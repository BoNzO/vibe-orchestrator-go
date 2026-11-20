package orchestrator

import (
	"fmt"
	"sort"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// TaskNode is the scheduling view of a task.
type TaskNode struct {
	ID     string
	Seq    int
	Status TaskStatus
}

// Eligible returns tasks that may start an attempt now: pending, ready or rework
// tasks whose dependencies are all satisfied (approved or explicitly
// skipped), in deterministic order (plan position, then id). A skipped
// dependency unblocks its dependents: skipping in-scope work must let
// the run proceed, never deadlock it. Serial execution picks Eligible[0].
func Eligible(tasks []TaskNode, deps map[string][]string, satisfied map[string]bool) []TaskNode {
	var out []TaskNode
	for _, t := range tasks {
		if t.Status != TaskPending && t.Status != TaskReady && t.Status != TaskRework {
			continue
		}
		ok := true
		for _, dep := range deps[t.ID] {
			if !satisfied[dep] {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Seq != out[j].Seq {
			return out[i].Seq < out[j].Seq
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// NodesFromPlan builds the scheduling view from a validated plan and the
// persisted statuses. Unknown statuses are rejected: silently treating a
// corrupt row as pending could re-run approved work.
func NodesFromPlan(tasks []contracts.PlanTask, statuses map[string]TaskStatus) ([]TaskNode, error) {
	out := make([]TaskNode, 0, len(tasks))
	for i, t := range tasks {
		status, ok := statuses[t.ID]
		if !ok {
			status = TaskPending
		}
		switch status {
		case TaskPending, TaskReady, TaskRunning, TaskVerifying,
			TaskApproved, TaskRework, TaskBlocked, TaskFailed, TaskSkipped:
		default:
			return nil, fmt.Errorf("orchestrator: task %s has unknown status %q", t.ID, status)
		}
		out = append(out, TaskNode{ID: t.ID, Seq: i, Status: status})
	}
	return out, nil
}
