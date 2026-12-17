package orchestrator

import (
	"fmt"
	"sort"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gates"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// CheckAcyclic verifies that plan dependencies form a DAG: every edge
// names a known task, no task depends on itself, and no cycle exists.
// It returns the deterministic execution order (dependencies first;
// ties broken by plan position, then id).
func CheckAcyclic(tasks []contracts.PlanTask) ([]string, error) {
	byID := map[string]contracts.PlanTask{}
	pos := map[string]int{}
	for i, t := range tasks {
		byID[t.ID] = t
		pos[t.ID] = i
	}
	for _, t := range tasks {
		for _, dep := range t.DependsOn {
			if _, ok := byID[dep]; !ok {
				return nil, fmt.Errorf("orchestrator: task %s depends on unknown task %s", t.ID, dep)
			}
			if dep == t.ID {
				return nil, fmt.Errorf("orchestrator: task %s depends on itself", t.ID)
			}
		}
	}
	// Kahn's algorithm with a sorted ready set for determinism.
	indeg := map[string]int{}
	dependents := map[string][]string{}
	for _, t := range tasks {
		indeg[t.ID] = len(t.DependsOn)
		for _, dep := range t.DependsOn {
			dependents[dep] = append(dependents[dep], t.ID)
		}
	}
	less := func(a, b string) bool {
		if pos[a] != pos[b] {
			return pos[a] < pos[b]
		}
		return a < b
	}
	var ready []string
	for _, t := range tasks {
		if indeg[t.ID] == 0 {
			ready = append(ready, t.ID)
		}
	}
	sort.Slice(ready, func(i, j int) bool { return less(ready[i], ready[j]) })
	var order []string
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		order = append(order, id)
		nexts := append([]string{}, dependents[id]...)
		sort.Slice(nexts, func(i, j int) bool { return less(nexts[i], nexts[j]) })
		for _, next := range nexts {
			indeg[next]--
			if indeg[next] == 0 {
				// Keep ready sorted after insertion.
				ready = append(ready, next)
				sort.Slice(ready, func(i, j int) bool { return less(ready[i], ready[j]) })
			}
		}
	}
	if len(order) != len(tasks) {
		cycle := findCycle(tasks, byID)
		return nil, fmt.Errorf("orchestrator: dependency cycle: %v", cycle)
	}
	return order, nil
}

// findCycle returns one dependency cycle for the error message.
func findCycle(tasks []contracts.PlanTask, byID map[string]contracts.PlanTask) []string {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := map[string]int{}
	var stack []string
	var cycle []string
	var visit func(id string) bool
	visit = func(id string) bool {
		color[id] = gray
		stack = append(stack, id)
		for _, dep := range byID[id].DependsOn {
			switch color[dep] {
			case gray:
				start := 0
				for i, s := range stack {
					if s == dep {
						start = i
						break
					}
				}
				cycle = append(append([]string{}, stack[start:]...), dep)
				return true
			case white:
				if visit(dep) {
					return true
				}
			}
		}
		stack = stack[:len(stack)-1]
		color[id] = black
		return false
	}
	ids := make([]string, 0, len(tasks))
	for _, t := range tasks {
		ids = append(ids, t.ID)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if color[id] == white {
			if visit(id) {
				return cycle
			}
		}
	}
	return []string{"unknown"}
}

// ValidatePlanForRun is full plan acceptance: structural contract rules,
// DAG validation, and the engine's verification policy. Every verification
// step must be a single allowlisted command runnable without a shell;
// prose or shell metacharacters would only surface mid-run as a blocked
// task, so the plan is refused here instead.
func ValidatePlanForRun(p contracts.Plan) ([]string, error) {
	if err := contracts.ValidatePlan(p); err != nil {
		return nil, err
	}
	for _, t := range p.Tasks {
		for i, f := range t.ExpectedFiles {
			if err := workspace.ValidateCandidatePath(f); err != nil {
				return nil, fmt.Errorf("orchestrator: task %s has unsafe expected_files[%d] %q: %w", t.ID, i, f, err)
			}
		}
		for _, step := range t.Verification {
			argv, err := gates.SplitVerification(step)
			if err != nil {
				return nil, fmt.Errorf("orchestrator: task %s has unverifiable step %q: %w", t.ID, step, err)
			}
			if err := gates.CheckVerificationAllowlist(argv); err != nil {
				return nil, fmt.Errorf("orchestrator: task %s has unverifiable step %q: %w", t.ID, step, err)
			}
		}
	}
	return CheckAcyclic(p.Tasks)
}
