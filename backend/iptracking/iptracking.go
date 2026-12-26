// Package iptracking updates the stored ip addresses of opted-in devices by
// scanning their local subnets for their mac addresses.
package iptracking

import (
	"context"
	"net"
	"sync/atomic"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/seriousm4x/upsnap/logging"
	"github.com/seriousm4x/upsnap/networking"
)

var sweepRunning atomic.Bool

// sweepOwed marks that a periodic sweep was skipped while no realtime
// clients were connected, so the next client to connect gets a catch-up
// sweep. Starts true so the first client after boot gets fresh ips.
var sweepOwed atomic.Bool

func init() {
	sweepOwed.Store(true)
}

var scanARP = networking.ScanARP

// TrackAllSubnets scans the local subnets of devices with ip tracking enabled
// and updates their ip address if their mac address is found at a different
// one. Non-scannable subnets are silently skipped, but their devices can
// still be updated by another subnet's scan that finds their mac address,
// as long as the new ip stays within the device's own subnet.
func TrackAllSubnets(app core.App) {
	log := logging.Logger(app)
	// skip if the previous sweep is still running
	if !sweepRunning.CompareAndSwap(false, true) {
		return
	}
	defer sweepRunning.Store(false)

	devices, err := app.FindRecordsByFilter("devices", "track_ip = true", "", 0, 0)
	if err != nil {
		log.Error("Failed to load devices for IP tracking", "error", err)
		return
	}

	// collect the unique scannable subnets of the tracked devices
	subnets := make(map[string]*net.IPNet)
	for _, device := range devices {
		subnet, err := networking.DeviceSubnet(device.GetString("ip"), device.GetString("netmask"))
		if err != nil {
			log.Error("Failed to determine device subnet for IP tracking", "device", device.GetString("name"), "error", err)
			continue
		}
		if networking.ValidateScannableSubnet(subnet) != nil {
			continue
		}
		subnets[subnet.String()] = subnet
	}

	for cidr, subnet := range subnets {
		if err := TrackOneSubnet(app, subnet); err != nil {
			log.Error("IP tracking scan failed", "subnet", cidr, "error", err)
		}
	}
}

// PeriodicSweep runs the scheduled sweep, or skips it when paused — no
// realtime clients connected while lazy_ping is on — owing a catch-up
// sweep to the next client that connects.
func PeriodicSweep(app core.App, pause bool) {
	if pause {
		sweepOwed.Store(true)
		return
	}
	TrackAllSubnets(app)
}

// CatchUpSweep runs a sweep if one is owed, i.e. the periodic sweep was
// skipped while nobody was connected or hasn't run since boot. Clients
// connecting while sweeps run on schedule trigger nothing.
func CatchUpSweep(app core.App) {
	if !sweepOwed.CompareAndSwap(true, false) {
		return
	}
	TrackAllSubnets(app)
}

// TrackOneSubnet runs an ARP scan of the given subnet and updates the ip
// address of any ip-tracked device whose mac address is found at a new
// address within its own subnet. Returns an error for a non-scannable subnet.
func TrackOneSubnet(app core.App, subnet *net.IPNet) error {
	log := logging.Logger(app)
	if err := networking.ValidateScannableSubnet(subnet); err != nil {
		return err
	}

	scan, err := scanARP(context.Background(), subnet)
	if err != nil {
		return err
	}
	macToIp := make(map[string]string, len(scan))
	for ip, mac := range scan {
		key := mac.String()
		if _, seen := macToIp[key]; seen {
			// A proxy or multi-address host cannot identify a unique new IP.
			macToIp[key] = ""
		} else {
			macToIp[key] = ip.String()
		}
	}

	devices, err := app.FindRecordsByFilter("devices", "track_ip = true", "", 0, 0)
	if err != nil {
		return err
	}

	for _, device := range devices {
		parsedMac, err := net.ParseMAC(device.GetString("mac"))
		if err != nil {
			continue
		}
		newIp := macToIp[parsedMac.String()]
		if newIp == "" || newIp == device.GetString("ip") {
			continue
		}
		// only move a device within its own subnet, so that a scan can't
		// relocate devices tracked on other subnets that see the same mac
		deviceSubnet, err := networking.DeviceSubnet(device.GetString("ip"), device.GetString("netmask"))
		if err != nil || !deviceSubnet.Contains(net.ParseIP(newIp)) {
			continue
		}
		oldIP := device.GetString("ip")
		device.Set("ip", newIp)
		// only write the changed ip field to avoid clobbering concurrent
		// status updates from the ping and wake/shutdown cronjobs
		device.IgnoreUnchangedFields(true)
		if err := app.Save(device); err != nil {
			log.Error("Failed to save tracked device IP", "device", device.GetString("name"), "error", err)
		} else {
			log.Info("Device IP changed", "device", device.GetString("name"), "from", oldIP, "to", newIp)
		}
	}
	return nil
}
