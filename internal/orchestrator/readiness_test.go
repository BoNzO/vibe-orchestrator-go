package orchestrator_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

var errStubStop = errors.New("stub agent stop")

// I103: strict readiness refuses the run before any agent starts, and the
// blocking reason is typed so operators can act on it.
func TestPlanRunStrictReadinessBlocksBeforeAgent(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	req := plannerReq(t.TempDir())
	req.PRDMarkdown = "| ID | priority | requirement |\n|---|---|---|\n| FR-01 | P0 | Runs start |\n"
	req.RequireAcceptance = true
	runner := &stubRunner{calls: 0}
	_, err := orchestrator.PlanRun(context.Background(), db, runner, req)
	if err == nil {
		t.Fatal("strict readiness accepted a row without acceptance criteria")
	}
	if !strings.Contains(err.Error(), "readiness:no-acceptance") {
		t.Fatalf("reason not typed: %v", err)
	}
	if runner.calls != 0 {
		t.Fatalf("agent called %d times before readiness", runner.calls)
	}
}

// I103: legacy PRDs stay valid because strict readiness is opt-in, and
// the invalid-contract rule still blocks deterministically.
func TestPlanRunReadinessKeepsLegacyPRDValid(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	req := plannerReq(t.TempDir())
	req.PRDMarkdown = "| ID | priority | requirement |\n|---|---|---|\n| FR-01 | P0 | Runs start |\n"
	legacy := &stubRunner{err: errStubStop}
	if _, err := orchestrator.PlanRun(context.Background(), db, legacy, req); err != nil && strings.Contains(err.Error(), "readiness") {
		t.Fatalf("legacy PRD blocked by readiness: %v", err)
	}
	if legacy.calls == 0 {
		t.Fatal("legacy PRD never reached the agent")
	}
	req2 := plannerReq(t.TempDir())
	req2.PRDMarkdown = "no ids"
	if _, err := orchestrator.PlanRun(context.Background(), db, &stubRunner{calls: 0}, req2); err == nil || !strings.Contains(err.Error(), "requirement IDs") {
		t.Fatalf("invalid contract must still name requirement IDs, got %v", err)
	}
}
