package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// RequirementCoverage binds one PRD requirement to the tasks covering it,
// so the report shows traceability gaps.
type RequirementCoverage struct {
	ID        string   `json:"id"`
	Text      string   `json:"text"`
	CoveredBy []string `json:"covered_by"`
}

// TaskSummary is the report view of one task of the active plan.
type TaskSummary struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Summary   string   `json:"summary"`
	Status    string   `json:"status"`
	Attempts  int      `json:"attempts"`
	Evidence  []string `json:"requirement_evidence,omitempty"`
	Verdict   string   `json:"last_verdict,omitempty"`
	GateGreen *bool    `json:"gate_green,omitempty"`
}

// ApprovalSummary is one undecided human decision.
type ApprovalSummary struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	TaskID    string `json:"task_id,omitempty"`
	Risk      string `json:"risk,omitempty"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

// BudgetSummary carries caps alongside consumed usage. Token and cost
// totals exist only when a budget row tracked finished attempts.
type BudgetSummary struct {
	MaxAttempts    int64   `json:"max_attempts"`
	MaxReplans     int64   `json:"max_replans"`
	MaxWallSeconds int64   `json:"max_wall_seconds"`
	UsedAttempts   int     `json:"used_attempts"`
	UsedReplans    int     `json:"used_replans"`
	WallSecs       int64   `json:"wall_secs"`
	InputTokens    int64   `json:"input_tokens"`
	OutputTokens   int64   `json:"output_tokens"`
	Cost           float64 `json:"cost"`
}

// Report is the audited end-of-run picture: status, requirement
// traceability, task outcomes, open approvals and budget consumption.
type Report struct {
	RunID            string                `json:"run_id"`
	Status           string                `json:"status"`
	PRDHash          string                `json:"prd_hash"`
	PlanVersion      int                   `json:"plan_version"`
	PlanVersionID    string                `json:"plan_version_id"`
	Requirements     []RequirementCoverage `json:"requirements"`
	Tasks            []TaskSummary         `json:"tasks"`
	PendingApprovals []ApprovalSummary     `json:"pending_approvals"`
	Budget           *BudgetSummary        `json:"budget,omitempty"`
	Events           int                   `json:"events"`
}

// BuildReport assembles the report from persisted rows only. Evidence
// comes from APPROVE reviews of the latest attempt per task; anything
// missing shows as a gap instead of an invented proof.
func BuildReport(ctx context.Context, db *storage.DB, runID string) (Report, error) {
	var rep Report
	rep.Tasks = []TaskSummary{}
	rep.Requirements = []RequirementCoverage{}
	rep.PendingApprovals = []ApprovalSummary{}
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		rep.RunID = run.ID
		rep.Status = run.Status
		rep.PRDHash = run.PRDHash
		rep.PlanVersionID = run.PlanVersionID
		versions, err := db.CountPlanVersions(ctx, conn, runID)
		if err != nil {
			return err
		}
		rep.PlanVersion = versions
		reqs, err := db.RequirementIDs(ctx, conn, runID)
		if err != nil {
			return err
		}
		byReq := map[string][]string{}
		tasks, err := db.ListTasks(ctx, conn, runID)
		if err != nil {
			return err
		}
		for _, t := range tasks {
			if t.PlanVersionID != run.PlanVersionID {
				continue
			}
			sum := TaskSummary{ID: t.ID, Title: t.Title, Summary: t.Description, Status: t.Status}
			n, err := db.CountAttempts(ctx, conn, t.ID)
			if err != nil {
				return err
			}
			sum.Attempts = n
			for _, rid := range t.RequirementIDs {
				byReq[rid] = append(byReq[rid], t.ID)
			}
			if n > 0 {
				att, err := db.GetAttempt(ctx, conn, t.ID, n)
				if err != nil {
					return err
				}
				rows, err := db.ListGateResults(ctx, conn, att.ID)
				if err != nil {
					return err
				}
				if len(rows) > 0 {
					green := true
					for _, g := range rows {
						if !g.Passed {
							green = false
							break
						}
					}
					sum.GateGreen = &green
				}
				reviews, err := db.ListReviews(ctx, conn, att.ID)
				if err != nil {
					return err
				}
				for _, r := range reviews {
					if r.Verdict != "" {
						sum.Verdict = r.Verdict
					}
					if contracts.Verdict(r.Verdict) != contracts.VerdictApprove {
						continue
					}
					var ev map[string]string
					if r.Evidence == "" || r.Evidence == "null" || r.Evidence == "{}" {
						continue
					}
					if err := json.Unmarshal([]byte(r.Evidence), &ev); err != nil {
						return fmt.Errorf("orchestrator: unreadable evidence for review %s: %w", r.ID, err)
					}
					for _, rid := range t.RequirementIDs {
						if v, ok := ev[rid]; ok && v != "" {
							sum.Evidence = append(sum.Evidence, rid+"="+v)
						}
					}
				}
			}
			rep.Tasks = append(rep.Tasks, sum)
		}
		for _, id := range reqs {
			rep.Requirements = append(rep.Requirements, RequirementCoverage{
				ID: id, CoveredBy: byReq[id],
			})
		}
		apprs, err := db.ListApprovals(ctx, conn, runID)
		if err != nil {
			return err
		}
		for _, a := range apprs {
			if a.Status != storage.ApprovalPending {
				continue
			}
			rep.PendingApprovals = append(rep.PendingApprovals, ApprovalSummary{
				ID: a.ID, Kind: a.Kind, TaskID: a.TaskID,
				Risk: a.Risk, Status: a.Status, ExpiresAt: a.ExpiresAt,
			})
		}
		if b, err := db.GetBudget(ctx, conn, runID); err == nil {
			u, uerr := usageInTx(ctx, db, conn, runID)
			if uerr != nil {
				return uerr
			}
			rep.Budget = &BudgetSummary{
				MaxAttempts: b.MaxAttempts, MaxReplans: b.MaxReplans,
				MaxWallSeconds: b.MaxWallSeconds, UsedAttempts: u.Attempts,
				UsedReplans: u.Replans, WallSecs: u.WallSecs,
				InputTokens: b.UsedInputTokens, OutputTokens: b.UsedOutputTokens,
				Cost: b.UsedCost,
			}
		} else if err != storage.ErrNotFound {
			return err
		}
		n, err := db.CountEvents(ctx, conn, runID)
		if err != nil {
			return err
		}
		rep.Events = n
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	return rep, nil
}

// usageInTx derives consumed budget inside an existing transaction:
// callers already holding the write connection must not open another.
func usageInTx(ctx context.Context, db *storage.DB, conn storage.Conn, runID string) (Usage, error) {
	var u Usage
	n, err := db.CountRunAttempts(ctx, conn, runID)
	if err != nil {
		return u, err
	}
	u.Attempts = n
	versions, err := db.CountPlanVersions(ctx, conn, runID)
	if err != nil {
		return u, err
	}
	if versions > 0 {
		u.Replans = versions - 1
	}
	run, err := db.GetRun(ctx, conn, runID)
	if err != nil {
		return u, err
	}
	created, err := time.Parse(time.RFC3339Nano, run.CreatedAt)
	if err != nil {
		return u, fmt.Errorf("orchestrator: run %s has an unreadable creation time: %w", runID, err)
	}
	if wall := db.Now().Sub(created); wall > 0 {
		u.WallSecs = int64(wall / time.Second)
	}
	return u, nil
}
