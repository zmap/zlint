package util

import "testing"

func TestGetHostEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		uri  string
		want string
	}{
		{"userinfo with colon and port", "https://user:pass@host.com:8443/path", "host.com"},
		{"userinfo with colon without port", "https://user:pass@host.com/path", "host.com"},
		{"ipv6 literal with port", "https://[2001:db8::1]:8443/path", "2001:db8::1"},
		{"ipv6 literal without port", "https://[2001:db8::1]/path", "2001:db8::1"},
		{"userinfo with colon and ipv6 literal", "https://user:pass@[::1]:8443/path", "::1"},
		{"trailing at sign", "https://user@/path", ""},
		{"unclosed ipv6 bracket", "https://[2001:db8::1/path", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			auth := GetAuthority(tc.uri)
			got := GetHost(auth)
			if got != tc.want {
				t.Fatalf("GetHost(GetAuthority(%q)) = %q, want %q (auth=%q)", tc.uri, got, tc.want, auth)
			}
		})
	}
	t.Run("AuthIsFQDNOrIP accepts ipv6 authority", func(t *testing.T) {
		if !AuthIsFQDNOrIP(GetAuthority("https://[2001:db8::1]:8443/path")) {
			t.Fatal("expected AuthIsFQDNOrIP to return true for valid IPv6 authority")
		}
	})
	t.Run("GetAuthority rejects scheme-less url", func(t *testing.T) {
		if got := GetAuthority("//host.com/path"); got != "" {
			t.Fatalf("GetAuthority without scheme = %q, want empty string", got)
		}
	})
}
