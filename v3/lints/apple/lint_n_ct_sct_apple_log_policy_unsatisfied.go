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

package apple

import (
	"github.com/zmap/zlint/v3/lint"
	"github.com/zmap/zlint/v3/util"
	"github.com/zmap/zlint/v3/util/ctpolicy"
)

func init() {
	lint.RegisterCertificateLint(&lint.CertificateLint{
		LintMetadata: lint.LintMetadata{
			Name:          "n_ct_sct_apple_log_policy_unsatisfied",
			Description:   "Embedded SCTs must satisfy Apple's CT policy using the configured Apple CT log list. The per-operator maximum on Apple's policy page is only checked when cap_scts_per_operator is set",
			Citation:      "https://support.apple.com/en-us/103214",
			Source:        lint.AppleRootStorePolicy,
			EffectiveDate: util.AppleCTPolicyDate,
		},
		Lint: func() lint.LintInterface { return &ctpolicy.Lint{Policy: ctpolicy.Apple} },
	})
}
