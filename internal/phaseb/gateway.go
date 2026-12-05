package phaseb

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func serveGateway(g *gateway.Gateway, ctx context.Context) (*http.Server, int, error) {
	if g == nil {
		return nil, 0, errors.New("phaseb: gateway unavailable")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, 0, err
	}
	// The relay reaches this listener through the libkrun
	// host.containers.internal alias, which maps to the host loopback. A
	// non-loopback bind would expose the gateway publicly; fail closed.
	if err := verifyHostGatewayLoopback(ln.Addr()); err != nil {
		_ = ln.Close()
		return nil, 0, err
	}
	srv := &http.Server{Handler: g}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	go func() { _ = srv.Serve(ln) }()
	return srv, ln.Addr().(*net.TCPAddr).Port, nil
}

// verifyHostGatewayLoopback refuses any listener that is not a single
// loopback TCP address. This is the verified forwarding boundary: the fixed
// relay target is host.containers.internal, and the gateway itself never binds
// a public interface.
func verifyHostGatewayLoopback(addr net.Addr) error {
	tcp, ok := addr.(*net.TCPAddr)
	if !ok || !tcp.IP.IsLoopback() {
		return errors.New("phaseb: gateway listener must be loopback")
	}
	return nil
}
