package campaign

import (
	"context"
	"database/sql"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func (l *Ledger) Snapshot(ctx context.Context, campaignID string) (Snapshot, error) {
	if l == nil || l.db == nil || !validID(campaignID) {
		return Snapshot{}, ErrInvalid
	}
	var snap Snapshot
	err := l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		c, err := getCampaign(ctx, conn, campaignID)
		if err != nil {
			return err
		}
		snap.CampaignID = c.id
		snap.ProtocolSHA256 = c.protocolSHA256
		snap.Status = c.status
		snap.GlobalCapUSD = c.globalCapUSD
		snap.PerRunCapUSD = c.perRunCapUSD
		snap.Deadline = c.deadline

		rows, err := conn.QueryContext(ctx, `SELECT slot,block,project,repetition,position,arm,COALESCE(run_id,''),status,started_at,stopped_at FROM campaign_runs WHERE campaign_id=? ORDER BY slot`, campaignID)
		if err != nil {
			return err
		}
		runIndex := make(map[string]int)
		armIndex := make(map[string]int)
		armSeen := map[string]bool{}
		for rows.Next() {
			var r RunSummary
			var status string
			if err := rows.Scan(&r.Slot, &r.Block, &r.Project, &r.Repetition, &r.Position, &r.Arm, &r.RunID, &status, &r.StartedAt, &r.StoppedAt); err != nil {
				_ = rows.Close()
				return err
			}
			r.Status = RunStatus(status)
			if r.RunID != "" {
				runIndex[r.RunID] = len(snap.Runs)
			}
			if !armSeen[r.Arm] {
				armSeen[r.Arm] = true
				armIndex[r.Arm] = len(snap.Arms)
				snap.Arms = append(snap.Arms, ArmSummary{Arm: r.Arm})
			}
			snap.Runs = append(snap.Runs, r)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}

		callRows, err := conn.QueryContext(ctx, `SELECT run_id,call_id,arm,model,state,reserved_cost_usd,cost_usd,cost_provenance,input_tokens,output_tokens,allowance_usd,billing_source,created_at,updated_at FROM campaign_calls WHERE campaign_id=? ORDER BY run_id,call_id`, campaignID)
		if err != nil {
			return err
		}
		for callRows.Next() {
			var call Call
			var state, provenance string
			var cost sql.NullFloat64
			if err := callRows.Scan(&call.RunID, &call.CallID, &call.Arm, &call.Model, &state, &call.ReservedUSD, &cost, &provenance, &call.InputTokens, &call.OutputTokens, &call.AllowanceUSD, &call.BillingSource, &call.CreatedAt, &call.UpdatedAt); err != nil {
				_ = callRows.Close()
				return err
			}
			call.State = CallState(state)
			call.Provenance = Provenance(provenance)
			if cost.Valid {
				v := cost.Float64
				call.CostUSD = &v
			}
			runPos, ok := runIndex[call.RunID]
			if !ok {
				_ = callRows.Close()
				return ErrRunNotFound
			}
			armPos, ok := armIndex[call.Arm]
			if !ok {
				_ = callRows.Close()
				return ErrRunNotFound
			}
			recordUsage(&snap.Usage, call)
			recordUsage(&snap.Runs[runPos].Usage, call)
			recordUsage(&snap.Arms[armPos].Usage, call)
			snap.Calls = append(snap.Calls, call)
		}
		if err := callRows.Err(); err != nil {
			_ = callRows.Close()
			return err
		}
		if err := callRows.Close(); err != nil {
			return err
		}
		// Physical replica execution calls are part of the same global budget,
		// never a separate unaccounted pool.
		execRows, err := conn.QueryContext(ctx, `SELECT state,reserved_cost_usd,cost_usd,cost_provenance,input_tokens,output_tokens,allowance_usd FROM campaign_execution_calls WHERE campaign_id=?`, campaignID)
		if err != nil {
			return err
		}
		for execRows.Next() {
			var call Call
			var state, provenance string
			var cost sql.NullFloat64
			if err := execRows.Scan(&state, &call.ReservedUSD, &cost, &provenance, &call.InputTokens, &call.OutputTokens, &call.AllowanceUSD); err != nil {
				_ = execRows.Close()
				return err
			}
			call.State = CallState(state)
			call.Provenance = Provenance(provenance)
			if cost.Valid {
				v := cost.Float64
				call.CostUSD = &v
			}
			recordUsage(&snap.Usage, call)
		}
		if err := execRows.Err(); err != nil {
			_ = execRows.Close()
			return err
		}
		if err := execRows.Close(); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return Snapshot{}, err
	}
	finalizeUsage(&snap.Usage)
	for i := range snap.Runs {
		finalizeUsage(&snap.Runs[i].Usage)
	}
	for i := range snap.Arms {
		finalizeUsage(&snap.Arms[i].Usage)
	}
	return snap, nil
}

func recordUsage(s *UsageSummary, call Call) {
	s.Calls++
	s.InputTokens += call.InputTokens
	s.OutputTokens += call.OutputTokens
	s.AllowanceUSD += call.AllowanceUSD
	switch call.State {
	case CallExpected:
		s.Expected++
		s.ReservedUSD += call.ReservedUSD
	case CallUnknown:
		s.Unknown++
		s.ReservedUSD += call.ReservedUSD
	case CallObserved:
		s.Observed++
		if call.CostUSD == nil {
			s.Unknown++
			s.ReservedUSD += call.ReservedUSD
			return
		}
		s.CostUSD += *call.CostUSD
		if call.Provenance == ProvenanceEstimated {
			s.estimated = true
		}
	}
}

func finalizeUsage(s *UsageSummary) {
	switch {
	case s.Unknown > 0:
		s.Provenance = ProvenanceUnknown
	case s.estimated:
		s.Provenance = ProvenanceEstimated
	case s.Observed > 0:
		s.Provenance = ProvenanceMeasured
	default:
		s.Provenance = ""
	}
}
