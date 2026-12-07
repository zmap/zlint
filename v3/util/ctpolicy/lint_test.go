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

package ctpolicy_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zmap/zcrypto/x509"
	"github.com/zmap/zcrypto/x509/ct"
	"github.com/zmap/zlint/v3/lint"
	_ "github.com/zmap/zlint/v3/lints/apple"
	_ "github.com/zmap/zlint/v3/lints/chrome"
	_ "github.com/zmap/zlint/v3/lints/community"
	_ "github.com/zmap/zlint/v3/lints/mozilla"
	"github.com/zmap/zlint/v3/util/ctpolicy"
)

// Two logs run by the same operator and one run by another.
const logList = `{"operators":[
 {"name":"A","logs":[
  {"log_id":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","state":{"usable":{"timestamp":"2026-01-01T00:00:00Z"}}},
  {"log_id":"AwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwM=","state":{"usable":{"timestamp":"2026-01-01T00:00:00Z"}}}]},
 {"name":"B","logs":[{"log_id":"AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=","state":{"usable":{"timestamp":"2026-01-01T00:00:00Z"}}}]}]}`

func sctFor(b byte) *ct.SignedCertificateTimestamp {
	var id ct.SHA256Hash
	for i := range id {
		id[i] = b
	}
	return &ct.SignedCertificateTimestamp{LogID: id, Timestamp: uint64(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC).UnixMilli())}
}

func subscriberCert(scts ...*ct.SignedCertificateTimestamp) *x509.Certificate {
	return &x509.Certificate{
		NotBefore:                      time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:                       time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC),
		SignedCertificateTimestampList: scts,
	}
}

func writeLogList(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "log_list.json")
	if err := os.WriteFile(path, []byte(logList), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLintNotApplicableWithoutLogList(t *testing.T) {
	l := &ctpolicy.Lint{Policy: ctpolicy.Chrome}
	if l.CheckApplies(subscriberCert(sctFor(1), sctFor(2))) {
		t.Error("lint must not apply when no log list is configured")
	}
}

func TestLintExecute(t *testing.T) {
	path := writeLogList(t)
	tests := []struct {
		name   string
		config ctpolicy.Config
		cert   *x509.Certificate
		want   lint.LintStatus
	}{
		{"two operators passes", ctpolicy.Config{LogListPath: path}, subscriberCert(sctFor(1), sctFor(2)), lint.Pass},
		{"one SCT warns", ctpolicy.Config{LogListPath: path}, subscriberCert(sctFor(1)), lint.Notice},
		{"same operator passes without cap", ctpolicy.Config{LogListPath: path}, subscriberCert(sctFor(1), sctFor(3)), lint.Pass},
		{"same operator warns with cap", ctpolicy.Config{LogListPath: path, CapSCTsPerOperator: true}, subscriberCert(sctFor(1), sctFor(3)), lint.Notice},
		{"unreadable log list is fatal", ctpolicy.Config{LogListPath: filepath.Join(t.TempDir(), "missing.json")}, subscriberCert(sctFor(1), sctFor(2)), lint.Fatal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := &ctpolicy.Lint{Policy: ctpolicy.Apple, Config: tc.config}
			if !l.CheckApplies(tc.cert) {
				t.Fatal("lint should apply when configured")
			}
			if got := l.Execute(tc.cert); got.Status != tc.want {
				t.Errorf("status=%v want %v details=%q", got.Status, tc.want, got.Details)
			}
		})
	}
}

func TestLogListIsCachedAcrossLintInstances(t *testing.T) {
	path := writeLogList(t)
	cfg := ctpolicy.Config{LogListPath: path}
	c := subscriberCert(sctFor(1), sctFor(2))
	if got := (&ctpolicy.Lint{Policy: ctpolicy.Chrome, Config: cfg}).Execute(c); got.Status != lint.Pass {
		t.Fatalf("first run: %v %q", got.Status, got.Details)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if got := (&ctpolicy.Lint{Policy: ctpolicy.Chrome, Config: cfg}).Execute(c); got.Status != lint.Pass {
		t.Errorf("a new Lint for the same path must reuse the parsed list, got %v %q", got.Status, got.Details)
	}
}

func TestLintsRegisteredAndConfigurable(t *testing.T) {
	names := []string{
		"n_ct_sct_apple_log_policy_unsatisfied",
		"n_ct_sct_chrome_log_policy_unsatisfied",
		"n_ct_sct_mozilla_log_policy_unsatisfied",
		"n_ct_sct_android_log_policy_unsatisfied",
	}
	path := writeLogList(t)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			registered := lint.GlobalRegistry().ByName(name)
			if registered == nil {
				t.Fatal("lint not registered")
			}
			cfg, err := lint.NewConfigFromString("[" + name + "]\nlog_list_path = '" + path + "'\n")
			if err != nil {
				t.Fatal(err)
			}
			instance := registered.Lint()
			if err := cfg.MaybeConfigure(instance, name); err != nil {
				t.Fatal(err)
			}
			c := subscriberCert(sctFor(1), sctFor(2))
			if !instance.CheckApplies(c) {
				t.Fatal("configured lint should apply")
			}
			if got := instance.Execute(c); got.Status != lint.Pass {
				t.Errorf("status=%v details=%q", got.Status, got.Details)
			}
		})
	}
}

func TestAppleCapConfigured(t *testing.T) {
	path := writeLogList(t)
	name := "n_ct_sct_apple_log_policy_unsatisfied"
	cfg, err := lint.NewConfigFromString("[" + name + "]\nlog_list_path = '" + path + "'\ncap_scts_per_operator = true\n")
	if err != nil {
		t.Fatal(err)
	}
	instance := lint.GlobalRegistry().ByName(name).Lint()
	if err := cfg.MaybeConfigure(instance, name); err != nil {
		t.Fatal(err)
	}
	if got := instance.Execute(subscriberCert(sctFor(1), sctFor(3))); got.Status != lint.Notice {
		t.Errorf("same-operator SCTs must warn when cap_scts_per_operator is set, got %v", got.Status)
	}
}
