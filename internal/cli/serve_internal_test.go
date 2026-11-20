package cli

import (
	"net"
	"testing"
)

func TestServeAddressAcceptsIPv6Loopback(t *testing.T) {
	t.Parallel()
	address := serveAddress("::1", 8787)
	host, port, err := net.SplitHostPort(address)
	if err != nil || host != "::1" || port != "8787" {
		t.Fatalf("IPv6 loopback address %q cannot be listened on: %v", address, err)
	}
}
