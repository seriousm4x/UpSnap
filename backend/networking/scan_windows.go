package networking

import (
	"context"
	"encoding/binary"
	"net"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sys/windows"
)

var sendARP = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("SendARP")

// Windows manages the ARP retry timeout internally.
func scanLink(ctx context.Context, link arpLink, _ time.Duration, found Neighbors) error {
	group, pending := errgroup.WithContext(ctx)
	group.SetLimit(32)
	var mu sync.Mutex
	source := binary.LittleEndian.Uint32(link.source.AsSlice())
	for _, ip := range link.targets {
		if pending.Err() != nil {
			break
		}
		group.Go(func() error {
			if pending.Err() != nil {
				return pending.Err()
			}
			dst := binary.LittleEndian.Uint32(ip.AsSlice())
			var mac [8]byte
			size := uint32(len(mac))
			code, _, _ := sendARP.Call(uintptr(dst), uintptr(source), uintptr(unsafe.Pointer(&mac[0])), uintptr(unsafe.Pointer(&size)))
			switch syscall.Errno(code) {
			case 0:
				if size == 6 {
					mu.Lock()
					found[ip] = net.HardwareAddr(mac[:6])
					mu.Unlock()
				}
			case windows.ERROR_GEN_FAILURE, windows.ERROR_BAD_NET_NAME, windows.ERROR_NOT_FOUND, windows.ERROR_HOST_UNREACHABLE, windows.ERROR_TIMEOUT:
				// No neighbor answered.
			default:
				return syscall.Errno(code)
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return err
	}
	return ctx.Err()
}
