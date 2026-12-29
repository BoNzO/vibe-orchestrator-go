package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gates"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/traceability"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// transitionCrashHook is nil in production; internal crash tests install it to
// kill a real child process at a deterministic commit seam.
var transitionCrashHook func(string)

// ApplyRunTransition validates a run move, persists it and appends the
// audit event in one transaction. State updates without an event cannot
// happen through this path: storage-level updaters stay available for
// tests and migrations, but engine code must come here.
func ApplyRunTransition(ctx context.Context, db *storage.DB, runID string, to RunStatus, planVersionID, engineOwner, actor, eventType, payload, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		if err := TransitionRun(RunStatus(run.Status), to); err != nil {
			return err
		}
		if planVersionID == "" {
			planVersionID = run.PlanVersionID
		}
		if engineOwner == "" {
			engineOwner = run.EngineOwner
		}
		if err := db.UpdateRun(ctx, conn, runID, string(to), planVersionID, engineOwner); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, runID, "", eventType, actor, payload, corrID)
	})
}

// ApplyTaskTransition validates a task move, persists it with the attempt
// count and appends the audit event in one transaction. The count must
// never move backwards: attempts are append-only history.
func ApplyTaskTransition(ctx context.Context, db *storage.DB, taskID string, to TaskStatus, attemptCount int, actor, eventType, payload, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		task, err := db.GetTask(ctx, conn, taskID)
		if err != nil {
			return err
		}
		if attemptCount < task.AttemptCount {
			return fmt.Errorf("orchestrator: attempt count cannot regress (%d < %d)", attemptCount, task.AttemptCount)
		}
		if err := TransitionTask(TaskStatus(task.Status), to); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, conn, taskID, string(to), attemptCount); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, task.RunID, taskID, eventType, actor, payload, corrID)
	})
}

// BuildApprovalInput derives the approval decision inputs from the
// database instead of trusting the caller: requirement IDs come from the
// planned task, gate passage from the recorded gate results of the given
// attempt, and verdict/evidence/findings from the persisted reviews. The
// X verdict is read from the review recorded under the supervisor's agent
// name; R reviews contribute findings and evidence but can never stand in
// for X. Anything missing or negative fails closed.
func BuildApprovalInput(ctx context.Context, db *storage.DB, taskID, attemptID, xReviewer string) (ApprovalInput, error) {
	var in ApprovalInput
	in.Evidence = map[string]string{}
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		task, err := db.GetTask(ctx, conn, taskID)
		if err != nil {
			return err
		}
		attempt, err := db.GetAttemptByID(ctx, conn, attemptID)
		if err != nil {
			return err
		}
		if attempt.TaskID != taskID {
			return fmt.Errorf("orchestrator: attempt %s does not belong to task %s", attemptID, taskID)
		}
		if attempt.Status != "succeeded" {
			return fmt.Errorf("orchestrator: attempt %s is %s, approvals require a succeeded attempt", attemptID, attempt.Status)
		}
		in.RequirementIDs = append([]string(nil), task.RequirementIDs...)
		proof, err := taskGateProofTx(ctx, db, conn, taskID, attemptID)
		if err != nil {
			return fmt.Errorf("orchestrator: no valid gate proof for attempt %s: %w", attemptID, err)
		}
		in.GatePassed = proof.Passed
		in.GateEvidence = strings.TrimSpace(proof.Summary)
		reviews, err := db.ListReviews(ctx, conn, attemptID)
		if err != nil {
			return err
		}
		var findings []contracts.Finding
		for _, r := range reviews {
			var f []contracts.Finding
			if err := json.Unmarshal([]byte(r.Findings), &f); err != nil {
				return fmt.Errorf("orchestrator: unreadable findings for review %s: %w", r.ID, err)
			}
			findings = append(findings, f...)
			var ev map[string]string
			if err := json.Unmarshal([]byte(r.Evidence), &ev); err != nil {
				return fmt.Errorf("orchestrator: unreadable evidence for review %s: %w", r.ID, err)
			}
			if r.Reviewer == xReviewer {
				in.XVerdict = contracts.Verdict(r.Verdict)
				for k, v := range ev {
					if v != "" {
						in.Evidence[k] = v
					}
				}
			}
		}
		for _, f := range findings {
			if f.Severity == contracts.SeverityCritical {
				in.CriticalFindings++
			}
		}
		if in.XVerdict == "" {
			return fmt.Errorf("orchestrator: no supervisor review recorded for attempt %s", attemptID)
		}
		functional, err := taskFunctionalMatrixTx(ctx, db, conn, task, attemptID, "")
		if err != nil {
			return err
		}
		in.Functional = functional
		return nil
	})
	if err != nil {
		return in, err
	}
	return in, nil
}

// ApplyTaskApproval is the only engine path to TaskApproved. It derives
// the gate result, the verdict, the evidence and the critical findings
// from persisted records and enforces the gate; callers cannot approve
// by assertion.
func ApplyTaskApproval(ctx context.Context, db *storage.DB, taskID, attemptID string, attemptCount int, xReviewer, actor, corrID string) error {
	in, err := BuildApprovalInput(ctx, db, taskID, attemptID, xReviewer)
	if err != nil {
		return err
	}
	if in.Functional == nil || !in.Functional.Complete {
		return fmt.Errorf("orchestrator: task approval requires complete functional coverage: %v", traceability.Diagnostics(in.Functional))
	}
	err = db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		check, err := verification.CheckTaskApprovalTx(ctx, db, conn, taskID, attemptID)
		if err != nil {
			return err
		}
		task, err := db.GetTask(ctx, conn, taskID)
		if err != nil {
			return err
		}
		if attemptCount < task.AttemptCount {
			return fmt.Errorf("orchestrator: attempt count cannot regress (%d < %d)", attemptCount, task.AttemptCount)
		}
		if in.Functional == nil || !in.Functional.Complete {
			return fmt.Errorf("orchestrator: task approval requires complete functional coverage: %v", traceability.Diagnostics(in.Functional))
		}
		if err := ApproveTaskTransition(TaskStatus(task.Status), in); err != nil {
			return err
		}
		if err := db.UpdateTaskStatus(ctx, conn, taskID, string(TaskApproved), attemptCount); err != nil {
			return err
		}
		run, err := db.GetRun(ctx, conn, task.RunID)
		if err != nil {
			return err
		}
		if check.Enforced && run.Hardened {
			if err := db.AdvanceIntegratedHead(ctx, conn, task.RunID, check.Manifest.BaselineCommit, check.Manifest.CandidateCommit, check.Manifest.Workspace, taskID, attemptID, check.Manifest.ID); err != nil {
				return fmt.Errorf("orchestrator: integrated head: %w", err)
			}
		}
		if check.Enforced {
			payload, _ := json.Marshal(map[string]string{"manifest_id": check.Manifest.ID, "manifest_hash": check.Manifest.ManifestHash, "policy_hash": check.Manifest.PolicyHash})
			if err := db.AppendEvent(ctx, conn, task.RunID, taskID, "task.verification_passed", actor, string(payload), corrID); err != nil {
				return err
			}
		}
		if transitionCrashHook != nil {
			transitionCrashHook("approval_before_commit")
		}
		return db.AppendEvent(ctx, conn, task.RunID, taskID, "task.approved", actor, `{}`, corrID)
	})
	if err == nil && transitionCrashHook != nil {
		transitionCrashHook("approval_after_commit")
	}
	return err
}

// FinalGate describes the command the orchestrator executes before
// completing a run. Its outcome is never supplied by the caller.
type FinalGate struct {
	Command []string
	WorkDir string
	Timeout time.Duration
	Env     []string
}

// ApplyReplanTransition is the only engine path back to planning: it
// validates the blocked-only replan edge and records the event with the
// reason in one transaction.
func ApplyReplanTransition(ctx context.Context, db *storage.DB, runID, reason, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		if err := RequestReplanTransition(RunStatus(run.Status)); err != nil {
			return err
		}
		if err := checkPersistedBudget(ctx, db, conn, runID, budgetReplan); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, runID, string(RunPlanning), run.PlanVersionID, run.EngineOwner); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, runID, "", EventRunPlanning, ActorOrchestrator,
			`{"replan":true,"reason":"`+jsonEscape(reason)+`"}`, corrID)
	})
}

// ApplyRunCompletion is the only engine path to RunCompleted. It verifies
// every task in the active plan (approved or skipped with an explicit
// decision), executes the final gate, and records its real outcome.
func ApplyRunCompletion(ctx context.Context, db *storage.DB, runID string, fg FinalGate, actor, corrID string) error {
	run, err := db.GetRun(ctx, db, runID)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			if verr := gates.ValidateMandatoryGateCommand(fg.Command); verr != nil {
				return verr
			}
		}
		return err
	}
	policyEnforced := run.Hardened
	if !policyEnforced {
		if _, err := verification.LatestPolicy(ctx, db, runID); err == nil {
			policyEnforced = true
		} else if !errors.Is(err, verification.ErrNoPolicy) {
			return err
		}
	}
	if policyEnforced {
		// Preconditions before any external effect. A hardened run never falls
		// back to the legacy host gate: its fresh final gate is the run-scope
		// trusted verification manifest.
		if err := verification.CheckRunCompletion(ctx, db, runID); err != nil {
			return err
		}
	}
	var gateOutcome gates.GateOutcome
	if !run.Hardened {
		if err := gates.ValidateMandatoryGateCommand(fg.Command); err != nil {
			return err
		}
		gateOutcome, err = gates.RunGate(ctx, gates.GateRequest{
			Command: fg.Command, WorkDir: fg.WorkDir, Timeout: fg.Timeout, Env: fg.Env,
		})
		if err != nil {
			return fmt.Errorf("orchestrator: final gate: %w", err)
		}
		if !gateOutcome.Passed {
			return fmt.Errorf("orchestrator: final gate failed (exit %d): %v", gateOutcome.ExitCode, fg.Command)
		}
	}
	err = db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := verification.CheckRunCompletionTx(ctx, db, conn, runID); err != nil {
			return err
		}
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		tasks, err := db.ListTasks(ctx, conn, runID)
		if err != nil {
			return err
		}
		if run.PlanVersionID == "" {
			return fmt.Errorf("orchestrator: run %s has no active plan", runID)
		}
		allDone := true
		activeCount := 0
		for _, t := range tasks {
			if t.PlanVersionID != run.PlanVersionID {
				continue
			}
			activeCount++
			if TaskStatus(t.Status) != TaskApproved && TaskStatus(t.Status) != TaskSkipped {
				allDone = false
				break
			}
		}
		if activeCount == 0 {
			return fmt.Errorf("orchestrator: run %s has no tasks in active plan", runID)
		}
		if err := CompleteRunTransition(RunStatus(run.Status), allDone, true); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, runID, string(RunCompleted), run.PlanVersionID, run.EngineOwner); err != nil {
			return err
		}
		if transitionCrashHook != nil {
			transitionCrashHook("completion_before_commit")
		}
		payload := map[string]string{}
		if run.Hardened {
			m, err := verification.LatestRunManifestTx(ctx, db, conn, runID)
			if err != nil {
				return err
			}
			payload["final_gate"] = "trusted-verification"
			payload["manifest_hash"] = m.ManifestHash
		} else {
			payload["final_gate"] = gates.CommandJSON(fg.Command)
			payload["output_hash"] = gateOutcome.OutputHash
		}
		body, _ := json.Marshal(payload)
		return db.AppendEvent(ctx, conn, runID, "", "run.completed", actor, string(body), corrID)
	})
	if err == nil && transitionCrashHook != nil {
		transitionCrashHook("completion_after_commit")
	}
	return err
}

// ApprovalKindSkip gates the human decision to drop in-scope work.
const ApprovalKindSkip = "skip_task"

// skipTaskPayload binds a skip approval to one task.
type skipTaskPayload struct {
	TaskID string `json:"task_id"`
	Reason string `json:"reason,omitempty"`
}

// ApplySkipTask is the only engine path to TaskSkipped: skipping in-scope
// work requires an approved scope decision bound to the task. The
// decision and the transition commit atomically.
func ApplySkipTask(ctx context.Context, db *storage.DB, taskID, approvalID, approver, reason, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return applySkipTask(ctx, db, conn, taskID, approvalID, approver, reason, corrID)
	})
}

// DecideSkipApproval commits the human decision and the scope change
// together. A rejected decision leaves the task untouched.
func DecideSkipApproval(ctx context.Context, db *storage.DB, approvalID, actor string, approve bool, reason, corrID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		appr, err := db.GetApproval(ctx, conn, approvalID)
		if err != nil {
			return err
		}
		if appr.Kind != ApprovalKindSkip || appr.TaskID == "" {
			return fmt.Errorf("orchestrator: approval %s is not a task skip", approvalID)
		}
		decision := storage.ApprovalRejected
		if approve {
			decision = storage.ApprovalApproved
		}
		if err := db.DecideApproval(ctx, conn, approvalID, decision, actor, reason); err != nil {
			return err
		}
		if !approve {
			return nil
		}
		return applySkipTask(ctx, db, conn, appr.TaskID, approvalID, actor, reason, corrID)
	})
}

func applySkipTask(ctx context.Context, db *storage.DB, conn storage.Conn, taskID, approvalID, approver, reason, corrID string) error {
	task, err := db.GetTask(ctx, conn, taskID)
	if err != nil {
		return err
	}
	switch TaskStatus(task.Status) {
	case TaskPending, TaskReady, TaskBlocked:
	default:
		return fmt.Errorf("orchestrator: task %s is %s, only pending/ready/blocked work can be skipped", taskID, task.Status)
	}
	appr, err := db.GetApproval(ctx, conn, approvalID)
	if err != nil {
		return err
	}
	if appr.RunID != task.RunID || appr.Kind != ApprovalKindSkip || appr.Status != storage.ApprovalApproved {
		return fmt.Errorf("orchestrator: approval %s is not an approved skip for task %s", approvalID, taskID)
	}
	// A scope decision goes stale: applying it after its expiry
	// would drop in-scope work on an outdated human judgment.
	if appr.ExpiresAt != "" {
		expires, err := time.Parse(time.RFC3339Nano, appr.ExpiresAt)
		if err != nil {
			return fmt.Errorf("orchestrator: skip approval %s has an unreadable expiry: %w", approvalID, err)
		}
		if !db.Now().Before(expires) {
			return fmt.Errorf("orchestrator: skip approval %s expired", approvalID)
		}
	}
	var payload skipTaskPayload
	if err := json.Unmarshal([]byte(appr.Payload), &payload); err != nil {
		return fmt.Errorf("orchestrator: skip approval %s has an unreadable payload: %w", approvalID, err)
	}
	if payload.TaskID == "" || payload.TaskID != taskID {
		return fmt.Errorf("orchestrator: skip approval %s does not name task %s", approvalID, taskID)
	}
	if err := db.UpdateTaskStatus(ctx, conn, taskID, string(TaskSkipped), task.AttemptCount); err != nil {
		return err
	}
	return db.AppendEvent(ctx, conn, task.RunID, taskID, "task.skipped", approver,
		`{"approval_id":"`+approvalID+`","reason":"`+jsonEscape(reason)+`"}`, corrID)
}
