// Package orchestrator is the deterministic authority over runs and
// tasks. It owns the state machines, the DAG, scheduling eligibility,
// approval gating and budget checks as pure functions, and the engine
// services (planning, execution, review, replan) that compose those rules
// with storage and the OpenCode adapter. No state transition and no side
// effect happens outside an explicit, validated, audited service call.
package orchestrator

import "fmt"

// RunStatus is the lifecycle state of a run.
type RunStatus string

// Run states.
const (
	RunCreated              RunStatus = "created"
	RunPlanning             RunStatus = "planning"
	RunAwaitingPlanApproval RunStatus = "awaiting_plan_approval"
	RunReady                RunStatus = "ready"
	RunRunning              RunStatus = "running"
	RunVerifying            RunStatus = "verifying"
	RunPaused               RunStatus = "paused"
	RunAwaitingHuman        RunStatus = "awaiting_human"
	RunBlocked              RunStatus = "blocked"
	RunFailed               RunStatus = "failed"
	RunCancelled            RunStatus = "cancelled"
	RunCompleted            RunStatus = "completed"
)

// runTransitions lists every legal move. Terminal states
// (completed, failed, cancelled) have no outgoing edge: a terminal run
// never resumes, only a new run or an explicit versioned operation does.
// "completed" is deliberately absent: it is only reachable through
// CompleteRunTransition, which enforces the final gate. "blocked" is
// reachable from awaiting_plan_approval so an expired or rejected plan
// approval lands in a resumable state instead of vanishing.
var runTransitions = map[RunStatus][]RunStatus{
	RunCreated:              {RunPlanning, RunFailed, RunCancelled},
	RunPlanning:             {RunAwaitingPlanApproval, RunReady, RunBlocked, RunFailed, RunCancelled},
	RunAwaitingPlanApproval: {RunReady, RunCancelled, RunBlocked},
	RunReady:                {RunRunning, RunCancelled},
	RunRunning:              {RunVerifying, RunPaused, RunAwaitingHuman, RunBlocked, RunFailed, RunCancelled},
	RunVerifying:            {RunBlocked, RunFailed, RunCancelled},
	RunPaused:               {RunRunning, RunCancelled},
	RunAwaitingHuman:        {RunRunning, RunFailed, RunCancelled},
	RunBlocked:              {RunRunning, RunFailed, RunCancelled},
}

// TransitionError is a rejected state move with the legal alternatives.
type TransitionError struct {
	Kind string
	From string
	To   string
	Want []string
}

func (e TransitionError) Error() string {
	return fmt.Sprintf("%s: illegal transition %s -> %s (allowed: %v)", e.Kind, e.From, e.To, e.Want)
}

// TransitionRun validates one run move.
func TransitionRun(from, to RunStatus) error {
	for _, next := range runTransitions[from] {
		if next == to {
			return nil
		}
	}
	return TransitionError{Kind: "run", From: string(from), To: string(to), Want: runNext(from)}
}

func runNext(from RunStatus) []string {
	var out []string
	for _, next := range runTransitions[from] {
		out = append(out, string(next))
	}
	return out
}

// TaskStatus is the lifecycle state of a task.
type TaskStatus string

// Task states.
const (
	TaskPending   TaskStatus = "pending"
	TaskReady     TaskStatus = "ready"
	TaskRunning   TaskStatus = "running"
	TaskVerifying TaskStatus = "verifying"
	TaskApproved  TaskStatus = "approved"
	TaskRework    TaskStatus = "rework"
	TaskBlocked   TaskStatus = "blocked"
	TaskFailed    TaskStatus = "failed"
	TaskSkipped   TaskStatus = "skipped"
)

// taskTransitions lists every legal move. "approved" and "skipped" are
// deliberately absent: approval is only reachable through
// ApproveTaskTransition, and skipping in-scope work only through
// ApplySkipTask, which requires an approved scope decision. Approved,
// failed and skipped are terminal: rework of approved work needs a new
// plan version, never a silent reopen.
var taskTransitions = map[TaskStatus][]TaskStatus{
	TaskPending:   {TaskReady, TaskFailed},
	TaskReady:     {TaskRunning, TaskBlocked, TaskFailed},
	TaskRunning:   {TaskVerifying, TaskRework, TaskBlocked, TaskFailed},
	TaskVerifying: {TaskRework, TaskBlocked, TaskFailed},
	TaskRework:    {TaskReady, TaskBlocked, TaskFailed},
	TaskBlocked:   {TaskReady, TaskFailed},
}

// TransitionTask validates one task move.
func TransitionTask(from, to TaskStatus) error {
	for _, next := range taskTransitions[from] {
		if next == to {
			return nil
		}
	}
	var want []string
	for _, next := range taskTransitions[from] {
		want = append(want, string(next))
	}
	return TransitionError{Kind: "task", From: string(from), To: string(to), Want: want}
}

// RequestReplanTransition is the only path back to planning: replans
// start exclusively from blocked, after an explicit versioned decision.
func RequestReplanTransition(from RunStatus) error {
	if from != RunBlocked {
		return TransitionError{Kind: "run", From: string(from), To: string(RunPlanning), Want: []string{string(RunBlocked)}}
	}
	return nil
}

// IsTerminalRun reports terminal run states.
func IsTerminalRun(s RunStatus) bool {
	return s == RunCompleted || s == RunFailed || s == RunCancelled
}

// IsTerminalTask reports terminal task states.
func IsTerminalTask(s TaskStatus) bool {
	return s == TaskApproved || s == TaskFailed || s == TaskSkipped
}

// ApproveTaskTransition is the only path to TaskApproved: the task must be
// verifying and the independent approval gate must pass. Generic
// TransitionTask calls can never approve, by construction.
func ApproveTaskTransition(from TaskStatus, in ApprovalInput) error {
	if from != TaskVerifying {
		return TransitionError{Kind: "task", From: string(from), To: string(TaskApproved), Want: []string{string(TaskVerifying)}}
	}
	return CanApproveTask(in)
}

// CompleteRunTransition is the only path to RunCompleted: the run must be
// verifying, every in-scope task approved, and the final gate green.
func CompleteRunTransition(from RunStatus, allApproved, finalGatePassed bool) error {
	if from != RunVerifying {
		return TransitionError{Kind: "run", From: string(from), To: string(RunCompleted), Want: []string{string(RunVerifying)}}
	}
	if !allApproved {
		return TransitionError{Kind: "run", From: string(from), To: string(RunCompleted), Want: []string{"all tasks approved"}}
	}
	if !finalGatePassed {
		return TransitionError{Kind: "run", From: string(from), To: string(RunCompleted), Want: []string{"final gate passed"}}
	}
	return nil
}
