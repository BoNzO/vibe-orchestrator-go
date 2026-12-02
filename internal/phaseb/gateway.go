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
	srv := &http.Server{Handler: g}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	go func() { _ = srv.Serve(ln) }()
	return srv, ln.Addr().(*net.TCPAddr).Port, nil
}
