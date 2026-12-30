package netguard

import (
	"net/netip"
	"testing"
)

func TestPublic(t *testing.T) {
	for _, s := range []string{
		"127.0.0.1", "10.0.0.1", "172.18.0.1", "192.168.1.1", "169.254.169.254", "0.0.0.0", "0.1.2.3",
		"100.64.0.1", "100.127.255.254", "198.18.0.1", "224.0.0.1", "240.0.0.1", "255.255.255.255",
		"::", "::1", "::ffff:127.0.0.1", "::ffff:10.0.0.1", "::127.0.0.1", "64:ff9b::7f00:1", "2002:7f00:1::",
		"fc00::1", "fd12::1", "fe80::1%eth0", "ff02::1", "fec0::1",
	} {
		if Public(netip.MustParseAddr(s)) {
			t.Errorf("%s must be refused", s)
		}
	}
	for _, s := range []string{"1.1.1.1", "100.63.255.255", "100.128.0.1", "172.32.0.1", "::ffff:8.8.8.8", "2606:4700:4700::1111"} {
		if !Public(netip.MustParseAddr(s)) {
			t.Errorf("%s must be allowed", s)
		}
	}
	if Public(netip.Addr{}) {
		t.Error("the zero address must be refused")
	}
}

func TestControl(t *testing.T) {
	for _, s := range []string{"127.0.0.1:80", "[::1]:443", "100.64.0.1:80", "[fe80::1%eth0]:80", "not-an-address"} {
		if Control("tcp", s, nil) == nil {
			t.Errorf("%s must be refused", s)
		}
	}
	if err := Control("tcp", "1.1.1.1:443", nil); err != nil {
		t.Error(err)
	}
}
