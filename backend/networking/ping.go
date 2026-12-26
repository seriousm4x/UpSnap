package networking

import (
	"errors"
	"net"
	"syscall"
	"time"
)

func isNoRouteOrDownError(err error) bool {
	return errors.Is(err, syscall.EHOSTUNREACH) || errors.Is(err, syscall.EHOSTDOWN)
}

func CheckPort(host string, port string) (bool, error) {
	timeout := 500 * time.Millisecond
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), timeout)
	if err != nil {
		netErr, ok := errors.AsType[*net.OpError](err)
		if isNoRouteOrDownError(err) || errors.Is(err, syscall.ECONNREFUSED) || (ok && netErr.Timeout()) {
			return false, nil
		}
		return false, err
	}
	defer conn.Close()
	return conn != nil, nil
}
