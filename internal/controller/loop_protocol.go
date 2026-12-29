// Package controller is the guest-side controller boundary. RemoteLoopJournal
// exposes the orchestrator.LoopJournal command surface over the trusted
// runtimeauthority session, while HostLoopCommandHandler serves those commands
// on the host without ever exposing a database handle to the guest.
package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// Loop command names carried over runtimeauthority.GuestClient.JournalCall.
// Every name is prefixed "loop_" so the host dispatcher can route it to the
// loop handler while keeping the existing AuthorizeGuest/journal binding.
const (
	methodLoadSnapshot      = "loop_load_snapshot"
	methodStartRun          = "loop_start_run"
	methodCheckRunBudget    = "loop_check_budget"
	methodMarkTaskReady     = "loop_mark_task_ready"
	methodExpireApproval    = "loop_expire_approval"
	methodBeginAttempt      = "loop_begin_attempt"
	methodOfflineScope      = "loop_offline_scope"
	methodCountAttempts     = "loop_count_attempts"
	methodAttempt           = "loop_attempt"
	methodAttemptClaim      = "loop_attempt_claim"
	methodIntegratedHead    = "loop_integrated_head"
	methodExecutionIntents  = "loop_execution_intents"
	methodFinishTask        = "loop_finish_task"
	methodFinishAbort       = "loop_finish_abort"
	methodBlockRun          = "loop_block_run"
	methodApplyRunVerifying = "loop_apply_verifying"
	methodPlan              = "loop_plan"
	methodApprovePlan       = "loop_approve_plan"
	methodReview            = "loop_review"
	methodVerifyTask        = "loop_verify_task"
	methodVerifyRun         = "loop_verify_run"
	methodRepairRun         = "loop_repair_run"
	methodCompleteRun       = "loop_complete_run"
)

// ErrUnsupportedLoopCommand marks a loop method that is not part of the closed
// command surface. Every method exposed by orchestrator.LoopJournal is mapped;
// only an unknown method string can reach this error.
var ErrUnsupportedLoopCommand = errors.New("controller: unknown loop command")

// UnsupportedLoopCommandError is the typed unknown-command error.
type UnsupportedLoopCommandError struct{ Method string }

func (e *UnsupportedLoopCommandError) Error() string {
	return fmt.Sprintf("%v: %s", ErrUnsupportedLoopCommand, e.Method)
}

func (e *UnsupportedLoopCommandError) Is(target error) bool {
	return target == ErrUnsupportedLoopCommand
}

// startRunPayload is the serializable StartRun request.
type startRunPayload struct {
	RunID       string
	MaxAttempts int
	MaxReplans  int
	MaxWallSecs int64
	EngineOwner string
	Actor       string
	CorrID      string
}

type runIDPayload struct{ RunID string }
type markTaskReadyPayload struct{ TaskID, Actor, CorrID string }
type expireApprovalPayload struct{ ApprovalID, Actor, Reason string }

// beginAttemptPayload mirrors the serializable fields of
// orchestrator.TaskAttemptRequest. Log is intentionally excluded: a logger is
// a host process resource, never guest input.
type beginAttemptPayload struct {
	Project        string
	RunID          string
	TaskID         string
	RunDir         string
	WorkspaceRoot  string
	WorkDir        string
	Agent          string
	Model          string
	Executable     string
	CLIVersion     string
	SchemaRef      string
	Timeout        time.Duration
	GateTimeout    time.Duration
	MaxOutputBytes int64
	Env            []string
	GateCommand    []string
	MaxAttempts    int
	LeaseTTL       time.Duration
	CorrelationID  string
}

type taskIDPayload struct{ TaskID string }
type attemptPayload struct {
	TaskID string
	N      int
}
type attemptClaimPayload struct{ RunID, AttemptID string }
type blockRunPayload struct{ RunID, Reason, CorrID string }
type applyVerifyingPayload struct{ RunID, Actor, CorrID string }

type attemptClaimResponse struct {
	IntentID string
	Found    bool
}

type integratedHeadResponse struct {
	Head  storage.IntegratedHeadRecord
	Found bool
}

type finishTaskPayload = struct {
	RunID         string
	TaskID        string
	AttemptID     string
	N             int
	Result        storage.ExecutionResult
	CorrelationID string
}

type finishAbortPayload = struct {
	WorkerLength  bool
	RunID         string
	Task          storage.Task
	Attempt       storage.Attempt
	IntentID      string
	MaxAttempts   int
	CorrelationID string
}

// planPayload carries only guest-owned deterministic planning data. Host paths,
// commands, agents, runtimes and schemas are supplied by the host callback.
type planPayload struct {
	Project           string
	RunID             string
	PRDMarkdown       string
	DeterministicPlan *contracts.Plan
	CorrelationID     string
}

type approvePlanPayload struct {
	RunID      string
	ApprovalID string
	Approver   string
	Approve    bool
	Reason     string
	CorrID     string
}

type reviewPayload struct {
	RunID         string
	TaskID        string
	AttemptID     string
	CorrelationID string
}

type verifyTaskPayload struct {
	RunID     string
	TaskID    string
	AttemptID string
}

type verifyRunPayload struct{ RunID string }

type repairRunResponse struct{ Created bool }

const loopCodeChecksFailed = "loop_checks_failed"

// loopChecksFailedError carries a failed mandatory verification check over the
// loop command protocol without flattening it into a generic authorization
// denial, so the guest loop can still create a bounded repair task.
type loopChecksFailedError struct{ err error }

func (e *loopChecksFailedError) Error() string { return e.err.Error() }
func (e *loopChecksFailedError) ProtocolCode() string {
	return loopCodeChecksFailed
}

type completeRunPayload struct {
	RunID  string
	Actor  string
	CorrID string
}

// decodeLoopPayload strictly decodes one loop command payload. Duplicate keys
// are rejected by the outer session decoder for the envelope; here we reject
// unknown fields and trailing values so the command surface stays closed.
func decodeLoopPayload(raw json.RawMessage, dst any) error {
	if len(raw) == 0 {
		raw = json.RawMessage(`{}`)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("controller: loop payload has a trailing value")
		}
		return err
	}
	return nil
}
