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
	"crypto/ecdsa"

	"github.com/zmap/zcrypto/x509"
	"github.com/zmap/zlint/v3/lint"
	"github.com/zmap/zlint/v3/util"
)

/************************************************
Chrome Root Program announcement, 3 December 2026
(https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o):

Starting at 00:00:00 UTC on March 15, 2027, Chrome blocks TLS server
authentication certificates that chain to a Chrome Root Store root where any
CA certificate in the chain has an ECDSA P-256 (secp256r1) key. The change
applies to all certificates, regardless of when they were issued or when they
expire. Subscriber (leaf) P-256 keys are not affected.

Because the distrust does not depend on issuance date, this lint applies to
every CA certificate regardless of its notBefore.
************************************************/

func init() {
	lint.RegisterCertificateLint(&lint.CertificateLint{
		LintMetadata: lint.LintMetadata{
			Name:          "e_ca_ecdsa_p256_key_not_allowed",
			Description:   "TLS server authentication CA certificates must not have an ECDSA P-256 public key",
			Citation:      "Chrome Root Program announcement, 3 December 2026 (enforced from 15 March 2027)",
			Source:        lint.ChromeRootStorePolicy,
			EffectiveDate: util.ZeroDate,
		},
		Lint: NewCAECDSAP256KeyNotAllowed,
	})
}

type caECDSAP256KeyNotAllowed struct{}

func NewCAECDSAP256KeyNotAllowed() lint.LintInterface {
	return &caECDSAP256KeyNotAllowed{}
}

func (l *caECDSAP256KeyNotAllowed) CheckApplies(c *x509.Certificate) bool {
	return util.IsCACert(c) && util.IsServerAuthCert(c) && c.PublicKeyAlgorithm == x509.ECDSA
}

func (l *caECDSAP256KeyNotAllowed) Execute(c *x509.Certificate) *lint.LintResult {
	var key *ecdsa.PublicKey
	switch k := c.PublicKey.(type) {
	case *x509.AugmentedECDSA:
		key = k.Pub
	case *ecdsa.PublicKey:
		key = k
	}
	if key == nil {
		return &lint.LintResult{Status: lint.Fatal, Details: "unable to parse ECDSA public key"}
	}

	if key.Params().Name == "P-256" {
		return &lint.LintResult{
			Status:  lint.Error,
			Details: "Chrome does not trust TLS server certificates whose chain includes a CA certificate with an ECDSA P-256 key",
		}
	}

	return &lint.LintResult{Status: lint.Pass}
}
