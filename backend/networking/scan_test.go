package networking

import (
	"net"
	"net/netip"
	"slices"
	"testing"
)

func TestTargetsOnLink(t *testing.T) {
	for _, tc := range []struct {
		request, local string
		want           []string
	}{
		{"10.0.0.0/16", "10.0.2.1/30", []string{"10.0.2.2"}},
		{"10.0.2.8/31", "10.0.2.1/24", []string{"10.0.2.8", "10.0.2.9"}},
		{"10.0.2.0/31", "10.0.2.0/31", []string{"10.0.2.1"}},
		{"10.0.2.23/32", "10.0.2.1/24", []string{"10.0.2.23"}},
		{"10.0.2.255/32", "10.0.2.1/24", nil},
		{"10.0.2.1/32", "10.0.2.1/24", nil},
		{"10.0.3.0/24", "10.0.2.1/24", nil},
	} {
		ips := targetsOnLink(netip.MustParsePrefix(tc.request), netip.MustParsePrefix(tc.local))
		var got []string
		for _, ip := range ips {
			got = append(got, ip.String())
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s on %s: got %v, want %v", tc.request, tc.local, got, tc.want)
		}
	}
}

func TestARPValidation(t *testing.T) {
	for _, cidr := range []string{"::/64", "10.0.0.0/8"} {
		_, subnet, _ := net.ParseCIDR(cidr)
		if _, err := ScanARP(t.Context(), subnet); err == nil {
			t.Errorf("accepted %s", cidr)
		}
	}
	_, subnet, _ := net.ParseCIDR("192.0.2.0/24")
	for _, value := range []string{"0s", "-1ms", "invalid"} {
		t.Setenv("UPSNAP_SCAN_TIMEOUT", value)
		if _, err := ScanARP(t.Context(), subnet); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
}
