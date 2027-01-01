package orchestrator_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func chainGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Chain", "GIT_AUTHOR_EMAIL=chain@example.invalid", "GIT_COMMITTER_NAME=Chain", "GIT_COMMITTER_EMAIL=chain@example.invalid", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func chainWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func chainSeedResult(t *testing.T, db *storage.DB, runID, intentID, attemptID, baseline, candidate, workspace string) {
	t.Helper()
	ctx := context.Background()
	intent, err := db.PrepareExecutionIntent(ctx, intentID, runID, workspace)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, intentID, intent.Revision, "refs/vibe/checkpoints/"+runID+"/"+intentID, baseline)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.AuthorizeExecutionIntent(ctx, intentID, intent.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, intentID, intent.Revision, "authorized", "reconciled", strings.Repeat("e", 64)); err != nil {
		t.Fatal(err)
	}
	result := storage.ExecutionResult{IntentID: intentID, AttemptID: attemptID, CandidateRef: "refs/vibe/checkpoints/" + runID + "/candidate-" + intentID, CandidateCommit: candidate, OutputHash: strings.Repeat("c", 64), Evidence: strings.Repeat("e", 64)}
	if err := db.BindExecutionResult(ctx, result); err != nil {
		t.Fatal(err)
	}
	if err := db.CompleteVerifiedExecutionResult(ctx, result, 4); err != nil {
		t.Fatal(err)
	}
}

func chainManifest(t *testing.T, ctx context.Context, db *storage.DB, runID, candidate, baseline, workspace, taskID, attemptID string, policy verification.PolicyVersion, criteria verification.CriteriaVersion) verification.Manifest {
	t.Helper()
	adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{RunID: runID, Scope: verification.ScopeTask, TaskID: taskID, AttemptID: attemptID, CandidateCommit: candidate, BaselineCommit: baseline, RuntimeIdentity: "runtime/v1", DependencyIdentity: "deps/v1", ProtectedTestsHash: verification.HashBytes([]byte("protected"))})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = workspace
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off")
	out, err := cmd.CombinedOutput()
	exit := 0
	if err != nil {
		exit = 1
	}
	sum := sha256.Sum256(out)
	var evidence []verification.FunctionalEvidence
	for _, binding := range verification.FunctionalBindingsForCheck(policy.Policy, "task-test") {
		_, err := os.Stat(filepath.Join(workspace, binding.TestFile))
		observed := err == nil
		evidence = append(evidence, verification.FunctionalEvidence{
			RequirementID: binding.RequirementID, TestFile: binding.TestFile, TestName: binding.TestName,
			Observed: observed, Passed: observed && exit == 0,
		})
	}
	m, err := verification.SaveManifest(ctx, db, verification.Manifest{
		AdmissionID: adm.ID, Scope: adm.Scope, RunID: runID, TaskID: taskID, AttemptID: attemptID,
		Workspace: workspace, CandidateRef: "refs/vibe/checkpoints/" + runID + "/candidate-" + taskID,
		CandidateCommit: candidate, BaselineCommit: baseline,
		CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash,
		PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash,
		RuntimeIdentity: adm.RuntimeIdentity, DependencyIdentity: adm.DependencyIdentity,
		ProtectedTestsHash: adm.ProtectedTestsHash,
		Results:            []verification.CheckResult{{ID: "task-test", CommandHash: verification.CommandHash([]string{"go", "test", "./..."}), ExitCode: exit, Passed: exit == 0, OutputHash: hex.EncodeToString(sum[:]), FunctionalEvidence: evidence}},
		Status:             map[bool]string{true: verification.StatusPassed, false: verification.StatusFailed}[exit == 0],
	})
	if err != nil {
		t.Fatalf("save manifest: %v output=%s", err, out)
	}
	if _, err := verification.RecordAttestation(ctx, db, runID, adm.ProtectedTestsHash, adm.DependencyIdentity, adm.RuntimeIdentity); err != nil {
		t.Fatal(err)
	}
	return m
}

func chainClaim(t *testing.T, id, iface, impl, proof, testFile string) map[string]string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"version": 1, "interface": iface, "implementation": impl, "implementation_ref": "ref:" + impl + "#" + map[string]string{"FR-01": "One", "FR-02": "Two", "FR-03": "Three"}[id], "proof": proof, "test_file": testFile})
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{id: string(raw)}
}

func TestFunctionalIntegratedEvidenceChainApprovesAndDelivers(t *testing.T) { runEvidenceChain(t, "") }

func TestFunctionalClaimCannotInventCoverage(t *testing.T) {
	for _, mode := range []string{"missing-test", "missing-symbol", "unauthorized", "conflict", "task-description", "production-as-test", "unrelated-file", "empty-test", "untested", "missing-output", "tampered-output"} {
		t.Run(mode, func(t *testing.T) { runEvidenceChain(t, mode) })
	}
}

func runEvidenceChain(t *testing.T, mode string) {
	ctx := context.Background()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	chainGit(t, repo, "init", "-q")
	chainWrite(t, filepath.Join(repo, "go.mod"), "module chain\n\ngo 1.23\n")
	chainGit(t, repo, "add", ".")
	chainGit(t, repo, "commit", "-qm", "baseline")
	base := chainGit(t, repo, "rev-parse", "HEAD")

	db := plannerDB(t)
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{
			{ID: "FR-01", Text: "feature one", AcceptanceCriteria: "one works"},
			{ID: "FR-02", Text: "feature two", AcceptanceCriteria: "two works"},
			{ID: "FR-03", Text: "feature three", AcceptanceCriteria: "three works"},
		},
		Tasks: []contracts.PlanTask{
			{ID: "t1", Title: "Feature one and two", Description: "a", RequirementIDs: []string{"FR-01", "FR-02"}, AcceptanceCriteria: []string{"one", "two"}, ExpectedFiles: []string{"a/a.go", "a/a_test.go"}, Verification: []string{"go test ./..."}},
			{ID: "t2", Title: "Feature three", Description: "b", DependsOn: []string{"t1"}, RequirementIDs: []string{"FR-03"}, AcceptanceCriteria: []string{"three"}, ExpectedFiles: []string{"b/b.go", "b/b_test.go"}, Verification: []string{"go test ./..."}},
		},
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateHardenedRun(ctx, conn, "run-chain", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-chain", "run-chain", 1, plan); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, "run-chain", "running", "pv-chain", ""); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-chain", "pv-chain", "pending", plan.Tasks)
	}); err != nil {
		t.Fatal(err)
	}
	covers := []string{"FR-01", "FR-02", "FR-03"}
	if mode == "unauthorized" {
		covers = []string{"FR-01", "FR-03"}
	}
	requirements := []verification.Criterion{}
	for _, id := range covers {
		requirements = append(requirements, verification.Criterion{ID: id, Text: "owner check " + id, Mandatory: true})
	}
	criteria, err := verification.SaveCriteria(ctx, db, "run-chain", "", verification.Criteria{Requirements: requirements})
	if err != nil {
		t.Fatal(err)
	}
	allBindings := []verification.FunctionalBinding{
		{RequirementID: "FR-01", CheckID: "task-test", TestFile: "a/a_test.go", TestName: "TestOne"},
		{RequirementID: "FR-02", CheckID: "task-test", TestFile: "a/a_test.go", TestName: "TestTwo"},
		{RequirementID: "FR-03", CheckID: "task-test", TestFile: "b/b_test.go", TestName: "TestThree"},
	}
	var bindings []verification.FunctionalBinding
	for _, binding := range allBindings {
		if slices.Contains(covers, binding.RequirementID) {
			bindings = append(bindings, binding)
		}
	}
	policy, err := verification.SavePolicy(ctx, db, "run-chain", verification.Policy{
		CriteriaVersion:    criteria.Criteria.Version,
		Checks:             []verification.Check{{ID: "task-test", Command: []string{"go", "test", "./..."}, Mandatory: true, Covers: covers, Scope: verification.ScopeTask}},
		ProtectedPaths:     []string{"a/a_test.go", "b/b_test.go"},
		ProtectedTestsHash: verification.HashBytes([]byte("protected")), RuntimeIdentity: "runtime/v1", DependencyIdentity: "deps/v1",
		FunctionalBindingVersion: verification.FunctionalBindingVersion,
		FunctionalBindings:       bindings,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Candidate A for task 1 with a real executable test.
	chainWrite(t, filepath.Join(repo, "a", "a.go"), "package a\n\nfunc One() int { return 1 }\nfunc Two() int { return 2 }\n")
	testSource := "package a\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) { if Two()!=2 {t.Fatal(2)} }\nfunc TestOne(t *testing.T) { if One() != 1 { t.Fatal(\"one\") } }\n"
	if mode == "untested" {
		testSource = strings.Replace(testSource, "TestTwo", "disabledTwo", 1)
	}
	chainWrite(t, filepath.Join(repo, "a", "a_test.go"), testSource)
	chainGit(t, repo, "add", ".")
	chainWrite(t, filepath.Join(repo, "notes.txt"), "not a test")
	chainWrite(t, filepath.Join(repo, "a", "empty_test.go"), "package a\n")
	chainGit(t, repo, "add", ".")
	chainGit(t, repo, "commit", "-qm", "candidate A")
	candA := chainGit(t, repo, "rev-parse", "HEAD")

	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if _, err := conn.ExecContext(ctx, `UPDATE tasks SET status='verifying' WHERE id='t1'`); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-1", RunID: "run-chain", TaskID: "t1", N: 1, Status: "succeeded", LeaseToken: 1}); err != nil {
			return err
		}
		_, err := conn.ExecContext(ctx, `UPDATE attempts SET ended_at='2000-01-01T00:00:00Z' WHERE id='att-1'`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	chainSeedResult(t, db, "run-chain", "intent-a", "att-1", base, candA, repo)
	m := chainManifest(t, ctx, db, "run-chain", candA, base, repo, "t1", "att-1", policy, criteria)
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateReview(ctx, conn, "rev-t1", "run-chain", "t1", "att-1", "architect", contracts.Review{SchemaVersion: contracts.SchemaVersion, TaskID: "t1", Verdict: contracts.VerdictApprove, RequirementEvidence: chainClaim(t, "FR-01", "Feature one", "a/a.go", "task-test", "a/a_test.go"), Rationale: "partial"})
	}); err != nil {
		t.Fatal(err)
	}
	// Missing FR-02 proof must reject approval.
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "owner", "c"); err == nil || !strings.Contains(err.Error(), "functional coverage") {
		t.Fatalf("incomplete evidence approved: %v", err)
	}
	if mode != "" {
		ev := chainClaim(t, "FR-02", "Feature two", "a/a.go", "task-test", "a/a_test.go")
		switch mode {
		case "missing-output", "tampered-output":
			gid := "trusted-" + m.ID + "-task-test"
			hash := ""
			if mode == "tampered-output" {
				hash = strings.Repeat("a", 64)
			}
			if err := db.CreateGateResult(ctx, db, storage.GateResult{ID: gid, RunID: "run-chain", TaskID: "t1", AttemptID: "att-1", CommandJSON: `["go","test","./..."]`, Passed: true, OutputHash: hash}); err != nil {
				t.Fatal(err)
			}
			ev["FR-02"] = strings.Replace(ev["FR-02"], "task-test", "gate:"+gid, 1)
		case "unrelated-file":
			ev["FR-02"] = strings.Replace(ev["FR-02"], "a/a_test.go", "notes.txt", 1)
		case "empty-test":
			ev["FR-02"] = strings.Replace(ev["FR-02"], "a/a_test.go", "a/empty_test.go", 1)
		case "missing-test":
			ev["FR-02"] = strings.Replace(ev["FR-02"], "a/a_test.go", "a/absent_test.go", 1)
		case "production-as-test":
			ev["FR-02"] = strings.Replace(ev["FR-02"], "a/a_test.go", "a/a.go", 1)
		case "missing-symbol":
			ev["FR-02"] = strings.Replace(ev["FR-02"], "ref:a/a.go#Two", "ref:a/a.go#Absent", 1)
		case "task-description":
			ev["FR-01"] = chainClaim(t, "FR-01", "Another description", "a/a.go", "task-test", "a/a_test.go")["FR-01"]
		case "conflict":
			ev["FR-01"] = strings.Replace(ev["FR-02"], "Feature two", "Other", 1)
		}
		if err := db.CreateReview(ctx, db, "rev-conflicting", "run-chain", "t1", "att-1", "architect", contracts.Review{SchemaVersion: contracts.SchemaVersion, TaskID: "t1", Verdict: contracts.VerdictApprove, RequirementEvidence: ev, Rationale: "claimed"}); err != nil {
			t.Fatal(err)
		}
		if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "owner", "c"); err == nil || !strings.Contains(err.Error(), "functional coverage") {
			t.Fatalf("invalid proof accepted or unrelated error: %v", err)
		}
		in, e := orchestrator.BuildApprovalInput(ctx, db, "t1", "att-1", "architect")
		if e != nil || in.Functional == nil || len(in.Functional.Rows) != 2 {
			t.Fatalf("missing matrix: %v", e)
		}
		want := "INVALID"
		if mode == "unauthorized" || mode == "missing-output" {
			want = "UNVERIFIED"
		}
		idx := 1
		if mode == "conflict" || mode == "task-description" {
			idx = 0
		}
		if string(in.Functional.Rows[idx].Status) != want {
			t.Fatalf("want %s, got %+v", want, in.Functional.Rows)
		}
		return
	}
	// Supply the missing explicit proof; approval now succeeds.
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateReview(ctx, conn, "rev-t1-fr02", "run-chain", "t1", "att-1", "architect", contracts.Review{SchemaVersion: contracts.SchemaVersion, TaskID: "t1", Verdict: contracts.VerdictApprove, RequirementEvidence: chainClaim(t, "FR-02", "Feature two", "a/a.go", "task-test", "a/a_test.go"), Rationale: "complete"})
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "owner", "c"); err != nil {
		t.Fatalf("complete task1 evidence rejected: %v", err)
	}
	// Candidate B for task 2 descends from A.
	chainWrite(t, filepath.Join(repo, "b", "b.go"), "package b\n\nfunc Three() int { return 3 }\n")
	chainWrite(t, filepath.Join(repo, "b", "b_test.go"), "package b\n\nimport \"testing\"\n\nfunc TestThree(t *testing.T) { if Three() != 3 { t.Fatal(\"three\") } }\n")
	chainGit(t, repo, "add", ".")
	chainGit(t, repo, "commit", "-qm", "candidate B")
	candB := chainGit(t, repo, "rev-parse", "HEAD")
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if _, err := conn.ExecContext(ctx, `UPDATE tasks SET status='verifying' WHERE id='t2'`); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-2", RunID: "run-chain", TaskID: "t2", N: 1, Status: "succeeded", LeaseToken: 1}); err != nil {
			return err
		}
		_, err := conn.ExecContext(ctx, `UPDATE attempts SET ended_at='2000-01-01T00:00:00Z' WHERE id='att-2'`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	chainSeedResult(t, db, "run-chain", "intent-b", "att-2", candA, candB, repo)
	chainManifest(t, ctx, db, "run-chain", candB, candA, repo, "t2", "att-2", policy, criteria)
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateReview(ctx, conn, "rev-t2", "run-chain", "t2", "att-2", "architect", contracts.Review{SchemaVersion: contracts.SchemaVersion, TaskID: "t2", Verdict: contracts.VerdictApprove, RequirementEvidence: chainClaim(t, "FR-03", "Feature three", "b/b.go", "task-test", "b/b_test.go"), Rationale: "ok"})
	}); err != nil {
		t.Fatal(err)
	}
	journal := orchestrator.NewLocalLoopJournal(db)
	// Before task 2 approval, delivery must be rejected as incomplete.
	if _, err := orchestrator.WriteDeliveryManifest(ctx, db, journal, orchestrator.LoopConfig{RunID: "run-chain", RunDir: t.TempDir(), CorrelationID: "d"}); err == nil || !strings.Contains(err.Error(), "functional coverage") {
		t.Fatalf("delivery accepted incomplete coverage: %v", err)
	}
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t2", "att-2", 1, "architect", "owner", "c"); err != nil {
		t.Fatalf("complete task2 evidence rejected: %v", err)
	}
	dir := t.TempDir()
	if m, err := orchestrator.BuildDeliveryManifest(ctx, db, journal, "run-chain"); err != nil || len(m.Functional) != 3 {
		t.Fatalf("delivery manifest precheck: functional=%+v incomplete=%v err=%v", m.Functional, m.Incomplete, err)
	} else {
		for _, row := range m.Functional {
			if !row.Satisfied {
				t.Fatalf("unsatisfied row: %+v incomplete=%v", row, m.Incomplete)
			}
		}
	}
	if _, err := orchestrator.WriteDeliveryManifest(ctx, db, journal, orchestrator.LoopConfig{RunID: "run-chain", RunDir: dir, CorrelationID: "d"}); err != nil {
		t.Fatalf("integrated delivery rejected: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "delivery-manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var dm orchestrator.DeliveryManifest
	if err := json.Unmarshal(raw, &dm); err != nil {
		t.Fatal(err)
	}
	seen := map[string]orchestrator.FunctionalRequirementSummary{}
	for _, row := range dm.Functional {
		seen[row.RequirementID] = row
	}
	if len(seen) != 3 || dm.Candidate != candB {
		t.Fatalf("delivery coverage/candidate wrong: %+v candidate=%s", dm.Functional, dm.Candidate)
	}
	for _, id := range []string{"FR-01", "FR-02"} {
		row := seen[id]
		if !row.Satisfied || row.Status != "VERIFIED" || len(row.Proofs) != 1 || row.Proofs[0].CandidateCommit != candA || row.Proofs[0].ProofOrigin != "verification_manifest" || row.Proofs[0].TaskID != "t1" || row.Proofs[0].AttemptID != "att-1" {
			t.Fatalf("%s provenance lost: %+v", id, row)
		}
	}
	if row := seen["FR-03"]; !row.Satisfied || len(row.Proofs) != 1 || row.Proofs[0].CandidateCommit != candB || row.Proofs[0].TaskID != "t2" {
		t.Fatalf("FR-03 provenance lost: %+v", row)
	}
	_ = verification.StatusPassed
	_ = time.Now
}
