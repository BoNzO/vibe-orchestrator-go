package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func e2eWrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func e2eGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=E2E", "GIT_AUTHOR_EMAIL=e2e@example.invalid",
		"GIT_COMMITTER_NAME=E2E", "GIT_COMMITTER_EMAIL=e2e@example.invalid", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestHardenedEndToEndSyntheticBoundaries(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	// Owner-authorized hardened creation.
	if err := db.CreateHardenedRun(ctx, db, "run-e2e", "verifying", "prd-hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-1", Text: "produce app", AcceptanceCriteria: "app exists"}},
		Tasks:         []contracts.PlanTask{{ID: "t1", Title: "Produce app", Description: "synthetic developer", DependsOn: []string{}, RequirementIDs: []string{"FR-1"}, AcceptanceCriteria: []string{"app"}, ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}}},
		Risks:         []string{}, OpenQuestions: []string{},
	}
	if err := db.CreatePlanVersion(ctx, db, "pv-e2e", "run-e2e", 1, plan); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, "run-e2e", "pv-e2e", "verifying", plan.Tasks); err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateRun(ctx, db, "run-e2e", "verifying", "pv-e2e", ""); err != nil {
		t.Fatal(err)
	}
	// Real Git baseline and synthetic developer candidate.
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	e2eGit(t, repo, "init", "-q")
	e2eWrite(t, filepath.Join(repo, "app_test.go"), []byte("package app\nimport (\"os\";\"testing\")\nfunc TestMarker(t *testing.T){b,e:=os.ReadFile(\"app.txt\");if e!=nil||len(b)==0{t.Fatal(e)}}\n"))
	e2eWrite(t, filepath.Join(repo, "app.txt"), []byte("baseline\n"))
	e2eWrite(t, filepath.Join(repo, "scripts", "check"), []byte("weak\n"))
	e2eGit(t, repo, "add", ".")
	e2eGit(t, repo, "commit", "-qm", "baseline")
	base := e2eGit(t, repo, "rev-parse", "HEAD")
	e2eWrite(t, filepath.Join(repo, "app.txt"), []byte("candidate\n"))
	e2eWrite(t, filepath.Join(repo, "scripts", "check"), []byte("agent weakened\n"))
	e2eGit(t, repo, "add", ".")
	e2eGit(t, repo, "commit", "-qm", "candidate")
	candidate := e2eGit(t, repo, "rev-parse", "HEAD")

	// Real protected verification policy; synthetic runtime boundary only.
	protected := filepath.Join(root, "protected")
	e2eWrite(t, filepath.Join(protected, "scripts", "check"), []byte("trusted acceptance\n"))
	e2eWrite(t, filepath.Join(protected, "app_test.go"), []byte("package app\nimport (\"os\";\"testing\")\nfunc TestMarker(t *testing.T){b,e:=os.ReadFile(\"app.txt\");if e!=nil||len(b)==0{t.Fatal(e)}}\n"))
	protectedHash, err := verification.ProtectedIdentity(protected, []string{"scripts/check", "app_test.go"})
	if err != nil {
		t.Fatal(err)
	}
	criteria, err := verification.SaveCriteria(ctx, db, "run-e2e", "", verification.Criteria{Requirements: []verification.Criterion{{ID: "FR-1", Text: "trusted check", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	policy, err := verification.SavePolicy(ctx, db, "run-e2e", verification.Policy{
		CriteriaVersion: criteria.Criteria.Version,
		Checks: []verification.Check{
			{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"FR-1"}, Scope: verification.ScopeTask},
			{ID: "trusted-run", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"FR-1"}, Scope: verification.ScopeRun},
		},
		ProtectedPaths: []string{"scripts/check", "app_test.go"}, ProtectedTestsHash: protectedHash,
		RuntimeIdentity: "fake-runtime/v1", DependencyIdentity: "deps/e2e",
		FunctionalBindingVersion: verification.FunctionalBindingVersion,
		FunctionalBindings: []verification.FunctionalBinding{{
			RequirementID: "FR-1", CheckID: "trusted", TestFile: "app_test.go", TestName: "TestMarker",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Existing admission/continuity authority on clean temporary fixtures.
	cont := filepath.Join(root, "continuity.json")
	contToken := "e2e-owner-session"
	journalPath := filepath.Join(root, "state.db")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[{"db":"`+journalPath+`","status":"active","token":"`+contToken+`"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	authority := runtimeauthority.NewStore(filepath.Join(root, "authority.json"))
	authority.ContinuityPath = cont
	rec, guestToken, err := authority.Create(runtimeauthority.CreateRequest{DomainRoot: root, Journal: journalPath, VMName: "vm-e2e", MachineID: "machine-e2e", InstanceID: "instance-e2e", ContinuityToken: contToken})
	if err != nil {
		t.Fatal(err)
	}
	guest := runtimeauthority.Guest{DomainRoot: root, Journal: journalPath, VMName: "vm-e2e", MachineID: "machine-e2e", InstanceID: "instance-e2e", Epoch: rec.Epoch, Token: guestToken}
	// Existing gateway with a synthetic upstream boundary; no real provider call.
	gw, err := gateway.New("http://127.0.0.1:9", []byte("synthetic-key"), gatewayTestTransport{})
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	if _, err := gw.Authorize("intent-e2e", gateway.Route{Provider: "opencode-go", Model: "synthetic-model", Path: "/openai/v1/chat/completions"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 1024, MaxResponseBytes: 1024, MaxOutputTokens: 16, MaxCostUSD: 0.01, Timeout: 5 * time.Second}, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	atom, err := verification.NewAuthorityRuntime(authority, guest, verification.FakeRuntime{Name: "fake-runtime/v1", Handler: func(req verification.RuntimeRequest) (verification.RuntimeOutcome, error) {
		check, err := os.ReadFile(filepath.Join(req.WorkDir, "scripts", "check"))
		if err != nil {
			return verification.RuntimeOutcome{}, err
		}
		if string(check) != "trusted acceptance\n" {
			return verification.RuntimeOutcome{ExitCode: 1}, nil
		}
		return verification.RuntimeOutcome{ExitCode: 0, Stdout: "=== RUN   TestMarker\n--- PASS: TestMarker (0.00s)\nPASS\n"}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	// Real execution intent/result; synthetic developer writes the candidate commit.
	if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: "att-e2e", RunID: "run-e2e", TaskID: "t1", N: 1, Status: "succeeded"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE attempts SET ended_at='2000-01-01T00:00:00Z' WHERE id='att-e2e'`); err != nil {
		t.Fatal(err)
	}
	intent, err := db.PrepareExecutionIntent(ctx, "intent-e2e", "run-e2e", repo)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, "intent-e2e", intent.Revision, "refs/vibe/checkpoints/run-e2e/cp", base)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.AuthorizeExecutionIntent(ctx, "intent-e2e", intent.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, "intent-e2e", intent.Revision, "authorized", "reconciled", strings.Repeat("e", 64)); err != nil {
		t.Fatal(err)
	}
	if err := db.BindExecutionResult(ctx, storage.ExecutionResult{IntentID: "intent-e2e", AttemptID: "att-e2e", CandidateRef: "refs/vibe/checkpoints/run-e2e/candidate", CandidateCommit: candidate, OutputHash: strings.Repeat("c", 64), Evidence: strings.Repeat("e", 64)}); err != nil {
		t.Fatal(err)
	}
	// Admission must match policy and authority generation.
	adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{RunID: "run-e2e", Scope: verification.ScopeTask, TaskID: "t1", AttemptID: "att-e2e", CandidateCommit: candidate, BaselineCommit: base, RuntimeIdentity: "fake-runtime/v1", DependencyIdentity: "deps/e2e", ProtectedTestsHash: protectedHash})
	if err != nil {
		t.Fatal(err)
	}
	runner := verification.Runner{Runtime: atom, Admit: func(ctx context.Context) error { return verification.AdmitDomain(ctx, db, "run-e2e") }}
	manifest, err := runner.Run(ctx, verification.VerifyRequest{RunID: "run-e2e", TaskID: "t1", AttemptID: "att-e2e", Workspace: repo, ProtectedRoot: protected, CandidateRef: "refs/vibe/checkpoints/run-e2e/candidate", CandidateCommit: candidate, BaselineCommit: base, Criteria: criteria, Policy: policy, ChangedFiles: []string{"app.txt"}, Admission: adm})
	if err != nil {
		t.Fatal(err)
	}
	manifest, err = verification.SaveManifest(ctx, db, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verification.RecordAttestation(ctx, db, "run-e2e", protectedHash, "deps/e2e", "fake-runtime/v1"); err != nil {
		t.Fatal(err)
	}
	// Existing scheduler artifacts for approval.
	if err := db.CreateGateResult(ctx, db, storage.GateResult{ID: "g-e2e", RunID: "run-e2e", TaskID: "t1", AttemptID: "att-e2e", CommandJSON: `["go","version"]`, Passed: true}); err != nil {
		t.Fatal(err)
	}
	claimRaw, _ := json.Marshal(map[string]any{"version": 1, "interface": "Produce app", "implementation": "app.txt", "implementation_ref": "ref:app.txt", "proof": "trusted", "test_file": "app_test.go"})
	if err := db.CreateReview(ctx, db, "rev-e2e", "run-e2e", "t1", "att-e2e", "architect", contracts.Review{SchemaVersion: contracts.SchemaVersion, TaskID: "t1", Verdict: contracts.VerdictApprove, RequirementEvidence: map[string]string{"FR-1": string(claimRaw)}, Rationale: "ok"}); err != nil {
		t.Fatal(err)
	}
	// Task approval through the real lifecycle.
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-e2e", 1, "architect", "e2e", "corr-e2e"); err != nil {
		t.Fatal(err)
	}
	// Fresh run-scope final verification after approval.
	time.Sleep(2 * time.Millisecond)
	runAdm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{RunID: "run-e2e", Scope: verification.ScopeRun, CandidateCommit: candidate, BaselineCommit: base, RuntimeIdentity: "fake-runtime/v1", DependencyIdentity: "deps/e2e", ProtectedTestsHash: protectedHash})
	if err != nil {
		t.Fatal(err)
	}
	runManifest, err := runner.Run(ctx, verification.VerifyRequest{RunID: "run-e2e", Workspace: repo, ProtectedRoot: protected, CandidateRef: "refs/vibe/checkpoints/run-e2e/candidate", CandidateCommit: candidate, BaselineCommit: base, Criteria: criteria, Policy: policy, ChangedFiles: []string{"app.txt"}, Admission: runAdm})
	if err != nil {
		t.Fatal(err)
	}
	runManifest, err = verification.SaveManifest(ctx, db, runManifest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verification.RecordAttestation(ctx, db, "run-e2e", protectedHash, "deps/e2e", "fake-runtime/v1"); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApplyRunCompletion(ctx, db, "run-e2e", orchestrator.FinalGate{}, "e2e", "corr-e2e"); err != nil {
		t.Fatal(err)
	}
	// Mission Control read-only projection.
	run, err := db.GetRun(ctx, db, "run-e2e")
	if err != nil || run.Status != "completed" {
		t.Fatalf("run: %+v %v", run, err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "approved" {
		t.Fatalf("task: %+v %v", task, err)
	}
	ev, err := buildEvidence(ctx, db, "run-e2e")
	if err != nil {
		t.Fatal(err)
	}
	if !ev.Verification.Available || !ev.Verification.Applicable || ev.Verification.ApplicabilityLevel != "full" || len(ev.Verification.Fulfilled) != 1 || ev.Verification.Fulfilled[0] != "FR-1" {
		t.Fatalf("evidence: %+v", ev.Verification)
	}
	board, err := buildBoard(ctx, db, contracts.Config{}, root, "run-e2e")
	if err != nil || board.Status != "completed" {
		t.Fatalf("board: %+v %v", board, err)
	}
	changes, err := buildChanges(ctx, db, "run-e2e")
	if err != nil || !changes.Available || changes.CandidateCommit != candidate {
		t.Fatalf("changes: %+v %v", changes, err)
	}
	if board.Quarantine.RunOpen != 0 || board.Quarantine.DomainOpen != 0 || !board.Quarantine.Clean {
		t.Fatalf("unexpected quarantine effects: %+v", board.Quarantine)
	}
	if err := gw.Revoke("intent-e2e"); err != nil {
		t.Fatalf("gateway revoke: %v", err)
	}
	if err := gw.Revoke("intent-e2e"); err == nil {
		t.Fatal("revoked gateway grant remained known")
	}
	// Negative: a second authority cannot independently authorize this domain.
	if _, _, err := authority.Create(runtimeauthority.CreateRequest{DomainRoot: root, Journal: journalPath, VMName: "other", MachineID: "m2", InstanceID: "i2"}); !errors.Is(err, runtimeauthority.ErrExists) && !errors.Is(err, runtimeauthority.ErrContained) {
		t.Fatalf("second authority: %v", err)
	}
	// Negative: fence request invalidates the guest generation.
	fenced, err := authority.RequestFence(rec.Epoch, "e2e-negative")
	if err != nil {
		t.Fatal(err)
	}
	if err := authority.ValidateGuest(guest); err == nil {
		t.Fatal("stale generation accepted after fence")
	}
	// Negative: unresolved continuity blocks a guest even with a matching file.
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[{"db":"`+journalPath+`","status":"unresolved"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := authority.ValidateGuest(runtimeauthority.Guest{DomainRoot: root, Journal: journalPath, VMName: "vm-e2e", MachineID: "machine-e2e", InstanceID: "instance-e2e", Epoch: fenced.Epoch, Token: ""}); !errors.Is(err, runtimeauthority.ErrStale) && !errors.Is(err, runtimeauthority.ErrContained) && !errors.Is(err, runtimeauthority.ErrUnauthorized) {
		t.Fatalf("unresolved continuity must block: %v", err)
	}
	t.Logf("candidate_commit=%s baseline_commit=%s", candidate, base)
	t.Logf("task_manifest=%s task_manifest_hash=%s", manifest.ID, manifest.ManifestHash)
	t.Logf("run_manifest=%s run_manifest_hash=%s", runManifest.ID, runManifest.ManifestHash)
	t.Logf("run_status=%s task_status=%s attention=%v clean=%v", run.Status, task.Status, board.NeedsAttention, board.Quarantine.Clean)
}

type gatewayTestTransport struct{}

func (gatewayTestTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("synthetic upstream must not be called")
}
