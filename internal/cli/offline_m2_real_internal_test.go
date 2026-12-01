package cli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestReadProviderKeyFileEnforcesPrivateCanonicalCredential(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, content string, mode os.FileMode) string {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	valid := write("valid.key", "sk-synthetic-key-0123456789\n", 0600)
	key, err := readProviderKeyFile(valid)
	if err != nil || string(key) != "sk-synthetic-key-0123456789" {
		t.Fatalf("valid key rejected or untrimmed: %q %v", key, err)
	}
	for name, content := range map[string]string{"empty.key": "\n", "binary.key": "abc\x01def"} {
		if _, err := readProviderKeyFile(write(name, content, 0600)); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}
	if _, err := readProviderKeyFile(write("public.key", "sk-synthetic-key", 0644)); err == nil {
		t.Fatal("group/world-readable credential accepted")
	}
	if _, err := readProviderKeyFile(write("large.key", strings.Repeat("a", 4097), 0600)); err == nil {
		t.Fatal("oversize credential accepted")
	}
	if _, err := readProviderKeyFile(write("exec.key", "sk-synthetic-key", 0700)); err == nil {
		t.Fatal("executable credential accepted")
	}
	link := filepath.Join(root, "link.key")
	if err := os.Symlink(valid, link); err != nil {
		t.Fatal(err)
	}
	if _, err := readProviderKeyFile(link); err == nil {
		t.Fatal("symlinked credential accepted")
	}
	if _, err := readProviderKeyFile("relative.key"); err == nil {
		t.Fatal("relative credential path accepted")
	}
	if _, err := readProviderKeyFile(filepath.Join(root, "missing.key")); err == nil {
		t.Fatal("missing credential accepted")
	}
}

// cancelRecordingTransport records that the provider-call context was
// canceled. It proves client/relay disconnection reaches the upstream request
// without depending on the synthetic server observing a closed connection.
type cancelRecordingTransport struct {
	base     http.RoundTripper
	canceled chan struct{}
	once     sync.Once
}

func (c *cancelRecordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	c.once.Do(func() {
		context.AfterFunc(ctx, func() {
			select {
			case c.canceled <- struct{}{}:
			default:
			}
		})
	})
	return c.base.RoundTrip(req)
}

func TestGatewayListenerPreservesClientCancellation(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-cancel", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "intent-cancel", "run-cancel", filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, "intent-cancel", i.Revision, "refs/vibe/checkpoints/run-cancel/intent-cancel", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, "intent-cancel", i.Revision); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
	}))
	defer upstream.Close()
	recorder := &cancelRecordingTransport{base: upstream.Client().Transport, canceled: make(chan struct{}, 1)}
	g, err := gateway.NewDurable(upstream.URL, []byte("provider-key"), recorder, db)
	if err != nil {
		t.Fatal(err)
	}
	limits := gateway.Limits{MaxRequests: 2, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, Timeout: time.Minute}
	token, err := g.Authorize("intent-cancel", gateway.Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	server, listener, err := serveM2Gateway(g, ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = server.Close() }()

	clientCtx, cancel := context.WithCancel(ctx)
	req, err := http.NewRequestWithContext(clientCtx, http.MethodPost, "http://"+listener.Addr().String()+"/v1/chat/completions", strings.NewReader(`{"model":"m","stream":true,"max_tokens":8}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-cancel")
	req.Header.Set("Content-Type", "application/json")
	done := make(chan error, 1)
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if resp != nil {
			_ = resp.Body.Close()
		}
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("upstream request never started")
	}
	cancel()
	select {
	case <-recorder.canceled:
	case <-time.After(3 * time.Second):
		t.Fatal("client cancellation did not reach the provider request context")
	}
	close(release)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("canceled client request returned success")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("client request did not return after cancellation")
	}

	var state string
	if err := db.QueryRowContext(ctx, `SELECT state FROM gateway_requests WHERE intent_id='intent-cancel'`).Scan(&state); err != nil || state != "expected" {
		t.Fatalf("interrupted request not durably uncertain: state=%q err=%v", state, err)
	}
	// The durable expected row blocks the next reservation: the run cannot
	// silently retry past an interrupted provider call.
	replay := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"m","stream":false,"max_tokens":8}`))
	replay.Header.Set("Authorization", "Bearer "+token)
	replay.Header.Set("X-Vibe-Intent", "intent-cancel")
	replay.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, replay)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected request did not block replay: %d", rec.Code)
	}
}
