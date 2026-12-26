//go:build linux

package networking

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	probing "github.com/prometheus-community/pro-bing"
	"kernel.org/pub/linux/libs/security/libcap/cap"
)

// libcap changes process-wide flags. Overlapping pings and discovery must
// restore the original state only after the last user has finished.
var rawAccess struct {
	sync.Mutex
	users    int
	original *cap.Set
}

func acquireRaw() error {
	rawAccess.Lock()
	defer rawAccess.Unlock()
	if rawAccess.users == 0 {
		current := cap.GetProc()
		if on, _ := current.GetFlag(cap.Permitted, cap.NET_RAW); !on {
			return fmt.Errorf("NET_RAW capability is required")
		}
		if on, _ := current.GetFlag(cap.Effective, cap.NET_RAW); !on {
			effective, err := current.Dup()
			if err != nil {
				return err
			}
			if err := effective.SetFlag(cap.Effective, true, cap.NET_RAW); err != nil {
				return err
			}
			if err := effective.SetProc(); err != nil {
				return err
			}
			rawAccess.original = current
		}
	}
	rawAccess.users++
	return nil
}

func releaseRaw() error {
	rawAccess.Lock()
	defer rawAccess.Unlock()
	rawAccess.users--
	if rawAccess.users == 0 && rawAccess.original != nil {
		if err := rawAccess.original.SetProc(); err != nil {
			return fmt.Errorf("restore NET_RAW capability: %w", err)
		}
		rawAccess.original = nil
	}
	return nil
}

func PingDevice(device *core.Record) (bool, error) {
	ping_cmd := device.GetString("ping_cmd")
	if ping_cmd == "" {
		ip, err := ResolveToIPAddr(device.GetString("ip"))
		if err != nil {
			return false, err
		}
		if ip == "" {
			return false, nil
		}
		pinger, err := probing.NewPinger(ip)
		if err != nil {
			return false, err
		}
		pinger.Count = 1
		pinger.Timeout = 500 * time.Millisecond

		privileged := true
		privilegedEnv := os.Getenv("UPSNAP_PING_PRIVILEGED")
		if privilegedEnv != "" {
			privileged, err = strconv.ParseBool(privilegedEnv)
			if err != nil {
				privileged = false
			}
		}
		if privileged {
			if err := acquireRaw(); err != nil {
				return false, err
			}
		}
		pinger.SetPrivileged(privileged)

		err = pinger.Run()
		if privileged {
			if restoreErr := releaseRaw(); restoreErr != nil {
				return false, errors.Join(err, restoreErr)
			}
		}
		if err != nil {
			if isNoRouteOrDownError(err) {
				return false, nil
			}
			return false, err
		}
		stats := pinger.Statistics()
		return stats.PacketLoss == 0, nil
	} else {
		var shell string
		var shell_arg string

		shell = "/bin/sh"
		shell_arg = "-c"

		cmd := exec.Command(shell, shell_arg, ping_cmd)
		err := cmd.Run()

		if err != nil {
			if _, ok := err.(*exec.ExitError); ok {
				return false, nil
			}
			return false, err
		}
		return true, nil
	}
}
