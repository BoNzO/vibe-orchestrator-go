package campaign

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

type GatewayGuard struct {
	ledger     *Ledger
	campaignID string
}

func (l *Ledger) GatewayGuard(campaignID string) (*GatewayGuard, error) {
	if l == nil || l.db == nil || !validID(campaignID) {
		return nil, ErrInvalid
	}
	return &GatewayGuard{ledger: l, campaignID: campaignID}, nil
}

func (g *GatewayGuard) runForIntent(ctx context.Context, intent string) (string, error) {
	if g == nil || g.ledger == nil || g.ledger.db == nil || !validID(intent) {
		return "", ErrInvalid
	}
	var runID string
	err := g.ledger.db.QueryRowContext(ctx, `SELECT run_id FROM execution_intents WHERE id=?`, intent).Scan(&runID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrIntentNotFound
	}
	if err != nil {
		return "", err
	}
	var count int
	if err := g.ledger.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_runs WHERE campaign_id=? AND run_id=?`, g.campaignID, runID).Scan(&count); err != nil {
		return "", err
	}
	if count != 1 {
		return "", ErrRunNotFound
	}
	return runID, nil
}

func (g *GatewayGuard) Reserve(ctx context.Context, intent, model string, boundUSD float64) (string, error) {
	runID, err := g.runForIntent(ctx, intent)
	if err != nil {
		return "", err
	}
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	callID := "call-" + hex.EncodeToString(random[:])
	if err := g.ledger.ReserveCall(ctx, g.campaignID, runID, callID, model, boundUSD); err != nil {
		return "", err
	}
	return callID, nil
}

func (g *GatewayGuard) Release(ctx context.Context, intent, callID string) error {
	runID, err := g.runForIntent(ctx, intent)
	if err != nil {
		return err
	}
	return g.ledger.ReleaseCall(ctx, g.campaignID, runID, callID)
}

func (g *GatewayGuard) Observe(ctx context.Context, intent, callID string, usage gateway.Usage) error {
	runID, err := g.runForIntent(ctx, intent)
	if err != nil {
		return err
	}
	cost := usage.MonetaryCostUSD
	return g.ledger.ObserveCall(ctx, g.campaignID, runID, callID, Usage{
		CostUSD: &cost, AllowanceUSD: usage.AllowanceUSD, BillingSource: usage.BillingSource,
		InputTokens: usage.InputTokens, OutputTokens: usage.OutputTokens, Provenance: ProvenanceMeasured,
	})
}

func (g *GatewayGuard) ObserveUnknown(ctx context.Context, intent, callID string) error {
	runID, err := g.runForIntent(ctx, intent)
	if err != nil {
		return err
	}
	return g.ledger.ObserveCall(ctx, g.campaignID, runID, callID, Usage{Provenance: ProvenanceUnknown})
}
