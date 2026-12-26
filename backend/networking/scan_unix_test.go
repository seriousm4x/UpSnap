//go:build linux || darwin || freebsd

package networking

import (
	"bytes"
	"encoding/hex"
	"net"
	"net/netip"
	"testing"
)

func TestARPFrames(t *testing.T) {
	link := arpLink{iface: net.Interface{HardwareAddr: net.HardwareAddr{2, 0, 0, 0, 0, 1}}, source: netip.MustParseAddr("192.0.2.1")}
	target := netip.MustParseAddr("192.0.2.2")
	want := "ffffffffffff02000000000108060001080006040001020000000001c0000201000000000000c0000202"
	if got := hex.EncodeToString(link.request(target)[:42]); got != want {
		t.Fatalf("request %s", got)
	}
	reply, err := hex.DecodeString("02000000000102000000000208060001080006040002020000000002c0000202020000000001c0000201")
	if err != nil {
		t.Fatal(err)
	}
	found := Neighbors{}
	sent := map[netip.Addr]bool{target: true}
	link.accept(reply, nil, found)
	link.accept(reply[:41], sent, found)
	for _, i := range []int{6, 12, 16, 18, 21, 22, 31, 32, 41} {
		bad := bytes.Clone(reply)
		bad[i] ^= 1
		link.accept(bad, sent, found)
	}
	if len(found) != 0 {
		t.Fatalf("accepted unrelated reply: %v", found)
	}
	link.accept(reply, sent, found)
	link.accept(reply, sent, found)
	clear(reply)
	if len(found) != 1 || found[target].String() != "02:00:00:00:00:02" {
		t.Fatalf("neighbors: %v", found)
	}
}
