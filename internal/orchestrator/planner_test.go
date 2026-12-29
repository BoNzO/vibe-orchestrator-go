package orchestrator_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func jsonUnmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

const plannerPRD = "| FR-01 | Guided setup | init and doctor pass |\n| FR-02 | Snapshots | hash recorded |\n"

const plannerPlan = `{"schema_version":1,"requirements":[{"id":"FR-01","text":"Guided setup","acceptance_criteria":"init green"},{"id":"FR-02","text":"Snapshots","acceptance_criteria":"hash stored"}],"tasks":[{"id":"t1","title":"Setup","description":"Set up","depends_on":[],"requirement_ids":["FR-01"],"acceptance_criteria":["doctor green"],"expected_files":["vibe.yaml"],"verification":["go version"]},{"id":"t2","title":"Snapshot","description":"Snapshot PRD","depends_on":["t1"],"requirement_ids":["FR-02"],"acceptance_criteria":["hash stored"],"expected_files":["docs/plan.md"],"verification":["go version"]}],"risks":[],"open_questions":[]}`

func runtimeID(runID string, version int, taskID string) string {
	return fmt.Sprintf("r%s.v%d.t%s", base64.RawURLEncoding.EncodeToString([]byte(runID)),
		version, base64.RawURLEncoding.EncodeToString([]byte(taskID)))
}

func TestPlanRunTaskIDsAreScopedToRun(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	for _, runID := range []string{"run-1", "run-2"} {
		req := plannerReq(t.TempDir())
		req.RunID = runID
		res, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req)
		if err != nil {
			t.Fatalf("plan %s: %v", runID, err)
		}
		if len(res.Order) != 2 || res.Order[0] != runtimeID(runID, 1, "t1") {
			t.Fatalf("wrong runtime task ids for %s: %v", runID, res.Order)
		}
	}
}

type stubRunner struct {
	outcome opencode.Outcome
	err     error
	calls   int
	last    opencode.RunConfig
}

func (s *stubRunner) Run(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
	s.calls++
	s.last = cfg
	return s.outcome, s.err
}

func okOutcome(text string) opencode.Outcome {
	return opencode.Outcome{
		SessionID: "ses_plan_1",
		Result: opencode.Result{
			Texts:          []string{text},
			TerminalReason: "stop",
		},
	}
}

func plannerDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"),
		clock.Fixed{T: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return db
}

func plannerReq(runDir string) orchestrator.PlanRequest {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		panic(err)
	}
	return orchestrator.PlanRequest{
		RunID:           "run-1",
		PRDMarkdown:     plannerPRD,
		RunDir:          runDir,
		WorkspaceRoot:   root,
		Agent:           "architect",
		Model:           "test/model",
		Executable:      "fake-opencode",
		CLIVersion:      "9.9.9",
		SchemaRef:       "internal/contracts/schema/plan.schema.json",
		Timeout:         time.Minute,
		MaxOutputBytes:  1 << 20,
		Env:             []string{"PATH=/usr/bin:/bin"},
		RequireApproval: true,
		CorrelationID:   "corr-1",
	}
}

func testClock() clock.Clock {
	return clock.Fixed{T: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)}
}

func TestPlanRunHappyWithApproval(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	runDir := t.TempDir()

	stub := &stubRunner{outcome: okOutcome(plannerPlan)}
	res, err := orchestrator.PlanRun(ctx, db, stub, plannerReq(runDir))
	if err != nil {
		t.Fatal(err)
	}
	if stub.calls != 1 {
		t.Fatalf("expected 1 agent call, got %d", stub.calls)
	}
	if !strings.Contains(stub.last.Message, "prompts/plan.md") {
		t.Fatalf("message must reference the prompt file: %q", stub.last.Message)
	}
	if res.Version != 1 || res.PlanVersionID == "" || res.ApprovalID == "" {
		t.Fatalf("result: %+v", res)
	}
	if len(res.Order) != 2 || res.Order[0] != runtimeID("run-1", 1, "t1") {
		t.Fatalf("order: %v", res.Order)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != "awaiting_plan_approval" || run.PlanVersionID != res.PlanVersionID {
		t.Fatalf("run: %+v", run)
	}
	if run.PRDHash == "" {
		t.Fatal("missing PRD hash")
	}
	tasks, err := db.ListTasks(ctx, db, "run-1")
	if err != nil || len(tasks) != 2 || tasks[0].ID != runtimeID("run-1", 1, "t1") || tasks[1].ID != runtimeID("run-1", 1, "t2") {
		t.Fatalf("tasks: %+v %v", tasks, err)
	}
	deps, err := db.TaskDependencies(ctx, db, "run-1")
	if err != nil || len(deps[runtimeID("run-1", 1, "t2")]) != 1 || deps[runtimeID("run-1", 1, "t2")][0] != runtimeID("run-1", 1, "t1") {
		t.Fatalf("deps: %v %v", deps, err)
	}
	ids, err := db.RequirementIDs(ctx, db, "run-1")
	if err != nil || len(ids) != 2 {
		t.Fatalf("requirements: %v %v", ids, err)
	}
	apprs, err := db.ListApprovals(ctx, db, "run-1")
	if err != nil || len(apprs) != 1 || apprs[0].Kind != "plan_approval" || apprs[0].Status != "pending" {
		t.Fatalf("approvals: %+v %v", apprs, err)
	}
	// Snapshot file persisted with restrictive permissions.
	data, err := os.ReadFile(filepath.Join(runDir, "prd.md"))
	if err != nil || string(data) != plannerPRD {
		t.Fatalf("snapshot: %q %v", data, err)
	}
	fi, err := os.Stat(filepath.Join(runDir, "prd.md"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("snapshot perm: %v %v", fi, err)
	}
	events, err := db.ListEvents(ctx, db, "run-1", 10)
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, e := range events {
		types = append(types, e.Type)
	}
	for _, want := range []string{"run.created", "run.planning", "run.agent_started", "run.agent_finished", "run.plan_ready"} {
		found := false
		for _, got := range types {
			if got == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing event %s in %v", want, types)
		}
	}
	byType := map[string]string{}
	for _, e := range events {
		byType[e.Type] = e.Payload
	}
	if !strings.Contains(byType["run.agent_started"], `"agent":"architect"`) ||
		!strings.Contains(byType["run.agent_started"], `"model":"test/model"`) {
		t.Fatalf("agent_started must name agent and model: %s", byType["run.agent_started"])
	}
	if !strings.Contains(byType["run.agent_finished"], `"terminal":"stop"`) {
		t.Fatalf("agent_finished must record the terminal reason: %s", byType["run.agent_finished"])
	}
}

func TestPlanRunStagesSchemaInRunDir(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	runDir := t.TempDir()
	stub := &stubRunner{outcome: okOutcome(plannerPlan)}
	req := plannerReq(runDir)
	if _, err := orchestrator.PlanRun(ctx, db, stub, req); err != nil {
		t.Fatal(err)
	}
	// The agent may only read inside its working directory, and the
	// materialized schema lives in /tmp: the pipeline must stage a copy
	// next to the prompt and reference that copy in the message.
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(root, req.SchemaRef))
	if err != nil {
		t.Fatal(err)
	}
	staged := filepath.Join(runDir, "schema.plan.schema.json")
	got, err := os.ReadFile(staged)
	if err != nil {
		t.Fatalf("schema must be staged inside the run dir: %v", err)
	}
	if string(got) != string(want) {
		t.Fatal("staged schema content differs from the source")
	}
	if !strings.Contains(stub.last.Message, staged) {
		t.Fatalf("agent message must reference the staged schema: %q", stub.last.Message)
	}
}

func TestPlanRunSavesRejectedResult(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	runDir := t.TempDir()
	// Prose starting with 'I': the exact shape that blocked a real run
	// before the decoder tolerated wrapping.
	stub := &stubRunner{outcome: okOutcome("I'll write the plan now, give me a moment.")}
	req := plannerReq(runDir)
	if _, err := orchestrator.PlanRun(ctx, db, stub, req); err == nil {
		t.Fatal("prose-only answer must block the run")
	}
	raw, err := os.ReadFile(filepath.Join(runDir, "prompts", "plan.result.txt"))
	if err != nil {
		t.Fatalf("rejected output must be saved next to the prompt: %v", err)
	}
	if !strings.Contains(string(raw), "I'll write the plan") {
		t.Fatalf("saved output must be the raw agent text, got %q", raw)
	}
}

func TestPlanRunStreamsAgentActivity(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	runDir := t.TempDir()
	req := plannerReq(runDir)
	req.Executable = buildFakeCLI(t)
	req.Env = append(req.Env, "FAKECLI_MODE=tool", "FAKECLI_TEXT="+plannerPlan)
	runner := opencode.FuncRunner(opencode.Run)
	if _, err := orchestrator.PlanRun(ctx, db, runner, req); err != nil {
		t.Fatal(err)
	}
	events, err := db.ListEvents(ctx, db, "run-1", 50)
	if err != nil {
		t.Fatal(err)
	}
	byType := map[string]string{}
	for _, e := range events {
		byType[e.Type] = e.Payload
	}
	for _, want := range []string{"run.prompt", "run.agent_started", "agent.tool", "agent.text", "run.agent_finished", "run.plan_ready"} {
		if _, ok := byType[want]; !ok {
			t.Fatalf("missing live event %s", want)
		}
	}
	if !strings.Contains(byType["run.prompt"], `"phase":"plan"`) || !strings.Contains(byType["run.prompt"], "prompts/plan.md") {
		t.Fatalf("run.prompt must name the plan prompt: %s", byType["run.prompt"])
	}
	if !strings.Contains(byType["agent.tool"], `"tool":"bash"`) || !strings.Contains(byType["agent.tool"], "go test ./...") {
		t.Fatalf("agent.tool must carry tool and target: %s", byType["agent.tool"])
	}
	if !strings.Contains(byType["agent.text"], "FR-01") {
		t.Fatalf("agent.text must carry the step text: %s", byType["agent.text"])
	}
}

func TestPlanRunWithoutApprovalGoesReady(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	req := plannerReq(t.TempDir())
	req.RequireApproval = false
	if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req); err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "ready" {
		t.Fatalf("run: %+v %v", run, err)
	}
	apprs, err := db.ListApprovals(ctx, db, "run-1")
	if err != nil || len(apprs) != 0 {
		t.Fatalf("unexpected approvals: %+v %v", apprs, err)
	}
}

func TestApprovePlan(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	res, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, plannerReq(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, testClock(), "run-1", res.ApprovalID, "owner", true, "lgtm", "corr-2"); err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "ready" {
		t.Fatalf("run: %+v %v", run, err)
	}
	appr, err := db.GetApproval(ctx, db, res.ApprovalID)
	if err != nil || appr.Status != "approved" || appr.DecidedBy != "owner" {
		t.Fatalf("approval: %+v %v", appr, err)
	}
	// Deciding twice fails: the run is no longer awaiting approval.
	if err := orchestrator.ApprovePlan(ctx, db, testClock(), "run-1", res.ApprovalID, "owner", true, "twice", "corr-3"); err == nil {
		t.Fatal("expected second decision to fail")
	}
}

func TestRejectPlanCancelsRun(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	res, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, plannerReq(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, testClock(), "run-1", res.ApprovalID, "owner", false, "wrong scope", "corr-2"); err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "cancelled" {
		t.Fatalf("run: %+v %v", run, err)
	}
}

func TestApprovePlanRejectsMismatch(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	res, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, plannerReq(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, testClock(), "run-1", "no-such-approval", "owner", true, "x", "c"); err == nil {
		t.Fatal("expected unknown approval rejection")
	}
	// Foreign approval of another kind cannot release this run.
	other := storage.Approval{ID: "ap-other", RunID: "run-1", Kind: "scope_change", Payload: `{}`, Risk: "low"}
	if err := db.CreateApproval(ctx, db, other); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, testClock(), "run-1", "ap-other", "owner", true, "x", "c"); err == nil {
		t.Fatal("expected kind mismatch rejection")
	}
	_ = res
}

func TestPlanRunFailuresStayReplannable(t *testing.T) {
	t.Parallel()
	badPlan := strings.Replace(plannerPlan, `"FR-02"`, `"FR-99"`, 1)
	cases := map[string]struct {
		outcome opencode.Outcome
		err     error
	}{
		"runner error":   {err: errBoom},
		"invalid json":   {outcome: okOutcome(`{nope`)},
		"coverage gap":   {outcome: okOutcome(badPlan)},
		"non-json text":  {outcome: okOutcome(`just prose, no JSON`)},
		"empty terminal": {outcome: opencode.Outcome{SessionID: "s", Result: opencode.Result{Texts: []string{plannerPlan}}}},
	}
	for name, c := range cases {
		db := plannerDB(t)
		ctx := context.Background()
		_, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: c.outcome, err: c.err}, plannerReq(t.TempDir()))
		if err == nil {
			t.Fatalf("%s: expected failure", name)
			continue
		}
		// No plan version exists, so there is nothing to revise: the run
		// must stay plannable instead of stranding in blocked.
		run, rerr := db.GetRun(ctx, db, "run-1")
		if rerr != nil || run.Status != "created" {
			t.Fatalf("%s: run not replannable: %+v %v", name, run, rerr)
		}
		versions, verr := db.CountPlanVersions(ctx, db, "run-1")
		if verr != nil || versions != 0 {
			t.Fatalf("%s: plan versions = %d, want 0 (%v)", name, versions, verr)
		}
		tasks, terr := db.ListTasks(ctx, db, "run-1")
		if terr != nil || len(tasks) != 0 {
			t.Fatalf("%s: partial tasks persisted: %+v", name, tasks)
		}
		// The retry that used to be impossible.
		if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, plannerReq(t.TempDir())); err != nil {
			t.Fatalf("%s: retry after failed initial plan: %v", name, err)
		}
		run, rerr = db.GetRun(ctx, db, "run-1")
		if rerr != nil || run.Status != "awaiting_plan_approval" {
			t.Fatalf("%s: retry did not plan: %+v %v", name, run, rerr)
		}
	}
}

func TestPlanRunCycleStaysReplannable(t *testing.T) {
	t.Parallel()
	cycle := `{"schema_version":1,"requirements":[{"id":"FR-01","text":"A","acceptance_criteria":"a"},{"id":"FR-02","text":"B","acceptance_criteria":"b"}],"tasks":[{"id":"t1","title":"A","description":"d","depends_on":["t2"],"requirement_ids":["FR-01"],"acceptance_criteria":["a"],"expected_files":["a"],"verification":["go version"]},{"id":"t2","title":"B","description":"d","depends_on":["t1"],"requirement_ids":["FR-02"],"acceptance_criteria":["a"],"expected_files":["a"],"verification":["go version"]}],"risks":[],"open_questions":[]}`
	db := plannerDB(t)
	ctx := context.Background()
	_, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(cycle)}, plannerReq(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("expected cycle rejection, got %v", err)
	}
	run, rerr := db.GetRun(ctx, db, "run-1")
	if rerr != nil || run.Status != "created" {
		t.Fatalf("run not replannable: %+v %v", run, rerr)
	}
}

func TestPlannerPromptRequiresCanonicalFilePathScope(t *testing.T) {
	t.Parallel()
	prompt := orchestrator.BuildPlannerPrompt("prd.md", "schema.json", []string{"FR-01"}, "")
	for _, want := range []string{
		"exact repository-relative file paths",
		"no directory paths or trailing slashes",
		"no globs",
		"list each generated artifact file explicitly",
		"include every file that must change to keep build and tests green",
		"never leave placeholder methods in a file outside a later task's expected files",
		"cover all files its own acceptance criteria need",
		"must not assign criteria that depend on another task's files",
		"include existing test files (also under cmd/) whose assertions on changed output or counters become stale",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("planner prompt missing %q: %s", want, prompt)
		}
	}
}

func TestPlanRunRejectsTrailingSlashExpectedFile(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	doc := strings.Replace(plannerPlan, `"expected_files":["vibe.yaml"]`, `"expected_files":["schemas/"]`, 1)
	_, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(doc)}, plannerReq(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "not canonical") {
		t.Fatalf("expected non-canonical expected_files rejection, got %v", err)
	}
}

func TestPlannerPromptExplicitlyExcludesEqualsAndShellOperators(t *testing.T) {
	t.Parallel()
	prompt := orchestrator.BuildPlannerPrompt("prd.md", "schema.json", []string{"FR-01"}, "")
	for _, want := range []string{"without a shell", "no shell metacharacters", "=", "-count=1", "&&", "go test ./..."} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("planner prompt missing %q: %s", want, prompt)
		}
	}
}

func TestPlanRunRejectsUnexecutableVerification(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"prose instruction": strings.Replace(plannerPlan, `"verification":["go version"]`, `"verification":["Run go test and confirm it passes"]`, 1),
		"shell operators":   strings.Replace(plannerPlan, `"verification":["go version"]`, `"verification":["go test ./... && echo done"]`, 1),
		"equals flag":       strings.Replace(plannerPlan, `"verification":["go version"]`, `"verification":["go test -count=1 ./..."]`, 1),
		"non-allowlisted":   strings.Replace(plannerPlan, `"verification":["go version"]`, `"verification":["cat greeting.txt"]`, 1),
	}
	for name, doc := range cases {
		db := plannerDB(t)
		ctx := context.Background()
		_, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(doc)}, plannerReq(t.TempDir()))
		if err == nil || !strings.Contains(err.Error(), "unverifiable") {
			t.Errorf("%s: expected unverifiable-step rejection, got %v", name, err)
		}
		if name == "equals flag" && !strings.Contains(err.Error(), "shell metacharacter '='") {
			t.Errorf("equals flag rejection did not identify '=': %v", err)
		}
	}
}

func TestPlanRunRequiresRequirementIDs(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	req := plannerReq(t.TempDir())
	req.PRDMarkdown = "A PRD without any markers."
	_, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req)
	if err == nil {
		t.Fatal("expected rejection of ID-less PRD")
	}
	if _, rerr := db.GetRun(ctx, db, "run-1"); rerr != storage.ErrNotFound {
		t.Fatalf("run must not exist, got %v", rerr)
	}
}

func TestPlanRunRejectsMixedIDScheme(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	req := plannerReq(t.TempDir())
	req.PRDMarkdown = "| FR-01 | text | accept |\n| REQ-02 | text | accept |\n"
	stub := &stubRunner{outcome: okOutcome(plannerPlan)}
	_, err := orchestrator.PlanRun(ctx, db, stub, req)
	if err == nil || !strings.Contains(err.Error(), "REQ-02") {
		t.Fatalf("expected fail-closed rejection naming the stray ID, got %v", err)
	}
	if stub.calls != 0 {
		t.Fatalf("stray IDs must be rejected before any agent call, got %d", stub.calls)
	}
	if _, rerr := db.GetRun(ctx, db, "run-1"); rerr != storage.ErrNotFound {
		t.Fatalf("run must not exist, got %v", rerr)
	}
}

func TestPlanRunRequiresCreated(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	stub := &stubRunner{outcome: okOutcome(plannerPlan)}
	if _, err := orchestrator.PlanRun(ctx, db, stub, plannerReq(t.TempDir())); err != nil {
		t.Fatal(err)
	}
	// A second planning attempt on the same run is rejected.
	if _, err := orchestrator.PlanRun(ctx, db, stub, plannerReq(t.TempDir())); err == nil {
		t.Fatal("expected rejection of second planning")
	}
	if stub.calls != 1 {
		t.Fatalf("agent must not run twice, calls=%d", stub.calls)
	}
}

func TestPlanRunFakeEndToEnd(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "fakecli")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, "./internal/opencode/testdata/fakecli")
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fakecli: %v\n%s", err, out)
	}
	db := plannerDB(t)
	ctx := context.Background()
	runDir := t.TempDir()
	req := plannerReq(runDir)
	req.Executable = bin
	req.Env = append(req.Env, "FAKECLI_MODE=ok", "FAKECLI_TEXT="+plannerPlan)
	runner := opencode.FuncRunner(opencode.Run)
	res, err := orchestrator.PlanRun(ctx, db, runner, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Order) != 2 || res.ApprovalID == "" {
		t.Fatalf("e2e result: %+v", res)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "awaiting_plan_approval" {
		t.Fatalf("e2e run: %+v %v", run, err)
	}
}

var errBoom = errSentinelPlan("boom")

type errSentinelPlan string

func (e errSentinelPlan) Error() string { return string(e) }

func TestPlanRunCanonicalText(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	prd := "| FR-01 | P0 | Canonical setup wording | init green |\n| FR-02 | P0 | Canonical snapshot wording | hash stored |\n"
	plan := strings.Replace(plannerPlan, `"text":"Guided setup"`, `"text":"Paraphrased setup"`, 1)
	plan = strings.Replace(plan, `"text":"Snapshots"`, `"text":"Paraphrased snapshot"`, 1)
	req := plannerReq(t.TempDir())
	req.PRDMarkdown = prd
	if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plan)}, req); err != nil {
		t.Fatal(err)
	}
	var text string
	err := db.QueryRowContext(ctx,
		`SELECT text FROM requirements WHERE run_id = 'run-1' AND id = 'FR-01'`).Scan(&text)
	if err != nil || text != "Canonical setup wording" {
		t.Fatalf("stored text: %q %v", text, err)
	}
}

func TestPlanRunSnapshotImmutable(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	runDir := t.TempDir()
	stub := &stubRunner{outcome: okOutcome(plannerPlan)}
	if _, err := orchestrator.PlanRun(ctx, db, stub, plannerReq(runDir)); err != nil {
		t.Fatal(err)
	}
	other := strings.Replace(plannerPRD, "Guided setup", "Something else", 1)
	req := plannerReq(runDir)
	req.PRDMarkdown = other
	if _, err := orchestrator.PlanRun(ctx, db, stub, req); err == nil {
		t.Fatal("expected rejection of a different PRD")
	}
	data, err := os.ReadFile(filepath.Join(runDir, "prd.md"))
	if err != nil || string(data) != plannerPRD {
		t.Fatalf("snapshot overwritten: %q %v", data, err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "awaiting_plan_approval" {
		t.Fatalf("run changed: %+v %v", run, err)
	}
}

type cancelStub struct {
	cancel func()
	err    error
}

func (s *cancelStub) Run(ctx context.Context, _ opencode.RunConfig) (opencode.Outcome, error) {
	s.cancel()
	return opencode.Outcome{}, s.err
}

func TestPlanRunCancelledContextStaysReplannable(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	runDir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	stub := &cancelStub{cancel: cancel, err: errors.New("agent down")}
	_, err := orchestrator.PlanRun(ctx, db, stub, plannerReq(runDir))
	if err == nil || !strings.Contains(err.Error(), "agent down") {
		t.Fatalf("expected agent error, got %v", err)
	}
	run, rerr := db.GetRun(context.Background(), db, "run-1")
	if rerr != nil || run.Status != "created" {
		t.Fatalf("run not replannable after cancel: %+v %v", run, rerr)
	}
}

func TestApprovePlanBindingMismatch(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, plannerReq(t.TempDir())); err != nil {
		t.Fatal(err)
	}
	other := storage.Approval{
		ID: "ap-foreign", RunID: "run-1", Kind: "plan_approval",
		Payload: `{"plan_version_id":"plan-other"}`, Risk: "scope",
		ExpiresAt: "2100-01-01T00:00:00Z",
	}
	if err := db.CreateApproval(ctx, db, other); err != nil {
		t.Fatal(err)
	}
	err := orchestrator.ApprovePlan(ctx, db, testClock(), "run-1", "ap-foreign", "owner", true, "x", "c")
	if err == nil || !strings.Contains(err.Error(), "plan version") {
		t.Fatalf("expected version binding rejection, got %v", err)
	}
}

func TestApprovePlanExpiryBlocks(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "awaiting_plan_approval", "h", "p"); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, "run-1", "awaiting_plan_approval", "pv-1", ""); err != nil {
			return err
		}
		return db.CreateApproval(ctx, conn, storage.Approval{
			ID: "ap-old", RunID: "run-1", Kind: "plan_approval",
			Payload: `{"plan_version_id":"pv-1"}`, Risk: "scope",
			ExpiresAt: "2020-01-01T00:00:00Z",
		})
	}); err != nil {
		t.Fatal(err)
	}
	err := orchestrator.ApprovePlan(ctx, db, testClock(), "run-1", "ap-old", "owner", true, "late", "c")
	if err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expected expiry rejection, got %v", err)
	}
	run, rerr := db.GetRun(ctx, db, "run-1")
	if rerr != nil || run.Status != "blocked" {
		t.Fatalf("run not blocked: %+v %v", run, rerr)
	}
	appr, aerr := db.GetApproval(ctx, db, "ap-old")
	if aerr != nil || appr.Status != "expired" {
		t.Fatalf("approval not expired: %+v %v", appr, aerr)
	}
}

func TestPlanRunRelativeRunDir(t *testing.T) {
	// No t.Parallel: this test changes the process working directory.
	base := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(base); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(cwd) }()

	db := plannerDB(t)
	ctx := context.Background()
	stub := &stubRunner{outcome: okOutcome(plannerPlan)}
	req := plannerReq(filepath.Join("runs", "rel"))
	// plannerReq resolved the workspace root after the chdir below, so
	// point the schema at the real repo file explicitly: containSchema
	// actually reads it now (previously it was only a prompt string).
	repo, err := filepath.Abs(filepath.Join(cwd, "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	req.SchemaRef = filepath.Join(repo, "internal", "contracts", "schema", "plan.schema.json")
	if _, err := orchestrator.PlanRun(ctx, db, stub, req); err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(stub.last.Message) && !strings.Contains(stub.last.Message, base) {
		t.Fatalf("agent message must reference absolute prompt path: %q", stub.last.Message)
	}
	abs, _ := filepath.Abs(filepath.Join("runs", "rel", "prompts", "plan.md"))
	if _, err := os.Stat(abs); err != nil {
		t.Fatalf("prompt file missing at %s: %v", abs, err)
	}
}

func TestPlanRunAdoptsLegacyRunWithoutHash(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, "run-1", "created", "", "prd.md")
	}); err != nil {
		t.Fatal(err)
	}
	req := plannerReq(t.TempDir())
	if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req); err != nil {
		t.Fatalf("legacy run without hash must be adopted: %v", err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.PRDHash == "" {
		t.Fatalf("hash not adopted: %+v %v", run, err)
	}
}

func TestPlanStoresCanonicalText(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	prd := "| FR-01 | P0 | Canonical setup wording | init green |\n| FR-02 | P0 | Canonical snapshot wording | hash stored |\n"
	plan := strings.Replace(plannerPlan, `"text":"Guided setup"`, `"text":"Paraphrased setup"`, 1)
	req := plannerReq(t.TempDir())
	req.PRDMarkdown = prd
	res, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plan)}, req)
	if err != nil {
		t.Fatal(err)
	}
	pv, err := db.GetPlanVersion(ctx, db, "run-1", res.Version)
	if err != nil {
		t.Fatal(err)
	}
	var stored struct {
		Requirements []struct {
			ID   string `json:"id"`
			Text string `json:"text"`
		} `json:"requirements"`
	}
	if err := jsonUnmarshal([]byte(pv.PlanJSON), &stored); err != nil {
		t.Fatal(err)
	}
	if len(stored.Requirements) != 2 || stored.Requirements[0].Text != "Canonical setup wording" {
		t.Fatalf("plan version must store canonical text: %+v", stored.Requirements)
	}
}

func TestLatestPlan(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	if _, _, _, err := orchestrator.LatestPlan(ctx, db, "run-1"); err == nil {
		t.Fatal("expected error with no plan versions")
	}
	req := plannerReq(t.TempDir())
	res, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req)
	if err != nil {
		t.Fatal(err)
	}
	plan, id, version, err := orchestrator.LatestPlan(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if version != 1 || id != res.PlanVersionID || len(plan.Tasks) != 2 {
		t.Fatalf("latest: %v %s %d", plan, id, version)
	}
}

func TestRequestReplan(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	newPlan := func() string {
		p := strings.ReplaceAll(plannerPlan, `"id":"t1"`, `"id":"a1"`)
		return strings.Replace(p, `"depends_on":["t1"]`, `"depends_on":["a1"]`, 1)
	}
	t.Run("happy path versions and namespaces", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		runDir := t.TempDir()
		req := plannerReq(runDir)
		if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req); err != nil {
			t.Fatal(err)
		}
		// Simulate a failure that blocks the run before the replan.
		if err := orchestrator.ApplyRunTransition(ctx, db, "run-1", orchestrator.RunBlocked, "", "",
			"test", "run.blocked", `{"reason":"test"}`, "corr"); err != nil {
			t.Fatal(err)
		}
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.UpdateTaskStatus(ctx, conn, runtimeID("run-1", 1, "t1"), "blocked", 1)
		}); err != nil {
			t.Fatal(err)
		}
		rreq := replanReq(runDir)
		res, err := orchestrator.RequestReplan(ctx, db, &stubRunner{outcome: okOutcome(newPlan())}, rreq)
		if err != nil {
			t.Fatalf("replan failed: %v", err)
		}
		if res.Version != 2 {
			t.Fatalf("expected plan version 2, got %+v", res)
		}
		tasks, err := db.ListTasks(ctx, db, "run-1")
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, tk := range tasks {
			if seen[tk.ID] {
				t.Fatalf("duplicate task id after replan: %s", tk.ID)
			}
			seen[tk.ID] = true
		}
		if !seen[runtimeID("run-1", 2, "a1")] || !seen[runtimeID("run-1", 1, "t1")] {
			t.Fatalf("expected namespaced v2 tasks plus v1 history, got %v", seen)
		}
		run, err := db.GetRun(ctx, db, "run-1")
		if err != nil || run.Status != "awaiting_plan_approval" {
			t.Fatalf("run: %+v %v", run, err)
		}
	})
	t.Run("requires blocked", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		req := plannerReq(t.TempDir())
		if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req); err != nil {
			t.Fatal(err)
		}
		if _, err := orchestrator.RequestReplan(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, replanReq(req.RunDir)); err == nil {
			t.Fatal("expected rejection: run is not blocked")
		}
	})
	t.Run("budget exhausted", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		runDir := t.TempDir()
		req := plannerReq(runDir)
		if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req); err != nil {
			t.Fatal(err)
		}
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.UpdateRun(ctx, conn, "run-1", "blocked", "", "")
		}); err != nil {
			t.Fatal(err)
		}
		rreq := replanReq(runDir)
		rreq.MaxReplans = 0
		if _, err := orchestrator.RequestReplan(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, rreq); err == nil {
			t.Fatal("expected replan budget rejection")
		}
	})
	t.Run("persisted replan cap cannot be raised by caller", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		runDir := t.TempDir()
		if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, plannerReq(runDir)); err != nil {
			t.Fatal(err)
		}
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-1", MaxReplans: 1}); err != nil {
				return err
			}
			if err := db.CreatePlanVersion(ctx, conn, "pv-2", "run-1", 2, samplePlanForTransition()); err != nil {
				return err
			}
			return db.UpdateRun(ctx, conn, "run-1", "blocked", "pv-2", "")
		}); err != nil {
			t.Fatal(err)
		}
		req := replanReq(runDir)
		req.MaxReplans = 10
		if _, err := orchestrator.RequestReplan(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req); err == nil || !strings.Contains(err.Error(), "replan budget exhausted") {
			t.Fatalf("expected persisted replan cap, got %v", err)
		}
	})
	t.Run("zero persisted replans forbids replan", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		runDir := t.TempDir()
		if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, plannerReq(runDir)); err != nil {
			t.Fatal(err)
		}
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-1", MaxReplans: 0}); err != nil {
				return err
			}
			return db.UpdateRun(ctx, conn, "run-1", "blocked", "", "")
		}); err != nil {
			t.Fatal(err)
		}
		req := replanReq(runDir)
		req.MaxReplans = 10
		if _, err := orchestrator.RequestReplan(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req); err == nil || !strings.Contains(err.Error(), "replan budget exhausted") {
			t.Fatalf("zero replan cap was bypassed: %v", err)
		}
	})
	t.Run("changed PRD rejected", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		runDir := t.TempDir()
		req := plannerReq(runDir)
		if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req); err != nil {
			t.Fatal(err)
		}
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.UpdateRun(ctx, conn, "run-1", "blocked", "", "")
		}); err != nil {
			t.Fatal(err)
		}
		rreq := replanReq(runDir)
		rreq.PRDMarkdown = "| FR-01 | X | Changed | y |\n| FR-02 | X | Changed | y |\n"
		if _, err := orchestrator.RequestReplan(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, rreq); err == nil {
			t.Fatal("expected rejection of changed PRD on replan")
		}
	})
}

func TestPlanRunAcceptedPlanScalesOwnerAttemptAllowance(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := plannerDB(t)
	runDir := t.TempDir()
	req := plannerReq(runDir)
	req.MaxAttempts = 1
	req.BudgetLimits = &orchestrator.Limits{
		MaxAttempts: 2, MaxReplans: 1, MaxWallSeconds: 3600,
		MaxInputTokens: 1234, MaxOutputTokens: 567, MaxCostUSD: 3.21, RecoveryReserveUSD: 0.20,
	}
	if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(`{"schema_version":1,"requirements":[{"id":"FR-01","text":"A","acceptance_criteria":"a"},{"id":"FR-02","text":"B","acceptance_criteria":"b"}],"tasks":[{"id":"t1","title":"One","description":"d","depends_on":[],"requirement_ids":["FR-01"],"acceptance_criteria":["a"],"expected_files":["f1"],"verification":["go version"]},{"id":"t2","title":"Two","description":"d","depends_on":["t1"],"requirement_ids":["FR-02"],"acceptance_criteria":["a"],"expected_files":["f2"],"verification":["go version"]},{"id":"t3","title":"Three","description":"d","depends_on":["t2"],"requirement_ids":["FR-01","FR-02"],"acceptance_criteria":["a"],"expected_files":["f3"],"verification":["go version"]}],"risks":[],"open_questions":[]}`)}, req); err != nil {
		t.Fatal(err)
	}
	budget, err := db.GetBudget(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if budget.MaxAttempts != 6 {
		t.Fatalf("accepted plan must use owner per-task allowance x tasks (2 x 3 = 6): %+v", budget)
	}
	if budget.MaxInputTokens != 1234 || budget.MaxOutputTokens != 567 || budget.MaxCostUSD != 3.21 || budget.RecoveryReserveUSD != 0.20 || budget.MaxWallSeconds != 3600 {
		t.Fatalf("owner caps not persisted before planning: %+v", budget)
	}
}

func TestRequestReplanRaisesAttemptCap(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := plannerDB(t)
	runDir := t.TempDir()
	plan3 := `{"schema_version":1,"requirements":[{"id":"FR-01","text":"A","acceptance_criteria":"a"},{"id":"FR-02","text":"B","acceptance_criteria":"b"}],"tasks":[{"id":"t1","title":"One","description":"d","depends_on":[],"requirement_ids":["FR-01"],"acceptance_criteria":["a"],"expected_files":["f1"],"verification":["go version"]},{"id":"t2","title":"Two","description":"d","depends_on":["t1"],"requirement_ids":["FR-02"],"acceptance_criteria":["a"],"expected_files":["f2"],"verification":["go version"]},{"id":"t3","title":"Three","description":"d","depends_on":["t2"],"requirement_ids":["FR-01","FR-02"],"acceptance_criteria":["a"],"expected_files":["f3"],"verification":["go version"]}],"risks":[],"open_questions":[]}`
	plan1 := `{"schema_version":1,"requirements":[{"id":"FR-01","text":"A","acceptance_criteria":"a"},{"id":"FR-02","text":"B","acceptance_criteria":"b"}],"tasks":[{"id":"solo","title":"Solo","description":"d","depends_on":[],"requirement_ids":["FR-01","FR-02"],"acceptance_criteria":["a"],"expected_files":["f1"],"verification":["go version"]}],"risks":[],"open_questions":[]}`
	req := plannerReq(runDir)
	req.MaxAttempts = 3
	if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req); err != nil {
		t.Fatal(err)
	}
	// Simulate the StartRun budget: 2 initial tasks * 3 attempts each.
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-1", MaxAttempts: 6, MaxReplans: 3, MaxWallSeconds: 3600}); err != nil {
			return err
		}
		return db.UpdateRun(ctx, conn, "run-1", "blocked", "", "")
	}); err != nil {
		t.Fatal(err)
	}
	rreq := replanReq(runDir)
	rreq.MaxAttempts = 3
	rreq.MaxReplans = 3
	res, err := orchestrator.RequestReplan(ctx, db, &stubRunner{outcome: okOutcome(plan3)}, rreq)
	if err != nil {
		t.Fatalf("replan with bigger plan failed: %v", err)
	}
	if res.Version != 2 {
		t.Fatalf("expected plan version 2, got %+v", res)
	}
	b, err := db.GetBudget(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if b.MaxAttempts != 9 {
		t.Fatalf("replan must raise the cap to per-task*new tasks: %+v", b)
	}
	// A shrinking replan must not lower the cap.
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, "run-1")
		if err != nil {
			return err
		}
		return db.UpdateRun(ctx, conn, "run-1", "blocked", run.PlanVersionID, "")
	}); err != nil {
		t.Fatal(err)
	}
	rreq2 := replanReq(runDir)
	rreq2.MaxAttempts = 3
	rreq2.MaxReplans = 3
	if _, err := orchestrator.RequestReplan(ctx, db, &stubRunner{outcome: okOutcome(plan1)}, rreq2); err != nil {
		t.Fatalf("shrinking replan failed: %v", err)
	}
	b, err = db.GetBudget(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if b.MaxAttempts != 9 {
		t.Fatalf("replan must never lower the cap: %+v", b)
	}
}

func replanReq(runDir string) orchestrator.ReplanRequest {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		panic(err)
	}
	return orchestrator.ReplanRequest{
		RunID:         "run-1",
		PRDMarkdown:   plannerPRD,
		RunDir:        runDir,
		WorkspaceRoot: root,
		Agent:         "architect",
		Model:         "test/model",
		Executable:    "fake-opencode",
		CLIVersion:    "9.9.9",
		SchemaRef:     "internal/contracts/schema/plan.schema.json",
		Timeout:       time.Minute,
		MaxReplans:    3,
		Reason:        "test replan",
		CorrelationID: "corr-replan",
	}
}

// The attempt cap is a budget for work not yet done. A replan that keeps
// the same shape used to raise nothing, so a run that had already spent
// its cap could never execute the replanned tasks.
func TestReplanRaisesAttemptCapOnTopOfSpentAttempts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := plannerDB(t)
	runDir := t.TempDir()
	req := plannerReq(runDir)
	req.MaxAttempts = 3
	if _, err := orchestrator.PlanRun(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, req); err != nil {
		t.Fatal(err)
	}
	// The StartRun budget for the initial two-task plan.
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-1", MaxAttempts: 6, MaxReplans: 3, MaxWallSeconds: 3600}); err != nil {
			return err
		}
		return db.UpdateRun(ctx, conn, "run-1", "blocked", "", "")
	}); err != nil {
		t.Fatal(err)
	}
	tasks, err := db.ListTasks(ctx, db, "run-1")
	if err != nil || len(tasks) != 2 {
		t.Fatalf("list tasks: %v (%d tasks)", err, len(tasks))
	}
	// Four attempts already spent, two per task.
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		for i := 0; i < 4; i++ {
			if _, err := conn.ExecContext(ctx,
				`INSERT INTO attempts(id, run_id, task_id, n, status, lease_token, started_at) VALUES (?,?,?,?,?,?,?)`,
				fmt.Sprintf("att-%d", i), "run-1", tasks[i%2].ID, i/2+1, "failed", 1,
				"2026-01-01T00:00:00Z"); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	rreq := replanReq(runDir)
	rreq.MaxAttempts = 3
	rreq.MaxReplans = 3
	if _, err := orchestrator.RequestReplan(ctx, db, &stubRunner{outcome: okOutcome(plannerPlan)}, rreq); err != nil {
		t.Fatal(err)
	}
	b, err := db.GetBudget(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if b.MaxAttempts != 10 {
		t.Fatalf("replan must grant its allowance on top of spent attempts (4+6=10): %+v", b)
	}
}

// TestPlannerPromptsRequireTaskGreenCompatibilityAndCLIRouter pins I195 and
// the R58 P2/P3/P4 blockers: every task must stay green with only its own
// expected_files (including stale cmd/e2e tests and existing callers), and
// CLI tasks must respect the real router/global flags and test through it.
func TestPlannerPromptsRequireTaskGreenCompatibilityAndCLIRouter(t *testing.T) {
	full := orchestrator.BuildPlannerPrompt("prd.md", "schema.json", []string{"FR-01"}, "")
	outline := orchestrator.BuildPlanOutlinePrompt("prd.md", "schema.outline.json", []string{"FR-01"}, "")
	details := orchestrator.BuildPlanDetailsPrompt("prd.md", "schema.details.json", "outline.json", []string{"t1"}, "")
	for name, prompt := range map[string]string{"full": full, "outline": outline} {
		for _, want := range []string{
			"Every task must keep the full repository build and tests green using only its own expected_files",
			"search the repository for and include every existing caller and test (including unit, CLI-entry and end-to-end tests)",
			"preserve the legacy behavior until the task that updates those callers",
			"inspect the real router and global flag parser",
			"never reuse an option the parser consumes before command dispatch",
			"include router or entry files in expected_files when they must change",
			"cover CLI behavior through the real router",
			"serialize the service critical section from lookup through mutation (mutex or single atomic repository operation)",
			"include a mock-only concurrent test",
			"require the literal in the actual error text or output",
			"require correct resolved file paths and helper parameter meaning",
			"preserve legacy inputs until the later caller-update task",
			"never assign strict rejection to an earlier store task while existing callers or tests outside its expected_files still send legacy inputs",
		} {
			if !strings.Contains(prompt, want) {
				t.Fatalf("%s planner prompt missing %q:\n%s", name, want, prompt)
			}
		}
	}
	for _, want := range []string{
		"Acceptance criteria must keep all existing repository tests green using only that task's outline expected_files",
		"never require a shared store/API contract change that breaks existing callers or tests unless those caller/test files are in the same task's expected_files",
		"CLI criteria must be exercised through the real router, not only a locally constructed FlagSet",
		"closing each resource once",
		"Each criterion must be enforceable at the layer that owns the state",
		"validate the invariant and state transitions before delegating or persisting",
		"mock-only self-contained tests",
		"require the service critical section from lookup through mutation to be serialized (mutex or single atomic repository operation) with a mock-only concurrent test",
		"an unsynchronized read-then-write is not acceptable",
		"must require that literal in the actual error text or output and a real-router assertion",
		"criteria using existing helpers must require correct resolved file paths and helper parameter meaning",
		"preserve legacy inputs until the later caller-update task",
		"never assign strict rejection to an earlier store task while existing callers or tests outside its expected_files still send legacy inputs",
	} {
		if !strings.Contains(details, want) {
			t.Fatalf("detail planner prompt missing %q:\n%s", want, details)
		}
	}
	for name, prompt := range map[string]string{"full": full, "outline": outline, "details": details} {
		lower := strings.ToLower(prompt)
		for _, forbidden := range []string{"gostock", "parent-stock", "duplicate_input", "reservation"} {
			if strings.Contains(lower, forbidden) {
				t.Fatalf("%s planner prompt contaminated by project domain term %q", name, forbidden)
			}
		}
	}
}
