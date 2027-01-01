// Package gateway authorizes one bounded provider route for each admitted
// execution intent. It is trusted infrastructure and must run outside workers.
package gateway

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

var ErrCampaignBudgetExhausted = errors.New("campaign: budget exhausted")
var ErrAccountingUnavailable = errors.New("gateway: accounting unavailable")
var ErrUpstreamUncertain = errors.New("gateway: upstream request outcome uncertain")

// errClientClosed marks a proxy write that failed because the worker hung up.
var errClientClosed = errors.New("gateway: client closed")

var safeID = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

// Route is selected by trusted run policy, never by a worker request.
type Route struct {
	Provider string
	Model    string
	Path     string
	// Engine scopes request validation. Empty means the OpenCode shape.
	Engine string
}

// Limits bound one intent independently of later M4 owner budgets.
// MaxCostUSD is a local stop on already observed provider cost: once the
// accumulated monetary cost reaches it, further requests are refused. It
// cannot undo an in-flight request, so it is a local guard, not a
// provider-side cap. Zero disables it (mock profile).
// maxAuthorizationCostUSD is the total cost ceiling for one explicit
// authorization. M2 legacy callers still pass 1.00; Phase B/M5 may fund a
// bounded higher request ceiling up to the frozen per-run cap.
const maxAuthorizationCostUSD = 3.21

type Limits struct {
	MaxRequests       int
	MaxRequestBytes   int64
	MaxResponseBytes  int64
	MaxOutputTokens   int64
	MaxRequestCostUSD float64
	MaxCostUSD        float64
	Timeout           time.Duration
	// StrictRequest rejects request fields that can multiply billable work
	// (multiple generations, reasoning, best-of). Used by the real profile.
	StrictRequest bool
	// RequireIncludedAllowance refuses a run whose observed billing source is
	// not the included Go subscription allowance.
	RequireIncludedAllowance bool
	// RequireSession injects a stable intent-scoped provider session header
	// when the worker does not send one. OpenCode Go documents this header as
	// mandatory for Go models.
	RequireSession bool
}

// Usage contains only observed counters and billing classification.
type Usage struct {
	Requests        int
	InputTokens     int64
	OutputTokens    int64
	MonetaryCostUSD float64
	AllowanceUSD    float64
	BillingSource   string
}

type grant struct {
	intent  string
	token   [32]byte
	expires time.Time
	route   Route
	limits  Limits
	usage   Usage
	failed  bool
	active  bool
	cancel  context.CancelFunc
}

// Gateway owns the real provider credential. It never forwards a worker's
// Authorization header to the provider or copies upstream secret headers back.
type Gateway struct {
	mu       sync.Mutex
	ledger   *storage.DB
	upstream *url.URL
	secret   []byte
	client   *http.Client
	byToken  map[[32]byte]*grant
	byIntent map[string]*grant
	campaign CampaignGuard
	personal *PersonalPolicy
	// now and wallTick are test seams for the independent wall-clock request
	// deadline watchdog. Production leaves them nil (time.Now, 250ms).
	now      func() time.Time
	wallTick time.Duration
}

// watchedBody lets the wall-clock deadline watchdog close a response body
// that an upstream transport is still reading after the authorized deadline.
type watchedBody struct {
	mu      sync.Mutex
	closer  io.Closer
	closed  bool
	expired bool
}

func (w *watchedBody) set(c io.Closer) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		if c != nil {
			_ = c.Close()
		}
		return
	}
	w.closer = c
}

func (w *watchedBody) expire() {
	w.mu.Lock()
	w.closed = true
	w.expired = true
	c := w.closer
	w.closer = nil
	w.mu.Unlock()
	if c != nil {
		_ = c.Close()
	}
}

func (w *watchedBody) isExpired() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.expired
}

// watchWallDeadline enforces the authorized per-request deadline against the
// wall clock for the entire request, including streamed response body reads.
// The context deadline relies on the runtime monotonic timer, which pauses
// while the host sleeps; a short wall-clock ticker catches the expired
// deadline promptly after wake, cancels the request and closes its body.
func (g *Gateway) watchWallDeadline(ctx context.Context, cancel context.CancelFunc, deadline time.Time, body *watchedBody) func() {
	interval := g.wallTick
	if interval <= 0 {
		interval = 250 * time.Millisecond
	}
	wallDeadline := deadline.Round(0)
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				now := time.Now()
				if g.now != nil {
					now = g.now()
				}
				if !now.Round(0).Before(wallDeadline) {
					body.expire()
					cancel()
					return
				}
			}
		}
	}()
	return func() { close(done) }
}

type CampaignGuard interface {
	Reserve(ctx context.Context, intent, model string, boundUSD float64) (string, error)
	Release(ctx context.Context, intent, callID string) error
	Observe(ctx context.Context, intent, callID string, usage Usage) error
	ObserveUnknown(ctx context.Context, intent, callID string) error
}

func (g *Gateway) SetCampaignGuard(guard CampaignGuard) {
	if g == nil {
		return
	}
	g.mu.Lock()
	g.campaign = guard
	g.mu.Unlock()
}

func (g *Gateway) campaignGuard() CampaignGuard {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.campaign
}

// BoundToJournal proves this handler reserves requests in the same M1 journal
// as the scheduler that owns the attempt.
func (g *Gateway) BoundToJournal(db *storage.DB) bool {
	return g != nil && db != nil && g.ledger == db
}

// New is restricted to loopback fixture transports. Production must use
// NewDurable so an upstream request cannot escape the SQLite request counter.
func New(rawURL string, providerKey []byte, transport http.RoundTripper) (*Gateway, error) {
	if transport == nil {
		return nil, errors.New("gateway: durable ledger required")
	}
	return newGateway(rawURL, providerKey, transport, nil)
}

// NewDurable requires an existing migrated M1 journal. The gateway does not
// create a second authority for intent or admission.
func NewDurable(rawURL string, providerKey []byte, transport http.RoundTripper, ledger *storage.DB) (*Gateway, error) {
	if ledger == nil {
		return nil, errors.New("gateway: durable ledger required")
	}
	return newGateway(rawURL, providerKey, transport, ledger)
}

// PersonalPolicy binds grants to host-derived limits and checks the owner
// decision in the same journal transaction that reserves the upstream call.
type PersonalPolicy struct {
	ValidateGrant func(Route, Limits) bool
	AdmitRequest  storage.GatewayRequestAdmission
}

// NewPersonalDurable creates a real-provider gateway with mandatory personal
// admission and the same durable accounting as the campaign gateway.
func NewPersonalDurable(rawURL string, key []byte, transport http.RoundTripper, db *storage.DB, policy PersonalPolicy) (*Gateway, error) {
	if policy.ValidateGrant == nil || policy.AdmitRequest == nil {
		return nil, errors.New("gateway: personal admission required")
	}
	g, err := NewDurable(rawURL, key, transport, db)
	if err != nil {
		return nil, err
	}
	g.personal = &policy
	return g, nil
}

// NewCampaign builds the production provider proxy for benchmark arms that do
// not use the M1 intent journal. The campaign guard is the durable accounting
// authority for every call.
func NewCampaign(rawURL string, providerKey []byte, guard CampaignGuard) (*Gateway, error) {
	if guard == nil {
		return nil, errors.New("gateway: campaign guard required")
	}
	g, err := newGateway(rawURL, providerKey, nil, nil)
	if err != nil {
		return nil, err
	}
	g.campaign = guard
	return g, nil
}

func newGateway(rawURL string, providerKey []byte, transport http.RoundTripper, ledger *storage.DB) (*Gateway, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" || len(providerKey) == 0 {
		return nil, errors.New("gateway: invalid trusted upstream")
	}
	for _, b := range providerKey {
		if b < '!' || b > '~' {
			return nil, errors.New("gateway: provider key cannot be encoded as an HTTP bearer")
		}
	}
	production := u.Scheme == "https" && u.Host == "opencode.ai" && u.Path == "/inference/go"
	fixture := transport != nil && u.Scheme == "http" && u.Path == "" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "::1" || u.Hostname() == "localhost")
	if (!production && !fixture) || (production && transport != nil) {
		return nil, errors.New("gateway: unsupported upstream")
	}
	if transport == nil {
		// Real M5 provider traffic uses HTTP/1.1: long-lived HTTP/2 streams to
		// the provider produced peer PROTOCOL_ERROR resets after many reviewer
		// calls (R59 slot 4), turning a completed request into an unknown call.
		transport = &http.Transport{
			Proxy: nil, DialContext: dialPublic,
			TLSClientConfig:   &tls.Config{MinVersion: tls.VersionTLS12},
			ForceAttemptHTTP2: false,
			TLSNextProto:      map[string]func(string, *tls.Conn) http.RoundTripper{},
		}
	}
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &Gateway{ledger: ledger, upstream: u, secret: bytes.Clone(providerKey), client: client, byToken: make(map[[32]byte]*grant), byIntent: make(map[string]*grant)}, nil
}

// Authorize mints a single opaque bearer credential bound to one intent.
func (g *Gateway) Authorize(intent string, route Route, limits Limits, expires time.Time) (string, error) {
	if !safeID.MatchString(intent) || route.Provider != "opencode-go" || !safeID.MatchString(route.Model) || (route.Path != "/openai/v1/responses" && route.Path != "/openai/v1/chat/completions" && route.Path != "/v1/chat/completions") || limits.MaxRequests < 1 || limits.MaxRequests > 100 || limits.MaxRequestBytes < 1 || limits.MaxRequestBytes > 1<<20 || limits.MaxResponseBytes < 1 || limits.MaxResponseBytes > 8<<20 || limits.MaxOutputTokens < 0 || limits.MaxOutputTokens > 8192 || (g.ledger != nil && limits.MaxOutputTokens == 0) || math.IsNaN(limits.MaxCostUSD) || math.IsInf(limits.MaxCostUSD, 0) || limits.MaxCostUSD < 0 || limits.MaxCostUSD > maxAuthorizationCostUSD || math.IsNaN(limits.MaxRequestCostUSD) || math.IsInf(limits.MaxRequestCostUSD, 0) || limits.MaxRequestCostUSD < 0 || limits.MaxRequestCostUSD > 1 || limits.Timeout < time.Second || limits.Timeout > 30*time.Minute {
		return "", errors.New("gateway: invalid authorization policy")
	}
	if g.personal != nil && (!limits.StrictRequest || !limits.RequireIncludedAllowance ||
		!limits.RequireSession || limits.MaxRequestCostUSD <= 0 || !g.personal.ValidateGrant(route, limits)) {
		return "", errors.New("gateway: personal grant outside host policy")
	}
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", errors.New("gateway: token generation failed")
	}
	token := hex.EncodeToString(random[:])
	hash := sha256.Sum256([]byte(token))
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.byIntent[intent] != nil {
		return "", errors.New("gateway: intent already authorized")
	}
	if g.ledger != nil {
		policy := storage.GatewayAuthorization{IntentID: intent, TokenHash: hex.EncodeToString(hash[:]), Provider: route.Provider, Model: route.Model, Path: route.Path, ExpiresAt: expires, MaxRequests: limits.MaxRequests, MaxRequestBytes: limits.MaxRequestBytes, MaxResponseBytes: limits.MaxResponseBytes, MaxOutputTokens: limits.MaxOutputTokens, Timeout: limits.Timeout}
		if g.personal != nil {
			policy.RequireCostBound = true
			policy.MaxRequestCostUSD = limits.MaxRequestCostUSD
			// The body byte cap is a conservative input token ceiling.
			policy.MaxRequestInputTokens = limits.MaxRequestBytes
		}
		if err := g.ledger.AuthorizeGateway(context.Background(), policy); err != nil {
			return "", err
		}
	}
	state := &grant{intent: intent, token: hash, expires: expires, route: route, limits: limits}
	g.byToken[hash] = state
	g.byIntent[intent] = state
	return token, nil
}

// Revoke invalidates the bearer credential and cancels an active request.
//
// The revoke crash boundary (before/after.m2.gateway.revoke) belongs to the
// controller context in completeM2, not to this method: Revoke carries no
// request context, so it cannot observe transitions. The relay teardown in
// finishM2 (relay-stop, relay-remove) already runs through runtime.mutate,
// which emits before/after.runtime.relay-stop and before/after.runtime.relay-remove
// around each operation (see runtime.go mutate); no duplicate transitions are
// emitted here.
func (g *Gateway) Revoke(intent string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	state := g.byIntent[intent]
	if state == nil {
		return errors.New("gateway: unknown intent")
	}
	active := state.active
	var ledgerErr error
	if g.ledger != nil {
		if active {
			ledgerErr = g.ledger.RevokeGatewayActive(context.Background(), intent)
		} else {
			ledgerErr = g.ledger.RevokeGateway(context.Background(), intent)
		}
	}
	if state.cancel != nil {
		state.cancel()
	}
	delete(g.byToken, state.token)
	delete(g.byIntent, intent)
	if active || errors.Is(ledgerErr, storage.ErrGatewayUncertain) {
		return errors.Join(ErrUpstreamUncertain, ledgerErr)
	}
	return ledgerErr
}

// Summary returns an error until every accepted request has observed usage.
func (g *Gateway) Summary(intent string) (Usage, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	state := g.byIntent[intent]
	if state == nil || state.active || state.failed || state.usage.Requests == 0 {
		return Usage{}, ErrAccountingUnavailable
	}
	if g.ledger != nil {
		if _, err := g.ledger.GatewayUsage(context.Background(), intent); err != nil {
			return Usage{}, ErrAccountingUnavailable
		}
	}
	return state.usage, nil
}

// includedBillingSource reports whether usage was drawn from the included Go
// subscription allowance rather than the fallback credit balance.
func includedBillingSource(source string) bool {
	return source == "go" || source == "go-plus"
}

// billingPolicyViolation reports a billing source outside the included
// allowance. Callers persist the observed usage first, then block the grant
// and open a durable incident.
func (g *Gateway) billingPolicyViolation(intent string, usage Usage) bool {
	if includedBillingSource(usage.BillingSource) {
		return false
	}
	if g.ledger != nil {
		_, _ = g.ledger.QuarantineExecution(context.Background(), intent, "billing_source_incompatible")
	}
	return true
}

// personalUsageViolation retains the observed accounting, then stops the
// run if the provider reports usage outside the reserved envelope.
func (g *Gateway) personalUsageViolation(state *grant, usage Usage) bool {
	if g.personal == nil || (usage.InputTokens <= state.limits.MaxRequestBytes &&
		usage.OutputTokens <= state.limits.MaxOutputTokens &&
		usage.MonetaryCostUSD <= state.limits.MaxRequestCostUSD) {
		return false
	}
	_, _ = g.ledger.QuarantineExecution(context.Background(), state.intent, "personal_provider_usage_outside_reservation")
	return true
}

// Close wipes the in-memory provider credential and grant maps. It cannot
// promise absolute zeroization of Go strings or runtime copies, only of the
// slices and maps this gateway controls.
func (g *Gateway) Close() {
	g.mu.Lock()
	defer g.mu.Unlock()
	for i := range g.secret {
		g.secret[i] = 0
	}
	g.secret = nil
	g.byToken = make(map[[32]byte]*grant)
	g.byIntent = make(map[string]*grant)
}

// The relay accepts JSON and SSE only. A plain-text admission denial would
// become a retryable 502. Never forward the underlying guard error or intent.
func writeAdmissionDenial(w http.ResponseWriter, status int, cause error) {
	body := `{"error":{"code":"request_denied","message":"Gateway request denied"}}`
	if errors.Is(cause, ErrCampaignBudgetExhausted) {
		body = `{"error":{"code":"campaign_budget_exhausted","message":"Campaign budget cannot cover the required reservation"}}`
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// One structured line per attempt makes a silent transport failure
	// (nothing arrives) distinguishable from a rejected request.
	log.Printf("gateway: attempt %s %s", r.Method, r.URL.Path)
	state, ctx, cancel, status := g.admit(r)
	if status != 0 {
		log.Printf("gateway: admit status %d", status)
		writeAdmissionDenial(w, status, nil)
		return
	}
	defer cancel()
	defer g.finish(state)
	var responseBody watchedBody
	deadline, hasDeadline := ctx.Deadline()
	stopWatch := func() {}
	if hasDeadline {
		stopWatch = g.watchWallDeadline(ctx, cancel, deadline, &responseBody)
	}
	defer stopWatch()
	raw, err := io.ReadAll(io.LimitReader(r.Body, state.limits.MaxRequestBytes+1))
	if err != nil || int64(len(raw)) > state.limits.MaxRequestBytes || !validBodyFor(state.route.Engine, raw, state.route.Model, state.route.Path, state.limits.MaxOutputTokens, state.limits.StrictRequest) {
		log.Printf("gateway: invalid request engine=%q %s", state.route.Engine, requestStructure(raw))
		g.fail(state)
		http.Error(w, "gateway: invalid request", http.StatusBadRequest)
		return
	}
	ordinal := 0
	guard := g.campaignGuard()
	chat := state.route.Path == "/openai/v1/chat/completions" || state.route.Path == "/v1/chat/completions"
	streaming := requestStreams(raw)
	if (guard != nil || g.personal != nil) && chat && streaming {
		raw, err = campaignChatUsage(raw, state.limits.MaxRequestBytes)
		if err != nil {
			g.fail(state)
			http.Error(w, "gateway: invalid chat usage options or request size", http.StatusBadRequest)
			return
		}
	}
	var campaignCall string
	campaignObserved := false
	if guard != nil {
		if state.limits.MaxRequestCostUSD <= 0 || math.IsNaN(state.limits.MaxRequestCostUSD) || math.IsInf(state.limits.MaxRequestCostUSD, 0) {
			g.fail(state)
			writeAdmissionDenial(w, http.StatusForbidden, nil)
			return
		}
		var campaignErr error
		campaignCall, campaignErr = guard.Reserve(ctx, state.intent, state.route.Model, state.limits.MaxRequestCostUSD)
		if campaignErr != nil {
			log.Printf("gateway: campaign reserve denied: %v", campaignErr)
			g.fail(state)
			writeAdmissionDenial(w, http.StatusForbidden, campaignErr)
			return
		}
		defer func() {
			if campaignCall != "" && !campaignObserved {
				unknownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				if err := guard.ObserveUnknown(unknownCtx, state.intent, campaignCall); err != nil {
					log.Printf("gateway: campaign unknown observation failed: %v", err)
				}
			}
		}()
	}
	if g.ledger != nil {
		recovery.Transition(ctx, "before.m2.gateway.reserve")
		if g.personal != nil {
			ordinal, err = g.ledger.ReserveGatewayRequestWithAdmission(ctx, state.intent, hex.EncodeToString(state.token[:]), g.personal.AdmitRequest)
		} else {
			ordinal, err = g.ledger.ReserveGatewayRequest(ctx, state.intent, hex.EncodeToString(state.token[:]))
		}
		if err != nil {
			if guard != nil && campaignCall != "" {
				_ = guard.Release(ctx, state.intent, campaignCall)
				campaignCall = ""
			}
			log.Printf("gateway: reserve denied: %v", err)
			g.fail(state)
			writeAdmissionDenial(w, http.StatusForbidden, nil)
			return
		}
		recovery.Transition(ctx, "after.m2.gateway.reserve")
	}
	upstream := *g.upstream
	upstream.Path = strings.TrimSuffix(upstream.Path, "/") + state.route.Path
	upReq, err := http.NewRequestWithContext(ctx, http.MethodPost, upstream.String(), bytes.NewReader(raw))
	if err != nil {
		g.fail(state)
		http.Error(w, "gateway: request denied", http.StatusBadGateway)
		return
	}
	upReq.Header.Set("Content-Type", "application/json")
	if streaming {
		upReq.Header.Set("Accept", "text/event-stream")
	} else {
		upReq.Header.Set("Accept", "application/json")
	}
	upReq.Header.Set("Authorization", "Bearer "+string(g.secret))
	upReq.Header.Set("User-Agent", "vibe-orchestrator-m0/0.1")
	session := ""
	if state.limits.RequireSession {
		// The real profile binds the provider session exclusively to the
		// trusted intent. A worker value is never forwarded, even if formally
		// valid: the worker cannot choose or substitute the provider identity.
		sum := sha256.Sum256([]byte("vibe-provider-session:" + state.intent))
		session = hex.EncodeToString(sum[:16])
	} else if worker := r.Header.Get("X-Opencode-Session"); safeID.MatchString(worker) {
		session = worker
	}
	if session != "" {
		upReq.Header.Set("X-Opencode-Session", session)
	}
	recovery.Transition(ctx, "before.m2.gateway.upstream")
	response, err := g.client.Do(upReq)
	if err != nil || response == nil {
		diag := ClassifyTransportFailure(err)
		log.Printf("gateway: upstream transport unavailable class=%s: %v", diag.Class, err)
		g.fail(state)
		http.Error(w, "gateway: upstream unavailable", http.StatusBadGateway)
		return
	}
	recovery.Transition(ctx, "after.m2.gateway.upstream")
	responseBody.set(response.Body)
	defer func() {
		responseBody.set(nil)
		_ = response.Body.Close()
	}()
	wantType := "text/event-stream"
	if !streaming {
		wantType = "application/json"
	}
	if response.StatusCode != http.StatusOK || !strings.HasPrefix(response.Header.Get("Content-Type"), wantType) {
		// Bounded provider diagnostics: only the error metadata, never the
		// prompt, request body or credential. Helps the owner diagnose a
		// rejected real-profile request without exposing content.
		detail, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		diag := ClassifyProviderRefusal(response.StatusCode, detail)
		log.Printf("gateway: upstream response rejected class=%s provider_code=%s status=%d %s request={%s}", diag.Class, diag.ProviderCode, response.StatusCode, upstreamErrorSummary(detail), requestStructure(raw))
		g.fail(state)
		http.Error(w, "gateway: upstream refused request", http.StatusBadGateway)
		return
	}
	if !streaming {
		body, readErr := io.ReadAll(io.LimitReader(response.Body, state.limits.MaxResponseBytes+1))
		if readErr != nil || int64(len(body)) > state.limits.MaxResponseBytes {
			g.fail(state)
			http.Error(w, "gateway: upstream response invalid", http.StatusBadGateway)
			return
		}
		usage, usageErr := parseJSONUsage(body)
		if usageErr != nil {
			diag := ClassifyStreamFailure(true, usageErr)
			log.Printf("gateway: json usage unavailable class=%s object=%q has_usage=%v", diag.Class, jsonObject(body), jsonHasUsage(body))
			g.fail(state)
			http.Error(w, "gateway: accounting unavailable", http.StatusBadGateway)
			return
		}
		if g.ledger != nil {
			recovery.Transition(ctx, "before.m2.gateway.observe")
			if err := g.ledger.ObserveGatewayRequest(ctx, state.intent, ordinal, storage.GatewayUsage{InputTokens: usage.InputTokens, OutputTokens: usage.OutputTokens, MonetaryCostUSD: usage.MonetaryCostUSD, AllowanceUSD: usage.AllowanceUSD, BillingSource: usage.BillingSource}); err != nil {
				g.fail(state)
				http.Error(w, "gateway: accounting unavailable", http.StatusBadGateway)
				return
			}
			recovery.Transition(ctx, "after.m2.gateway.observe")
		}
		if guard != nil {
			if err := guard.Observe(ctx, state.intent, campaignCall, usage); err != nil {
				g.fail(state)
				http.Error(w, "gateway: accounting unavailable", http.StatusBadGateway)
				return
			}
			campaignObserved = true
		}
		g.recordUsage(state, usage)
		if g.personalUsageViolation(state, usage) {
			g.fail(state)
			http.Error(w, "gateway: provider usage outside the reservation", http.StatusBadGateway)
			return
		}
		if state.limits.RequireIncludedAllowance && g.billingPolicyViolation(state.intent, usage) {
			g.fail(state)
			http.Error(w, "gateway: billing source outside the authorized allowance", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(body)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	var stream []byte
	var stripped int
	if chat {
		stream, err = copyChatBounded(w, response.Body, state.limits.MaxResponseBytes, &stripped)
	} else {
		stream, err = copyBounded(w, response.Body, state.limits.MaxResponseBytes)
	}
	if responseBody.isExpired() && err != nil {
		err = context.DeadlineExceeded
	}
	if shouldFailStream(err, stream) {
		diag := ClassifyStreamFailure(false, nil)
		log.Printf("gateway: stream copy failed class=%s: %v", diag.Class, err)
		g.fail(state)
		return
	}
	clientClosed := err != nil
	if clientClosed {
		// The worker hung up after the provider finished. The call is
		// accounted from the retained bytes; the client's early close is not
		// an upstream failure.
		log.Printf("gateway: terminal stream retained after client close or deadline")
	}
	usage, err := parseUsage(stream, state.route.Path)
	if err != nil {
		dumpFailureStream(stream)
		diag := ClassifyStreamFailure(true, err)
		log.Printf("gateway: stream usage unavailable class=%s %s usage_requested=%t stripped_chunks=%d", diag.Class, streamDiag(stream, state.route.Path), (guard != nil || g.personal != nil) && chat && streaming, stripped)
		g.fail(state)
		return
	}
	obsCtx := ctx
	if clientClosed {
		var cancel context.CancelFunc
		obsCtx, cancel = context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
	}
	if g.ledger != nil {
		recovery.Transition(ctx, "before.m2.gateway.observe")
		if err := g.ledger.ObserveGatewayRequest(obsCtx, state.intent, ordinal, storage.GatewayUsage{InputTokens: usage.InputTokens, OutputTokens: usage.OutputTokens, MonetaryCostUSD: usage.MonetaryCostUSD, AllowanceUSD: usage.AllowanceUSD, BillingSource: usage.BillingSource}); err != nil {
			log.Printf("gateway: usage observe failed ordinal=%d: %v", ordinal, err)
			g.fail(state)
			return
		}
		recovery.Transition(ctx, "after.m2.gateway.observe")
	}
	if guard != nil {
		if err := guard.Observe(obsCtx, state.intent, campaignCall, usage); err != nil {
			log.Printf("gateway: campaign observe failed: %v", err)
			g.fail(state)
			return
		}
		campaignObserved = true
	}
	g.recordUsage(state, usage)
	if g.personalUsageViolation(state, usage) {
		g.fail(state)
		return
	}
	if state.limits.RequireIncludedAllowance && g.billingPolicyViolation(state.intent, usage) {
		g.fail(state)
		return
	}
}

func (g *Gateway) recordUsage(state *grant, usage Usage) {
	g.mu.Lock()
	state.usage.Requests++
	state.usage.InputTokens += usage.InputTokens
	state.usage.OutputTokens += usage.OutputTokens
	state.usage.MonetaryCostUSD += usage.MonetaryCostUSD
	state.usage.AllowanceUSD += usage.AllowanceUSD
	state.usage.BillingSource = usage.BillingSource
	g.mu.Unlock()
}

func (g *Gateway) admit(r *http.Request) (*grant, context.Context, context.CancelFunc, int) {
	parts := strings.Split(r.Header.Get("Authorization"), " ")
	if len(parts) != 2 || parts[0] != "Bearer" || len(parts[1]) != 64 {
		return nil, nil, nil, http.StatusUnauthorized
	}
	hash := sha256.Sum256([]byte(parts[1]))
	g.mu.Lock()
	defer g.mu.Unlock()
	state := g.byToken[hash]
	if state == nil || state.intent != r.Header.Get("X-Vibe-Intent") || !time.Now().Before(state.expires) {
		return nil, nil, nil, http.StatusUnauthorized
	}
	costExhausted := state.limits.MaxCostUSD > 0 && state.usage.MonetaryCostUSD >= state.limits.MaxCostUSD
	if reason := denyReason(state, r, costExhausted); reason != "" {
		log.Printf("gateway: deny %s", reason)
		return nil, nil, nil, http.StatusForbidden
	}
	deadline := time.Now().Add(state.limits.Timeout)
	if state.expires.Before(deadline) {
		deadline = state.expires
	}
	ctx, cancel := context.WithDeadline(r.Context(), deadline)
	state.active = true
	state.cancel = cancel
	return state, ctx, cancel, 0
}

func (g *Gateway) fail(state *grant) {
	g.mu.Lock()
	state.failed = true
	g.mu.Unlock()
}

func (g *Gateway) finish(state *grant) {
	g.mu.Lock()
	state.active = false
	state.cancel = nil
	g.mu.Unlock()
}

func validBodyFor(engine string, raw []byte, model, path string, maxOutput int64, strict bool) bool {
	if engine == "freehand" {
		return validFreeHandBody(raw, model, maxOutput)
	}
	return validBody(raw, model, path, maxOutput, strict)
}

// freeHandAllowedFields is the closed allowlist for the FreeHand openai-chat
// client. Every field not listed is refused; the model, the JSON stream and
// the output bound are still checked below.
var freeHandAllowedFields = map[string]bool{
	"model": true, "messages": true, "tools": true, "tool_choice": true,
	"stream": true, "stream_options": true, "max_tokens": true,
	"temperature": true, "top_p": true, "stop": true, "user": true,
	"reasoning_effort": true, "thinking": true,
	"presence_penalty": true, "frequency_penalty": true,
	"parallel_tool_calls": true,
}

func validFreeHandBody(raw []byte, model string, maxOutput int64) bool {
	ok, why := freeHandBodyCheck(raw, model, maxOutput)
	if !ok {
		log.Printf("gateway: freehand body refused: %s", why)
	}
	return ok
}

func freeHandBodyCheck(raw []byte, model string, maxOutput int64) (bool, string) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	first, err := decoder.Token()
	if err != nil || first != json.Delim('{') {
		return false, "not-object"
	}
	seen := make(map[string]bool)
	var requestedModel string
	var stream bool
	var requestedOutput int64
	messages := false
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return false, "token"
		}
		name, ok := key.(string)
		if !ok || seen[name] || !freeHandAllowedFields[name] {
			return false, "field:" + name
		}
		seen[name] = true
		var value json.RawMessage
		if decoder.Decode(&value) != nil {
			return false, "value:" + name
		}
		switch name {
		case "model":
			if json.Unmarshal(value, &requestedModel) != nil {
				return false, "model-decode"
			}
		case "stream":
			if json.Unmarshal(value, &stream) != nil {
				return false, "stream-decode"
			}
		case "max_tokens":
			if json.Unmarshal(value, &requestedOutput) != nil || requestedOutput < 0 {
				return false, "max_tokens"
			}
		case "messages":
			var list []json.RawMessage
			if json.Unmarshal(value, &list) != nil || len(list) == 0 {
				return false, "messages"
			}
			messages = true
		}
	}
	last, err := decoder.Token()
	if err != nil || last != json.Delim('}') {
		return false, "close"
	}
	var trailing json.RawMessage
	if decoder.Decode(&trailing) != io.EOF {
		return false, "trailing"
	}
	if requestedModel != model {
		return false, "model-mismatch"
	}
	if !stream {
		return false, "not-stream"
	}
	if !messages {
		return false, "no-messages"
	}
	if maxOutput > 0 && requestedOutput > maxOutput {
		return false, "output-cap"
	}
	return true, ""
}

func validBody(raw []byte, model, path string, maxOutput int64, strict bool) bool {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	first, err := decoder.Token()
	if err != nil || first != json.Delim('{') {
		return false
	}
	seen := make(map[string]bool)
	var requestedModel string
	var stream bool
	var requestedOutput int64
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return false
		}
		name, ok := key.(string)
		if !ok || seen[name] {
			return false
		}
		seen[name] = true
		var value json.RawMessage
		if decoder.Decode(&value) != nil {
			return false
		}
		if strict && (!realAllowedFields[name] || strictCostField(name, value)) {
			return false
		}
		switch name {
		case "model":
			if json.Unmarshal(value, &requestedModel) != nil {
				return false
			}
		case "stream":
			if json.Unmarshal(value, &stream) != nil {
				return false
			}
		case "max_tokens", "max_completion_tokens", "max_output_tokens":
			if requestedOutput != 0 || json.Unmarshal(value, &requestedOutput) != nil || requestedOutput < 1 {
				return false
			}
		}
	}
	last, err := decoder.Token()
	if err != nil || last != json.Delim('}') {
		return false
	}
	var trailing json.RawMessage
	if decoder.Decode(&trailing) != io.EOF || requestedModel != model || !seen["stream"] || (path == "/openai/v1/responses" && !stream) {
		return false
	}
	if maxOutput > 0 && (requestedOutput < 1 || requestedOutput > maxOutput) {
		return false
	}
	if path == "/openai/v1/responses" && requestedOutput > 0 && !seen["max_output_tokens"] {
		return false
	}
	return true
}

// realAllowedFields is the closed allowlist for the real profile, derived from
// the keys OpenCode 1.18.34 actually sends (max_tokens, messages, model,
// stream, stream_options, tool_choice, tools) plus the numeric alternates the
// gateway validates. Any other field is refused rather than silently bounded:
// unknown fields fail closed instead of relying on a partial denylist.
var realAllowedFields = map[string]bool{
	"max_tokens":            true,
	"max_completion_tokens": true,
	"max_output_tokens":     true,
	"messages":              true,
	"model":                 true,
	"stream":                true,
	"stream_options":        true,
	"tool_choice":           true,
	"tools":                 true,
	// ADR 0049: only the exact bounded low reasoning effort variant is
	// admitted; all other reasoning controls stay refused.
	"reasoning_effort": true,
}

// strictCostField rejects fields that can multiply billable work or bypass
// the output cap in the real profile: multiple generations, best-of sampling
// and reasoning controls. Fields absent from the body are fine; any
// non-default value is refused rather than silently bounded.
func strictCostField(name string, value json.RawMessage) bool {
	switch name {
	case "n", "best_of", "num_choices":
		var n int
		if json.Unmarshal(value, &n) != nil || (n != 0 && n != 1) {
			return true
		}
	case "reasoning_effort":
		var effort string
		if json.Unmarshal(value, &effort) != nil || effort != "low" {
			return true
		}
	case "reasoning", "thinking", "enable_thinking":
		return true
	}
	return false
}

// jsonObject returns only the top-level object field of a JSON response.
func jsonObject(body []byte) string {
	var obj struct {
		Object string `json:"object"`
	}
	_ = json.Unmarshal(body, &obj)
	return obj.Object
}

// jsonHasUsage reports whether a JSON response carries a usage object.
func jsonHasUsage(body []byte) bool {
	var obj struct {
		Usage json.RawMessage `json:"usage"`
	}
	return json.Unmarshal(body, &obj) == nil && len(obj.Usage) > 0 && string(obj.Usage) != "null"
}

// streamDiag reports bounded markers of a provider stream, never its content.
func streamDiag(stream []byte, path string) string {
	done := bytes.Contains(stream, []byte("data: [DONE]"))
	completed := bytes.Contains(stream, []byte("event: response.completed"))
	usageChunk := bytes.Contains(stream, []byte(`"usage"`))
	billing := bytes.Contains(stream, []byte(`"billing_source"`))
	return fmt.Sprintf("path=%s bytes=%d done=%v completed=%v usage=%v billing=%v", path, len(stream), done, completed, usageChunk, billing)
}

// requestStructure reports schema-level fields of the outbound request for
// diagnosis. It never logs message content, tool schemas or prompt text.
func requestStructure(raw []byte) string {
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil {
		return "body=unparsed"
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var model string
	var stream bool
	var maxTokens int64
	var tools int
	if v, ok := obj["model"]; ok {
		_ = json.Unmarshal(v, &model)
	}
	if v, ok := obj["stream"]; ok {
		_ = json.Unmarshal(v, &stream)
	}
	for _, k := range []string{"max_tokens", "max_completion_tokens", "max_output_tokens"} {
		if v, ok := obj[k]; ok {
			_ = json.Unmarshal(v, &maxTokens)
		}
	}
	if v, ok := obj["tools"]; ok {
		var arr []json.RawMessage
		_ = json.Unmarshal(v, &arr)
		tools = len(arr)
	}
	return fmt.Sprintf("bytes=%d keys=%v model=%q stream=%v max_tokens=%d tools=%d", len(raw), keys, model, stream, maxTokens, tools)
}

// upstreamErrorSummary extracts only bounded error metadata from a provider
// rejection. Free-form bodies and request echoes are never logged.
func upstreamErrorSummary(body []byte) string {
	var payload struct {
		Error struct {
			Type    string `json:"type"`
			Code    any    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return "body=unparsed"
	}
	message := payload.Error.Message
	if len(message) > 240 {
		message = message[:240]
	}
	message = strings.NewReplacer("\n", " ", "\r", " ").Replace(message)
	return fmt.Sprintf("type=%q code=%v message=%q", payload.Error.Type, payload.Error.Code, message)
}

// campaignChatUsage runs after body validation and before either reservation.
// Request a final usage chunk even when the worker omits or disables it.
// Only observed provider usage can settle a call.
func campaignChatUsage(raw []byte, limit int64) ([]byte, error) {
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil || body == nil {
		return nil, errors.New("invalid chat body")
	}
	options := make(map[string]json.RawMessage)
	if v, ok := body["stream_options"]; ok && string(v) != "null" {
		if err := json.Unmarshal(v, &options); err != nil {
			return nil, err
		}
		if string(options["include_usage"]) == "true" {
			return raw, nil
		}
	}
	options["include_usage"] = json.RawMessage("true")
	encoded, err := json.Marshal(options)
	if err != nil {
		return nil, err
	}
	body["stream_options"] = encoded
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(body); err != nil {
		return nil, err
	}
	out := bytes.TrimSpace(buf.Bytes())
	if int64(len(out)) > limit {
		return nil, errors.New("chat usage exceeds request limit")
	}
	return out, nil
}

func requestStreams(raw []byte) bool {
	var body struct {
		Stream bool `json:"stream"`
	}
	_ = json.Unmarshal(raw, &body)
	return body.Stream
}

func parseJSONUsage(body []byte) (Usage, error) {
	var response struct {
		Object string       `json:"object"`
		Usage  *usageRecord `json:"usage"`
	}
	if json.Unmarshal(body, &response) != nil || response.Object != "chat.completion" || response.Usage == nil {
		return Usage{}, ErrAccountingUnavailable
	}
	return response.Usage.summary()
}

// copyChatBounded strips repeated intermediate usage objects from chat
// completion SSE chunks before forwarding and retaining the normalized stream.
// The final usage chunk and finish-reason chunk remain intact for accounting.
func copyChatBounded(dst http.ResponseWriter, src io.Reader, limit int64, stripped *int) ([]byte, error) {
	return copyChatBoundedWithRawLimit(dst, src, limit, 64<<20, stripped)
}

// copyChatBoundedWithRawLimit separates the normalized chat ceiling from the
// independent raw provider byte ceiling. Production always passes 64 MiB; the
// helper exists so the two bounds remain independently testable.
func copyChatBoundedWithRawLimit(dst http.ResponseWriter, src io.Reader, limit, rawLimit int64, stripped *int) ([]byte, error) {
	reader := bufio.NewReader(src)
	var retained, block bytes.Buffer
	var rawBytes int64
	writeBlock := func(b []byte) error {
		cleaned := normalizeChatBlock(b)
		if stripped != nil && !bytes.Equal(cleaned, b) {
			(*stripped)++
		}
		if int64(retained.Len()+len(cleaned)) > limit {
			return fmt.Errorf("gateway: response limit: normalized=%d limit=%d raw=%d", retained.Len()+len(cleaned), limit, rawBytes)
		}
		_, _ = retained.Write(cleaned)
		if _, err := dst.Write(cleaned); err != nil {
			return fmt.Errorf("%w: %v", errClientClosed, err)
		}
		if flush, ok := dst.(http.Flusher); ok {
			flush.Flush()
		}
		return nil
	}
	for {
		line, err := reader.ReadBytes('\n')
		rawBytes += int64(len(line))
		if rawBytes > rawLimit {
			return retained.Bytes(), fmt.Errorf("gateway: response limit: raw=%d limit=%d normalized=%d", rawBytes, rawLimit, retained.Len())
		}
		if len(line) > 0 {
			_, _ = block.Write(line)
			if len(bytes.TrimRight(line, "\r\n")) == 0 {
				if writeErr := writeBlock(block.Bytes()); writeErr != nil {
					return retained.Bytes(), writeErr
				}
				block.Reset()
			}
		}
		if err == io.EOF {
			if block.Len() > 0 {
				if writeErr := writeBlock(block.Bytes()); writeErr != nil {
					return retained.Bytes(), writeErr
				}
			}
			return retained.Bytes(), nil
		}
		if err != nil {
			dumpFailureStream(retained.Bytes())
			return retained.Bytes(), err
		}
	}
}

func normalizeChatBlock(block []byte) []byte {
	var payload []byte
	for _, line := range bytes.Split(block, []byte{'\n'}) {
		if bytes.HasPrefix(line, []byte("data: ")) {
			payload = append(payload, bytes.TrimPrefix(line, []byte("data: "))...)
		}
	}
	if len(payload) == 0 || bytes.Equal(payload, []byte("[DONE]")) {
		return block
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(payload, &obj) != nil {
		return block
	}
	if _, ok := obj["usage"]; !ok {
		return block
	}
	rawChoices, ok := obj["choices"]
	if !ok {
		return block
	}
	var choices []map[string]json.RawMessage
	if json.Unmarshal(rawChoices, &choices) != nil || len(choices) == 0 {
		return block
	}
	for _, choice := range choices {
		if raw, ok := choice["finish_reason"]; ok && len(raw) > 0 && string(raw) != "null" && string(raw) != `""` {
			return block
		}
	}
	delete(obj, "usage")
	cleaned, err := json.Marshal(obj)
	if err != nil {
		return block
	}
	out := make([]byte, 0, len(cleaned)+8)
	out = append(out, "data: "...)
	out = append(out, cleaned...)
	out = append(out, '\n', '\n')
	return out
}

func copyBounded(dst http.ResponseWriter, src io.Reader, limit int64) ([]byte, error) {
	var retained bytes.Buffer
	buf := make([]byte, 32<<10)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if int64(retained.Len()+n) > limit {
				return nil, errors.New("gateway: response limit")
			}
			_, _ = retained.Write(buf[:n])
			if _, writeErr := dst.Write(buf[:n]); writeErr != nil {
				return retained.Bytes(), fmt.Errorf("%w: %v", errClientClosed, writeErr)
			}
			if flush, ok := dst.(http.Flusher); ok {
				flush.Flush()
			}
		}
		if err == io.EOF {
			return retained.Bytes(), nil
		}
		if err != nil {
			dumpFailureStream(retained.Bytes())
			return retained.Bytes(), err
		}
	}
}

// dumpFailureStream keeps the bytes a failing upstream already sent, for an
// explicit diagnostic mode only (VIBE_GATEWAY_DUMP=<absolute path>). It writes
// 0600, never logs content, and is a no-op unless the operator asks for it:
// the bytes may contain the prompt, so the file is evidence, not telemetry.
func dumpFailureStream(raw []byte) {
	path := os.Getenv("VIBE_GATEWAY_DUMP")
	if path == "" || len(raw) == 0 || !filepath.IsAbs(path) {
		return
	}
	_ = os.WriteFile(path, raw, 0o600)
}

func parseUsage(stream []byte, path string) (Usage, error) {
	var finalUsage *usageRecord
	complete := false
	done := false
	chat := path == "/openai/v1/chat/completions" || path == "/v1/chat/completions"
	for _, block := range bytes.Split(stream, []byte("\n\n")) {
		var payload []byte
		final := false
		for _, line := range bytes.Split(block, []byte{'\n'}) {
			if bytes.Equal(line, []byte("event: response.completed")) {
				final = true
			}
			if bytes.HasPrefix(line, []byte("data: ")) {
				payload = append(payload, bytes.TrimPrefix(line, []byte("data: "))...)
			}
		}
		if bytes.Equal(payload, []byte("[DONE]")) {
			done = true
			continue
		}
		var item struct {
			Usage    *usageRecord    `json:"usage"`
			Choices  json.RawMessage `json:"choices"`
			Response struct {
				Usage *usageRecord `json:"usage"`
			} `json:"response"`
		}
		if json.Unmarshal(payload, &item) != nil {
			continue
		}
		if chat {
			// Real upstream streams attach incremental usage to every chunk;
			// only the last usage-bearing chunk carries the billing summary.
			if item.Usage != nil {
				finalUsage = item.Usage
				complete = true
			}
			continue
		}
		if !final {
			continue
		}
		complete = true
		if item.Usage != nil {
			finalUsage = item.Usage
		} else {
			finalUsage = item.Response.Usage
		}
	}
	if !complete || finalUsage == nil || (chat && !done) {
		return Usage{}, ErrAccountingUnavailable
	}
	last, err := finalUsage.summary()
	if err != nil || last.BillingSource == "" {
		return Usage{}, ErrAccountingUnavailable
	}
	return last, nil
}

type usageRecord struct {
	InputTokens      *int64   `json:"input_tokens"`
	OutputTokens     *int64   `json:"output_tokens"`
	PromptTokens     *int64   `json:"prompt_tokens"`
	CompletionTokens *int64   `json:"completion_tokens"`
	Cost             *float64 `json:"cost"`
	OpenCode         struct {
		BillingSource string   `json:"billing_source"`
		Allowance     *float64 `json:"allowance"`
		ListCost      *float64 `json:"list_cost"`
	} `json:"opencode"`
}

func (u usageRecord) summary() (Usage, error) {
	in, out := u.InputTokens, u.OutputTokens
	if in == nil || out == nil {
		in, out = u.PromptTokens, u.CompletionTokens
	}
	if in == nil || out == nil || *in < 0 || *out < 0 {
		return Usage{}, ErrAccountingUnavailable
	}
	switch u.OpenCode.BillingSource {
	case "go", "go-plus", "balance", "free":
	default:
		return Usage{}, ErrAccountingUnavailable
	}
	listCost := u.OpenCode.ListCost
	if listCost == nil {
		if u.OpenCode.BillingSource == "go" || u.OpenCode.BillingSource == "go-plus" {
			return Usage{}, ErrAccountingUnavailable
		}
		listCost = u.Cost
	}
	if listCost == nil || math.IsNaN(*listCost) || math.IsInf(*listCost, 0) || *listCost < 0 {
		return Usage{}, ErrAccountingUnavailable
	}
	usage := Usage{InputTokens: *in, OutputTokens: *out, MonetaryCostUSD: *listCost, BillingSource: u.OpenCode.BillingSource}
	if u.OpenCode.BillingSource == "go" || u.OpenCode.BillingSource == "go-plus" {
		if u.OpenCode.Allowance == nil || *u.OpenCode.Allowance < 0 || math.IsNaN(*u.OpenCode.Allowance) || math.IsInf(*u.OpenCode.Allowance, 0) {
			return Usage{}, ErrAccountingUnavailable
		}
		usage.AllowanceUSD = *u.OpenCode.Allowance
	}
	return usage, nil
}

// UsageMeter is one provider-reported subscription meter. It is a preventive
// read: the Go usage endpoint costs nothing and reveals the remaining
// allowance before any inference request is submitted.
type UsageMeter struct {
	Status   string `json:"status"`
	Percent  int    `json:"percent"`
	ResetsAt string `json:"resetsAt"`
}

// UsageStatus holds the three Go windows (5-hour, weekly, monthly).
type UsageStatus struct {
	Rolling UsageMeter `json:"rolling"`
	Weekly  UsageMeter `json:"weekly"`
	Monthly UsageMeter `json:"monthly"`
}

// Ready reports that no window is rate-limited, so a bounded real-provider
// test can draw from the included allowance instead of the fallback credit.
func (s UsageStatus) Ready() bool {
	for _, m := range []UsageMeter{s.Rolling, s.Weekly, s.Monthly} {
		if m.Status != "ok" || m.Percent < 0 || m.Percent >= 100 {
			return false
		}
	}
	return true
}

// ProbeUsage reads the provider's usage meters at the same trusted upstream
// that will serve inference. It authenticates with the provider credential,
// sends no prompt and mutates nothing; it must run only in the real-provider
// profile, never for the synthetic fixture.
func (g *Gateway) ProbeUsage(ctx context.Context) (UsageStatus, error) {
	var status UsageStatus
	if g == nil || g.client == nil || g.upstream == nil || len(g.secret) == 0 {
		return status, newProbeError(RefusalUnknown, "gateway: usage probe unavailable", false)
	}
	u := *g.upstream
	u.Path = strings.TrimSuffix(u.Path, "/") + "/v1/usage"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return status, newProbeError(RefusalUnknown, "gateway: usage probe request invalid", false)
	}
	req.Header.Set("Authorization", "Bearer "+string(g.secret))
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "vibe-orchestrator-m0/0.1")
	resp, err := g.client.Do(req)
	if err != nil || resp == nil {
		class := ClassifyTransportFailure(err).Class
		return status, newProbeError(class, quotaProbeMessage(class), true)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		class := ClassifyProviderRefusal(resp.StatusCode, detail).Class
		msg := "gateway: usage probe refused"
		if class == RefusalAuthentication || class == RefusalAuthorization {
			msg = quotaProbeMessage(class)
		}
		return status, newProbeError(class, msg, true)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10+1))
	if err != nil || len(raw) > 64<<10 {
		return status, newProbeError(RefusalUnknown, "gateway: usage probe invalid", true)
	}
	var payload struct {
		Usage UsageStatus `json:"usage"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return status, newProbeError(RefusalUnknown, "gateway: usage probe invalid", true)
	}
	status = payload.Usage
	for _, m := range []UsageMeter{status.Rolling, status.Weekly, status.Monthly} {
		if (m.Status != "ok" && m.Status != "rate-limited") || m.Percent < 0 || m.Percent > 100 || m.ResetsAt == "" {
			return UsageStatus{}, newProbeError(RefusalUnknown, "gateway: usage probe invalid", true)
		}
	}
	return status, nil
}

func dialPublic(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, errors.New("gateway: invalid upstream address")
	}
	resolved, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(resolved) == 0 {
		return nil, errors.New("gateway: upstream DNS unavailable")
	}
	for _, ip := range resolved {
		if !publicIP(ip) {
			return nil, errors.New("gateway: upstream DNS is not public")
		}
	}
	return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, net.JoinHostPort(resolved[0].String(), port))
}

func publicIP(ip netip.Addr) bool {
	return ip.IsValid() && ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.Is4In6() && !netip.MustParsePrefix("100.64.0.0/10").Contains(ip)
}

// denyReason names the first failing admission condition. It never includes
// request content, so it is safe for the operational log.
func denyReason(state *grant, r *http.Request, costExhausted bool) string {
	switch {
	case state.failed:
		return "intent_failed"
	case state.active:
		return "intent_active"
	case state.usage.Requests >= state.limits.MaxRequests:
		return "request_cap"
	case costExhausted:
		return "cost_cap"
	case r.Method != http.MethodPost:
		return "method"
	case r.URL.Path != state.route.Path:
		return "path:" + r.URL.Path
	case r.URL.RawQuery != "":
		return "query"
	case r.Header.Get("Content-Type") != "application/json":
		return "content_type:" + r.Header.Get("Content-Type")
	case r.Header.Get("Content-Encoding") != "":
		return "content_encoding"
	}
	return ""
}

// shouldFailStream decides the intent outcome from a proxy error and the
// bytes already received. A client that hangs up only after the provider's
// terminal marker does not invalidate a completed call; anything short of a
// terminal stream still fails closed.
func shouldFailStream(err error, stream []byte) bool {
	if err == nil {
		return false
	}
	terminal := bytes.Contains(stream, []byte("data: [DONE]")) || bytes.Contains(stream, []byte("event: response.completed"))
	// A worker hang-up cancels the request context: the upstream read then
	// reports context.Canceled even though the provider already finished.
	// Likewise, if the retained stream already contains the terminal marker,
	// a deadline after completion leaves the outcome ascertainable; later
	// usage parsing still fails closed when required accounting is missing.
	if terminal && (errors.Is(err, errClientClosed) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) {
		return false
	}
	return true
}
