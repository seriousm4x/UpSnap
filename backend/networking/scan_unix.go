//go:build linux || darwin || freebsd

package networking

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"time"

	"golang.org/x/sys/unix"
)

// Ethernet II, ARP, Ethernet/IPv4, six-byte MAC and four-byte IPv4 addresses.
var arpHeader = []byte{0x08, 0x06, 0, 1, 0x08, 0, 6, 4, 0}

func (l arpLink) request(ip netip.Addr) []byte {
	frame := make([]byte, 60)
	copy(frame, []byte{255, 255, 255, 255, 255, 255})
	copy(frame[6:], l.iface.HardwareAddr)
	copy(frame[12:], arpHeader)
	frame[21] = 1
	copy(frame[22:], l.iface.HardwareAddr)
	copy(frame[28:], l.source.AsSlice())
	copy(frame[38:], ip.AsSlice())
	return frame
}

func (l arpLink) accept(frame []byte, sent map[netip.Addr]bool, found Neighbors) {
	if len(frame) < 42 || !bytes.Equal(frame[12:21], arpHeader) || frame[21] != 2 ||
		!bytes.Equal(frame[32:38], l.iface.HardwareAddr) || !bytes.Equal(frame[38:42], l.source.AsSlice()) {
		return
	}
	mac := net.HardwareAddr(frame[22:28])
	ip := netip.AddrFrom4([4]byte(frame[28:32]))
	if !sent[ip] || mac[0]&1 != 0 || [6]byte(mac) == [6]byte{} || !bytes.Equal(frame[6:12], mac) || bytes.Equal(mac, l.iface.HardwareAddr) {
		return
	}
	found[ip] = bytes.Clone(mac)
}

func scanLink(ctx context.Context, link arpLink, timeout time.Duration, found Neighbors) error {
	fd, size, err := openARP(link.iface)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	buf := make([]byte, size)
	poll := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	sent := make(map[netip.Addr]bool, len(link.targets))
	accept := func(frame []byte) { link.accept(frame, sent, found) }
	// Interleave bounded batches with reads so replies cannot fill the socket.
	for batch := range slices.Chunk(link.targets, 8) {
		for _, ip := range batch {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := sendARP(fd, link.iface.Index, link.request(ip)); err != nil {
				return err
			}
			sent[ip] = true
		}
		wait := 10 * time.Millisecond
		if len(sent) == len(link.targets) {
			wait = timeout
		}
		until := time.Now().Add(wait)
		for time.Now().Before(until) {
			if err := ctx.Err(); err != nil {
				return err
			}
			ms := min(100, int(time.Until(until).Milliseconds())+1)
			n, err := unix.Poll(poll, max(0, ms))
			if err == unix.EINTR || n == 0 && err == nil {
				continue
			}
			if err != nil {
				return err
			}
			if poll[0].Revents&unix.POLLIN == 0 {
				return errors.New("ARP socket unavailable")
			}
			n, err = unix.Read(fd, buf)
			if err == unix.EINTR || err == unix.EAGAIN {
				continue
			}
			if err != nil {
				return err
			}
			readARP(buf[:n], accept)
		}
	}
	return nil
}
