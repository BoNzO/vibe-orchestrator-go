package gateway

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func stallGatewayFixture(t *testing.T, timeout time.Duration, h2 bool, handler http.HandlerFunc) (*Gateway, *storage.DB, string, *fakeCampaignGuard) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	const run, intent = "run-stream-stall", "intent-stream-stall"
	if err := db.CreateRun(ctx, db, run, "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, intent, run, filepath.Join(t.TempDir(), "ws"))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, intent, i.Revision, "refs/vibe/checkpoints/"+run+"/"+intent, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent, i.Revision); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(handler)
	srv.EnableHTTP2 = h2
	if h2 {
		srv.StartTLS()
	} else {
		srv.Start()
	}
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	g := &Gateway{
		ledger: db, upstream: u, secret: []byte("provider-key"),
		client:   &http.Client{Transport: srv.Client().Transport},
		byToken:  make(map[[32]byte]*grant),
		byIntent: make(map[string]*grant),
	}
	guard := &fakeCampaignGuard{nextCallID: "call-" + intent}
	g.SetCampaignGuard(guard)
	limits := Limits{MaxRequests: 4, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, MaxCostUSD: 3.21, MaxRequestCostUSD: 0.1, Timeout: timeout, StrictRequest: true, RequireIncludedAllowance: true, RequireSession: true}
	token, err := g.Authorize(intent, Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, limits, time.Now().Add(30*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return g, db, token, guard
}

// TestGatewayStalledUpstreamBodyHonorsPerRequestDeadline reproduces a
// stalled streamed provider body on hermetic HTTP/1.1 and HTTP/2 servers.
// The wall clock jumps (as it does across host sleep while Go monotonic
// timers pause), and the gateway must still enforce the overall authorized
// request deadline, including the body stream. Missing terminal marker and
// usage must stay unknown with the campaign reservation and no replay.
func TestGatewayStalledUpstreamBodyHonorsPerRequestDeadline(t *testing.T) {
	for _, tc := range []struct {
		name string
		h2   bool
	}{{"http1", false}, {"http2", true}} {
		t.Run(tc.name, func(t *testing.T) {
			release := make(chan struct{})
			started := make(chan string, 1)
			var calls int32
			handler := func(w http.ResponseWriter, r *http.Request) {
				n := atomic.AddInt32(&calls, 1)
				w.Header().Set("Content-Type", "text/event-stream")
				w.WriteHeader(http.StatusOK)
				if n == 1 {
					_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\n")
					_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":2,\"completion_tokens\":1,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0.0001,\"allowance\":0.0002}}}\n\n")
					_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
					if f, ok := w.(http.Flusher); ok {
						f.Flush()
					}
					return
				}
				// Second request: headers and a partial SSE block, then stall
				// with neither terminal marker nor usage.
				_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n")
				if f, ok := w.(http.Flusher); ok {
					f.Flush()
				}
				started <- fmt.Sprintf("HTTP/%d.%d", r.ProtoMajor, r.ProtoMinor)
				<-release
			}
			const intent = "intent-stream-stall"
			g, db, token, guard := stallGatewayFixture(t, 5*time.Minute, tc.h2, handler)
			var fakeNow atomic.Int64
			fakeNow.Store(time.Now().UnixNano())
			g.now = func() time.Time { return time.Unix(0, fakeNow.Load()) }
			g.wallTick = 10 * time.Millisecond
			first := httptest.NewRecorder()
			g.ServeHTTP(first, timeoutChatRequest(intent, token).Clone(context.Background()))
			if first.Code != http.StatusOK || !strings.Contains(first.Body.String(), "[DONE]") {
				t.Fatalf("warmup stream failed: code=%d body=%s", first.Code, first.Body.String())
			}
			rec := httptest.NewRecorder()
			done := make(chan time.Duration, 1)
			go func() {
				start := time.Now()
				g.ServeHTTP(rec, timeoutChatRequest(intent, token).Clone(context.Background()))
				done <- time.Since(start)
			}()
			select {
			case proto := <-started:
				t.Logf("upstream protocol %s", proto)
			case <-time.After(2 * time.Second):
				t.Fatal("upstream handler did not start")
			}
			// Simulate a wall-clock jump that the monotonic context timer
			// would not observe until after the host wakes from sleep.
			fakeNow.Add(int64(6 * time.Minute))
			select {
			case elapsed := <-done:
				t.Logf("ServeHTTP returned after %s", elapsed)
				if elapsed > 2*time.Second {
					t.Fatalf("stalled upstream deadline not enforced: elapsed=%s", elapsed)
				}
			case <-time.After(3 * time.Second):
				close(release)
				t.Fatal("ServeHTTP hung on stalled upstream body after per-request wall deadline")
			}
			close(release)
			var ordinal int
			var state string
			if err := db.QueryRowContext(context.Background(), `SELECT ordinal,state FROM gateway_requests WHERE intent_id=? ORDER BY ordinal DESC LIMIT 1`, intent).Scan(&ordinal, &state); err != nil {
				t.Fatal(err)
			}
			if ordinal != 2 || state != "expected" {
				t.Fatalf("stalled partial stream ordinal=%d state=%q, want ordinal 2 expected fail-closed unknown", ordinal, state)
			}
			if len(guard.unknown) != 1 || guard.unknown[0] != intent+":call-"+intent {
				t.Fatalf("campaign unknown reservation not retained: %v", guard.unknown)
			}
			if len(guard.observe) != 1 {
				t.Fatalf("only the completed warmup call may be observed: %+v", guard.observe)
			}
			replay := httptest.NewRecorder()
			g.ServeHTTP(replay, timeoutChatRequest(intent, token).Clone(context.Background()))
			if replay.Code < 400 || atomic.LoadInt32(&calls) != 2 {
				t.Fatalf("replay admitted after stalled unknown: code=%d upstream=%d", replay.Code, calls)
			}
			if err := g.Revoke(intent); err == nil || !strings.Contains(err.Error(), "uncertain") {
				t.Fatalf("revoke stalled stream=%v, want upstream uncertain", err)
			}
			var authState string
			if err := db.QueryRowContext(context.Background(), `SELECT state FROM gateway_authorizations WHERE intent_id=?`, intent).Scan(&authState); err != nil || authState != "uncertain" {
				t.Fatalf("authorization state=%q err=%v, want uncertain", authState, err)
			}
			if atomic.LoadInt32(&calls) != 2 {
				t.Fatalf("replay reached upstream: %d", calls)
			}
		})
	}
}
