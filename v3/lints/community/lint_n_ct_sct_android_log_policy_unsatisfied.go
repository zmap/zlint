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

package community

import (
	"github.com/zmap/zlint/v3/lint"
	"github.com/zmap/zlint/v3/util"
	"github.com/zmap/zlint/v3/util/ctpolicy"
)

func init() {
	lint.RegisterCertificateLint(&lint.CertificateLint{
		LintMetadata: lint.LintMetadata{
			Name:          "n_ct_sct_android_log_policy_unsatisfied",
			Description:   "Embedded SCTs must satisfy Android's CT policy using the configured Android CT log list in the Google v3 format",
			Citation:      "https://developer.android.com/privacy-and-security/certificate-transparency-policy",
			Source:        lint.Community,
			EffectiveDate: util.ChromeCTPolicyDate,
		},
		Lint: func() lint.LintInterface { return &ctpolicy.Lint{Policy: ctpolicy.Chrome} },
	})
}
