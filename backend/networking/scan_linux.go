package networking

import (
	"encoding/binary"
	"errors"
	"net"

	"golang.org/x/sys/unix"
)

var arpProtocol = binary.NativeEndian.Uint16([]byte{0x08, 0x06})

func openARP(iface net.Interface) (int, int, error) {
	if err := acquireRaw(); err != nil {
		return -1, 0, err
	}
	fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_RAW|unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK, 0)
	if restoreErr := releaseRaw(); restoreErr != nil {
		if err == nil {
			unix.Close(fd)
		}
		return -1, 0, errors.Join(err, restoreErr)
	}
	if err != nil {
		return -1, 0, err
	}
	if err := unix.Bind(fd, &unix.SockaddrLinklayer{Protocol: arpProtocol, Ifindex: iface.Index}); err != nil {
		unix.Close(fd)
		return -1, 0, err
	}
	return fd, 64, nil
}

func sendARP(fd, index int, frame []byte) error {
	addr := &unix.SockaddrLinklayer{Protocol: arpProtocol, Ifindex: index, Halen: 6}
	copy(addr.Addr[:], frame[:6])
	return unix.Sendto(fd, frame, 0, addr)
}

func readARP(buf []byte, accept func([]byte)) {
	accept(buf)
}
