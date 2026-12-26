//go:build darwin || freebsd

package networking

import (
	"errors"
	"fmt"
	"net"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

func openARP(iface net.Interface) (int, int, error) {
	for i := 0; i < 256; i++ {
		path := "/dev/bpf"
		if runtime.GOOS == "darwin" {
			path = fmt.Sprintf("/dev/bpf%d", i)
		}
		fd, err := unix.Open(path, unix.O_RDWR|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
		if err == unix.EBUSY {
			continue
		}
		if err != nil {
			return -1, 0, err
		}
		size, err := configureBPF(fd, iface.Name)
		if err != nil {
			unix.Close(fd)
			return -1, 0, err
		}
		return fd, size, nil
	}
	return -1, 0, unix.EBUSY
}

func configureBPF(fd int, name string) (int, error) {
	if err := syscall.SetBpfInterface(fd, name); err != nil {
		return 0, err
	}
	link, err := syscall.BpfDatalink(fd)
	if err != nil {
		return 0, err
	}
	if link != syscall.DLT_EN10MB {
		return 0, errors.New("ARP requires Ethernet framing")
	}
	if err := syscall.SetBpfImmediate(fd, 1); err != nil {
		return 0, err
	}
	// Keep only Ethernet ARP replies, up to the end of the IPv4 target.
	filter := []syscall.BpfInsn{
		*syscall.BpfStmt(unix.BPF_LD|unix.BPF_H|unix.BPF_ABS, 12),
		*syscall.BpfJump(unix.BPF_JMP|unix.BPF_JEQ|unix.BPF_K, 0x0806, 0, 3),
		*syscall.BpfStmt(unix.BPF_LD|unix.BPF_H|unix.BPF_ABS, 20),
		*syscall.BpfJump(unix.BPF_JMP|unix.BPF_JEQ|unix.BPF_K, 2, 0, 1),
		*syscall.BpfStmt(unix.BPF_RET|unix.BPF_K, 42),
		*syscall.BpfStmt(unix.BPF_RET|unix.BPF_K, 0),
	}
	if err := syscall.SetBpf(fd, filter); err != nil {
		return 0, err
	}
	return syscall.BpfBuflen(fd)
}

func sendARP(fd, _ int, frame []byte) error {
	_, err := unix.Write(fd, frame)
	return err
}

func readARP(buf []byte, accept func([]byte)) {
	const align = syscall.BPF_ALIGNMENT
	for len(buf) >= unix.SizeofBpfHdr {
		h := (*unix.BpfHdr)(unsafe.Pointer(&buf[0]))
		start := int(h.Hdrlen)
		end := start + int(h.Caplen)
		if start == 0 || end > len(buf) {
			return
		}
		accept(buf[start:end])
		buf = buf[min(len(buf), (end+align-1)&^(align-1)):]
	}
}
