package networking

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"time"
)

type Neighbors map[netip.Addr]net.HardwareAddr

type arpLink struct {
	iface   net.Interface
	source  netip.Addr
	targets []netip.Addr
}

func targetsOnLink(requested, local netip.Prefix) []netip.Addr {
	if !requested.Overlaps(local) {
		return nil
	}
	network := requested.Masked()
	if local.Bits() > network.Bits() {
		network = local.Masked()
	}
	var targets []netip.Addr
	for ip := network.Addr(); network.Contains(ip); ip = ip.Next() {
		if ip == local.Addr() || ip.IsMulticast() || ip.IsUnspecified() {
			continue
		}
		// /31 links have two usable addresses. A /32 selects a single host.
		if local.Bits() < 31 && (ip == local.Masked().Addr() || !local.Contains(ip.Next())) {
			continue
		}
		targets = append(targets, ip)
	}
	return targets
}

var scanSlot = make(chan struct{}, 1)

// ScanARP shares one local discovery path between the dashboard and IP tracking.
func ScanARP(ctx context.Context, subnet *net.IPNet) (Neighbors, error) {
	prefix, err := netip.ParsePrefix(subnet.String())
	if err != nil || !prefix.Addr().Is4() || prefix.Bits() < 16 {
		return nil, errors.New("ARP discovery requires an IPv4 range of /16 or smaller")
	}
	timeout := 500 * time.Millisecond
	if value := os.Getenv("UPSNAP_SCAN_TIMEOUT"); value != "" {
		timeout, err = time.ParseDuration(value)
		if err != nil || timeout <= 0 {
			return nil, errors.New("UPSNAP_SCAN_TIMEOUT must be a positive duration, e.g. 500ms")
		}
	}
	select {
	case scanSlot <- struct{}{}:
		defer func() { <-scanSlot }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	found := Neighbors{}
	attached := false
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagBroadcast == 0 || len(iface.HardwareAddr) != 6 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			return nil, err
		}
		seen := map[netip.Addr]bool{}
		var networks []netip.Prefix
		for _, addr := range addrs {
			local, err := netip.ParsePrefix(addr.String())
			if err == nil && local.Overlaps(prefix) {
				networks = append(networks, local)
				seen[local.Addr()] = true
			}
		}
		for _, local := range networks {
			attached = true
			link := arpLink{iface: iface, source: local.Addr()}
			for _, ip := range targetsOnLink(prefix, local) {
				if !seen[ip] {
					seen[ip] = true
					link.targets = append(link.targets, ip)
				}
			}
			if len(link.targets) > 0 {
				if err := scanLink(ctx, link, timeout, found); err != nil {
					return nil, fmt.Errorf("ARP discovery on %s: %w", iface.Name, err)
				}
			}
		}
	}
	if !attached {
		return nil, errors.New("scan range does not overlap a directly attached IPv4 network")
	}
	return found, nil
}
