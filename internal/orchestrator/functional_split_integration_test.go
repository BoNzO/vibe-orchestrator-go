package orchestrator_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

type splitFixture struct {
	red   bool
	db    *storage.DB
	ctx   context.Context
	runID string
	repo  string

	candA string
	candB string
	base  string
	cfg   orchestrator.LoopConfig
}

func newSplitFixture(t *testing.T, red bool) splitFixture {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	chainGit(t, repo, "init", "-q")
	chainWrite(t, filepath.Join(repo, "go.mod"), "module split\n\ngo 1.23\n")
	chainGit(t, repo, "add", ".")
	chainGit(t, repo, "commit", "-qm", "baseline")
	base := chainGit(t, repo, "rev-parse", "HEAD")
	chainWrite(t, filepath.Join(repo, "a", "a.go"), "package a\n\nfunc One() int { return 1 }\n")
	chainGit(t, repo, "add", ".")
	if red {
		chainWrite(t, filepath.Join(repo, "a", "a_test.go"), `package a
import "testing"
func TestLocal(t *testing.T) { t.Fatal("local regression") }
`)
		chainGit(t, repo, "add", "a/a_test.go")
	}
	chainGit(t, repo, "commit", "-qm", "candidate A")
	candA := chainGit(t, repo, "rev-parse", "HEAD")
	chainWrite(t, filepath.Join(repo, "b", "b.go"), "package b\n\nfunc Two() int { return 2 }\n")
	chainGit(t, repo, "add", ".")
	chainGit(t, repo, "commit", "-qm", "candidate B")
	candB := chainGit(t, repo, "rev-parse", "HEAD")
	protected := filepath.Join(root, "protected")
	chainWrite(t, filepath.Join(protected, "internal", "vibe_test.go"), `package split
import ("testing"; "split/a"; "split/b")
func TestBound(t *testing.T) {
 if a.One()+b.Two()!=3 { t.Fatal("incomplete integration") }
}
`)

	runID := "run-split"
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
	rec, guestToken, err := auth.Create(runtimeauthority.CreateRequest{DomainRoot: root, Journal: filepath.Join(root, "state.db"), VMName: "vm-e2e", MachineID: "machine-e2e", InstanceID: "instance-e2e"})
	if err != nil {
		t.Fatal(err)
	}
	guest := runtimeauthority.Guest{DomainRoot: root, Journal: filepath.Join(root, "state.db"), VMName: "vm-e2e", MachineID: "machine-e2e", InstanceID: "instance-e2e", Epoch: rec.Epoch, Token: guestToken}
	dependency, err := verification.DependencyIdentity(repo, []string{"go.mod"})
	if err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "split requirement", AcceptanceCriteria: "works"}},
		Tasks: []contracts.PlanTask{
			{ID: "t1", Title: "Diagnostic", Description: "first part", DependsOn: []string{}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"a/a.go"}, Verification: []string{"go test ./..."}},
			{ID: "t2", Title: "Wiring", Description: "second part", DependsOn: []string{"t1"}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"b"}, ExpectedFiles: []string{"b/b.go"}, Verification: []string{"go test ./..."}},
		}, Risks: []string{}, OpenQuestions: []string{}}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateHardenedRun(ctx, conn, runID, "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-"+runID, runID, 1, plan); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, runID, "running", "pv-"+runID, ""); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, runID, "pv-"+runID, "pending", plan.Tasks)
	}); err != nil {
		t.Fatal(err)
	}
	criteria, err := verification.SaveCriteria(ctx, db, runID, "", verification.Criteria{Requirements: []verification.Criterion{{ID: "C1", Text: "owner", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	protectedHash, err := verification.ProtectedIdentity(protected, []string{"internal/vibe_test.go"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = verification.SavePolicy(ctx, db, runID, verification.Policy{
		CriteriaVersion: criteria.Criteria.Version,
		Checks: []verification.Check{
			{ID: "task-check", Command: []string{"go", "test", "./..."}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeTask},
			{ID: "functional", Command: []string{"go", "test", "-v", "-count=1", "-run", "^TestBound$", "./..."}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeRun},
		},
		ProtectedPaths:        []string{"internal/vibe_test.go"},
		RunOnlyProtectedPaths: []string{"internal/vibe_test.go"},
		ProtectedTestsHash:    protectedHash, RuntimeIdentity: "fake-split/v1", DependencyIdentity: dependency,
		FunctionalBindingVersion: verification.FunctionalBindingVersion,
		FunctionalBindings:       []verification.FunctionalBinding{{RequirementID: "FR-01", CheckID: "functional", TestFile: "internal/vibe_test.go", TestName: "TestBound"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := orchestrator.LoopConfig{RunID: runID, Offline: &orchestrator.OfflineExecution{
		Runtime:       verification.FakeRuntime{Name: "fake-split/v1", Handler: func(req verification.RuntimeRequest) (verification.RuntimeOutcome, error) { return runSplitGo(t, req) }},
		ProtectedRoot: protected, DependencyPaths: []string{"go.mod"}, Authority: auth, Guest: guest}}
	return splitFixture{red: red, db: db, ctx: ctx, runID: runID, repo: repo, candA: candA, candB: candB, base: base, cfg: cfg}
}

func runSplitGo(t *testing.T, req verification.RuntimeRequest) (verification.RuntimeOutcome, error) {
	t.Helper()
	if req.Command[0] != "go" || req.Command[1] != "test" {
		t.Fatalf("unexpected check: %v", req.Command)
	}
	cmd := exec.Command("go", req.Command[1:]...)
	cmd.Dir = req.WorkDir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOTOOLCHAIN=local")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("%v: %s", err, output)
	}
	if cmd.ProcessState == nil {
		return verification.RuntimeOutcome{}, err
	}
	return verification.RuntimeOutcome{ExitCode: cmd.ProcessState.ExitCode(), Stdout: string(output)}, nil
}

func (f splitFixture) approveTask(t *testing.T, taskID, attemptID, implementation, symbol, baseline, candidate string) {
	t.Helper()
	if err := f.db.Transact(f.ctx, func(ctx context.Context, conn storage.Conn) error {
		if _, err := conn.ExecContext(ctx, `UPDATE tasks SET status='verifying' WHERE id=? AND run_id=?`, taskID, f.runID); err != nil {
			return err
		}
		if err := f.db.CreateAttempt(ctx, conn, storage.Attempt{ID: attemptID, RunID: f.runID, TaskID: taskID, N: 1, Status: "succeeded", LeaseToken: 1}); err != nil {
			return err
		}
		_, err := conn.ExecContext(ctx, `UPDATE attempts SET ended_at='2000-01-01T00:00:00Z' WHERE id=?`, attemptID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	chainSeedResult(t, f.db, f.runID, "intent-"+attemptID, attemptID, baseline, candidate, f.repo)
	if err := orchestrator.NewLocalLoopJournal(f.db).VerifyTask(f.ctx, f.cfg, taskID, attemptID); err != nil {
		t.Fatal(err)
	}
	if f.red {
		dir := t.TempDir()
		schema := filepath.Join(dir, "review.json")
		chainWrite(t, schema, "{}")
		out, err := orchestrator.RunTaskReviews(f.ctx, f.db, nil, orchestrator.ReviewRequest{RunID: f.runID, TaskID: taskID, AttemptID: attemptID, RunDir: dir, WorkDir: f.repo, SchemaRef: schema, Executable: "unused", SupervisorAgent: "architect", MaxAttempts: 1, CorrelationID: "c"})
		if err != nil || out.Action != orchestrator.ReviewActionBlocked || out.Reason != "recorded gates are red" {
			t.Fatalf("red task gate: %+v err=%v", out, err)
		}
		return
	}
	raw, err := json.Marshal(map[string]any{
		"version": 1, "interface": taskID + " interface",
		"implementation": implementation, "implementation_ref": "ref:" + implementation + "#" + symbol,
		"proof": "functional", "test_file": "internal/vibe_test.go",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.db.Transact(f.ctx, func(ctx context.Context, conn storage.Conn) error {
		return f.db.CreateReview(ctx, conn, "rev-"+attemptID, f.runID, taskID, attemptID, "architect", contracts.Review{
			SchemaVersion: contracts.SchemaVersion, TaskID: taskID, Verdict: contracts.VerdictApprove,
			RequirementEvidence: map[string]string{"FR-01": string(raw)}, Rationale: "split task complete",
		})
	}); err != nil {
		t.Fatal(err)
	}
	in, err := orchestrator.BuildApprovalInput(f.ctx, f.db, taskID, attemptID, "architect")
	if err != nil || in.Functional == nil || !in.Functional.Complete {
		t.Fatalf("partial task local matrix incomplete: %+v err=%v", in.Functional, err)
	}
	for _, row := range in.Functional.Rows {
		if row.Satisfied || row.Status != "UNVERIFIED" || len(row.Proofs) != 0 {
			t.Fatalf("partial task claimed integrated requirement proof: %+v", row)
		}
	}
	if err := orchestrator.ApplyTaskApproval(f.ctx, f.db, taskID, attemptID, 1, "architect", "owner", "c"); err != nil {
		t.Fatalf("partial task approval failed: %v", err)
	}
}

func (f splitFixture) runIntegratedManifest(t *testing.T, stdout string) {
	t.Helper()
	if stdout != "" {
		f.cfg.Offline.Runtime = verification.FakeRuntime{Name: "fake-split/v1", Handler: func(req verification.RuntimeRequest) (verification.RuntimeOutcome, error) {
			return verification.RuntimeOutcome{Stdout: stdout}, nil
		}}
	}
	if err := orchestrator.NewLocalLoopJournal(f.db).VerifyRun(f.ctx, f.cfg); err != nil {
		t.Fatal(err)
	}
}

func TestFunctionalSplitRequirementApprovalAndIntegratedDelivery(t *testing.T) {
	t.Run("split requirement approves partial tasks and verifies only on integrated candidate", func(t *testing.T) {
		f := newSplitFixture(t, false)
		f.approveTask(t, "t1", "att-split-1", "a/a.go", "One", f.base, f.candA)
		f.approveTask(t, "t2", "att-split-2", "b/b.go", "Two", f.candA, f.candB)
		journal := orchestrator.NewLocalLoopJournal(f.db)
		m, err := orchestrator.BuildDeliveryManifest(f.ctx, f.db, journal, f.runID)
		if err != nil || len(m.Functional) != 1 || m.Functional[0].Satisfied {
			t.Fatalf("delivery must not borrow task-local evidence: %+v err=%v", m.Functional, err)
		}
		if _, err := orchestrator.WriteDeliveryManifest(f.ctx, f.db, journal, orchestrator.LoopConfig{RunID: f.runID, RunDir: t.TempDir(), CorrelationID: "c"}); err == nil || !strings.Contains(err.Error(), "functional coverage") {
			t.Fatalf("delivery accepted missing integrated behavioral proof: %v", err)
		}
		f.runIntegratedManifest(t, "")
		m, err = orchestrator.BuildDeliveryManifest(f.ctx, f.db, journal, f.runID)
		if err != nil || len(m.Functional) != 1 || !m.Functional[0].Satisfied || m.Functional[0].Status != "VERIFIED" {
			t.Fatalf("integrated requirement not verified: %+v err=%v", m.Functional, err)
		}
		if len(m.Functional[0].Proofs) != 2 {
			t.Fatalf("expected integrated proof bound to both split tasks: %+v", m.Functional[0].Proofs)
		}
		for _, proof := range m.Functional[0].Proofs {
			if proof.CandidateCommit != f.candB || proof.ProofOrigin != "verification_manifest" || proof.TestName != "TestBound" {
				t.Fatalf("integrated proof provenance wrong: %+v", proof)
			}
		}
		if _, err := orchestrator.WriteDeliveryManifest(f.ctx, f.db, journal, orchestrator.LoopConfig{RunID: f.runID, RunDir: t.TempDir(), CorrelationID: "c"}); err != nil {
			t.Fatalf("integrated delivery rejected: %v", err)
		}
	})
	t.Run("unobserved integrated evidence keeps requirement unverified", func(t *testing.T) {
		f := newSplitFixture(t, false)
		f.approveTask(t, "t1", "att-split-1", "a/a.go", "One", f.base, f.candA)
		f.approveTask(t, "t2", "att-split-2", "b/b.go", "Two", f.candA, f.candB)
		f.runIntegratedManifest(t, "ok  \tsplit/internal\t0.01s\n")
		journal := orchestrator.NewLocalLoopJournal(f.db)
		m, err := orchestrator.BuildDeliveryManifest(f.ctx, f.db, journal, f.runID)
		if err != nil || len(m.Functional) != 1 || m.Functional[0].Satisfied || m.Functional[0].Status == "VERIFIED" {
			t.Fatalf("unobserved integrated evidence verified requirement: %+v err=%v", m.Functional, err)
		}
		if _, err := orchestrator.WriteDeliveryManifest(f.ctx, f.db, journal, orchestrator.LoopConfig{RunID: f.runID, RunDir: t.TempDir(), CorrelationID: "c"}); err == nil {
			t.Fatal("delivery accepted unobserved integrated evidence")
		}
	})
}

func TestFunctionalRedTaskGateBlocksReview(t *testing.T) {
	f := newSplitFixture(t, true)
	f.approveTask(t, "t1", "att-split-1", "a/a.go", "One", f.base, f.candA)
}
