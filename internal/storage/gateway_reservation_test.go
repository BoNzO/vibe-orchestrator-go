package storage_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestPreventiveReservationRequiresRecordedConfigAndCaps(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	p := gatewayPolicy(1)
	p.RequireCostBound = true
	p.MaxRequestCostUSD = 0.10
	p.MaxRequestInputTokens = 100

	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, "intent-a", p.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("missing recorded config accepted: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO run_configs(run_id,fingerprint,created_at) VALUES('run-a',?,'now')`, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE gateway_authorizations SET config_fingerprint=? WHERE intent_id='intent-a'`, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, "intent-a", p.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("missing persisted caps accepted: %v", err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-a", MaxAttempts: 1, MaxInputTokens: 100, MaxOutputTokens: 100, MaxCostUSD: 1})
	}); err != nil {
		t.Fatal(err)
	}
	// Caps and config are present: the refusal can only come from the missing
	// observed worker/effect, never from an implicit widening of the bounds.
	if _, err := db.ReserveGatewayRequest(ctx, "intent-a", p.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("incomplete authorization accepted: %v", err)
	}
}

func TestPreventiveReservationReservesAndAccountsBoundedRequest(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	p := gatewayPolicy(2)
	p.RequireCostBound = true
	p.MaxRequestCostUSD = 0.01
	p.MaxRequestInputTokens = 10
	p.MaxOutputTokens = 10
	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO run_configs(run_id,fingerprint,created_at) VALUES('run-a',?,'now')`, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE gateway_authorizations SET config_fingerprint=? WHERE intent_id='intent-a'`, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-a", MaxAttempts: 1, MaxInputTokens: 100, MaxOutputTokens: 100, MaxCostUSD: 1})
	}); err != nil {
		t.Fatal(err)
	}
	container, err := db.ExpectExecutionEffect(ctx, "intent-a", "container", "vibe-worker", "sha256:"+strings.Repeat("d", 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-a", "container", "vibe-worker", container.Revision, strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); err != nil {
		t.Fatalf("bounded reservation refused: %v", err)
	}
	if err := db.ObserveGatewayRequest(ctx, p.IntentID, 1, storage.GatewayUsage{InputTokens: 3, OutputTokens: 4, MonetaryCostUSD: 0.01, BillingSource: "go"}); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetBudget(ctx, db, "run-a")
	if err != nil || got.UsedInputTokens != 3 || got.UsedOutputTokens != 4 || got.UsedCost != 0.01 {
		t.Fatalf("observed usage not accounted: %+v err=%v", got, err)
	}
}

func TestGatewayAuthorizationRejectsMalformedPreventiveBounds(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	cases := []func(*storage.GatewayAuthorization){
		func(p *storage.GatewayAuthorization) { p.RequireCostBound = true },
		func(p *storage.GatewayAuthorization) { p.MaxRequestCostUSD = -0.1 },
		func(p *storage.GatewayAuthorization) { p.MaxRequestInputTokens = -1 },
	}
	for _, mutate := range cases {
		p := gatewayPolicy(1)
		mutate(&p)
		if err := db.AuthorizeGateway(ctx, p); !errors.Is(err, storage.ErrGatewayConflict) {
			t.Fatalf("malformed preventive bound accepted: %+v err=%v", p, err)
		}
	}
}

func TestPreventiveReservationCountsExpectedAndUncertain(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	p := gatewayPolicy(3)
	p.RequireCostBound = true
	p.MaxRequestCostUSD = 0.01
	p.MaxRequestInputTokens = 10
	p.MaxOutputTokens = 10
	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO run_configs(run_id,fingerprint,created_at) VALUES('run-a',?,'now')`, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE gateway_authorizations SET config_fingerprint=? WHERE intent_id='intent-a'`, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-a", MaxAttempts: 1, MaxInputTokens: 15, MaxOutputTokens: 15, MaxCostUSD: 1})
	}); err != nil {
		t.Fatal(err)
	}
	container, err := db.ExpectExecutionEffect(ctx, "intent-a", "container", "vibe-worker", "sha256:"+strings.Repeat("d", 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-a", "container", "vibe-worker", container.Revision, strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("expected reservation ignored in availability: %v", err)
	}
}

func TestPreventiveReservationZeroCapsDisableOnlyWithoutBoundRequirement(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	p := gatewayPolicy(1)
	p.MaxRequestCostUSD = 0.01
	p.MaxRequestInputTokens = 10
	p.MaxOutputTokens = 10
	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-a", MaxAttempts: 1})
	}); err != nil {
		t.Fatal(err)
	}
	container, err := db.ExpectExecutionEffect(ctx, "intent-a", "container", "vibe-worker", "sha256:"+strings.Repeat("d", 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-a", "container", "vibe-worker", container.Revision, strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); err != nil {
		t.Fatalf("disabled caps refused a non-bound request: %v", err)
	}
}

func TestPreventiveReservationRejectsNegativeCaps(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	p := gatewayPolicy(1)
	p.MaxRequestCostUSD = 0.01
	p.MaxRequestInputTokens = 1
	p.MaxOutputTokens = 1
	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-a", MaxAttempts: 1, MaxInputTokens: 1, MaxOutputTokens: 1, MaxCostUSD: 1})
	}); err != nil {
		t.Fatal(err)
	}
	container, err := db.ExpectExecutionEffect(ctx, "intent-a", "container", "vibe-worker", "sha256:"+strings.Repeat("d", 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-a", "container", "vibe-worker", container.Revision, strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE run_budget_caps SET max_input_tokens=-1,max_output_tokens=-1,max_cost_usd=-1 WHERE run_id='run-a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("negative caps accepted: %v", err)
	}
}

func TestPreventiveReservationRejectsConfigDrift(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	if _, err := db.ExecContext(ctx, `INSERT INTO run_configs(run_id,fingerprint,created_at) VALUES('run-a',?,'now')`, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	p := gatewayPolicy(1)
	p.RequireCostBound = true
	p.MaxRequestCostUSD = 0.01
	p.MaxRequestInputTokens = 10
	p.MaxOutputTokens = 10
	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE run_configs SET fingerprint=? WHERE run_id='run-a'`, strings.Repeat("b", 64)); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-a", MaxAttempts: 1, MaxInputTokens: 10, MaxOutputTokens: 10, MaxCostUSD: 1})
	}); err != nil {
		t.Fatal(err)
	}
	container, err := db.ExpectExecutionEffect(ctx, "intent-a", "container", "vibe-worker", "sha256:"+strings.Repeat("d", 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-a", "container", "vibe-worker", container.Revision, strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("drifted configuration accepted: %v", err)
	}
}

func TestPreventiveReservationRejectsResidualAndReserveOverrun(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	if _, err := db.ExecContext(ctx, `INSERT INTO run_configs(run_id,fingerprint,created_at) VALUES('run-a',?,'now')`, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	p := gatewayPolicy(1)
	p.RequireCostBound = true
	p.MaxRequestCostUSD = 0.01
	p.MaxRequestInputTokens = 10
	p.MaxOutputTokens = 10
	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-a", MaxAttempts: 1, MaxInputTokens: 5, MaxOutputTokens: 5, MaxCostUSD: 1})
	}); err != nil {
		t.Fatal(err)
	}
	container, err := db.ExpectExecutionEffect(ctx, "intent-a", "container", "vibe-worker", "sha256:"+strings.Repeat("d", 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-a", "container", "vibe-worker", container.Revision, strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("token residual exceeded: %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE run_budget_caps SET max_input_tokens=10,max_output_tokens=10,recovery_reserve_usd=2 WHERE run_id='run-a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("reserve overrun accepted: %v", err)
	}
}

func TestGatewayUsageEmptyAndRevokeAllWithoutGrants(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	if err := db.RevokeAllGateway(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GatewayUsage(ctx, "intent-a"); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("empty usage not refused: %v", err)
	}
}

func TestReservationHonorsCumulativeWallBudget(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	p := gatewayPolicy(1)
	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-a", MaxAttempts: 1, MaxWallSeconds: 1, WallSemantics: storage.WallSemanticsActiveV2})
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		_, err := db.AccountWall(ctx, conn, "run-a", db.Now().Add(2*time.Second))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	container, err := db.ExpectExecutionEffect(ctx, "intent-a", "container", "vibe-worker", "sha256:"+strings.Repeat("d", 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-a", "container", "vibe-worker", container.Revision, strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); !errors.Is(err, storage.ErrGatewayConflict) {
		t.Fatalf("exhausted wall accepted: %v", err)
	}
}

func TestReservationAllowsLegacyWallWithinLimit(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	gatewayIntent(t, db, "intent-a", "run-a")
	p := gatewayPolicy(1)
	if err := db.AuthorizeGateway(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-a", MaxAttempts: 1, MaxWallSeconds: 100})
	}); err != nil {
		t.Fatal(err)
	}
	container, err := db.ExpectExecutionEffect(ctx, "intent-a", "container", "vibe-worker", "sha256:"+strings.Repeat("d", 64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-a", "container", "vibe-worker", container.Revision, strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ReserveGatewayRequest(ctx, p.IntentID, p.TokenHash); err != nil {
		t.Fatalf("legacy wall within limit refused: %v", err)
	}
}
