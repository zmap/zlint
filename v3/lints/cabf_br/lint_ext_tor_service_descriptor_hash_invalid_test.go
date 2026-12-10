package cabf_br

import (
	"testing"

	"github.com/zmap/zlint/v3/lint"
	"github.com/zmap/zlint/v3/test"
)

func TestTorDescHashInvalid(t *testing.T) {
	testCases := []struct {
		Name            string
		InputFilename   string
		ExpectedResult  lint.LintStatus
		ExpectedDetails string
	}{
		{
			Name:           "Onion subject, no service descriptor extension, before util.CABV201Date",
			InputFilename:  "onionSANEVBefore201.pem",
			ExpectedResult: lint.NE,
		},
		{
			Name:            "Onion subject, no service descriptor extension, after util.CABV201Date",
			InputFilename:   "onionSANEV.pem",
			ExpectedResult:  lint.Error,
			ExpectedDetails: "certificate contained a .onion domain but is missing a TorServiceDescriptor extension (oid 2.23.140.1.31)",
		},
		{
			Name:            "Onion subject, bad service descriptor, unknown hash algorithm",
			InputFilename:   "onionSANBadServDescUnknownHashAlg.pem",
			ExpectedResult:  lint.Error,
			ExpectedDetails: `TorServiceDescriptor extension (oid 2.23.140.1.31) contained a TorServiceDescriptorHash for Onion URI "https://zmap.onion" with an unknown hash algorithm`,
		},
		{
			Name:            "Onion subject, bad service descriptor, missing hostname",
			InputFilename:   "onionSANBadServDescInvalidUTF8OnionURI.pem",
			ExpectedResult:  lint.Error,
			ExpectedDetails: `TorServiceDescriptor extension (oid 2.23.140.1.31) contained TorServiceDescriptorHash object with Onion URI missing a hostname`,
		},
		{
			Name:            "Onion subject, bad service descriptor, hash alg and hash bit len mismatch",
			InputFilename:   "onionSANBadServDescHashMismatch.pem",
			ExpectedResult:  lint.Error,
			ExpectedDetails: `TorServiceDescriptor extension (oid 2.23.140.1.31) contained a TorServiceDescriptorHash with hash algorithm "SHA256" but only 128 bits of hash not 256`,
		},
		{
			Name:            "Multiple Onion subjects, one missing service descriptor hash entry",
			InputFilename:   "onionSANMissingServDescHash.pem",
			ExpectedResult:  lint.Error,
			ExpectedDetails: `.onion subject domain name "missing.onion" does not have a corresponding TorServiceDescriptorHash for its eTLD+1`,
		},
		{
			Name:            "More service descriptor hash entries than Onion subjects",
			InputFilename:   "onionSANTooManyServDesc.pem",
			ExpectedResult:  lint.Error,
			ExpectedDetails: `TorServiceDescriptor extension (oid 2.23.140.1.31) contained a TorServiceDescriptorHash with a hostname ("other.onion") not present as a subject in the certificate`,
		},
		{
			Name:           "Onion subject, valid service descriptor extension",
			InputFilename:  "onionSANGoodServDesc.pem",
			ExpectedResult: lint.Pass,
		},
		{
			Name:           "V3 address does not require TorServiceDescriptorHash",
			InputFilename:  "facebookOnionV3Address.pem",
			ExpectedResult: lint.NA,
		},
		{
			Name:           "V3 address with also a regular DNS name",
			InputFilename:  "onionV3AndDNS.pem",
			ExpectedResult: lint.NA,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			result := test.TestLint("e_ext_tor_service_descriptor_hash_invalid", tc.InputFilename)
			if result.Status != tc.ExpectedResult {
				t.Errorf("expected result %v was %v", tc.ExpectedResult, result.Status)
			}
			if result.Details != tc.ExpectedDetails {
				t.Errorf("expected result details %q was %q", tc.ExpectedDetails, result.Details)
			}
		})
	}
}

func TestTorDescHashOnionV2Names(t *testing.T) {
	testCases := []struct {
		name       string
		dnsNames   []string
		commonName string
		nonEV      bool
		isCA       bool
		want       lint.LintStatus
	}{
		{
			name:     "v2 base address",
			dnsNames: []string{"of3wk4tupf2ws33q.onion"},
			want:     lint.Error,
		},
		{
			name:     "v2 subdomain",
			dnsNames: []string{"www.of3wk4tupf2ws33q.onion"},
			want:     lint.Error,
		},
		{
			name:     "v2 wildcard",
			dnsNames: []string{"*.of3wk4tupf2ws33q.onion"},
			want:     lint.Error,
		},
		{
			name:     "v2 nested subdomain",
			dnsNames: []string{"api.www.of3wk4tupf2ws33q.onion"},
			want:     lint.Error,
		},
		{
			name:       "v2 common name",
			dnsNames:   []string{"example.com"},
			commonName: "www.of3wk4tupf2ws33q.onion",
			want:       lint.Error,
		},
		{
			name: "mixed v3 and v2 subdomain",
			dnsNames: []string{
				"facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfyd.onion",
				"www.of3wk4tupf2ws33q.onion",
			},
			want: lint.Error,
		},
		{
			name:     "v3 address",
			dnsNames: []string{"facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfyd.onion"},
			want:     lint.NA,
		},
		{
			name:     "v3 address with v2-shaped subdomain",
			dnsNames: []string{"of3wk4tupf2ws33q.facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfyd.onion"},
			want:     lint.NA,
		},
		{
			name:     "short onion address with v2-shaped subdomain",
			dnsNames: []string{"of3wk4tupf2ws33q.short.onion"},
			want:     lint.NA,
		},
		{
			name:     "invalid base32 address with v2-shaped subdomain",
			dnsNames: []string{"of3wk4tupf2ws33q.0f3wk4tupf2ws33q.onion"},
			want:     lint.NA,
		},
		{
			name: "v3 address and a non-onion TLD",
			dnsNames: []string{
				"facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfyd.onion",
				"of3wk4tupf2ws33q.notonion",
			},
			want: lint.NA,
		},
		{
			name:     "non-EV v2 subdomain",
			dnsNames: []string{"www.of3wk4tupf2ws33q.onion"},
			nonEV:    true,
			want:     lint.NA,
		},
		{
			name:     "CA v2 subdomain",
			dnsNames: []string{"www.of3wk4tupf2ws33q.onion"},
			isCA:     true,
			want:     lint.NA,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cert := test.ReadTestCert("onionSANEV.pem")
			cert.DNSNames = tc.dnsNames
			cert.Subject.CommonName = tc.commonName
			cert.IsCA = tc.isCA
			if tc.nonEV {
				cert.PolicyIdentifiers = nil
			}
			result := test.TestLintCert("e_ext_tor_service_descriptor_hash_invalid", cert, lint.NewEmptyConfig())
			if result.Status != tc.want {
				t.Errorf("expected result %v was %v", tc.want, result.Status)
			}
			wantDetails := ""
			if tc.want == lint.Error {
				wantDetails = "certificate contained a .onion domain but is missing a TorServiceDescriptor extension (oid 2.23.140.1.31)"
			}
			if result.Details != wantDetails {
				t.Errorf("expected result details %q was %q", wantDetails, result.Details)
			}
		})
	}
}
