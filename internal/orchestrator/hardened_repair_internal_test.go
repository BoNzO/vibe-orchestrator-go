package orchestrator_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func runHardenedRunRepairScenario(t *testing.T, finalAlwaysFails, rework bool) (orchestrator.LoopResult, *storage.DB, *hardenedLauncher, error) {
	t.Helper()
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "source")
	control := filepath.Join(root, "control")
	stages := filepath.Join(root, "stages")
	records := filepath.Join(root, "records")
	proofs := filepath.Join(root, "proofs")
	protected := filepath.Join(root, "protected")
	for _, p := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs, filepath.Join(protected, "scripts"), filepath.Join(source, "scripts")} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", source}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=Repair", "GIT_AUTHOR_EMAIL=repair@example.invalid", "GIT_COMMITTER_NAME=Repair", "GIT_COMMITTER_EMAIL=repair@example.invalid")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	for path, body := range map[string]string{
		filepath.Join(source, "a_test.go"):           "package app\nimport (\"os\";\"testing\")\nfunc TestA(t *testing.T){if b,e:=os.ReadFile(\"a.txt\");e!=nil||len(b)==0{t.Fatal(e)}}\n",
		filepath.Join(source, "b_test.go"):           "package app\nimport (\"os\";\"testing\")\nfunc TestB(t *testing.T){if b,e:=os.ReadFile(\"b.txt\");e!=nil||len(b)==0{t.Fatal(e)}}\n",
		filepath.Join(source, "go.mod"):              "module e2e\n\ngo 1.23\n",
		filepath.Join(source, "scripts", "check"):    "weak\n",
		filepath.Join(protected, "scripts", "check"): "trusted acceptance\n",
		filepath.Join(protected, "a_test.go"):        "package app\nimport (\"os\";\"testing\")\nfunc TestA(t *testing.T){if b,e:=os.ReadFile(\"a.txt\");e!=nil||len(b)==0{t.Fatal(e)}}\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	git("commit", "-qm", "baseline")
	base := git("rev-parse", "HEAD")
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	cont := filepath.Join(root, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	auth := runtimeauthority.NewStore(filepath.Join(root, "authority.json"))
	auth.ContinuityPath = cont
	rec, guestToken, err := auth.Create(runtimeauthority.CreateRequest{DomainRoot: root, Journal: filepath.Join(root, "state.db"), VMName: "vm-repair", MachineID: "machine-repair", InstanceID: "instance-repair"})
	if err != nil {
		t.Fatal(err)
	}
	guest := runtimeauthority.Guest{DomainRoot: root, Journal: filepath.Join(root, "state.db"), VMName: "vm-repair", MachineID: "machine-repair", InstanceID: "instance-repair", Epoch: rec.Epoch, Token: guestToken}
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "produce app", AcceptanceCriteria: "app"}},
		Tasks: []contracts.PlanTask{
			{ID: "t1", Title: "A", DependsOn: []string{}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"A"}, ExpectedFiles: []string{"a.txt", "b.txt", "scripts/check"}, Verification: []string{"go version"}},
			{ID: "t2", Title: "B", DependsOn: []string{"t1"}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"B"}, ExpectedFiles: []string{"b.txt"}, Verification: []string{"go version"}},
		},
		Risks: []string{}, OpenQuestions: []string{}}
	repoRoot, _ := filepath.Abs(filepath.Join("..", ".."))
	runDir := filepath.Join(root, "run")
	if err := os.Mkdir(runDir, 0o700); err != nil {
		t.Fatal(err)
	}
	req := orchestrator.PlanRequest{RunID: "run-repair", PRDMarkdown: "# PRD\nFR-01: app\n", RunDir: runDir, WorkspaceRoot: repoRoot, DeterministicPlan: &plan, Hardened: true, OfflineScope: &orchestrator.OfflineScope{Workspace: source, Baseline: base}, MaxAttempts: 2, CorrelationID: "corr", RequireApproval: true}
	planned, err := orchestrator.PlanRun(ctx, db, nil, req)
	if err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, testClock(), "run-repair", planned.ApprovalID, "owner", true, "owner", ""); err != nil {
		t.Fatal(err)
	}
	dependency, err := verification.DependencyIdentity(source, []string{"go.mod"})
	if err != nil {
		t.Fatal(err)
	}
	protectedHash, err := verification.ProtectedIdentity(protected, []string{"scripts/check", "a_test.go"})
	if err != nil {
		t.Fatal(err)
	}
	criteria, err := verification.SaveCriteria(ctx, db, "run-repair", "", verification.Criteria{Requirements: []verification.Criterion{{ID: "FR-01", Text: "task", Mandatory: true}, {ID: "C2", Text: "final", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = verification.SavePolicy(ctx, db, "run-repair", verification.Policy{CriteriaVersion: criteria.Criteria.Version, Checks: []verification.Check{
		{ID: "task-build", Command: []string{"task-build"}, Mandatory: true, Covers: []string{"FR-01"}, Scope: verification.ScopeTask},
		{ID: "public-final", Command: []string{"public-final"}, Mandatory: true, Covers: []string{"C2"}, Scope: verification.ScopeRun},
	}, ProtectedPaths: []string{"scripts/check", "a_test.go"}, ProtectedTestsHash: protectedHash, RuntimeIdentity: "fake-runtime/v1", DependencyIdentity: dependency,
		FunctionalBindingVersion: verification.FunctionalBindingVersion,
		FunctionalBindings:       []verification.FunctionalBinding{{RequirementID: "FR-01", CheckID: "task-build", TestFile: "a_test.go", TestName: "TestA"}}})
	if err != nil {
		t.Fatal(err)
	}
	launcher := &hardenedLauncher{root: stages, j: sqlitejournal.Journal{DB: db}, bVersions: []string{"B-stub\n", "B-mid\n", "B-repair1\n", "B-repair2\n"}}
	pipeline, err := offline.New(control, records, proofs, db, idleRecoveryRuntime{}, launcher, workspace.CandidateLimits{MaxChanges: 4, MaxFileBytes: 4096, MaxTotalBytes: 16384})
	if err != nil {
		t.Fatal(err)
	}
	finalCalls := 0
	verifyRuntime := verification.FakeRuntime{Name: "fake-runtime/v1", Handler: func(r verification.RuntimeRequest) (verification.RuntimeOutcome, error) {
		body, err := os.ReadFile(filepath.Join(r.WorkDir, "scripts", "check"))
		if err != nil || string(body) != "trusted acceptance\n" {
			return verification.RuntimeOutcome{ExitCode: 1, Stdout: "protected check missing"}, nil
		}
		a, err := os.ReadFile(filepath.Join(r.WorkDir, "a.txt"))
		if err != nil || string(a) != "A\n" {
			return verification.RuntimeOutcome{ExitCode: 1, Stdout: "a marker missing"}, nil
		}
		switch r.Command[0] {
		case "task-build":
			if rework && launcher.launches == 1 {
				return verification.RuntimeOutcome{ExitCode: 1, Stdout: "initial task check failed"}, nil
			}
			if _, err := os.ReadFile(filepath.Join(r.WorkDir, "b.txt")); err != nil {
				return verification.RuntimeOutcome{ExitCode: 1, Stdout: "b missing"}, nil
			}
			return verification.RuntimeOutcome{ExitCode: 0, Stdout: "=== RUN   TestA\n--- PASS: TestA (0.00s)\nPASS\n"}, nil
		case "public-final":
			finalCalls++
			if finalAlwaysFails || finalCalls == 1 {
				return verification.RuntimeOutcome{ExitCode: 1, Stdout: "public PRD acceptance failed: final marker missing (repair-marker)"}, nil
			}
			bb, err := os.ReadFile(filepath.Join(r.WorkDir, "b.txt"))
			if err != nil || string(bb) != "B-repair1\n" {
				return verification.RuntimeOutcome{ExitCode: 1, Stdout: "public PRD acceptance failed: final marker missing (repair-marker)"}, nil
			}
			return verification.RuntimeOutcome{ExitCode: 0}, nil
		default:
			return verification.RuntimeOutcome{ExitCode: 1}, nil
		}
	}}
	review := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictApprove, planned.Order[0], claimEvidence("A", "a.txt", "ref:a.txt", "task-build", "a_test.go")),
		reviewOutcomeFor(t, contracts.VerdictApprove, planned.Order[1], claimEvidence("B", "b.txt", "ref:b.txt", "task-build", "a_test.go")),
		reviewOutcomeFor(t, contracts.VerdictApprove, "run-repair-run-repair-1", claimEvidence("A", "a.txt", "ref:a.txt", "task-build", "a_test.go")),
		reviewOutcomeFor(t, contracts.VerdictApprove, "run-repair-run-repair-2", claimEvidence("A", "a.txt", "ref:a.txt", "task-build", "a_test.go")),
	}}
	if rework {
		launcher.bVersions = []string{"B-broken\n", "B-stub\n", "B-mid\n", "B-partial\n", "B-repair1\n"}
		review.outcomes[3] = review.outcomes[2]
		review.outcomes[2] = reviewOutcomeFor(t, contracts.VerdictRework, "run-repair-run-repair-1", nil)
	}
	cfg := orchestrator.LoopConfig{
		Project: "P1",
		RunID:   "run-repair", RunDir: runDir, WorkspaceRoot: repoRoot, WorkDir: source,
		Executable: "fake", CLIVersion: "9.9.9", ArchitectAgent: "architect", ArchitectModel: "m",
		DeveloperAgent: "developer", DeveloperModel: "m", ReviewerEnabled: false,
		Env: []string{"PATH=/usr/bin:/bin"}, GateCommand: []string{"./scripts/check"},
		SchemaReview:   filepath.Join(repoRoot, "internal/contracts/schema/review.schema.json"),
		TimeoutAttempt: time.Minute, TimeoutGate: time.Minute, TimeoutReview: time.Minute, TimeoutPlan: time.Minute,
		MaxOutputBytes: 1 << 20, MaxAttempts: 2, MaxReplans: 1, CorrelationID: "corr",
		Offline: &orchestrator.OfflineExecution{Pipeline: pipeline, Invocation: opencode.RunConfig{Agent: "developer", Model: "synthetic", Message: "Project-level instructions: implement the authorized files within scope.\n", Timeout: time.Minute}, Runtime: verifyRuntime, ProtectedRoot: protected, DependencyPaths: []string{"go.mod"}, Authority: auth, Guest: guest},
	}
	out, err := orchestrator.Loop(ctx, db, review, cfg)
	return out, db, launcher, err
}

func TestHardenedRunRepairShowsFindingAndCompletesAfterGreen(t *testing.T) {
	ctx := context.Background()
	out, db, launcher, err := runHardenedRunRepairScenario(t, false, false)
	if err != nil {
		t.Fatalf("repaired loop: %v", err)
	}
	if !out.Completed || out.RunStatus != string(orchestrator.RunCompleted) {
		t.Fatalf("repair did not complete: %+v", out)
	}
	if len(launcher.messages) != 3 {
		t.Fatalf("launches = %d, want 2 tasks + 1 repair", len(launcher.messages))
	}
	if !strings.Contains(launcher.messages[2], "public PRD acceptance failed: final marker missing (repair-marker)") {
		t.Fatalf("repair prompt missing finding:\n%s", launcher.messages[2])
	}
	repair, err := db.GetTask(ctx, db, "run-repair-run-repair-1")
	if err != nil || repair.Status != string(orchestrator.TaskApproved) {
		t.Fatalf("repair task = %+v err=%v", repair, err)
	}
	if !strings.Contains(repair.Description, "Run-only protected public test files are intentionally absent") {
		t.Fatalf("repair task description must explain intentionally absent run-only public tests: %s", repair.Description)
	}
	if got := strings.Count(launcher.messages[2], repair.Description); got != 1 {
		t.Fatalf("repair prompt must include the repair description/finding exactly once, got %d:\n%s", got, launcher.messages[2])
	}
	if strings.Contains(launcher.messages[2], "repair_context") {
		t.Fatalf("repair prompt must not carry a duplicate repair_context section:\n%s", launcher.messages[2])
	}
	if !strings.Contains(launcher.messages[2], "Project-level instructions: implement the authorized files within scope.") {
		t.Fatalf("repair prompt lost project-level instructions")
	}
	union := strings.Join(repair.ExpectedFiles, ",")
	for _, want := range []string{"a.txt", "b.txt", "scripts/check"} {
		if !strings.Contains(union, want) {
			t.Fatalf("repair task missing authorized file %s: %v", want, repair.ExpectedFiles)
		}
	}
	manifest, err := verification.LatestManifestForRun(ctx, db, "run-repair")
	if err != nil || manifest.Status != verification.StatusPassed || manifest.Scope != verification.ScopeRun {
		t.Fatalf("final run manifest = %+v err=%v", manifest, err)
	}
	var requested, completed int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id='run-repair' AND type='run.repair_requested'`).Scan(&requested); err != nil || requested != 1 {
		t.Fatalf("repair events = %d err=%v", requested, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id='run-repair' AND type='run.completed'`).Scan(&completed); err != nil || completed != 1 {
		t.Fatalf("completed events = %d err=%v", completed, err)
	}
}

func TestHardenedRunRepairExhaustedNeverCompletes(t *testing.T) {
	ctx := context.Background()
	out, db, _, err := runHardenedRunRepairScenario(t, true, false)
	if err != nil {
		t.Fatalf("unrepaired loop error: %v", err)
	}
	if out.Completed || out.RunStatus != string(orchestrator.RunBlocked) {
		t.Fatalf("exhausted repair completed or wrong status: %+v", out)
	}
	var completed, repairs int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id='run-repair' AND type='run.completed'`).Scan(&completed); err != nil || completed != 0 {
		t.Fatalf("completed events = %d err=%v", completed, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id='run-repair' AND type='run.repair_requested'`).Scan(&repairs); err != nil || repairs != 2 {
		t.Fatalf("repair requests = %d err=%v, want bounded 2", repairs, err)
	}
}

func TestHardenedRunRepairReworkAfterThreeProductiveAttempts(t *testing.T) {
	out, db, launcher, err := runHardenedRunRepairScenario(t, false, true)
	if err != nil || !out.Completed || launcher.launches != 5 {
		t.Fatalf("repair rework stopped: %+v launches=%d err=%v", out, launcher.launches, err)
	}
	ctx := context.Background()
	b, err := db.GetBudget(ctx, db, "run-repair")
	if err != nil || b.MaxAttempts != 5 {
		t.Fatalf("expected 3 spent + 2 repair attempts: %+v %v", b, err)
	}
	manifest, err := verification.LatestManifestForRun(ctx, db, "run-repair")
	if err != nil || manifest.Status != verification.StatusPassed {
		t.Fatalf("missing final green verification: %v", err)
	}
}
