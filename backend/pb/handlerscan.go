package pb

import (
	"context"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/endobit/oui"
	"github.com/seriousm4x/upsnap/networking"
	"golang.org/x/sync/errgroup"
)

type scannedDevice struct {
	Name      string `json:"name"`
	IP        string `json:"ip"`
	MAC       string `json:"mac"`
	MACVendor string `json:"mac_vendor"`
}

func HandlerScan(e *core.RequestEvent) error {
	settings, err := e.App.FindFirstRecordByFilter("settings_private", "")
	if err != nil {
		return err
	}
	_, subnet, err := net.ParseCIDR(settings.GetString("scan_range"))
	if err != nil {
		return e.BadRequestError("Invalid scan range", err)
	}
	ctx := e.Request.Context()
	neighbors, err := networking.ScanARP(ctx, subnet)
	if err != nil {
		return e.BadRequestError(err.Error(), nil)
	}
	return e.JSON(http.StatusOK, map[string]any{
		"netmask": net.IP(subnet.Mask).String(),
		"devices": describeNeighbors(ctx, neighbors, net.DefaultResolver.LookupAddr),
	})
}

func describeNeighbors(ctx context.Context, neighbors networking.Neighbors, lookup func(context.Context, string) ([]string, error)) []scannedDevice {
	ips := slices.SortedFunc(maps.Keys(neighbors), netip.Addr.Compare)
	devices := make([]scannedDevice, len(ips))
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var group errgroup.Group
	group.SetLimit(16)
	for i, ip := range ips {
		mac := neighbors[ip]
		vendor := oui.VendorFromMAC(mac)
		if vendor == "" {
			vendor = "Unknown"
		}
		devices[i] = scannedDevice{vendor, ip.String(), strings.ToUpper(mac.String()), vendor}
		if ctx.Err() == nil {
			group.Go(func() error {
				names, err := lookup(ctx, ip.String())
				if err == nil && len(names) > 0 {
					if name := strings.TrimSuffix(names[0], "."); name != "" {
						devices[i].Name = name
					}
				}
				return nil
			})
		}
	}
	group.Wait()
	return devices
}
