package phaseb

import (
	"context"
	"net/http"
	"net/http/httptest"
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
	newProviderQuotaGateway = func([]byte) (*gateway.Gateway, error) {
		return gateway.New(srv.URL, []byte("probe-key"), srv.Client().Transport)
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
