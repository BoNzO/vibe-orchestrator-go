// Package web serves the embedded local-first dashboard and the v1
// HTTP API over loopback. Reads are public on localhost; every
// mutation requires a bearer token and a matching Origin, and no CORS
// headers are ever emitted. The UI ships as embedded static files:
// no CDN, no external requests.
package web

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	stdlog "log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// AuthTokenEnv is the only credential the dashboard accepts. Tokens
// never live in YAML: the process environment (or a secret manager
// injecting it) is the single source.
const AuthTokenEnv = "VIBE_AUTH_TOKEN"

// MaxBodyBytes caps JSON request bodies; PRD snapshots travel here.
const MaxBodyBytes = 8 << 20

// Server is the configured HTTP dashboard. Use NewServer, then Serve on
// a loopback listener (the CLI builds it from validated config).
type Server struct {
	db         *storage.DB
	cfg        contracts.Config
	workspace  string
	token      string
	env        []string
	schemas    map[string]string
	mux        *http.ServeMux
	log        *logging.Logger
	loops      *loopManager
	jobs       *prdJobs
	legacyTest bool
	// runLoop executes one run to completion. It is a field (defaulting
	// to executeLoop) so tests can substitute a blocking stub; the
	// production path always runs the real orchestrator.
	runLoop func(ctx context.Context, runID string) error
	// deleteRun hard-deletes one run. It is a field so tests can
	// substitute failures (busy engine, missing run) without a live
	// engine; the production path always runs the real service.
	deleteRun func(ctx context.Context, req orchestrator.DeleteRunRequest) (orchestrator.DeleteRunResult, error)
}

// NewServer wires routes. It fails closed when mutations require auth
// but no token is configured: an unauthenticated dashboard must never
// serve mutating endpoints.
func NewServer(db *storage.DB, cfg contracts.Config, workspace, token string, log *logging.Logger) (*Server, error) {
	if db == nil {
		return nil, fmt.Errorf("web: database is required")
	}
	if cfg.Web.RequireAuthForMutations && token == "" {
		return nil, fmt.Errorf("web: mutating API requires auth: set %s", AuthTokenEnv)
	}
	s := &Server{
		db: db, cfg: cfg, workspace: workspace, token: token,
		env: opencode.BuildEnv(cfg.OpenCode.EnvAllowlist),
		log: log, loops: newLoopManager(),
		jobs: newPRDJobs(),
	}
	s.runLoop = s.executeLoop
	s.deleteRun = func(ctx context.Context, req orchestrator.DeleteRunRequest) (orchestrator.DeleteRunResult, error) {
		return orchestrator.DeleteRun(ctx, s.db, req)
	}
	var err error
	if _, s.schemas, err = contracts.MaterializeSchemas(); err != nil {
		return nil, err
	}
	s.routes()
	return s, nil
}

// Check the authority before routing, including public reads and streams.
// Forwarded headers cannot authorize requests to the local listener.
func loopbackHost(addr net.Addr, next http.Handler) http.Handler {
	_, port, err := net.SplitHostPort(addr.String())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed := r.Host == "127.0.0.1:"+port || r.Host == "[::1]:"+port || strings.EqualFold(r.Host, "localhost:"+port)
		if err != nil || !allowed {
			http.Error(w, "invalid dashboard host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Serve runs until ctx is done or the listener closes. Timeouts bound
// header reads; streaming endpoints manage their own deadlines, so no
// write timeout is set.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	serveCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.loops.bind(serveCtx)
	srv := &http.Server{
		Handler: loopbackHost(ln.Addr(), s.mux),
		// Surface listener failures and recovered panics on stderr:
		// with no deadline on conversions, a dead handler must leave a
		// trace in the serve terminal instead of a silent "Failed to fetch".
		ErrorLog:          stdlog.New(os.Stderr, "vibe: ", stdlog.LstdFlags),
		ReadHeaderTimeout: 10 * time.Second,
	}
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-serveCtx.Done()
		// Loops first: cmdServe closes the state database after Serve
		// returns, so every dashboard-started engine must be cancelled
		// and drained before the listener shuts down.
		s.loops.stopAll()
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
	}()
	err := srv.Serve(ln)
	cancel()
	<-shutdownDone
	if err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("web: serve: %w", err)
	}
	return nil
}

// mutate wraps state-changing handlers with bearer auth and a
// same-origin check. Browser JavaScript sends the token as an
// Authorization header (never a cookie), so stolen-cookie CSRF does not
// apply; the Origin check still rejects cross-site form and fetch
// abuse that smuggles the user's loopback access.
func (s *Server) mutate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		if !sameOrigin(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin mutations are forbidden"})
			return
		}
		next(w, r)
	}
}

func (s *Server) authorized(r *http.Request) bool {
	if s.token == "" {
		return false
	}
	const prefix = "Bearer "
	h := r.Header.Get("Authorization")
	if len(h) <= len(prefix) || h[:len(prefix)] != prefix {
		return false
	}
	got := h[len(prefix):]
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) == 1
}

// sameOrigin accepts requests without an Origin header (curl, API
// clients) and requires an exact host match otherwise. The dashboard
// is same-origin by construction, so anything else is cross-site.
func sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	u, err := url.Parse(o)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Host == r.Host
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, err error) {
	msg := "internal error"
	if code < 500 {
		msg = err.Error()
	}
	writeJSON(w, code, map[string]string{"error": msg})
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON: " + err.Error()})
		return false
	}
	return true
}
