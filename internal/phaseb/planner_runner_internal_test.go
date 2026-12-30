package phaseb

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func TestValidateAcceptsAgenticPlannerConfig(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.Plan = nil
	cfg.PlannerAgent = "plan"
	cfg.PlannerModel = "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if err := cfg.Validate(); err != nil {
		t.Fatalf("agentic config rejected: %v", err)
	}
	cfg.PlannerAgent = "build"
	if err := cfg.Validate(); err == nil {
		t.Fatal("writer agent accepted as planner")
	}
	cfg.PlannerAgent = "plan"
	cfg.Plan = &contracts.Plan{SchemaVersion: contracts.SchemaVersion}
	if err := cfg.Validate(); err == nil {
		t.Fatal("dual plan source accepted")
	}
}

func TestSeedAgenticPlanUsesIsolatedRunner(t *testing.T) {
	cfg, helper := fixture(t)
	plan := contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-01", Text: "app", AcceptanceCriteria: "app"}},
		Tasks: []contracts.PlanTask{{
			ID: "t1", Title: "A", Description: "do A", DependsOn: []string{},
			RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"A"},
			ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"},
		}},
		Risks: []string{}, OpenQuestions: []string{},
	}
	cfg.Plan = nil
	cfg.FixturePreAuthorized = true // this is a fixture: the X plan is approved explicitly
	cfg.PlannerAgent = "plan"
	cfg.PlannerModel = "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	old := newPlannerRunner
	newPlannerRunner = func(Config, *podmanruntime.OfflineLauncher, *storage.DB, string) (orchestrator.AgentRunner, error) {
		return opencode.FuncRunner(func(context.Context, opencode.RunConfig) (opencode.Outcome, error) {
			calls++
			return opencode.Outcome{SessionID: "ses_plan_x", Result: opencode.Result{Texts: []string{string(raw)}, TerminalReason: "stop"}}, nil
		}), nil
	}
	defer func() { newPlannerRunner = old }()
	comp, err := ComposeWithCommand(context.Background(), cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	if err := comp.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("planner calls=%d, want 1", calls)
	}
	run, err := comp.DB.GetRun(context.Background(), comp.DB, cfg.RunID)
	if err != nil || run.Status != "ready" {
		t.Fatalf("run=%+v err=%v", run, err)
	}
}

func TestIsolatedPlannerFailsClosedWithoutDependencies(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.PlannerAgent = "plan"
	cfg.PlannerModel = "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if _, err := newIsolatedPlanner(cfg, nil, nil, t.TempDir()); err == nil {
		t.Fatal("planner without launcher accepted")
	}
	cfg.PlannerAgent = "build"
	if _, err := newIsolatedPlanner(cfg, nil, nil, t.TempDir()); err == nil {
		t.Fatal("writer planner accepted")
	}
}

func TestValidateReviewerConfiguration(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.ReviewerAgent = "plan"
	cfg.ReviewerModel = "vibe-fixture/review"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("read-only reviewer rejected: %v", err)
	}
	cfg.ReviewerAgent = "build"
	if err := cfg.Validate(); err == nil {
		t.Fatal("writer agent accepted as reviewer")
	}
	cfg.ReviewerAgent = "plan"
	cfg.ReviewerModel = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("reviewer without model accepted")
	}
}

func TestIsolatedReviewerFailsClosedWithoutDependencies(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.ReviewerAgent = "plan"
	cfg.ReviewerModel = "vibe-fixture/review"
	if _, err := newIsolatedReviewer(cfg, nil, nil, t.TempDir()); err == nil {
		t.Fatal("reviewer without launcher accepted")
	}
	cfg.ReviewerAgent = "build"
	if _, err := newIsolatedReviewer(cfg, nil, nil, t.TempDir()); err == nil {
		t.Fatal("writer reviewer accepted")
	}
}

func TestReviewPathArgAndStageFailClosed(t *testing.T) {
	if p, err := reviewPathArg("Read and follow the instructions in /a/b/c.md. Answer.", "instructions in "); err != nil || p != "/a/b/c.md" {
		t.Fatalf("path=%q err=%v", p, err)
	}
	if _, err := reviewPathArg("no marker here", "instructions in "); err == nil {
		t.Fatal("missing marker accepted")
	}
	if _, err := reviewPathArg("instructions in relative.md.", "instructions in "); err == nil {
		t.Fatal("relative path accepted")
	}
	cfg, _ := fixture(t)
	db, err := storage.Open(filepath.Join(cfg.Root, "review.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := copyTrusted(cfg.ReviewSchema, filepath.Join(cfg.Root, "copy.out")); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := reviewStage(context.Background(), cfg, db, "intent-nocand", cfg.runDir(), "Read and follow the instructions in "+filepath.Join(cfg.runDir(), "p.md")+". The JSON must validate against "+filepath.Join(cfg.runDir(), "s.json")+"."); err == nil {
		t.Fatal("review stage without candidate accepted")
	}
}

func TestRecordIsolatedCheckpointBindsLedger(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", source}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=f", "GIT_AUTHOR_EMAIL=f@x", "GIT_COMMITTER_NAME=f", "GIT_COMMITTER_EMAIL=f@x")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "a.txt"), []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run("add", "a.txt")
	run("commit", "-qm", "B0")
	out, err := exec.Command("git", "-C", source, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	baseline := strings.TrimSpace(string(out))
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-x", "created", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-x", "run-x", source); err != nil {
		t.Fatal(err)
	}
	if _, _, err := recordIsolatedCheckpoint(ctx, db, source, "run-x", "intent-x", baseline); err != nil {
		t.Fatalf("checkpoint: %v", err)
	}
	effects, err := db.ListExecutionEffects(ctx, "intent-x")
	if err != nil || len(effects) != 1 || effects[0].Kind != "checkpoint" || effects[0].State != "observed" {
		t.Fatalf("effects: %+v %v", effects, err)
	}
}

func TestPlannerStageExportsBaselineAndPrompt(t *testing.T) {
	ctx := context.Background()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "source")
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", source}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=f", "GIT_AUTHOR_EMAIL=f@x", "GIT_COMMITTER_NAME=f", "GIT_COMMITTER_EMAIL=f@x")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "a.txt"), []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run("add", "a.txt")
	run("commit", "-qm", "B0")
	out, err := exec.Command("git", "-C", source, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(filepath.Join(runDir, "prompts"), 0o700); err != nil {
		t.Fatal(err)
	}
	prompt := filepath.Join(runDir, "prompts", "plan.md")
	if err := os.WriteFile(prompt, []byte("plan"), 0o600); err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(dir, "stages", "intent-p")
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-p", "created", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-p", "run-p", source); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Root: dir, RunID: "run-p", Source: source, Stages: filepath.Join(dir, "stages"), Baseline: strings.TrimSpace(string(out))}
	msg := "Read and follow the instructions in " + prompt + ". Answer."
	got, err := plannerStage(ctx, cfg, db, "intent-p", stage, msg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "/workspace/.vibe-run/prompts/plan.md") {
		t.Fatalf("message not rewritten: %q", got)
	}
	if _, err := os.Stat(filepath.Join(stage, ".vibe-run", "prompts", "plan.md")); err != nil {
		t.Fatalf("prompt not staged: %v", err)
	}
	if _, err := os.Stat(filepath.Join(stage, "a.txt")); err != nil {
		t.Fatalf("baseline not exported: %v", err)
	}
	t.Run("R23 compact outline excludes source and previous artifacts", func(t *testing.T) {
		cfg := cfg
		cfg.RunID = "run-index"
		if err := db.CreateRun(ctx, db, cfg.RunID, "created", "h", "prd"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.PrepareExecutionIntent(ctx, "intent-index", cfg.RunID, filepath.Join(dir, "index-workspace")); err != nil {
			t.Fatal(err)
		}
		dest := filepath.Join(dir, "stages", "intent-index")
		const name = "prompts/compact-plan.outline.md"
		const schema = "schema.plan-outline.schema.json"
		for _, rel := range []string{name, schema, "prd.md"} {
			if err := os.WriteFile(filepath.Join(runDir, rel), []byte(runDir+"/prd.md"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		msg := orchestrator.PromptMessage(filepath.Join(runDir, name), filepath.Join(runDir, schema))
		got, err := plannerStage(ctx, cfg, db, "intent-index", dest, msg)
		if err != nil || strings.Contains(got, runDir) {
			t.Fatalf("stage %q: %v", got, err)
		}
		for _, rel := range []string{"a.txt", ".vibe-run/prompts/plan.md"} {
			if _, err := os.Lstat(filepath.Join(dest, rel)); !os.IsNotExist(err) {
				t.Fatalf("unexpected %s", rel)
			}
		}
		var paths []string
		raw, err := os.ReadFile(filepath.Join(dest, "baseline-paths.json"))
		if err != nil || json.Unmarshal(raw, &paths) != nil || len(paths) != 1 || paths[0] != "a.txt" {
			t.Fatalf("index %q %v", raw, err)
		}
		for _, rel := range []string{name, schema, "prd.md"} {
			raw, err := os.ReadFile(filepath.Join(dest, ".vibe-run", rel))
			if err != nil || string(raw) != "/workspace/.vibe-run/prd.md" {
				t.Fatalf("artifact %q %v", raw, err)
			}
		}
	})
	// An existing destination and an unknown intent both fail closed.
	if _, err := plannerStage(ctx, cfg, db, "intent-p", stage, msg); err == nil {
		t.Fatal("existing stage accepted")
	}
	if _, err := plannerStage(ctx, cfg, db, "missing-intent", filepath.Join(dir, "stages", "missing"), msg); err == nil {
		t.Fatal("unknown intent accepted")
	}
}

func TestGuestToHostMapsFenceOnly(t *testing.T) {
	if got, err := guestToHost("/root", "/fence/source"); err != nil || got != "/root/source" {
		t.Fatalf("map: %q %v", got, err)
	}
	if got, err := guestToHost("/root", "/root/source"); err != nil || got != "/root/source" {
		t.Fatalf("host passthrough: %q %v", got, err)
	}
	for _, bad := range []string{"/fence", "/fence/../x", "/fence/a/../.."} {
		if _, err := guestToHost("/root", bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

// The read-only closing sequence must leave the domain admissible: settle as
// reconciled (worker protocol), bind the result, then complete. Between settle
// and complete a new intent is refused, which pins the ordering.
func TestReadOnlyCompletionDoesNotQuarantineTheDomain(t *testing.T) {
	ctx := context.Background()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "source")
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", source}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=f", "GIT_AUTHOR_EMAIL=f@x", "GIT_COMMITTER_NAME=f", "GIT_COMMITTER_EMAIL=f@x")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "a.txt"), []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run("add", "a.txt")
	run("commit", "-qm", "B0")
	raw, err := exec.Command("git", "-C", source, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	baseline := strings.TrimSpace(string(raw))
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-q", "created", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-ro", "run-q", source); err != nil {
		t.Fatal(err)
	}
	ref, commit, err := recordIsolatedCheckpoint(ctx, db, source, "run-q", "intent-ro", baseline)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, "intent-ro", 2); err != nil {
		t.Fatal(err)
	}
	evidence := strings.Repeat("a", 64)
	if _, err := db.SettleExecutionIntent(ctx, "intent-ro", 3, "authorized", "reconciled", evidence); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-next", "run-q", source); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("uncompleted reconciled intent must block admission: %v", err)
	}
	result := storage.ExecutionResult{IntentID: "intent-ro", CandidateRef: ref, CandidateCommit: commit, OutputHash: evidence, Evidence: evidence}
	if err := db.BindExecutionResult(ctx, result); err != nil {
		t.Fatalf("bind: %v", err)
	}
	if err := db.CompleteVerifiedExecutionResult(ctx, result, 4); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-next", "run-q", source); err != nil {
		t.Fatalf("domain must admit after a completed read-only intent: %v", err)
	}
}

func TestVerifyRoleOutputRejectsInvalidContracts(t *testing.T) {
	full := orchestrator.PromptMessage("/run/plan.md", "/run/schema.plan.schema.json")
	outline := orchestrator.PromptMessage("/run/plan.outline.md", "/run/schema.plan-outline.schema.json")
	details := orchestrator.PromptMessage("/run/plan.tasks-1.md", "/run/schema.plan-details.schema.json")
	for _, pair := range [][2]string{{full, syntheticPlanDetailsJSONForTest}, {details, syntheticPlanJSONForTest}, {outline, syntheticPlanDetailsJSONForTest}, {"", syntheticPlanJSONForTest}} {
		if verifyRoleOutput(podmanruntime.ReadOnlyPlanner, pair[0], pair[1]) == nil {
			t.Fatal("wrong stage accepted")
		}
	}
	bad := strings.Replace(syntheticPlanDetailsJSONForTest, "do it", strings.Repeat("x", 513), 1)
	if err := verifyRoleOutput(podmanruntime.ReadOnlyPlanner, details, bad); err == nil || !strings.Contains(err.Error(), "/tasks/0/description") || strings.Contains(err.Error(), "missing property 'requirements'") {
		t.Fatalf("wrong details diagnostic: %v", err)
	}
	if err := verifyRoleOutput(podmanruntime.ReadOnlyPlanner, full, `{"schema_version":1}`); err == nil {
		t.Fatal("invalid plan accepted")
	}
	if err := verifyRoleOutput(podmanruntime.ReadOnlyReviewer, "", `{}`); err == nil {
		t.Fatal("invalid review accepted")
	}
	if err := verifyRoleOutput("other", "", "{}"); err == nil {
		t.Fatal("unknown role accepted")
	}
	if err := verifyRoleOutput(podmanruntime.ReadOnlyPlanner, full, syntheticPlanJSONForTest); err != nil {
		t.Fatalf("valid plan rejected: %v", err)
	}
	if err := verifyRoleOutput(podmanruntime.ReadOnlyPlanner, outline, syntheticPlanOutlineJSONForTest); err != nil {
		t.Fatalf("valid plan outline rejected: %v", err)
	}
	if err := verifyRoleOutput(podmanruntime.ReadOnlyPlanner, details, syntheticPlanDetailsJSONForTest); err != nil {
		t.Fatalf("valid plan details rejected: %v", err)
	}
}

const syntheticPlanOutlineJSONForTest = `{"schema_version":1,"tasks":[{"id":"t1","title":"T","depends_on":[],"requirement_ids":["FR-01"],"expected_files":["a.txt"],"verification":["./scripts/check"]}]}`

const syntheticPlanDetailsJSONForTest = `{"schema_version":1,"tasks":[{"id":"t1","description":"do it","acceptance_criteria":["works"]}]}`

const syntheticPlanJSONForTest = `{"schema_version":1,"requirements":[{"id":"FR-01","text":"t","acceptance_criteria":"a"}],"tasks":[{"id":"t1","title":"T","description":"d","depends_on":[],"requirement_ids":["FR-01"],"acceptance_criteria":["a"],"expected_files":["a.txt"],"verification":["./scripts/check"]}],"risks":[],"open_questions":[]}`

func TestReviewStageExportsCandidateAndPrompt(t *testing.T) {
	ctx := context.Background()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "source")
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", source}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=f", "GIT_AUTHOR_EMAIL=f@x", "GIT_COMMITTER_NAME=f", "GIT_COMMITTER_EMAIL=f@x")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "a.txt"), []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run("add", "a.txt")
	run("commit", "-qm", "B0")
	baseline := run("rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(source, "b.txt"), []byte("b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run("add", "b.txt")
	run("commit", "-qm", "B1")
	candidate := run("rev-parse", "HEAD")
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-r", "created", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-dev", "run-r", source); err != nil {
		t.Fatal(err)
	}
	ref, _, err := recordIsolatedCheckpoint(ctx, db, source, "run-r", "intent-dev", baseline)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, "intent-dev", 2); err != nil {
		t.Fatal(err)
	}
	evidence := strings.Repeat("b", 64)
	if _, err := db.SettleExecutionIntent(ctx, "intent-dev", 3, "authorized", "reconciled", evidence); err != nil {
		t.Fatal(err)
	}
	result := storage.ExecutionResult{IntentID: "intent-dev", CandidateRef: ref, CandidateCommit: candidate, OutputHash: evidence, Evidence: evidence}
	if err := db.BindExecutionResult(ctx, result); err != nil {
		t.Fatal(err)
	}
	if err := db.CompleteVerifiedExecutionResult(ctx, result, 4); err != nil {
		t.Fatal(err)
	}
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(filepath.Join(runDir, "prompts"), 0o700); err != nil {
		t.Fatal(err)
	}
	prompt := filepath.Join(runDir, "prompts", "review.md")
	schema := filepath.Join(runDir, "review.schema.json")
	if err := os.WriteFile(prompt, []byte("review"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(schema, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-ro", "run-r", source); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Root: dir, RunID: "run-r", Source: source, Stages: filepath.Join(dir, "stages"), Baseline: baseline}
	stage := filepath.Join(dir, "stages", "review")
	msg := "Read and follow the instructions in " + prompt + ". The JSON must validate against " + schema + "."
	got, candRef, candCommit, err := reviewStage(ctx, cfg, db, "intent-ro", stage, msg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "/workspace/.vibe-review/instructions.md") {
		t.Fatalf("message not rewritten: %q", got)
	}
	if _, err := os.Stat(filepath.Join(stage, ".vibe-review", "instructions.md")); err != nil {
		t.Fatalf("prompt not staged: %v", err)
	}
	if !strings.Contains(got, "/workspace/.vibe-review/review.schema.json") || strings.Contains(got, schema) {
		t.Fatalf("schema path not rewritten: %q", got)
	}
	if _, err := os.Stat(filepath.Join(stage, ".vibe-review", "review.schema.json")); err != nil {
		t.Fatalf("schema not staged: %v", err)
	}
	if _, err := os.Stat(filepath.Join(stage, "b.txt")); err != nil {
		t.Fatalf("candidate not exported: %v", err)
	}
	if candRef != ref || candCommit != candidate {
		t.Fatalf("candidate identity: %q %q", candRef, candCommit)
	}
}

func TestSecondAttemptReviewUsesReviewedCandidateParentBaseline(t *testing.T) {
	ctx := context.Background()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "source")
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	runGit := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", source}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=f", "GIT_AUTHOR_EMAIL=f@x", "GIT_COMMITTER_NAME=f", "GIT_COMMITTER_EMAIL=f@x")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "a.txt"), []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit("add", "a.txt")
	runGit("commit", "-qm", "B0")
	baseline := runGit("rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(source, "a.txt"), []byte("a1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit("add", "a.txt")
	runGit("commit", "-qm", "E1")
	cand1 := runGit("rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(source, "a.txt"), []byte("a2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit("add", "a.txt")
	runGit("commit", "-qm", "E2")
	cand2 := runGit("rev-parse", "HEAD")
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-r2", "created", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	bind := func(intentID, candidate, base string) {
		if _, err := db.PrepareExecutionIntent(ctx, intentID, "run-r2", source); err != nil {
			t.Fatal(err)
		}
		ref, _, err := recordIsolatedCheckpoint(ctx, db, source, "run-r2", intentID, base)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.AuthorizeExecutionIntent(ctx, intentID, 2); err != nil {
			t.Fatal(err)
		}
		evidence := strings.Repeat("b", 64)
		if _, err := db.SettleExecutionIntent(ctx, intentID, 3, "authorized", "reconciled", evidence); err != nil {
			t.Fatal(err)
		}
		result := storage.ExecutionResult{IntentID: intentID, CandidateRef: ref, CandidateCommit: candidate, OutputHash: evidence, Evidence: evidence}
		if err := db.BindExecutionResult(ctx, result); err != nil {
			t.Fatal(err)
		}
		if err := db.CompleteVerifiedExecutionResult(ctx, result, 4); err != nil {
			t.Fatal(err)
		}
	}
	bind("intent-w1", cand1, baseline)
	time.Sleep(2 * time.Millisecond)
	bind("intent-w2", cand2, cand1)
	latest, err := verification.LatestCandidate(ctx, db, "run-r2")
	if err != nil || latest.Commit != cand2 || latest.Baseline != cand1 {
		t.Fatalf("latest candidate: %+v err=%v", latest, err)
	}
	isolatedWorkspacePath, isolatedBaseline, isolatedCandidate, err := isolatedPlan(ctx, db, Config{Root: dir, RunID: "run-r2", Source: source, Baseline: baseline}, podmanruntime.ReadOnlyReviewer)
	if err != nil || isolatedWorkspacePath != source || isolatedBaseline != cand1 || isolatedCandidate.Commit != cand2 {
		t.Fatalf("isolated reviewer plan: workspace=%q baseline=%q candidate=%+v err=%v", isolatedWorkspacePath, isolatedBaseline, isolatedCandidate, err)
	}
	plannerWorkspace, plannerBaseline, _, err := isolatedPlan(ctx, db, Config{Root: dir, RunID: "run-r2", Source: source, Baseline: baseline}, podmanruntime.ReadOnlyPlanner)
	if err != nil || plannerWorkspace != source || plannerBaseline != baseline {
		t.Fatalf("isolated planner plan: workspace=%q baseline=%q err=%v", plannerWorkspace, plannerBaseline, err)
	}
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(filepath.Join(runDir, "prompts"), 0o700); err != nil {
		t.Fatal(err)
	}
	prompt := filepath.Join(runDir, "prompts", "review.md")
	schema := filepath.Join(runDir, "review.schema.json")
	if err := os.WriteFile(prompt, []byte("review"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(schema, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Root: dir, RunID: "run-r2", Source: source, Stages: filepath.Join(dir, "stages"), Baseline: baseline}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-review", "run-r2", source); err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(dir, "stages", "review-second")
	msg := "Read and follow the instructions in " + prompt + ". The JSON must validate against " + schema + "."
	if _, _, _, err := reviewStage(ctx, cfg, db, "intent-review", stage, msg); err != nil {
		t.Fatal(err)
	}
	effects, err := db.ListExecutionEffects(ctx, "intent-review")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range effects {
		if e.Kind == "staging" && e.ExpectedIdentity != cand1 {
			t.Fatalf("second-attempt reviewer staging baseline = %s, want candidate parent %s (config baseline %s)", e.ExpectedIdentity, cand1, baseline)
		}
	}
	found := false
	for _, e := range effects {
		if e.Kind == "staging" && e.ExpectedIdentity == cand1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("reviewer staging effect missing expected candidate parent baseline: %+v", effects)
	}
}

// A reviewer's intent must live in the workspace that holds the candidate
// (the isolated execution repo), not in the fixture source.
func TestIsolatedWorkspaceFollowsTheCandidate(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-w", "created", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	exec := "/fence/run/execution-repo"
	if _, err := db.PrepareExecutionIntent(ctx, "intent-dev", "run-w", exec); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordIntentCheckpoint(ctx, "intent-dev", 1, "refs/vibe/checkpoints/run-w/intent-dev", strings.Repeat("a", 40)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, "intent-dev", 2); err != nil {
		t.Fatal(err)
	}
	evidence := strings.Repeat("b", 64)
	if _, err := db.SettleExecutionIntent(ctx, "intent-dev", 3, "authorized", "reconciled", evidence); err != nil {
		t.Fatal(err)
	}
	res := storage.ExecutionResult{IntentID: "intent-dev", CandidateRef: "refs/vibe/checkpoints/run-w/candidate-intent-dev", CandidateCommit: strings.Repeat("c", 40), OutputHash: evidence, Evidence: evidence}
	if err := db.BindExecutionResult(ctx, res); err != nil {
		t.Fatal(err)
	}
	if err := db.CompleteVerifiedExecutionResult(ctx, res, 4); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Root: "/root", RunID: "run-w", Source: "/root/source"}
	got, err := isolatedWorkspace(ctx, db, cfg, podmanruntime.ReadOnlyReviewer)
	if err != nil || got != "/root/run/execution-repo" {
		t.Fatalf("reviewer workspace: %q %v", got, err)
	}
	if got, err := isolatedWorkspace(ctx, db, cfg, podmanruntime.ReadOnlyPlanner); err != nil || got != "/root/source" {
		t.Fatalf("planner workspace: %q %v", got, err)
	}
	if _, err := isolatedWorkspace(ctx, db, Config{Root: "/root", RunID: "missing", Source: "/root/source"}, podmanruntime.ReadOnlyReviewer); err == nil {
		t.Fatal("missing candidate accepted")
	}
}

func TestR14PlannerDetailRetryContract(t *testing.T) {
	msg := orchestrator.PromptMessage("/run/plan.tasks-1.md", "/run/schema.plan-detail-slots.schema.json")
	doc := func(criteria string) string {
		return strings.Replace(syntheticPlanDetailsJSONForTest, `["works"]`, criteria, 1)
	}
	valid := doc(`{"fourth":"d","first":"a","third":"c","second":"b"}`)
	if err := verifyRoleOutput(podmanruntime.ReadOnlyPlanner, msg, valid); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{443, 512, 513} {
		input := strings.Replace(valid, "do it", strings.Repeat("x", n), 1)
		err := verifyRoleOutput(podmanruntime.ReadOnlyPlanner, msg, input)
		if (err == nil) != (n <= 512) {
			t.Fatalf("retry description length %d: %v", n, err)
		}
	}
	decoded, err := contracts.DecodePlanDetailSlots([]byte(valid))
	if err != nil || strings.Join(decoded.Tasks[0].AcceptanceCriteria, ",") != "a,b,c,d" {
		t.Fatalf("criteria lost: %v %v", decoded, err)
	}
	for _, criteria := range []string{
		`["a","b","c","d","e"]`,
		`{"first":"a","second":"b","third":"c","fourth":"d","fifth":"e"}`,
		`{"first":"a","first":"b"}`, `{"first":"a","third":"c"}`, `{}`,
		`{"first":"` + strings.Repeat("x", 161) + `"}`,
	} {
		if verifyRoleOutput(podmanruntime.ReadOnlyPlanner, msg, doc(criteria)) == nil {
			t.Fatalf("accepted invalid criteria %s", criteria)
		}
	}
	long := strings.Replace(valid, "do it", strings.Repeat("x", 400), 1)
	for _, key := range []string{"a", "b", "c", "d"} {
		long = strings.Replace(long, `"`+key+`"`, `"`+strings.Repeat(key, 126)+`"`, 1)
	}
	if verifyRoleOutput(podmanruntime.ReadOnlyPlanner, msg, long) == nil {
		t.Fatal("combined limit bypassed")
	}
}

func TestReviewTerminalOutputAndSettlement(t *testing.T) {
	ctx := context.Background()
	stream := `{"type":"step_start"}
{"type":"text","part":{"text":"example {\"id\":1}"}}
{"type":"step_finish","part":{"reason":"tool-calls"}}
{"type":"step_start"}
`
	text := func(s string) string {
		b, _ := json.Marshal(s)
		return `{"type":"text","part":{"text":` + string(b) + "}}\n"
	}
	stop := "{\"type\":\"step_finish\",\"part\":{\"reason\":\"stop\"}}\n"
	check := func(s string) error {
		r, err := opencode.ParseStream(strings.NewReader(s), 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		return verifyReadOnlyResult(podmanruntime.ReadOnlyReviewer, "", r)
	}
	doc := syntheticReview("task")
	if err := check(stream + text(doc) + stop); err != nil {
		t.Fatal(err)
	}
	if err := check(stream + text("{}") + stop); err == nil || errors.Is(err, orchestrator.ErrReviewFormat) {
		t.Fatal("schema violation became a framing retry")
	}
	for _, s := range []string{stream + text(doc) + stop + text(doc), stream + text(doc) + stop + stop, stream + "{broken\n" + text(doc) + stop} {
		if err := check(s); err == nil || errors.Is(err, orchestrator.ErrReviewFormat) {
			t.Fatalf("invalid stream accepted or retried: %v", err)
		}
	}
	rejected := check(stream + text(doc) + text(doc) + stop)
	if !errors.Is(rejected, orchestrator.ErrAmbiguousReview) {
		t.Fatalf("ambiguous response: %v", rejected)
	}
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "r", "running", "h", "p"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i", "r", dir); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordIntentCheckpoint(ctx, "i", 1, "refs/vibe/checkpoints/i", strings.Repeat("a", 40)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, "i", 2); err != nil {
		t.Fatal(err)
	}
	if err := rejectReadOnlyResult(ctx, db, "i", rejected); !errors.Is(err, orchestrator.ErrAmbiguousReview) {
		t.Fatal(err)
	}
	i, err := db.GetExecutionIntent(ctx, "i")
	if err != nil || i.Phase != "settled" || i.Outcome != "aborted" {
		t.Fatalf("unsettled intent: %+v %v", i, err)
	}
	if err := rejectReadOnlyResult(ctx, db, "i", rejected); err == nil || errors.Is(err, orchestrator.ErrReviewFormat) || errors.Is(err, orchestrator.ErrAmbiguousReview) {
		t.Fatal("failed settlement must block")
	}
}
