package util

import "testing"

func TestIsOnionV2Address(t *testing.T) {
	testCases := []struct {
		name string
		want bool
	}{
		{"of3wk4tupf2ws33q.onion", true},
		{"www.of3wk4tupf2ws33q.onion", true},
		{"*.of3wk4tupf2ws33q.onion", true},
		{"api.www.of3wk4tupf2ws33q.onion", true},
		{"of3wk4tupf2ws33q.short.onion", false},
		{"of3wk4tupf2ws33q.0f3wk4tupf2ws33q.onion", false},
		{"facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfyd.onion", false},
		{"of3wk4tupf2ws33q.facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfyd.onion", false},
		{"of3wk4tupf2ws33q.notonion", false},
		{"of3wk4tupf2ws33q.com", false},
		{"onion", false},
		{"", false},
		{"of3wk4tupf2ws33.onion", false},
		{"of3wk4tupf2ws33qq.onion", false},
		{"0f3wk4tupf2ws33q.onion", false},
		{"OF3WK4TUPF2WS33Q.onion", false},
		{"of3wk4tupf2ws33q.ONION", false},
		{"of3wk4tupf2ws33q.onion.", false},
		{"of3wk4tupf2ws33q..onion", false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsOnionV2Address(tc.name); got != tc.want {
				t.Errorf("IsOnionV2Address(%q) = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}

func TestIsOnionV3(t *testing.T) {
	data := []struct {
		in   string
		want bool
	}{
		{
			"*.facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfyd.onion",
			true,
		},
		{
			"*.facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfyd.com",
			false,
		},
		{
			// Tricky to spot, but different final byte (e instead of d)
			"*.facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfye.onion",
			false,
		},
		{
			"pg6mmjiyjmcrsslvykfwnntlaru7p5svn6y2ymmju6nubxndf4pscryd.onion",
			true,
		},

		{
			"sp3k262uwy4r2k3ycr5awluarykdpag6a7y33jxop4cs2lu5uz5sseqd.onion",
			true,
		},

		{
			"xa4r2iadxm55fbnqgwwi5mymqdcofiu3w6rpbtqn7b2dyn7mgwj64jyd.onion",
			true,
		},
		{
			"facebook.onion",
			false,
		},
		{
			// Trigger bad base32 decoding with the leading #
			"#a4r2iadxm55fbnqgwwi5mymqdcofiu3w6rpbtqn7b2dyn7mgwj64jyd.onion",
			false,
		},
	}
	for _, test := range data {
		test := test
		t.Run(test.in, func(t *testing.T) {
			got := IsOnionV3Address(test.in)
			if got != test.want {
				t.Errorf("expected %v got %v", test.want, got)
			}
		})
	}
}

func TestAllAreOnionV3(t *testing.T) {
	data := []struct {
		in   []string
		want bool
	}{
		{
			[]string{"*.facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfyd.onion"},
			true,
		},
		{
			[]string{},
			true,
		},
		{
			[]string{
				"pg6mmjiyjmcrsslvykfwnntlaru7p5svn6y2ymmju6nubxndf4pscryd.onion",
				"sp3k262uwy4r2k3ycr5awluarykdpag6a7y33jxop4cs2lu5uz5sseqd.onion",
				"xa4r2iadxm55fbnqgwwi5mymqdcofiu3w6rpbtqn7b2dyn7mgwj64jyd.onion",
			},
			true,
		},
		{
			[]string{
				"pg6mmjiyjmcrsslvykfwnntlaru7p5svn6y2ymmju6nubxndf4pscryd.onion",
				"facebook.com",
				"xa4r2iadxm55fbnqgwwi5mymqdcofiu3w6rpbtqn7b2dyn7mgwj64jyd.onion",
			},
			false,
		},
		{
			[]string{
				"facebook.com",
				"pg6mmjiyjmcrsslvykfwnntlaru7p5svn6y2ymmju6nubxndf4pscryd.onion",
				"xa4r2iadxm55fbnqgwwi5mymqdcofiu3w6rpbtqn7b2dyn7mgwj64jyd.onion",
			},
			false,
		},
		{
			[]string{
				"pg6mmjiyjmcrsslvykfwnntlaru7p5svn6y2ymmju6nubxndf4pscryd.onion",
				"xa4r2iadxm55fbnqgwwi5mymqdcofiu3w6rpbtqn7b2dyn7mgwj64jyd.onion",
				"facebook.com",
			},
			false,
		},
	}
	for _, test := range data {
		test := test
		var name string
		if len(test.in) == 0 {
			name = "empty"
		} else {
			name = test.in[0]
		}
		t.Run(name, func(t *testing.T) {
			got := allAreOnionVX(test.in, IsOnionV3Address)
			if got != test.want {
				t.Errorf("expected %v got %v", test.want, got)
			}
		})
	}
}

func TestAtLeastOneIsOnionV2(t *testing.T) {
	data := []struct {
		in   []string
		want bool
	}{
		{
			[]string{"*.facebookwkhpilnemxj7asaniu7vnjjbiltxjqhye3mhbshg7kx5tfyd.onion"},
			false,
		},
		{
			[]string{},
			false,
		},
		{
			[]string{
				"u6nubxndf4pscryd.onion",
				"sp3k262uwy4r2k3ycr5awluarykdpag6a7y33jxop4cs2lu5uz5sseqd.onion",
				"xa4r2iadxm55fbnqgwwi5mymqdcofiu3w6rpbtqn7b2dyn7mgwj64jyd.onion",
			},
			true,
		},
		{
			[]string{
				"pg6mmjiyjmcrsslvykfwnntlaru7p5svn6y2ymmju6nubxndf4pscryd.onion",
				"u6nubxndf4pscryd.onion",
				"xa4r2iadxm55fbnqgwwi5mymqdcofiu3w6rpbtqn7b2dyn7mgwj64jyd.onion",
			},
			true,
		},
		{
			[]string{
				"facebook.com",
				"pg6mmjiyjmcrsslvykfwnntlaru7p5svn6y2ymmju6nubxndf4pscryd.onion",
				"u6nubxndf4pscryd.onion",
			},
			true,
		},
		{
			[]string{
				"pg6mmjiyjmcrsslvykfwnntlaru7p5svn6y2ymmju6nubxndf4pscryd.onion",
				"xa4r2iadxm55fbnqgwwi5mymqdcofiu3w6rpbtqn7b2dyn7mgwj64jyd.onion",
				"facebook.com",
			},
			false,
		},
		{
			[]string{"barelabelonion"}, false,
		},
		{
			[]string{"zmap.io", "of3wk4tupf2ws33q.onion"},
			true,
		},
	}
	for _, test := range data {
		test := test
		var name string
		if len(test.in) == 0 {
			name = "empty"
		} else {
			name = test.in[0]
		}
		t.Run(name, func(t *testing.T) {
			got := anyAreOnionVX(test.in, IsOnionV2Address)
			if got != test.want {
				t.Errorf("expected %v got %v", test.want, got)
			}
		})
	}
}
