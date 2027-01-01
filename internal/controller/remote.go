package controller

import (
	"context"
	"errors"
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// RemoteLoopJournal implements orchestrator.LoopJournal by sending typed
// commands to the host authority. It owns no storage handle: the guest cannot
// read or mutate SQLite directly, and every command is authorized against the
// guest/journal binding before the host applies it.
type RemoteLoopJournal struct {
	client *runtimeauthority.GuestClient
	guest  runtimeauthority.Guest
}

// NewRemoteLoopJournal binds the guest-side journal to one authorized session.
func NewRemoteLoopJournal(client *runtimeauthority.GuestClient, guest runtimeauthority.Guest) (*RemoteLoopJournal, error) {
	if client == nil {
		return nil, errors.New("controller: remote loop journal requires a guest client")
	}
	return &RemoteLoopJournal{client: client, guest: guest}, nil
}

var _ orchestrator.LoopJournal = (*RemoteLoopJournal)(nil)

func (j *RemoteLoopJournal) call(ctx context.Context, method string, req, out any) error {
	if err := j.client.JournalCall(ctx, j.guest, method, req, out); err != nil {
		return fmt.Errorf("controller remote journal %s: %w", method, err)
	}
	return nil
}

// LoadSnapshot reads the scheduling view of a run from the host journal.
func (j *RemoteLoopJournal) LoadSnapshot(ctx context.Context, runID string) (orchestrator.LoopSnapshot, error) {
	var out orchestrator.LoopSnapshot
	return out, j.call(ctx, methodLoadSnapshot, runIDPayload{RunID: runID}, &out)
}

// StartRun moves a ready run to running and persists its budget.
func (j *RemoteLoopJournal) StartRun(ctx context.Context, runID string, limits orchestrator.Limits, engineOwner, actor, corrID string) error {
	return j.call(ctx, methodStartRun, startRunPayload{
		RunID: runID, MaxAttempts: limits.MaxAttempts, MaxReplans: limits.MaxReplans,
		MaxWallSecs: limits.MaxWallSeconds, EngineOwner: engineOwner, Actor: actor, CorrID: corrID,
	}, nil)
}

// CheckRunBudget enforces the persisted attempt and wall-time caps.
func (j *RemoteLoopJournal) CheckRunBudget(ctx context.Context, runID string) error {
	return j.call(ctx, methodCheckRunBudget, runIDPayload{RunID: runID}, nil)
}

// MarkTaskReady moves pending work to ready.
func (j *RemoteLoopJournal) MarkTaskReady(ctx context.Context, taskID, actor, corrID string) error {
	return j.call(ctx, methodMarkTaskReady, markTaskReadyPayload{TaskID: taskID, Actor: actor, CorrID: corrID}, nil)
}

// ExpireApproval marks a pending approval expired.
func (j *RemoteLoopJournal) ExpireApproval(ctx context.Context, approvalID, actor, reason string) error {
	return j.call(ctx, methodExpireApproval, expireApprovalPayload{ApprovalID: approvalID, Actor: actor, Reason: reason}, nil)
}

// BeginTaskAttempt asks the host to validate budgets, skip decisions and
// leases and to record the attempt and running transition atomically. The
// guest sees only the durable attempt identity; a lost response is not replayed
// by this method, the caller must decide how to recover.
func (j *RemoteLoopJournal) BeginTaskAttempt(ctx context.Context, req orchestrator.TaskAttemptRequest) (orchestrator.AttemptStart, error) {
	var out orchestrator.AttemptStart
	err := j.call(ctx, methodBeginAttempt, beginAttemptPayload{
		Project: req.Project, RunID: req.RunID, TaskID: req.TaskID, RunDir: req.RunDir, WorkspaceRoot: req.WorkspaceRoot,
		WorkDir: req.WorkDir, Agent: req.Agent, Model: req.Model, Executable: req.Executable,
		CLIVersion: req.CLIVersion, SchemaRef: req.SchemaRef, Timeout: req.Timeout,
		GateTimeout: req.GateTimeout, MaxOutputBytes: req.MaxOutputBytes, Env: req.Env,
		GateCommand: req.GateCommand, MaxAttempts: req.MaxAttempts, LeaseTTL: req.LeaseTTL,
		CorrelationID: req.CorrelationID,
	}, &out)
	return out, err
}

// OfflineScope returns the persisted owner scope of an offline run.
func (j *RemoteLoopJournal) OfflineScope(ctx context.Context, runID string) (orchestrator.OfflineScope, error) {
	var out orchestrator.OfflineScope
	return out, j.call(ctx, methodOfflineScope, runIDPayload{RunID: runID}, &out)
}

// CountAttempts returns the durable attempt count for a task.
func (j *RemoteLoopJournal) CountAttempts(ctx context.Context, taskID string) (int, error) {
	var out int
	return out, j.call(ctx, methodCountAttempts, taskIDPayload{TaskID: taskID}, &out)
}

// Attempt returns one durable attempt by task and attempt number.
func (j *RemoteLoopJournal) Attempt(ctx context.Context, taskID string, n int) (storage.Attempt, error) {
	var out storage.Attempt
	return out, j.call(ctx, methodAttempt, attemptPayload{TaskID: taskID, N: n}, &out)
}

// AttemptClaim returns the durable execution intent claimed by an attempt.
func (j *RemoteLoopJournal) AttemptClaim(ctx context.Context, runID, attemptID string) (string, bool, error) {
	var out attemptClaimResponse
	if err := j.call(ctx, methodAttemptClaim, attemptClaimPayload{RunID: runID, AttemptID: attemptID}, &out); err != nil {
		return "", false, err
	}
	return out.IntentID, out.Found, nil
}

// IntegratedHead returns the latest authorized integrated candidate. A missing
// head is reported as storage.ErrNotFound so the offline scheduler can treat it
// as the first execution without special-casing an opaque remote error.
func (j *RemoteLoopJournal) IntegratedHead(ctx context.Context, runID string) (storage.IntegratedHeadRecord, error) {
	var out integratedHeadResponse
	if err := j.call(ctx, methodIntegratedHead, runIDPayload{RunID: runID}, &out); err != nil {
		return storage.IntegratedHeadRecord{}, err
	}
	if !out.Found {
		return storage.IntegratedHeadRecord{}, storage.ErrNotFound
	}
	return out.Head, nil
}

// ExecutionIntentsForRun returns every execution intent of a run.
func (j *RemoteLoopJournal) ExecutionIntentsForRun(ctx context.Context, runID string) ([]storage.ExecutionIntent, error) {
	var out []storage.ExecutionIntent
	return out, j.call(ctx, methodExecutionIntents, runIDPayload{RunID: runID}, &out)
}

// FinishOfflineTask reconciles a trusted execution result into verifying.
func (j *RemoteLoopJournal) FinishOfflineTask(ctx context.Context, req orchestrator.FinishOfflineTaskRequest) error {
	return j.call(ctx, methodFinishTask, finishTaskPayload{
		RunID: req.RunID, TaskID: req.TaskID, AttemptID: req.AttemptID, N: req.N,
		Result: req.Result, CorrelationID: req.CorrelationID,
	}, nil)
}

// FinishOfflineAbort reconciles a preserved aborted execution into blocked.
func (j *RemoteLoopJournal) FinishOfflineAbort(ctx context.Context, req orchestrator.FinishOfflineAbortRequest) error {
	return j.call(ctx, methodFinishAbort, finishAbortPayload{
		WorkerLength: req.WorkerLength,
		RunID:        req.RunID, Task: req.Task, Attempt: req.Attempt, IntentID: req.IntentID,
		MaxAttempts: req.MaxAttempts, CorrelationID: req.CorrelationID,
	}, nil)
}

// BlockRun parks a run with a redacted reason.
func (j *RemoteLoopJournal) BlockRun(ctx context.Context, runID, reason, corrID string) error {
	return j.call(ctx, methodBlockRun, blockRunPayload{RunID: runID, Reason: reason, CorrID: corrID}, nil)
}

// ApplyRunVerifying arms final completion once every active task is done.
func (j *RemoteLoopJournal) ApplyRunVerifying(ctx context.Context, runID, actor, corrID string) error {
	return j.call(ctx, methodApplyRunVerifying, applyVerifyingPayload{RunID: runID, Actor: actor, CorrID: corrID}, nil)
}

// Plan sends only guest-owned deterministic planning inputs. The host supplies
// its own run directory, workspace, agents, schema and command configuration.
func (j *RemoteLoopJournal) Plan(ctx context.Context, req orchestrator.PlanRequest) (orchestrator.PlanResult, error) {
	var out orchestrator.PlanResult
	err := j.call(ctx, methodPlan, planPayload{
		Project: req.Project, RunID: req.RunID, PRDMarkdown: req.PRDMarkdown,
		DeterministicPlan: req.DeterministicPlan, CorrelationID: req.CorrelationID,
	}, &out)
	return out, err
}

// ApprovePlan sends the human decision; the host applies its own trusted clock.
func (j *RemoteLoopJournal) ApprovePlan(ctx context.Context, _ clock.Clock, runID, approvalID, approver string, approve bool, reason, corrID string) error {
	return j.call(ctx, methodApprovePlan, approvePlanPayload{
		RunID: runID, ApprovalID: approvalID, Approver: approver,
		Approve: approve, Reason: reason, CorrID: corrID,
	}, nil)
}

// Review sends the attempt identity only. The host owns the live runner and
// the review command configuration.
func (j *RemoteLoopJournal) Review(ctx context.Context, _ orchestrator.AgentRunner, req orchestrator.ReviewRequest) (orchestrator.ReviewOutcome, error) {
	var out orchestrator.ReviewOutcome
	err := j.call(ctx, methodReview, reviewPayload{
		RunID: req.RunID, TaskID: req.TaskID, AttemptID: req.AttemptID,
		CorrelationID: req.CorrelationID,
	}, &out)
	return out, err
}

// VerifyTask asks the host to verify one task with its own runtime and policy.
func (j *RemoteLoopJournal) VerifyTask(ctx context.Context, cfg orchestrator.LoopConfig, taskID, attemptID string) error {
	return j.call(ctx, methodVerifyTask, verifyTaskPayload{
		RunID: cfg.RunID, TaskID: taskID, AttemptID: attemptID,
	}, nil)
}

// VerifyRun asks the host to run the trusted final verification.
func (j *RemoteLoopJournal) VerifyRun(ctx context.Context, cfg orchestrator.LoopConfig) error {
	err := j.call(ctx, methodVerifyRun, verifyRunPayload{RunID: cfg.RunID}, nil)
	if errors.Is(err, runtimeauthority.ErrLoopChecksFailed) {
		return fmt.Errorf("%w: %w", verification.ErrChecksFailed, err)
	}
	return err
}

// RepairRun asks the host to create one bounded repair task from the latest
// failed run-scope manifest. The guest never supplies scope, files or commands.
func (j *RemoteLoopJournal) RepairRun(ctx context.Context, cfg orchestrator.LoopConfig) (bool, error) {
	var out repairRunResponse
	if err := j.call(ctx, methodRepairRun, runIDPayload{RunID: cfg.RunID}, &out); err != nil {
		return false, err
	}
	return out.Created, nil
}

// CompleteRun asks the host to run the final gate and complete the run. The
// guest never supplies a command, environment or working directory.
func (j *RemoteLoopJournal) CompleteRun(ctx context.Context, cfg orchestrator.LoopConfig, actor, corrID string) error {
	return j.call(ctx, methodCompleteRun, completeRunPayload{
		RunID: cfg.RunID, Actor: actor, CorrID: corrID,
	}, nil)
}
