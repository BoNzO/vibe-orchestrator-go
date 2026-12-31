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

const (
	splitImpl  = "internal/cli/reconcile_duplicates_strict.go"
	splitTest  = "internal/cli/m5_functional_v2_test.go"
	splitCheck = "p1-task-functional-fr01"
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
	return splitCandidates(t, red, false)
}

func splitCandidates(t *testing.T, red, rename bool) splitFixture {
	t.Helper()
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
	chainWrite(t, filepath.Join(repo, splitImpl), "package cli\n\nfunc preScanStrictDuplicates() int { return 1 }\n")
	chainGit(t, repo, "add", ".")
	if red {
		chainWrite(t, filepath.Join(repo, "internal/cli/local_test.go"), `package cli
import "testing"
func TestLocal(t *testing.T) { t.Fatal("local regression") }
`)
		chainGit(t, repo, "add", "internal/cli/local_test.go")
	}
	chainGit(t, repo, "commit", "-qm", "candidate A")
	candA := chainGit(t, repo, "rev-parse", "HEAD")
	chainWrite(t, filepath.Join(repo, "b", "b.go"), "package b\n\nfunc Two() int { return 2 }\n")
	chainGit(t, repo, "add", ".")
	if rename {
		chainWrite(t, filepath.Join(repo, splitImpl), "package cli\nfunc renamedScan() int { return 1 }\n")
		chainGit(t, repo, "add", splitImpl)
	}
	chainGit(t, repo, "commit", "-qm", "candidate B")
	candB := chainGit(t, repo, "rev-parse", "HEAD")
	protected := filepath.Join(root, "protected")
	testSource := `package cli
import ("testing"; "split/b")
func TestM5V2P1FR01StrictDuplicateRefusal(t *testing.T) {
 if preScanStrictDuplicates()+b.Two()!=3 { t.Fatal("incomplete integration") }
}
`
	if rename {
		testSource = strings.Replace(testSource, "preScanStrictDuplicates", "renamedScan", 1)
	}
	chainWrite(t, filepath.Join(protected, splitTest), testSource)

	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "split requirement", AcceptanceCriteria: "works"}},
		Tasks: []contracts.PlanTask{
			{ID: "t1", Title: "Diagnostic", Description: "first part", DependsOn: []string{}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{splitImpl}, Verification: []string{"go test ./..."}},
			{ID: "t2", Title: "Wiring", Description: "second part", DependsOn: []string{"t1"}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"b"}, ExpectedFiles: []string{"b/b.go"}, Verification: []string{"go test ./..."}},
		}, Risks: []string{}, OpenQuestions: []string{}}
	policy := verification.Policy{
		Checks: []verification.Check{
			{ID: "p1-task-test", Command: []string{"go", "test", "./..."}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeTask},
			{ID: splitCheck, Command: []string{"go", "test", "-v", "-count=1", "-run", "^TestM5V2P1FR01StrictDuplicateRefusal$", "./..."}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeRun},
		},
		ProtectedPaths:        []string{splitTest},
		RunOnlyProtectedPaths: []string{splitTest},

		FunctionalBindingVersion: verification.FunctionalBindingVersion,
		FunctionalBindings:       []verification.FunctionalBinding{{RequirementID: "FR-01", CheckID: splitCheck, TestFile: splitTest, TestName: "TestM5V2P1FR01StrictDuplicateRefusal"}},
	}
	fixture := setupFunctionalReviewFixture(t, root, repo, protected, plan, policy)
	fixture.red, fixture.base, fixture.candA, fixture.candB = red, base, candA, candB
	return fixture
}

func setupFunctionalReviewFixture(t *testing.T, root, repo, protected string, plan contracts.Plan, policy verification.Policy) splitFixture {
	t.Helper()
	ctx := context.Background()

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
	protectedHash, err := verification.ProtectedIdentity(protected, policy.ProtectedPaths)
	if err != nil {
		t.Fatal(err)
	}
	policy.CriteriaVersion = criteria.Criteria.Version
	policy.ProtectedTestsHash, policy.RuntimeIdentity, policy.DependencyIdentity = protectedHash, "fake-split/v1", dependency
	_, err = verification.SavePolicy(ctx, db, runID, policy)
	if err != nil {
		t.Fatal(err)
	}
	cfg := orchestrator.LoopConfig{RunID: runID, Offline: &orchestrator.OfflineExecution{
		Runtime:       verification.FakeRuntime{Name: "fake-split/v1", Handler: func(req verification.RuntimeRequest) (verification.RuntimeOutcome, error) { return runSplitGo(t, req) }},
		ProtectedRoot: protected, DependencyPaths: []string{"go.mod"}, Authority: auth, Guest: guest}}
	return splitFixture{db: db, ctx: ctx, runID: runID, repo: repo, cfg: cfg}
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

func (f splitFixture) recordTaskVerification(t *testing.T, taskID, attemptID, baseline, candidate string) {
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
}

func (f splitFixture) verifyTask(t *testing.T, taskID, attemptID, implementation, symbol, baseline, candidate string) {
	t.Helper()
	f.recordTaskVerification(t, taskID, attemptID, baseline, candidate)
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
	claim := map[string]any{
		"version": 1, "interface": taskID + " interface",
		"implementation": implementation, "implementation_ref": "ref:" + implementation + "#" + symbol,
		"proof": splitCheck, "test_file": splitTest,
	}
	if taskID == "t1" {
		claim["interface"] = "reconcile --fail-on-duplicates (opt-in pre-scan refusal with DUPLICATE_INPUT, exit code 2, before output is opened)"
		f.review(t, taskID, attemptID, "reviewer", claim)
		claim["interface"] = "reconcile --fail-on-duplicates (pre-scan of left and right sources by grouping key; DUPLICATE_INPUT diagnostic with source, key and row count, no row contents)"
	}
	f.review(t, taskID, attemptID, "architect", claim)
}

func (f splitFixture) review(t *testing.T, taskID, attemptID, reviewer string, claim map[string]any) {
	t.Helper()
	raw, err := json.Marshal(claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.db.CreateReview(f.ctx, f.db, reviewer+"-"+attemptID, f.runID, taskID, attemptID, reviewer, contracts.Review{
		SchemaVersion: contracts.SchemaVersion, TaskID: taskID, Verdict: contracts.VerdictApprove, RequirementEvidence: map[string]string{"FR-01": string(raw)}, Rationale: "split task complete",
	}); err != nil {
		t.Fatal(err)
	}
}

func (f splitFixture) approveTask(t *testing.T, taskID, attemptID, implementation, symbol, baseline, candidate string) {
	t.Helper()
	f.verifyTask(t, taskID, attemptID, implementation, symbol, baseline, candidate)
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
		f.approveTask(t, "t1", "att-split-1", splitImpl, "preScanStrictDuplicates", f.base, f.candA)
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
			if proof.CandidateCommit != f.candB || proof.ProofOrigin != "verification_manifest" || proof.TestName != "TestM5V2P1FR01StrictDuplicateRefusal" {
				t.Fatalf("integrated proof provenance wrong: %+v", proof)
			}
		}
		if _, err := orchestrator.WriteDeliveryManifest(f.ctx, f.db, journal, orchestrator.LoopConfig{RunID: f.runID, RunDir: t.TempDir(), CorrelationID: "c"}); err != nil {
			t.Fatalf("integrated delivery rejected: %v", err)
		}
	})
	t.Run("unobserved integrated evidence keeps requirement unverified", func(t *testing.T) {
		f := newSplitFixture(t, false)
		f.approveTask(t, "t1", "att-split-1", splitImpl, "preScanStrictDuplicates", f.base, f.candA)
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
	f.verifyTask(t, "t1", "att-split-1", splitImpl, "preScanStrictDuplicates", f.base, f.candA)
}

func TestFunctionalSplitRejectsConflictingEvidence(t *testing.T) {
	for field, value := range map[string]any{
		"version":            2,
		"interface":          " ",
		"proof":              "p1-task-functional-fr02",
		"test_file":          "internal/cli/other_test.go",
		"implementation":     "internal/cli/other.go",
		"implementation_ref": "ref:" + splitImpl + "#Other",
	} {
		t.Run(field, func(t *testing.T) {
			f := newSplitFixture(t, false)
			f.verifyTask(t, "t1", "att-split-1", splitImpl, "preScanStrictDuplicates", f.base, f.candA)
			claim := map[string]any{
				"version": 1, "interface": "strict duplicates",
				"implementation": splitImpl, "implementation_ref": "ref:" + splitImpl + "#preScanStrictDuplicates",
				"proof": splitCheck, "test_file": splitTest,
			}
			claim[field] = value
			f.review(t, "t1", "att-split-1", "additional", claim)
			err := orchestrator.ApplyTaskApproval(f.ctx, f.db, "t1", "att-split-1", 1, "architect", "owner", "c")
			if err == nil || !strings.Contains(err.Error(), "proof_tampered for FR-01") {
				t.Fatalf("expected conflicting evidence rejection, got %v", err)
			}
		})
	}
}

func TestFunctionalDeliveryRejectsInvalidatedEvidence(t *testing.T) {
	for _, reason := range []string{"renamed symbol", "new admission", "stale attestation"} {
		t.Run(reason, func(t *testing.T) {
			f := splitCandidates(t, false, reason == "renamed symbol")
			f.approveTask(t, "t1", "att-split-1", splitImpl, "preScanStrictDuplicates", f.base, f.candA)
			f.approveTask(t, "t2", "att-split-2", "b/b.go", "Two", f.candA, f.candB)
			f.runIntegratedManifest(t, "")
			policy, err := verification.LatestPolicy(f.ctx, f.db, f.runID)
			if err != nil {
				t.Fatal(err)
			}
			p := policy.Policy
			switch reason {
			case "new admission":
				_, err = verification.AdmitVerification(f.ctx, f.db, verification.AdmitRequest{RunID: f.runID, Scope: verification.ScopeRun, CandidateCommit: f.candB, BaselineCommit: f.candA, RuntimeIdentity: p.RuntimeIdentity, DependencyIdentity: p.DependencyIdentity, ProtectedTestsHash: p.ProtectedTestsHash})
			case "stale attestation":
				_, err = f.db.ExecContext(f.ctx, "UPDATE verification_attestations SET created_at='2000-01-01T00:00:00Z' WHERE run_id=?", f.runID)
			}
			if err != nil {
				t.Fatal(err)
			}
			journal := orchestrator.NewLocalLoopJournal(f.db)
			if _, err := orchestrator.WriteDeliveryManifest(f.ctx, f.db, journal, orchestrator.LoopConfig{RunID: f.runID, RunDir: t.TempDir(), CorrelationID: "c"}); err == nil || !strings.Contains(err.Error(), "functional coverage") {
				t.Fatalf("expected functional coverage rejection, got %v", err)
			}
		})
	}
}
