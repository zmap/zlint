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

package chrome

import (
	"testing"

	"github.com/zmap/zlint/v3/lint"
	"github.com/zmap/zlint/v3/test"
)

func TestCAECDSAP256KeyNotAllowed(t *testing.T) {
	testCases := []struct {
		desc string
		path string
		want lint.LintStatus
	}{
		{
			desc: "Sub-CA with serverAuth EKU and a P-256 key",
			path: "chrome_p256_subca_serverauth.pem",
			want: lint.Error,
		},
		{
			desc: "Sub-CA without an EKU extension and a P-256 key",
			path: "chrome_p256_subca_no_eku.pem",
			want: lint.Error,
		},
		{
			desc: "Sub-CA with a P-256 key issued in 2016 (applies regardless of issuance date)",
			path: "chrome_p256_subca_old.pem",
			want: lint.Error,
		},
		{
			desc: "Self-signed root with a P-256 key",
			path: "chrome_p256_root.pem",
			want: lint.Error,
		},
		{
			desc: "Sub-CA with a P-384 key",
			path: "chrome_p384_subca_serverauth.pem",
			want: lint.Pass,
		},
		{
			desc: "Sub-CA with a P-521 key",
			path: "chrome_p521_subca_serverauth.pem",
			want: lint.Pass,
		},
		{
			desc: "Sub-CA with an RSA key",
			path: "chrome_rsa_subca_serverauth.pem",
			want: lint.NA,
		},
		{
			desc: "S/MIME-only Sub-CA with a P-256 key",
			path: "chrome_p256_subca_smime.pem",
			want: lint.NA,
		},
		{
			desc: "Subscriber certificate with a P-256 key",
			path: "chrome_p256_subscriber.pem",
			want: lint.NA,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			out := test.TestLint("e_ca_ecdsa_p256_key_not_allowed", tc.path)
			if out.Status != tc.want {
				t.Errorf("expected status %s for %s, got %s", tc.want, tc.path, out.Status)
			}
		})
	}
}
