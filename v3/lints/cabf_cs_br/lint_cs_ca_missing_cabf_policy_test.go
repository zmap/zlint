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

package cabf_cs_br

import (
	"testing"

	"github.com/zmap/zlint/v3/lint"
	"github.com/zmap/zlint/v3/test"
)

func TestCSCAMissingCABFPolicy(t *testing.T) {
	testCases := []struct {
		Desc string
		Path string
		Want lint.LintStatus
	}{
		{
			Desc: "Subscriber certificate (out of scope)",
			Path: "code_signing/cs_ca0_rootx_csx_evx_tsx_cpx_effx.pem",
			Want: lint.NA,
		},
		{
			Desc: "Root CA certificate (out of scope)",
			Path: "code_signing/cs_ca1_root1_csx_evx_tsx_cpx_effx.pem",
			Want: lint.NA,
		},
		{
			Desc: "Normal SubCA, but not for Code Signing nor Time Stamping",
			Path: "code_signing/cs_ca1_root0_cs0_evx_ts0_cpx_effx.pem",
			Want: lint.Pass,
		},
		{
			Desc: "Code Signing SubCA with wrong Policy OID(s), issued after effective date",
			Path: "code_signing/cs_ca1_root0_cs1_evx_ts0_cp0_eff1.pem",
			Want: lint.Error,
		},
		{
			Desc: "Code Signing SubCA with wrong Policy OID(s), issued before effective date",
			Path: "code_signing/cs_ca1_root0_cs1_evx_ts0_cp0_eff0.pem",
			Want: lint.NE,
		},
		{
			Desc: "Code Signing SubCA with correct Policy OID (non-EV)",
			Path: "code_signing/cs_ca1_root0_cs1_ev0_ts0_cp1_eff1.pem",
			Want: lint.Pass,
		},
		{
			Desc: "Code Signing SubCA with correct Policy OID (EV)",
			Path: "code_signing/cs_ca1_root0_cs1_ev1_ts0_cp1_eff1.pem",
			Want: lint.Pass,
		},
		{
			Desc: "Time Stamping SubCA with wrong Policy OID(s), issued after effective date",
			Path: "code_signing/cs_ca1_root0_cs0_evx_ts1_cp0_eff1.pem",
			Want: lint.Error,
		},
		{
			Desc: "Time Stamping SubCA with wrong Policy OID(s), issued before effective date",
			Path: "code_signing/cs_ca1_root0_cs0_evx_ts1_cp0_eff0.pem",
			Want: lint.NE,
		},
		{
			Desc: "Time Stamping SubCA with correct Policy OID(s)",
			Path: "code_signing/cs_ca1_root0_cs0_evx_ts1_cp1_eff1.pem",
			Want: lint.Pass,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.Desc, func(t *testing.T) {
			result := test.TestLint("e_cs_ca_missing_cabf_policy", tc.Path)
			if result.Status != tc.Want {
				t.Errorf("expected result was %v, got %v\n", tc.Want, result.Status)
			}
		})
	}
}
