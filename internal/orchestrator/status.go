// Package orchestrator is the deterministic authority over runs and
// tasks. It owns the state machines, the DAG, scheduling eligibility,
// approval gating and budget checks as pure functions: no database, no
// subprocess, no network. Adapters and services compose these with the
// storage layer, so every transition can be tested without I/O.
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
var runTransitions = map[RunStatus][]RunStatus{
	RunCreated:              {RunPlanning, RunFailed, RunCancelled},
	RunPlanning:             {RunAwaitingPlanApproval, RunReady, RunBlocked, RunFailed, RunCancelled},
	RunAwaitingPlanApproval: {RunReady, RunCancelled},
	RunReady:                {RunRunning, RunCancelled},
	RunRunning:              {RunVerifying, RunPaused, RunAwaitingHuman, RunBlocked, RunFailed, RunCancelled},
	RunVerifying:            {RunCompleted, RunBlocked, RunFailed, RunCancelled},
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

// taskTransitions lists every legal move. Approved, failed and skipped are
// terminal: rework of approved work needs a new plan version, never a
// silent reopen.
var taskTransitions = map[TaskStatus][]TaskStatus{
	TaskPending:   {TaskReady, TaskSkipped, TaskFailed},
	TaskReady:     {TaskRunning, TaskSkipped, TaskBlocked, TaskFailed},
	TaskRunning:   {TaskVerifying, TaskBlocked, TaskFailed},
	TaskVerifying: {TaskApproved, TaskRework, TaskBlocked, TaskFailed},
	TaskRework:    {TaskReady, TaskBlocked, TaskFailed},
	TaskBlocked:   {TaskReady, TaskSkipped, TaskFailed},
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

// IsTerminalRun reports terminal run states.
func IsTerminalRun(s RunStatus) bool {
	return s == RunCompleted || s == RunFailed || s == RunCancelled
}

// IsTerminalTask reports terminal task states.
func IsTerminalTask(s TaskStatus) bool {
	return s == TaskApproved || s == TaskFailed || s == TaskSkipped
}
