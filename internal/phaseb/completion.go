package phaseb

import (
	"context"
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// verifyExecutionCompletion proves the host-side execution invariants before a
// guest run is reported complete. It reads only the trusted host journal: the
// guest cannot fabricate gateway usage, revocation, candidate or output rows.
//
// Required for every run:
//   - at least one observed candidate and one observed output;
//   - no open execution incident;
//   - no leftover expected effect.
//
// Required when requireM2 is true (the real phase-B composition):
//   - at least one M2 gateway grant;
//   - every grant revoked;
//   - at least one observed gateway usage request;
//   - no expected/uncertain gateway request.
func verifyExecutionCompletion(ctx context.Context, db *storage.DB, runID string, requireM2 bool) error {
	if db == nil || runID == "" {
		return fmt.Errorf("phaseb: completion verification unavailable")
	}
	count := func(query string, args ...any) (int, error) {
		var n int
		if err := db.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
			return 0, err
		}
		return n, nil
	}
	candidate, err := count(`SELECT COUNT(*) FROM execution_effects e JOIN execution_intents i ON i.id=e.intent_id WHERE i.run_id=? AND e.kind='candidate' AND e.state='observed'`, runID)
	if err != nil {
		return err
	}
	if candidate == 0 {
		return fmt.Errorf("phaseb: run %s has no observed candidate", runID)
	}
	output, err := count(`SELECT COUNT(*) FROM execution_effects e JOIN execution_intents i ON i.id=e.intent_id WHERE i.run_id=? AND e.kind='output' AND e.state='observed'`, runID)
	if err != nil {
		return err
	}
	if output == 0 {
		return fmt.Errorf("phaseb: run %s has no observed output", runID)
	}
	incidents, err := count(`SELECT COUNT(*) FROM execution_incidents c JOIN execution_intents i ON i.id=c.intent_id WHERE i.run_id=? AND c.status='open'`, runID)
	if err != nil {
		return err
	}
	if incidents != 0 {
		return fmt.Errorf("phaseb: run %s has %d open execution incidents", runID, incidents)
	}
	expected, err := count(`SELECT COUNT(*) FROM execution_effects e JOIN execution_intents i ON i.id=e.intent_id WHERE i.run_id=? AND e.state='expected'`, runID)
	if err != nil {
		return err
	}
	if expected != 0 {
		return fmt.Errorf("phaseb: run %s has %d expected effects", runID, expected)
	}
	grants, err := count(`SELECT COUNT(*) FROM gateway_authorizations a JOIN execution_intents i ON i.id=a.intent_id WHERE i.run_id=?`, runID)
	if err != nil {
		return err
	}
	if requireM2 && grants == 0 {
		return fmt.Errorf("phaseb: run %s has no M2 gateway grant", runID)
	}
	if grants == 0 {
		return nil
	}
	unrevoked, err := count(`SELECT COUNT(*) FROM gateway_authorizations a JOIN execution_intents i ON i.id=a.intent_id WHERE i.run_id=? AND a.state<>'revoked'`, runID)
	if err != nil {
		return err
	}
	if unrevoked != 0 {
		return fmt.Errorf("phaseb: run %s has %d unrevoked M2 grants", runID, unrevoked)
	}
	observed, err := count(`SELECT COUNT(*) FROM gateway_requests r JOIN execution_intents i ON i.id=r.intent_id WHERE i.run_id=? AND r.state='observed'`, runID)
	if err != nil {
		return err
	}
	if observed == 0 {
		return fmt.Errorf("phaseb: run %s has no observed M2 gateway usage", runID)
	}
	pending, err := count(`SELECT COUNT(*) FROM gateway_requests r JOIN execution_intents i ON i.id=r.intent_id WHERE i.run_id=? AND r.state IN ('expected','uncertain')`, runID)
	if err != nil {
		return err
	}
	if pending != 0 {
		return fmt.Errorf("phaseb: run %s has %d pending or uncertain M2 requests", runID, pending)
	}
	return nil
}
