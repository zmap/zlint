/*
 * ZLint Copyright 2026 Regents of the University of Michigan
 *
 * Licensed under the Apache License, Version 2.0 (the "License"); you may not
 * use this file except in compliance with the License. You may obtain a copy
 * of the License at http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
 * implied. See the License for the specific language governing
 * permissions and limitations under the License.
 */

package mozilla

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zmap/zcrypto/x509"
	"github.com/zmap/zcrypto/x509/ct"
	"github.com/zmap/zlint/v3/lint"
)

const lintName = "n_ct_sct_mozilla_log_policy_unsatisfied"

// Two logs from different operators.
const logList = `{"operators":[
 {"name":"A","logs":[{"log_id":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","state":{"usable":{"timestamp":"2026-01-01T00:00:00Z"}}}]},
 {"name":"B","logs":[{"log_id":"AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=","state":{"usable":{"timestamp":"2026-01-01T00:00:00Z"}}}]}]}`

func sctFor(b byte) *ct.SignedCertificateTimestamp {
	var id ct.SHA256Hash
	for i := range id {
		id[i] = b
	}
	return &ct.SignedCertificateTimestamp{LogID: id, Timestamp: uint64(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC).UnixMilli())}
}

func testCert(scts ...*ct.SignedCertificateTimestamp) *x509.Certificate {
	return &x509.Certificate{
		NotBefore:                      time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:                       time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC),
		SignedCertificateTimestampList: scts,
	}
}

func TestMozillaCTLogPolicy(t *testing.T) {
	registered := lint.GlobalRegistry().ByName(lintName)
	if registered == nil {
		t.Fatal("lint not registered")
	}
	if registered.Source != lint.MozillaRootStorePolicy {
		t.Errorf("source=%v want lint.MozillaRootStorePolicy", registered.Source)
	}

	path := filepath.Join(t.TempDir(), "log_list.json")
	if err := os.WriteFile(path, []byte(logList), 0o600); err != nil {
		t.Fatal(err)
	}
	configured, err := lint.NewConfigFromString("[" + lintName + "]\nlog_list_path = '" + path + "'\n")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		configure bool
		cert      *x509.Certificate
		applies   bool
		want      lint.LintStatus
	}{
		{"unconfigured lint does not apply", false, testCert(sctFor(1), sctFor(2)), false, lint.NA},
		{"two operators pass", true, testCert(sctFor(1), sctFor(2)), true, lint.Pass},
		{"a single SCT is a notice", true, testCert(sctFor(1)), true, lint.Notice},
		{"no SCTs is a notice", true, testCert(), true, lint.Notice},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			instance := registered.Lint()
			if tc.configure {
				if err := configured.MaybeConfigure(instance, lintName); err != nil {
					t.Fatal(err)
				}
			}
			if got := instance.CheckApplies(tc.cert); got != tc.applies {
				t.Fatalf("CheckApplies=%v want %v", got, tc.applies)
			}
			if !tc.applies {
				return
			}
			if got := instance.Execute(tc.cert); got.Status != tc.want {
				t.Errorf("status=%v want %v details=%q", got.Status, tc.want, got.Details)
			}
		})
	}
}
