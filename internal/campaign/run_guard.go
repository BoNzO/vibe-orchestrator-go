package campaign

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

type RunGuard struct {
	ledger     *Ledger
	campaignID string
	runID      string
	arm        string
}

func (l *Ledger) RunGuard(campaignID, runID, arm string) (*RunGuard, error) {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(runID) || !validArm(arm) {
		return nil, ErrInvalid
	}
	var count int
	if err := l.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM campaign_runs WHERE campaign_id=? AND run_id=? AND arm=?`, campaignID, runID, arm).Scan(&count); err != nil {
		return nil, err
	}
	if count != 1 {
		return nil, ErrRunNotFound
	}
	return &RunGuard{ledger: l, campaignID: campaignID, runID: runID, arm: arm}, nil
}

func newRunCallID() (string, error) {
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	return "call-" + hex.EncodeToString(random[:]), nil
}

func (g *RunGuard) Reserve(ctx context.Context, _, model string, boundUSD float64) (string, error) {
	if g == nil || g.ledger == nil {
		return "", ErrInvalid
	}
	callID, err := newRunCallID()
	if err != nil {
		return "", err
	}
	if err := g.ledger.ReserveCall(ctx, g.campaignID, g.runID, callID, model, boundUSD); err != nil {
		return "", err
	}
	return callID, nil
}

func (g *RunGuard) Release(ctx context.Context, _ string, callID string) error {
	if g == nil || g.ledger == nil {
		return ErrInvalid
	}
	return g.ledger.ReleaseCall(ctx, g.campaignID, g.runID, callID)
}

func (g *RunGuard) Observe(ctx context.Context, _ string, callID string, usage gateway.Usage) error {
	if g == nil || g.ledger == nil {
		return ErrInvalid
	}
	cost := usage.MonetaryCostUSD
	return g.ledger.ObserveCall(ctx, g.campaignID, g.runID, callID, Usage{
		CostUSD: &cost, AllowanceUSD: usage.AllowanceUSD, BillingSource: usage.BillingSource,
		InputTokens: usage.InputTokens, OutputTokens: usage.OutputTokens, Provenance: ProvenanceMeasured,
	})
}

func (g *RunGuard) ObserveUnknown(ctx context.Context, _ string, callID string) error {
	if g == nil || g.ledger == nil {
		return ErrInvalid
	}
	return g.ledger.ObserveCall(ctx, g.campaignID, g.runID, callID, Usage{Provenance: ProvenanceUnknown})
}
