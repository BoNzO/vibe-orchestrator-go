package phaseb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestProviderPreflightUsesHeadroomAndBlocksBeforeInferenceSend(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		ok     bool
	}{
		{"available", 200, `{"usage":{"rolling":{"status":"ok","percent":10,"resetsAt":"x"},"weekly":{"status":"ok","percent":20,"resetsAt":"y"},"monthly":{"status":"ok","percent":30,"resetsAt":"z"}}}`, true},
		{"insufficient-headroom", 200, `{"usage":{"rolling":{"status":"ok","percent":95,"resetsAt":"x"},"weekly":{"status":"ok","percent":20,"resetsAt":"y"},"monthly":{"status":"ok","percent":30,"resetsAt":"z"}}}`, false},
		{"quota-429", 429, `{"error":{"type":"GoUsageLimitError","message":"weekly quota"}}`, false},
		{"rate-429", 429, `{"error":{"type":"rate_limit"}}`, false},
		{"auth-401", 401, `{"error":{"type":"invalid_api_key"}}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var probeHits, inferenceHits int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/chat/completions" || r.URL.Path == "/openai/v1/responses" {
					atomic.AddInt32(&inferenceHits, 1)
				}
				if r.URL.Path == "/v1/usage" {
					atomic.AddInt32(&probeHits, 1)
				}
				if tc.status == 200 {
					w.Header().Set("Content-Type", "application/json")
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			g, err := gateway.New(srv.URL, []byte("probe-key"), srv.Client().Transport)
			if err != nil {
				t.Fatal(err)
			}
			err = providerPreflight(context.Background(), g)
			if tc.ok && err != nil {
				t.Fatalf("preflight refused available quota: %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("preflight accepted insufficient/failed quota")
			}
			if tc.status == 200 && atomic.LoadInt32(&probeHits) != 1 {
				t.Fatalf("probe hits = %d, want 1", probeHits)
			}
			if atomic.LoadInt32(&inferenceHits) != 0 {
				t.Fatalf("preflight refusal sent inference request: %d", inferenceHits)
			}
		})
	}
}

func TestProbeProviderQuotaRecordsDecisionInLedger(t *testing.T) {
	ctx := context.Background()
	cfg := Config{ProviderMode: "real", ProviderKeyFile: m5KeyFile(t, true)}
	db, err := storage.Open(t.TempDir()+"/state.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	ledger, err := campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	startCfg := campaign.Config{
		ID: "qtest", ProtocolSHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		GlobalCapUSD: 1, PerRunCapUSD: 1, Deadline: time.Now().Add(time.Hour),
		Slots:                []campaign.Slot{{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"}},
		RequireProviderQuota: true, QuotaTTL: time.Minute, QuotaMinFreePercent: 10,
	}
	if err := ledger.Start(ctx, startCfg); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/usage" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"usage":{"rolling":{"status":"ok","percent":10,"resetsAt":"x"},"weekly":{"status":"ok","percent":20,"resetsAt":"y"},"monthly":{"status":"ok","percent":30,"resetsAt":"z"}}}`))
	}))
	defer srv.Close()
	old := newProviderQuotaGateway
	newProviderQuotaGateway = func([]byte) (*gateway.UsageClient, error) {
		return gateway.NewUsageClient(srv.URL, []byte("probe-key"), srv.Client().Transport)
	}
	defer func() { newProviderQuotaGateway = old }()
	decision, err := ProbeProviderQuota(ctx, cfg, ledger, "qtest")
	if err != nil || decision.Status != gateway.QuotaAvailable {
		t.Fatalf("probe record = %+v err=%v", decision, err)
	}
	latest, err := ledger.LatestProviderQuotaDecision(ctx, "qtest")
	if err != nil || latest.Status != gateway.QuotaAvailable {
		t.Fatalf("latest = %+v err=%v", latest, err)
	}
	if required := func() bool { r, _ := ledger.ProviderQuotaRequired(ctx, "qtest"); return r }(); !required {
		t.Fatal("quota policy not recorded")
	}
	// Synthetic mode must refuse without probing.
	if _, err := ProbeProviderQuota(ctx, Config{ProviderMode: "synthetic"}, ledger, "qtest"); err == nil {
		t.Fatal("synthetic mode accepted quota probe")
	}
}

func TestProviderQuotaProductionConstructorInitializesWithoutLedger(t *testing.T) {
	client, err := newProviderQuotaGateway([]byte("synthetic-readonly-key"))
	if err != nil {
		t.Fatalf("production phaseb quota constructor failed: %v", err)
	}
	if client == nil {
		t.Fatal("production phaseb quota constructor returned nil client")
	}
	client.Close()
}

type quotaMockServer struct {
	mu            sync.Mutex
	srv           *httptest.Server
	status        int
	body          string
	usageHits     int
	inferenceHits int
}

func availableUsageJSON() string {
	return `{"usage":{"rolling":{"status":"ok","percent":10,"resetsAt":"r"},"weekly":{"status":"ok","percent":20,"resetsAt":"w"},"monthly":{"status":"ok","percent":30,"resetsAt":"m"}}}`
}

func insufficientUsageJSON() string {
	return `{"usage":{"rolling":{"status":"ok","percent":95,"resetsAt":"r"},"weekly":{"status":"ok","percent":20,"resetsAt":"w"},"monthly":{"status":"ok","percent":30,"resetsAt":"m"}}}`
}

func newQuotaMockServer(t *testing.T) *quotaMockServer {
	t.Helper()
	m := &quotaMockServer{status: 200, body: availableUsageJSON()}
	m.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if r.Method == http.MethodGet && r.URL.Path == "/v1/usage" {
			m.usageHits++
		} else {
			m.inferenceHits++
		}
		if m.status == 200 {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(m.status)
		_, _ = w.Write([]byte(m.body))
	}))
	t.Cleanup(m.srv.Close)
	return m
}

func (m *quotaMockServer) set(status int, body string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.status = status
	m.body = body
}

func (m *quotaMockServer) counts() (usage, inference int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.usageHits, m.inferenceHits
}

func newLoopbackQuotaClient(t *testing.T, m *quotaMockServer, key []byte) *gateway.UsageClient {
	t.Helper()
	client, err := gateway.NewUsageClient(m.srv.URL, key, m.srv.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	return client
}

func useLoopbackProviderQuotaGateway(t *testing.T, m *quotaMockServer) {
	t.Helper()
	old := newProviderQuotaGateway
	newProviderQuotaGateway = func(key []byte) (*gateway.UsageClient, error) {
		return gateway.NewUsageClient(m.srv.URL, key, m.srv.Client().Transport)
	}
	t.Cleanup(func() { newProviderQuotaGateway = old })
}

func t20QuotaCampaignConfig(id string, deadline time.Time, ttl time.Duration) campaign.Config {
	slots := make([]campaign.Slot, 0, 5)
	for i := 1; i <= 5; i++ {
		slots = append(slots, campaign.Slot{Slot: i, Block: "P" + string(rune('0'+i)) + "-R1", Project: "P" + string(rune('0'+i)), Repetition: 1, Position: 1, Arm: "C"})
	}
	return campaign.Config{
		ID: id, ProtocolSHA256: strings.Repeat("a", 64), GlobalCapUSD: 5, PerRunCapUSD: 1,
		Deadline: deadline, Slots: slots, RequireProviderQuota: true,
		QuotaTTL: ttl, QuotaMinFreePercent: 10,
	}
}

func t20QuotaPrivateRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	return root
}

func openT20QuotaLedger(t *testing.T, statePath string) (*storage.DB, *campaign.Ledger) {
	t.Helper()
	db, err := storage.Open(statePath, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	ledger, err := campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	return db, ledger
}

func TestT20QuotaChainPreInitInitPhaseBAdmission(t *testing.T) {
	ctx := context.Background()
	mock := newQuotaMockServer(t)
	useLoopbackProviderQuotaGateway(t, mock)
	statePath := filepath.Join(t.TempDir(), "state.db")
	phaseCfg := Config{ProviderMode: "real", ProviderKeyFile: m5KeyFile(t, true)}
	// 3-5: real read-only client, loopback usage response, quota_available, no ledger yet.
	client, err := gateway.NewUsageClient(mock.srv.URL, []byte("synthetic-key"), mock.srv.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	status, probeErr := client.ProbeUsage(ctx)
	client.Close()
	now := time.Now().UTC()
	decision := gateway.EvaluateQuota(status, probeErr, now, now, 15*time.Minute, 10)
	if probeErr != nil || decision.Status != gateway.QuotaAvailable {
		t.Fatalf("pre-init quota decision=%+v err=%v", decision, probeErr)
	}
	if _, err := os.Stat(statePath); !os.IsNotExist(err) {
		t.Fatalf("pre-init probe created a ledger/state file: %v", err)
	}
	// 6-7: real SQLite ledger init with mandatory quota policy.
	db, ledger := openT20QuotaLedger(t, statePath)
	campaignID := "t20-quota-chain"
	cfg := t20QuotaCampaignConfig(campaignID, time.Now().Add(5*time.Hour), 15*time.Minute)
	if err := ledger.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if required, err := ledger.ProviderQuotaRequired(ctx, campaignID); err != nil || !required {
		t.Fatalf("quota policy required=%v err=%v", required, err)
	}
	// 8-9: Phase B second probe through the real read-only client and ledger persistence.
	decision2, err := ProbeProviderQuota(ctx, phaseCfg, ledger, campaignID)
	if err != nil || decision2.Status != gateway.QuotaAvailable {
		t.Fatalf("phaseb probe decision=%+v err=%v", decision2, err)
	}
	latest, err := ledger.LatestProviderQuotaDecision(ctx, campaignID)
	if err != nil || latest.Status != gateway.QuotaAvailable {
		t.Fatalf("persisted quota decision=%+v err=%v", latest, err)
	}
	var checks int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_provider_quota_checks WHERE campaign_id=?`, campaignID).Scan(&checks); err != nil || checks != 1 {
		t.Fatalf("persisted quota checks=%d err=%v", checks, err)
	}
	// 10-11: admission with authorized root.
	root := t20QuotaPrivateRoot(t)
	if err := ledger.AdmitRunWithRoot(ctx, campaignID, 1, "run-1", root, "fixture-1"); err != nil {
		t.Fatalf("admission after fresh quota failed: %v", err)
	}
	roots, err := db.CampaignAuthorizedRoots(ctx, campaignID)
	if err != nil || len(roots) != 1 || roots[0].RunID != "run-1" {
		t.Fatalf("admission root not registered: %+v %v", roots, err)
	}
	usage, inference := mock.counts()
	if usage < 2 || inference != 0 {
		t.Fatalf("usage hits=%d inference hits=%d", usage, inference)
	}
}

func TestT20QuotaChainNegativePaths(t *testing.T) {
	ctx := context.Background()
	t.Run("insufficient-before-init", func(t *testing.T) {
		mock := newQuotaMockServer(t)
		mock.set(200, insufficientUsageJSON())
		client := newLoopbackQuotaClient(t, mock, []byte("synthetic-key"))
		status, probeErr := client.ProbeUsage(ctx)
		now := time.Now().UTC()
		decision := gateway.EvaluateQuota(status, probeErr, now, now, 15*time.Minute, 10)
		if probeErr != nil || decision.Status != gateway.QuotaInsufficient {
			t.Fatalf("pre-init insufficient decision=%+v err=%v", decision, probeErr)
		}
		usage, inference := mock.counts()
		if usage != 1 || inference != 0 {
			t.Fatalf("usage=%d inference=%d", usage, inference)
		}
	})
	t.Run("insufficient-after-init", func(t *testing.T) {
		mock := newQuotaMockServer(t)
		useLoopbackProviderQuotaGateway(t, mock)
		mock.set(200, insufficientUsageJSON())
		db, ledger := openT20QuotaLedger(t, filepath.Join(t.TempDir(), "state.db"))
		campaignID := "t20-insufficient"
		cfg := t20QuotaCampaignConfig(campaignID, time.Now().Add(5*time.Hour), 15*time.Minute)
		if err := ledger.Start(ctx, cfg); err != nil {
			t.Fatal(err)
		}
		decision, err := ProbeProviderQuota(ctx, Config{ProviderMode: "real", ProviderKeyFile: m5KeyFile(t, true)}, ledger, campaignID)
		if err != nil || decision.Status != gateway.QuotaInsufficient {
			t.Fatalf("decision=%+v err=%v", decision, err)
		}
		root := t20QuotaPrivateRoot(t)
		if err := ledger.AdmitRunWithRoot(ctx, campaignID, 1, "run-1", root, "fixture-1"); !errors.Is(err, campaign.ErrQuotaBlocked) {
			t.Fatalf("admission with insufficient quota err=%v", err)
		}
		var checks int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_provider_quota_checks WHERE campaign_id=?`, campaignID).Scan(&checks); err != nil || checks != 1 {
			t.Fatalf("checks=%d err=%v", checks, err)
		}
	})
	t.Run("stale-after-init", func(t *testing.T) {
		mock := newQuotaMockServer(t)
		useLoopbackProviderQuotaGateway(t, mock)
		_, ledger := openT20QuotaLedger(t, filepath.Join(t.TempDir(), "state.db"))
		campaignID := "t20-stale"
		cfg := t20QuotaCampaignConfig(campaignID, time.Now().Add(5*time.Hour), time.Second)
		if err := ledger.Start(ctx, cfg); err != nil {
			t.Fatal(err)
		}
		decision, err := ProbeProviderQuota(ctx, Config{ProviderMode: "real", ProviderKeyFile: m5KeyFile(t, true)}, ledger, campaignID)
		if err != nil || decision.Status != gateway.QuotaAvailable {
			t.Fatalf("initial decision=%+v err=%v", decision, err)
		}
		time.Sleep(1200 * time.Millisecond)
		root := t20QuotaPrivateRoot(t)
		if err := ledger.AdmitRunWithRoot(ctx, campaignID, 1, "run-1", root, "fixture-1"); !errors.Is(err, campaign.ErrQuotaBlocked) {
			t.Fatalf("admission with stale quota err=%v", err)
		}
		latest, err := ledger.LatestProviderQuotaDecision(ctx, campaignID)
		if err != nil || latest.Status != gateway.QuotaStale {
			t.Fatalf("stale latest=%+v err=%v", latest, err)
		}
	})
	t.Run("second-probe-error", func(t *testing.T) {
		mock := newQuotaMockServer(t)
		useLoopbackProviderQuotaGateway(t, mock)
		_, ledger := openT20QuotaLedger(t, filepath.Join(t.TempDir(), "state.db"))
		campaignID := "t20-second-error"
		cfg := t20QuotaCampaignConfig(campaignID, time.Now().Add(5*time.Hour), 15*time.Minute)
		if err := ledger.Start(ctx, cfg); err != nil {
			t.Fatal(err)
		}
		phaseCfg := Config{ProviderMode: "real", ProviderKeyFile: m5KeyFile(t, true)}
		if dec, err := ProbeProviderQuota(ctx, phaseCfg, ledger, campaignID); err != nil || dec.Status != gateway.QuotaAvailable {
			t.Fatalf("first probe decision=%+v err=%v", dec, err)
		}
		mock.set(500, `{"error":"upstream failure"}`)
		dec, err := ProbeProviderQuota(ctx, phaseCfg, ledger, campaignID)
		if err != nil || dec.Status == gateway.QuotaAvailable {
			t.Fatalf("second probe decision=%+v err=%v", dec, err)
		}
		root := t20QuotaPrivateRoot(t)
		if err := ledger.AdmitRunWithRoot(ctx, campaignID, 1, "run-1", root, "fixture-1"); !errors.Is(err, campaign.ErrQuotaBlocked) {
			t.Fatalf("admission after second probe error err=%v", err)
		}
	})
	t.Run("decision-recording-error", func(t *testing.T) {
		mock := newQuotaMockServer(t)
		useLoopbackProviderQuotaGateway(t, mock)
		_, ledger := openT20QuotaLedger(t, filepath.Join(t.TempDir(), "state.db"))
		// Campaign is deliberately not initialized: persistence must fail closed.
		_, err := ProbeProviderQuota(ctx, Config{ProviderMode: "real", ProviderKeyFile: m5KeyFile(t, true)}, ledger, "t20-missing-campaign")
		if err == nil {
			t.Fatal("quota decision persistence error was ignored")
		}
		usage, inference := mock.counts()
		if usage != 1 || inference != 0 {
			t.Fatalf("usage=%d inference=%d", usage, inference)
		}
	})
	t.Run("available-then-exhausted-before-admission", func(t *testing.T) {
		mock := newQuotaMockServer(t)
		useLoopbackProviderQuotaGateway(t, mock)
		db, ledger := openT20QuotaLedger(t, filepath.Join(t.TempDir(), "state.db"))
		campaignID := "t20-exhausted"
		cfg := t20QuotaCampaignConfig(campaignID, time.Now().Add(5*time.Hour), 15*time.Minute)
		if err := ledger.Start(ctx, cfg); err != nil {
			t.Fatal(err)
		}
		phaseCfg := Config{ProviderMode: "real", ProviderKeyFile: m5KeyFile(t, true)}
		if dec, err := ProbeProviderQuota(ctx, phaseCfg, ledger, campaignID); err != nil || dec.Status != gateway.QuotaAvailable {
			t.Fatalf("first probe decision=%+v err=%v", dec, err)
		}
		mock.set(200, insufficientUsageJSON())
		dec, err := ProbeProviderQuota(ctx, phaseCfg, ledger, campaignID)
		if err != nil || dec.Status != gateway.QuotaInsufficient {
			t.Fatalf("second probe decision=%+v err=%v", dec, err)
		}
		var checks int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_provider_quota_checks WHERE campaign_id=?`, campaignID).Scan(&checks); err != nil || checks != 2 {
			t.Fatalf("checks=%d want 2 err=%v", checks, err)
		}
		root := t20QuotaPrivateRoot(t)
		if err := ledger.AdmitRunWithRoot(ctx, campaignID, 1, "run-1", root, "fixture-1"); !errors.Is(err, campaign.ErrQuotaBlocked) {
			t.Fatalf("admission despite exhausted second probe err=%v", err)
		}
		usage, inference := mock.counts()
		if usage != 2 || inference != 0 {
			t.Fatalf("usage=%d inference=%d", usage, inference)
		}
	})
}
