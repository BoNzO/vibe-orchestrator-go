package orchestrator

import (
	"sort"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// TaskNode is the scheduling view of a task.
type TaskNode struct {
	ID     string
	Seq    int
	Status TaskStatus
}

// Eligible returns tasks that may start an attempt now: pending or rework
// tasks whose dependencies are all approved, in deterministic order
// (plan position, then id). Serial execution picks Eligible[0].
func Eligible(tasks []TaskNode, deps map[string][]string, approved map[string]bool) []TaskNode {
	var out []TaskNode
	for _, t := range tasks {
		if t.Status != TaskPending && t.Status != TaskRework {
			continue
		}
		ok := true
		for _, dep := range deps[t.ID] {
			if !approved[dep] {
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
// persisted statuses. Unknown statuses are treated as pending so a corrupt
// row fails loudly at transition time, never silently.
func NodesFromPlan(tasks []contracts.PlanTask, statuses map[string]TaskStatus) []TaskNode {
	out := make([]TaskNode, 0, len(tasks))
	for i, t := range tasks {
		status, ok := statuses[t.ID]
		if !ok {
			status = TaskPending
		}
		out = append(out, TaskNode{ID: t.ID, Seq: i, Status: status})
	}
	return out
}
