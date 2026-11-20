package orchestrator_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func TestRunTransitions(t *testing.T) {
	t.Parallel()
	legal := [][2]orchestrator.RunStatus{
		{"created", "planning"},
		{"planning", "awaiting_plan_approval"},
		{"planning", "ready"},
		{"awaiting_plan_approval", "ready"},
		{"ready", "running"},
		{"running", "verifying"},
		{"running", "paused"},
		{"running", "awaiting_human"},
		{"paused", "running"},
		{"awaiting_human", "running"},
		{"blocked", "running"},
		{"verifying", "blocked"},
		{"awaiting_plan_approval", "blocked"},
		{"running", "cancelled"},
		{"blocked", "cancelled"},
	}
	for _, l := range legal {
		if err := orchestrator.TransitionRun(l[0], l[1]); err != nil {
			t.Errorf("%s -> %s should be legal: %v", l[0], l[1], err)
		}
	}
	illegal := [][2]orchestrator.RunStatus{
		{"created", "ready"},
		{"created", "completed"},
		{"planning", "completed"},
		{"verifying", "completed"},
		{"ready", "ready"},
		{"running", "ready"},
		{"completed", "running"},
		{"failed", "running"},
		{"cancelled", "running"},
		{"completed", "completed"},
		{"awaiting_plan_approval", "planning"},
		{"paused", "ready"},
	}
	for _, l := range illegal {
		if err := orchestrator.TransitionRun(l[0], l[1]); err == nil {
			t.Errorf("%s -> %s should be illegal", l[0], l[1])
		}
	}
	if !orchestrator.IsTerminalRun("completed") || !orchestrator.IsTerminalRun("failed") {
		t.Fatal("terminal runs not detected")
	}
	if orchestrator.IsTerminalRun("blocked") {
		t.Fatal("blocked must be resumable")
	}
}

func TestTaskTransitions(t *testing.T) {
	t.Parallel()
	legal := [][2]orchestrator.TaskStatus{
		{"pending", "ready"},
		{"ready", "running"},
		{"running", "verifying"},
		{"running", "rework"},
		{"verifying", "rework"},
		{"rework", "ready"},
		{"verifying", "blocked"},
		{"blocked", "ready"},
		{"ready", "failed"},
	}
	for _, l := range legal {
		if err := orchestrator.TransitionTask(l[0], l[1]); err != nil {
			t.Errorf("%s -> %s should be legal: %v", l[0], l[1], err)
		}
	}
	// Approval and completion bypass the generic machine on purpose:
	// they are only reachable through their guarded transitions.
	// Skipping is guarded the same way: it needs an approved decision.
	illegal := [][2]orchestrator.TaskStatus{
		{"pending", "running"},
		{"pending", "approved"},
		{"pending", "skipped"},
		{"ready", "skipped"},
		{"blocked", "skipped"},
		{"verifying", "skipped"},
		{"verifying", "approved"},
		{"verifying", "ready"},
		{"approved", "rework"},
		{"approved", "ready"},
		{"failed", "ready"},
		{"skipped", "ready"},
		{"running", "approved"},
		{"rework", "approved"},
	}
	for _, l := range illegal {
		if err := orchestrator.TransitionTask(l[0], l[1]); err == nil {
			t.Errorf("%s -> %s should be illegal", l[0], l[1])
		}
	}
}

func planTasks() []contracts.PlanTask {
	mk := func(id string, deps ...string) contracts.PlanTask {
		return contracts.PlanTask{ID: id, Title: id, DependsOn: deps}
	}
	return []contracts.PlanTask{mk("a"), mk("b", "a"), mk("c", "a"), mk("d", "b", "c")}
}

func TestCheckAcyclicOrder(t *testing.T) {
	t.Parallel()
	order, err := orchestrator.CheckAcyclic(planTasks())
	if err != nil {
		t.Fatal(err)
	}
	pos := map[string]int{}
	for i, id := range order {
		pos[id] = i
	}
	if !(pos["a"] < pos["b"] && pos["a"] < pos["c"] && pos["b"] < pos["d"] && pos["c"] < pos["d"]) {
		t.Fatalf("order violates dependencies: %v", order)
	}
}

func TestCheckAcyclicRejects(t *testing.T) {
	t.Parallel()
	mk := func(id string, deps ...string) contracts.PlanTask {
		return contracts.PlanTask{ID: id, Title: id, DependsOn: deps}
	}
	cases := map[string][]contracts.PlanTask{
		"cycle":    {mk("a", "b"), mk("b", "a")},
		"self":     {mk("a", "a")},
		"unknown":  {mk("a", "ghost")},
		"long set": {mk("a", "b"), mk("b", "c"), mk("c", "a")},
	}
	for name, tasks := range cases {
		if _, err := orchestrator.CheckAcyclic(tasks); err == nil {
			t.Errorf("%s: expected rejection", name)
		} else if name == "cycle" && !strings.Contains(err.Error(), "cycle") {
			t.Errorf("cycle error should name the cycle: %v", err)
		}
	}
}

func TestEligibleDeterministic(t *testing.T) {
	t.Parallel()
	tasks := []orchestrator.TaskNode{
		{ID: "c", Seq: 2, Status: orchestrator.TaskPending},
		{ID: "a", Seq: 0, Status: orchestrator.TaskPending},
		{ID: "b", Seq: 1, Status: orchestrator.TaskPending},
		{ID: "run", Seq: 3, Status: orchestrator.TaskRunning},
	}
	deps := map[string][]string{"c": {"a", "b"}}
	approved := map[string]bool{}
	got := orchestrator.Eligible(tasks, deps, approved)
	if len(got) != 2 || got[0].ID != "a" || got[1].ID != "b" {
		t.Fatalf("expected [a b], got %v", got)
	}
	approved = map[string]bool{"a": true, "b": true}
	got = orchestrator.Eligible(tasks, deps, approved)
	if len(got) != 3 || got[2].ID != "c" {
		t.Fatalf("expected c eligible last, got %v", got)
	}
	// Rework tasks with satisfied deps are eligible again.
	rework := []orchestrator.TaskNode{{ID: "a", Seq: 0, Status: orchestrator.TaskRework}}
	if got := orchestrator.Eligible(rework, nil, approved); len(got) != 1 {
		t.Fatalf("expected rework eligible, got %v", got)
	}
	// A skipped dependency unblocks its dependents: skipping in-scope
	// work lets the run proceed instead of deadlocking it.
	dep := []orchestrator.TaskNode{
		{ID: "t1", Seq: 0, Status: orchestrator.TaskSkipped},
		{ID: "t2", Seq: 1, Status: orchestrator.TaskPending},
	}
	sat := map[string]bool{"t1": true}
	if got := orchestrator.Eligible(dep, map[string][]string{"t2": {"t1"}}, sat); len(got) != 1 || got[0].ID != "t2" {
		t.Fatalf("expected t2 eligible after t1 skip, got %v", got)
	}
}

func TestCanApproveTask(t *testing.T) {
	t.Parallel()
	good := orchestrator.ApprovalInput{
		GatePassed:     true,
		GateEvidence:   "exit 0",
		XVerdict:       contracts.VerdictApprove,
		RequirementIDs: []string{"FR-01"},
		Evidence:       map[string]string{"FR-01": "gate green"},
	}
	if err := orchestrator.CanApproveTask(good); err != nil {
		t.Fatalf("good input rejected: %v", err)
	}
	bad := good
	bad.GatePassed = false
	if err := orchestrator.CanApproveTask(bad); err == nil {
		t.Fatal("red gate must block approval")
	}
	bad = good
	bad.XVerdict = contracts.VerdictRework
	if err := orchestrator.CanApproveTask(bad); err == nil {
		t.Fatal("non-APPROVE verdict must block approval")
	}
	bad = good
	bad.Evidence = map[string]string{}
	if err := orchestrator.CanApproveTask(bad); err == nil {
		t.Fatal("missing requirement evidence must block approval")
	}
	bad = good
	bad.CriticalFindings = 1
	if err := orchestrator.CanApproveTask(bad); err == nil {
		t.Fatal("critical findings must block approval")
	}
}

func TestCheckUsage(t *testing.T) {
	t.Parallel()
	limits := orchestrator.Limits{MaxAttempts: 3, MaxReplans: 2, MaxWallSeconds: 60}
	if err := orchestrator.CheckUsage(limits, orchestrator.Usage{Attempts: 2}); err != nil {
		t.Fatalf("within budget rejected: %v", err)
	}
	for _, u := range []orchestrator.Usage{
		{Attempts: 3}, {Replans: 2}, {WallSecs: 60},
	} {
		if err := orchestrator.CheckUsage(limits, u); err == nil {
			t.Fatalf("exhausted budget accepted: %+v", u)
		}
	}
	// Unknown cost/token usage never invents a failure.
	if err := orchestrator.CheckUsage(limits, orchestrator.Usage{}); err != nil {
		t.Fatal(err)
	}
}
