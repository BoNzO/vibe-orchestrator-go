package cli

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/web"
)

// cmdServe runs the embedded dashboard until interrupted. The bind
// address comes from validated config (loopback only) with optional
// flag overrides; mutations always require the VIBE_AUTH_TOKEN bearer.
func (c *command) cmdServe(args []string) int {
	var o globalOpts
	var port int
	var bind string
	fs, ok := c.parseFlags("serve", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.IntVar(&port, "port", 0, "override configured port (0 = config)")
		fs.StringVar(&bind, "bind", "", "override configured bind (must stay loopback)")
	})
	if !ok {
		return ExitError
	}
	_ = fs
	if bind == "0.0.0.0" || bind == "::" {
		return c.fail("refusing non-loopback bind %q", bind)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ws, cfg, _, err := loadConfig(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	if bind == "" {
		bind = cfg.Web.Bind
	}
	if bind != "127.0.0.1" && bind != "::1" && bind != "localhost" {
		return c.fail("refusing non-loopback bind %q", bind)
	}
	if port == 0 {
		port = cfg.Web.Port
	}
	if port < 1 || port > 65535 {
		return c.fail("bad port %d", port)
	}
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	token := os.Getenv(web.AuthTokenEnv)
	srv, err := web.NewServer(db, cfg, ws, token, nil)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	ln, err := net.Listen("tcp", serveAddress(bind, port))
	if err != nil {
		return c.fail("listen: %v", logging.Redact(err.Error()))
	}
	fmt.Fprintf(c.out, "vibe dashboard on http://%s (mutations require %s bearer)\n", ln.Addr(), web.AuthTokenEnv)
	if err := srv.Serve(ctx, ln); err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	return ExitOK
}

func serveAddress(bind string, port int) string {
	return net.JoinHostPort(bind, strconv.Itoa(port))
}
