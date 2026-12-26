package pb

import (
	"context"
	"net"
	"net/netip"
	"strings"
	"testing"

	"github.com/seriousm4x/upsnap/networking"
)

func TestDescribeNeighbors(t *testing.T) {
	neighbors := networking.Neighbors{
		netip.MustParseAddr("192.0.2.10"): {0, 0, 12, 0, 0, 10},
		netip.MustParseAddr("192.0.2.2"):  {2, 0, 0, 0, 0, 2},
		netip.MustParseAddr("192.0.2.11"): {2, 0, 0, 0, 0, 11},
	}
	lookup := func(_ context.Context, ip string) ([]string, error) {
		if ip == "192.0.2.2" {
			return []string{"desktop.local."}, nil
		}
		return nil, &net.DNSError{IsNotFound: true}
	}
	devices := describeNeighbors(t.Context(), neighbors, lookup)
	if len(devices) != 3 || devices[0].Name != "desktop.local" || devices[1].MAC != "00:00:0C:00:00:0A" || !strings.Contains(devices[1].MACVendor, "Cisco") || devices[1].Name != devices[1].MACVendor || devices[2].Name != "Unknown" {
		t.Fatalf("unexpected results: %+v", devices)
	}
	if describeNeighbors(t.Context(), nil, lookup) == nil {
		t.Fatal("empty scan should return an array")
	}
}
