package controller

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// HostLoopServices carries the host-owned dependencies for loop commands whose
// inputs are not guest-serializable. The guest never supplies a clock, runner,
// runtime, policy, command, environment or host path.
//
// PlanRequest and LoopConfig are the normal composition hooks: the host
// resolves a run to its trusted configuration. The method callbacks are an
// explicit override for hosts that need a different policy; when nil the
// handler delegates to the local journal with those host-owned dependencies.
type HostLoopServices struct {
	// Clock decides plan-approval expiry on the host. Nil uses clock.System{}.
	Clock clock.Clock
	// Runner executes review agents on the host. Nil means reviews cannot run.
	Runner orchestrator.AgentRunner
	// PlanRequest supplies the host-owned planning configuration for a run.
	PlanRequest func(runID string) (orchestrator.PlanRequest, bool)
	// LoopConfig supplies the host-owned execution/verification configuration.
	LoopConfig func(runID string) (orchestrator.LoopConfig, bool)

	Plan        func(context.Context, orchestrator.PlanRequest) (orchestrator.PlanResult, error)
	ApprovePlan func(context.Context, clock.Clock, string, string, string, bool, string, string) error
	Review      func(context.Context, orchestrator.ReviewRequest) (orchestrator.ReviewOutcome, error)
	VerifyTask  func(context.Context, orchestrator.LoopConfig, string, string) error
	VerifyRun   func(context.Context, orchestrator.LoopConfig) error
	RepairRun   func(context.Context, orchestrator.LoopConfig) (bool, error)
	CompleteRun func(context.Context, orchestrator.LoopConfig, string, string) error
}

// HostLoopCommandHandler serves loop commands on the host. It wraps the local
// journal and never exposes the *storage.DB to the guest.
//
// Every orchestrator.LoopJournal method is supported. Commands that need host
// resources (Plan, ApprovePlan, Review, VerifyTask, VerifyRun, CompleteRun)
// receive those resources through HostLoopServices; the guest payload carries
// only serializable identity/planning data.
type HostLoopCommandHandler struct {
	journal  *orchestrator.LocalLoopJournal
	services HostLoopServices
}

var _ runtimeauthority.HostLoopHandler = (*HostLoopCommandHandler)(nil)

// NewHostLoopCommandHandler binds the loop command surface to the local journal.
// Optional services supply the host-owned clock, runner, runtime and policy.
func NewHostLoopCommandHandler(db *storage.DB, services ...HostLoopServices) *HostLoopCommandHandler {
	h := &HostLoopCommandHandler{journal: orchestrator.NewLocalLoopJournal(db)}
	if len(services) > 0 {
		h.services = services[0]
	}
	return h
}

// WithServices installs the host-owned dependencies after construction.
func (h *HostLoopCommandHandler) WithServices(services HostLoopServices) *HostLoopCommandHandler {
	h.services = services
	return h
}

// HandleLoopCommand decodes one typed payload and applies it through the local
// journal. It runs inside the host AuthorizeGuest guard.
func (h *HostLoopCommandHandler) HandleLoopCommand(ctx context.Context, method string, payload json.RawMessage) (any, error) {
	switch method {
	case methodLoadSnapshot:
		var req runIDPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return h.journal.LoadSnapshot(ctx, req.RunID)
	case methodStartRun:
		var req startRunPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.journal.StartRun(ctx, req.RunID, orchestrator.Limits{
			MaxAttempts: req.MaxAttempts, MaxReplans: req.MaxReplans, MaxWallSeconds: req.MaxWallSecs,
		}, req.EngineOwner, req.Actor, req.CorrID)
	case methodCheckRunBudget:
		var req runIDPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.journal.CheckRunBudget(ctx, req.RunID)
	case methodMarkTaskReady:
		var req markTaskReadyPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.journal.MarkTaskReady(ctx, req.TaskID, req.Actor, req.CorrID)
	case methodExpireApproval:
		var req expireApprovalPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.journal.ExpireApproval(ctx, req.ApprovalID, req.Actor, req.Reason)
	case methodBeginAttempt:
		var req beginAttemptPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return h.journal.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{
			Project: req.Project, RunID: req.RunID, TaskID: req.TaskID, RunDir: req.RunDir,
			WorkspaceRoot: req.WorkspaceRoot, WorkDir: req.WorkDir, Agent: req.Agent,
			Model: req.Model, Executable: req.Executable, CLIVersion: req.CLIVersion,
			SchemaRef: req.SchemaRef, Timeout: req.Timeout, GateTimeout: req.GateTimeout,
			MaxOutputBytes: req.MaxOutputBytes, Env: req.Env, GateCommand: req.GateCommand,
			MaxAttempts: req.MaxAttempts, LeaseTTL: req.LeaseTTL, CorrelationID: req.CorrelationID,
		})
	case methodOfflineScope:
		var req runIDPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return h.journal.OfflineScope(ctx, req.RunID)
	case methodCountAttempts:
		var req taskIDPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return h.journal.CountAttempts(ctx, req.TaskID)
	case methodAttempt:
		var req attemptPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return h.journal.Attempt(ctx, req.TaskID, req.N)
	case methodAttemptClaim:
		var req attemptClaimPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		intentID, found, err := h.journal.AttemptClaim(ctx, req.RunID, req.AttemptID)
		if err != nil {
			return nil, err
		}
		return attemptClaimResponse{IntentID: intentID, Found: found}, nil
	case methodIntegratedHead:
		var req runIDPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		head, err := h.journal.IntegratedHead(ctx, req.RunID)
		if errors.Is(err, storage.ErrNotFound) {
			return integratedHeadResponse{Found: false}, nil
		}
		return integratedHeadResponse{Head: head, Found: err == nil}, err
	case methodExecutionIntents:
		var req runIDPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return h.journal.ExecutionIntentsForRun(ctx, req.RunID)
	case methodFinishTask:
		var req finishTaskPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.journal.FinishOfflineTask(ctx, orchestrator.FinishOfflineTaskRequest{
			RunID: req.RunID, TaskID: req.TaskID, AttemptID: req.AttemptID, N: req.N,
			Result: req.Result, CorrelationID: req.CorrelationID,
		})
	case methodFinishAbort:
		var req finishAbortPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.journal.FinishOfflineAbort(ctx, orchestrator.FinishOfflineAbortRequest{
			WorkerLength: req.WorkerLength,
			RunID:        req.RunID, Task: req.Task, Attempt: req.Attempt,
			IntentID: req.IntentID, MaxAttempts: req.MaxAttempts, CorrelationID: req.CorrelationID,
		})
	case methodBlockRun:
		var req blockRunPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.journal.BlockRun(ctx, req.RunID, req.Reason, req.CorrID)
	case methodApplyRunVerifying:
		var req applyVerifyingPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.journal.ApplyRunVerifying(ctx, req.RunID, req.Actor, req.CorrID)
	case methodPlan:
		var req planPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return h.plan(ctx, req)
	case methodApprovePlan:
		var req approvePlanPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.approvePlan(ctx, req)
	case methodReview:
		var req reviewPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return h.review(ctx, req)
	case methodVerifyTask:
		var req verifyTaskPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.verifyTask(ctx, req)
	case methodVerifyRun:
		var req verifyRunPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		err := h.verifyRun(ctx, req)
		if err != nil && errors.Is(err, verification.ErrChecksFailed) {
			return nil, &loopChecksFailedError{err: err}
		}
		return nil, err
	case methodRepairRun:
		var req runIDPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		created, err := h.repairRun(ctx, req)
		if err != nil {
			return nil, err
		}
		return repairRunResponse{Created: created}, nil
	case methodCompleteRun:
		var req completeRunPayload
		if err := decodeLoopPayload(payload, &req); err != nil {
			return nil, err
		}
		return nil, h.completeRun(ctx, req)
	default:
		return nil, &UnsupportedLoopCommandError{Method: method}
	}
}

func (h *HostLoopCommandHandler) plan(ctx context.Context, req planPayload) (orchestrator.PlanResult, error) {
	planReq := h.planRequest(req.RunID)
	planReq.RunID = req.RunID
	if req.Project != "" {
		planReq.Project = req.Project
	}
	if req.PRDMarkdown != "" {
		planReq.PRDMarkdown = req.PRDMarkdown
	}
	if req.DeterministicPlan != nil {
		planReq.DeterministicPlan = req.DeterministicPlan
	}
	if req.CorrelationID != "" {
		planReq.CorrelationID = req.CorrelationID
	}
	if h.services.Plan != nil {
		return h.services.Plan(ctx, planReq)
	}
	return h.journal.Plan(ctx, planReq)
}

func (h *HostLoopCommandHandler) approvePlan(ctx context.Context, req approvePlanPayload) error {
	clk := h.services.Clock
	if clk == nil {
		clk = clock.System{}
	}
	if h.services.ApprovePlan != nil {
		return h.services.ApprovePlan(ctx, clk, req.RunID, req.ApprovalID, req.Approver, req.Approve, req.Reason, req.CorrID)
	}
	return h.journal.ApprovePlan(ctx, clk, req.RunID, req.ApprovalID, req.Approver, req.Approve, req.Reason, req.CorrID)
}

func (h *HostLoopCommandHandler) review(ctx context.Context, req reviewPayload) (orchestrator.ReviewOutcome, error) {
	cfg := h.loopConfig(req.RunID)
	reviewReq := orchestrator.ReviewRequest{
		Project: cfg.Project, RunID: cfg.RunID, TaskID: req.TaskID, AttemptID: req.AttemptID,
		RunDir: cfg.RunDir, WorkspaceRoot: cfg.WorkspaceRoot, WorkDir: cfg.WorkDir,
		ReviewerAgent: cfg.ReviewerAgent, ReviewerModel: cfg.ReviewerModel,
		ReviewerEnabled: cfg.ReviewerEnabled, SupervisorAgent: cfg.ArchitectAgent,
		SupervisorModel: cfg.ArchitectModel, Executable: cfg.Executable,
		CLIVersion: cfg.CLIVersion, SchemaRef: cfg.SchemaReview,
		Timeout: cfg.TimeoutReview, MaxOutputBytes: cfg.MaxOutputBytes,
		Env: cfg.Env, MaxAttempts: cfg.MaxAttempts, CorrelationID: req.CorrelationID,
	}
	if reviewReq.RunID == "" {
		reviewReq.RunID = req.RunID
	}
	if h.services.Review != nil {
		return h.services.Review(ctx, reviewReq)
	}
	return h.journal.Review(ctx, h.services.Runner, reviewReq)
}

func (h *HostLoopCommandHandler) verifyTask(ctx context.Context, req verifyTaskPayload) error {
	cfg := h.loopConfig(req.RunID)
	if cfg.RunID == "" {
		cfg.RunID = req.RunID
	}
	if h.services.VerifyTask != nil {
		return h.services.VerifyTask(ctx, cfg, req.TaskID, req.AttemptID)
	}
	return h.journal.VerifyTask(ctx, cfg, req.TaskID, req.AttemptID)
}

func (h *HostLoopCommandHandler) verifyRun(ctx context.Context, req verifyRunPayload) error {
	cfg := h.loopConfig(req.RunID)
	if cfg.RunID == "" {
		cfg.RunID = req.RunID
	}
	if h.services.VerifyRun != nil {
		return h.services.VerifyRun(ctx, cfg)
	}
	return h.journal.VerifyRun(ctx, cfg)
}

func (h *HostLoopCommandHandler) repairRun(ctx context.Context, req runIDPayload) (bool, error) {
	cfg := h.loopConfig(req.RunID)
	if cfg.RunID == "" {
		cfg.RunID = req.RunID
	}
	if h.services.RepairRun != nil {
		return h.services.RepairRun(ctx, cfg)
	}
	return h.journal.RepairRun(ctx, cfg)
}

func (h *HostLoopCommandHandler) completeRun(ctx context.Context, req completeRunPayload) error {
	cfg := h.loopConfig(req.RunID)
	if cfg.RunID == "" {
		cfg.RunID = req.RunID
	}
	if h.services.CompleteRun != nil {
		return h.services.CompleteRun(ctx, cfg, req.Actor, req.CorrID)
	}
	return h.journal.CompleteRun(ctx, cfg, req.Actor, req.CorrID)
}

func (h *HostLoopCommandHandler) planRequest(runID string) orchestrator.PlanRequest {
	if h.services.PlanRequest == nil {
		return orchestrator.PlanRequest{}
	}
	req, ok := h.services.PlanRequest(runID)
	if !ok {
		return orchestrator.PlanRequest{}
	}
	return req
}

func (h *HostLoopCommandHandler) loopConfig(runID string) orchestrator.LoopConfig {
	if h.services.LoopConfig == nil {
		return orchestrator.LoopConfig{}
	}
	cfg, ok := h.services.LoopConfig(runID)
	if !ok {
		return orchestrator.LoopConfig{}
	}
	return cfg
}
