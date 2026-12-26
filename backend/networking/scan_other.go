//go:build !linux && !windows && !darwin && !freebsd

package networking

import (
	"context"
	"errors"
	"time"
)

func scanLink(context.Context, arpLink, time.Duration, Neighbors) error {
	return errors.New("ARP discovery is unavailable on this platform")
}
