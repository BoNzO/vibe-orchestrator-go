package phaseb

import (
	"context"
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// pauseWallAfterPlan suspends cumulative wall consumption only after proving
// the recorded quiescence of the planning phase: no expected/uncertain effects,
// no pending provider request or live grant, no unobserved verification
// runtime and no open incident. The awaiting state alone is not proof.
func pauseWallAfterPlan(ctx context.Context, db *storage.DB, runID string) error {
	checks := []struct {
		query string
		args  []any
	}{
		{`SELECT COUNT(*) FROM execution_effects WHERE state IN ('expected','uncertain')`, nil},
		{`SELECT COUNT(*) FROM gateway_requests WHERE state IN ('expected','uncertain')`, nil},
		{`SELECT COUNT(*) FROM gateway_authorizations WHERE state<>'revoked'`, nil},
		{`SELECT COUNT(*) FROM verification_runtime_effects WHERE state<>'observed'`, nil},
		{`SELECT COUNT(*) FROM execution_incidents WHERE status='open'`, nil},
		{`SELECT COUNT(*) FROM execution_domain_incidents WHERE status='open'`, nil},
	}
	for _, check := range checks {
		var n int
		if err := db.QueryRowContext(ctx, check.query, check.args...).Scan(&n); err != nil {
			return fmt.Errorf("phaseb: wall pause proof: %w", err)
		}
		if n != 0 {
			return fmt.Errorf("phaseb: wall pause refused: %d outstanding records", n)
		}
	}
	return db.PauseWallBudget(ctx, runID, "plan awaiting owner approval; no expected effects, pending gateway, live grant, verification runtime or open incident")
}
