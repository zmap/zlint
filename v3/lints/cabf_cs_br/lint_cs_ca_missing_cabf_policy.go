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
	"github.com/zmap/zcrypto/x509"
	"github.com/zmap/zlint/v3/lint"
	"github.com/zmap/zlint/v3/util"
)

func init() {
	lint.RegisterCertificateLint(&lint.CertificateLint{
		LintMetadata: lint.LintMetadata{
			Name:                    "e_cs_ca_missing_cabf_policy",
			Description:             "Checks for required CABF-reserved policy OIDs in SubCAs for Code Signing or Time Stamping",
			Citation:                "CABF CS BRs, Section 7.1.6.1 (Reserved Certificate Policy Identifiers)",
			Source:                  lint.CABFCSBaselineRequirements,
			EffectiveDate:           util.CABF_CS_BRs_3_0_Date,
			OverrideFrameworkFilter: true,
		},
		Lint: NewCSCAMissingCABFPolicy,
	})
}

type CSCAMissingCABFPolicy struct{}

func NewCSCAMissingCABFPolicy() lint.LintInterface {
	return &CSCAMissingCABFPolicy{}
}

func (l *CSCAMissingCABFPolicy) CheckApplies(c *x509.Certificate) bool {
	return util.IsCACert(c) && !util.IsSelfSigned(c)
}

func (l *CSCAMissingCABFPolicy) Execute(c *x509.Certificate) *lint.LintResult {

	if util.HasEKU(c, x509.ExtKeyUsageCodeSigning) &&
		!util.IsCodeSigning(c.PolicyIdentifiers) {
		return &lint.LintResult{
			Status:  lint.Error,
			Details: "Missing CABF-Reserved Certificate Policy Identifier for Code Signing",
		}
	}

	if util.HasEKU(c, x509.ExtKeyUsageTimeStamping) &&
		!util.IsTimeStamping(c.PolicyIdentifiers) {
		return &lint.LintResult{
			Status:  lint.Error,
			Details: "Missing CABF-Reserved Certificate Policy Identifier for Time Stamping",
		}
	}

	return &lint.LintResult{Status: lint.Pass}
}
