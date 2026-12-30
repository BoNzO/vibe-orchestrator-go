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
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

type v2ManifestProject struct {
	Requirements   []string `json:"requirements"`
	PolicyFile     string   `json:"policy_file"`
	PolicySHA256   string   `json:"policy_sha256"`
	PublicTest     string   `json:"public_test"`
	PublicTestSHA  string   `json:"public_test_sha256"`
	TargetTestFile string   `json:"target_test_file"`
}

type v2Manifest struct {
	SchemaVersion   int                          `json:"schema_version"`
	PackageIdentity string                       `json:"package_identity"`
	ContractVersion int                          `json:"contract_version"`
	Projects        map[string]v2ManifestProject `json:"projects"`
}

// Regression (e): the new versioned policies for P1-P5 bind FR-01/FR-02 to
// named public behavioral tests and authorize task approval with real observed
// execution evidence from the verifier runner.
func TestFunctionalV2PoliciesApproveP1P5(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join("..", "..")
	manifestRaw, err := os.ReadFile(filepath.Join(root, "tests/benchmark/m5/functional-v2/manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest v2Manifest
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.PackageIdentity != "m5-functional-v2" || manifest.ContractVersion != 1 {
		t.Fatalf("wrong v2 package identity: %+v", manifest)
	}
	for _, project := range []string{"P1", "P2", "P3", "P4", "P5"} {
		t.Run(project, func(t *testing.T) {
			entry, ok := manifest.Projects[project]
			if !ok {
				t.Fatalf("missing manifest project %s", project)
			}
			policyRaw, err := os.ReadFile(filepath.Join(root, "tests/benchmark/m5/functional-v2", entry.PolicyFile))
			if err != nil {
				t.Fatal(err)
			}
			var policyTemplate verification.Policy
			if err := json.Unmarshal(policyRaw, &policyTemplate); err != nil {
				t.Fatal(err)
			}
			testRaw, err := os.ReadFile(filepath.Join(root, entry.PublicTest))
			if err != nil {
				t.Fatal(err)
			}
			if entry.TargetTestFile == "" || !strings.HasSuffix(entry.TargetTestFile, "_test.go") {
				t.Fatalf("invalid target test file %q", entry.TargetTestFile)
			}
			for _, rid := range []string{"FR-01", "FR-02"} {
				binding, ok := verification.FunctionalBindingFor(policyTemplate, rid)
				if !ok || binding.TestFile != entry.TargetTestFile || !strings.Contains(string(testRaw), "func "+binding.TestName+"(") {
					t.Fatalf("%s binding %s does not match public behavioral test: %+v", project, rid, binding)
				}
			}

			runID := "run-v2-" + strings.ToLower(project)
			attID := "att-v2-" + strings.ToLower(project)
			taskID := "t1"
			repo := filepath.Join(t.TempDir(), "repo")
			if err := os.MkdirAll(repo, 0o755); err != nil {
				t.Fatal(err)
			}
			chainGit(t, repo, "init", "-q")
			chainWrite(t, filepath.Join(repo, "go.mod"), "module v2fixture\n\ngo 1.23\n")
			chainGit(t, repo, "add", ".")
			chainGit(t, repo, "commit", "-qm", "baseline")
			base := chainGit(t, repo, "rev-parse", "HEAD")
			implPath := strings.TrimSuffix(entry.TargetTestFile, "_test.go") + "_functional_impl.go"
			chainWrite(t, filepath.Join(repo, implPath), "package m5fixture\n\nfunc M5FR01() {}\nfunc M5FR02() {}\n")
			chainGit(t, repo, "add", ".")
			chainGit(t, repo, "commit", "-qm", "candidate")
			cand := chainGit(t, repo, "rev-parse", "HEAD")

			protectedRoot := t.TempDir()
			chainWrite(t, filepath.Join(protectedRoot, entry.TargetTestFile), string(testRaw))

			// Completion requires the integrated manifest to postdate approval.
			db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = db.Close() })
			if err := db.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
				Requirements: []contracts.Requirement{
					{ID: "FR-01", Text: project + " new behavior", AcceptanceCriteria: "behavioral check passes"},
					{ID: "FR-02", Text: project + " preserved behavior", AcceptanceCriteria: "parity check passes"},
				},
				Tasks: []contracts.PlanTask{{
					ID: taskID, Title: project + " functional behavior", Description: "implement",
					DependsOn: []string{}, RequirementIDs: []string{"FR-01", "FR-02"},
					AcceptanceCriteria: []string{"FR-01", "FR-02"}, ExpectedFiles: []string{implPath},
					Verification: []string{"go test ./..."},
				}},
				Risks: []string{}, OpenQuestions: []string{},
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
			criteria, err := verification.SaveCriteria(ctx, db, runID, "", verification.Criteria{
				Requirements: []verification.Criterion{{ID: "C1", Text: project + " owner criterion", Mandatory: true}},
			})
			if err != nil {
				t.Fatal(err)
			}
			policy := policyTemplate
			policy.CriteriaVersion = criteria.Criteria.Version
			policy.ProtectedTestsHash, err = verification.ProtectedIdentity(protectedRoot, policy.ProtectedPaths)
			if err != nil {
				t.Fatal(err)
			}
			policy.RuntimeIdentity = "fake-v2/v1"
			policy.DependencyIdentity = "deps/v2"
			savedPolicy, err := verification.SavePolicy(ctx, db, runID, policy)
			if err != nil {
				t.Fatalf("v2 policy rejected: %v", err)
			}
			if savedPolicy.Policy.FunctionalBindingVersion != verification.FunctionalBindingVersion {
				t.Fatal("functional binding version lost")
			}
			if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
				if _, err := conn.ExecContext(ctx, `UPDATE tasks SET status='verifying' WHERE id=? AND run_id=?`, taskID, runID); err != nil {
					return err
				}
				if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: attID, RunID: runID, TaskID: taskID, N: 1, Status: "succeeded", LeaseToken: 1}); err != nil {
					return err
				}
				_, err := conn.ExecContext(ctx, `UPDATE attempts SET ended_at='2000-01-01T00:00:00Z' WHERE id=?`, attID)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			chainSeedResult(t, db, runID, "intent-"+runID, attID, base, cand, repo)
			claims := map[string]string{}
			for i, rid := range []string{"FR-01", "FR-02"} {
				binding, ok := verification.FunctionalBindingFor(savedPolicy.Policy, rid)
				if !ok {
					t.Fatalf("missing binding %s", rid)
				}
				symbol := "M5FR0" + string(rune('1'+i))
				raw, err := json.Marshal(map[string]any{
					"version": 1, "interface": project + " " + rid,
					"implementation": implPath, "implementation_ref": "ref:" + implPath + "#" + symbol,
					"proof": binding.CheckID, "test_file": binding.TestFile,
				})
				if err != nil {
					t.Fatal(err)
				}
				claims[rid] = string(raw)
			}
			if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
				return db.CreateReview(ctx, conn, "rev-"+runID, runID, taskID, attID, "architect", contracts.Review{
					SchemaVersion: contracts.SchemaVersion, TaskID: taskID, Verdict: contracts.VerdictApprove,
					RequirementEvidence: claims, Rationale: "complete v2 behavioral evidence",
				})
			}); err != nil {
				t.Fatal(err)
			}
			adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{
				RunID: runID, Scope: verification.ScopeTask, TaskID: taskID, AttemptID: attID,
				CandidateCommit: cand, BaselineCommit: base,
				RuntimeIdentity: "fake-v2/v1", DependencyIdentity: "deps/v2", ProtectedTestsHash: savedPolicy.Policy.ProtectedTestsHash,
			})
			if err != nil {
				t.Fatal(err)
			}
			integrated := false
			runner := verification.Runner{
				Runtime: verification.FakeRuntime{Name: "fake-v2/v1", Handler: func(req verification.RuntimeRequest) (verification.RuntimeOutcome, error) {
					data, err := os.ReadFile(filepath.Join(req.WorkDir, entry.TargetTestFile))
					if integrated {
						if err != nil || string(data) != string(testRaw) {
							t.Fatalf("integrated check %s missing protected source: %v", req.CheckID, err)
						}
					} else if !os.IsNotExist(err) {
						t.Fatalf("task check %s exposed protected test: %v", req.CheckID, err)
					}
					var out strings.Builder
					for _, binding := range verification.FunctionalBindingsForCheck(savedPolicy.Policy, req.CheckID) {
						out.WriteString("=== RUN   " + binding.TestName + "\n--- PASS: " + binding.TestName + " (0.00s)\n")
					}
					if out.Len() > 0 {
						out.WriteString("PASS\n")
					}
					return verification.RuntimeOutcome{ExitCode: 0, Stdout: out.String()}, nil
				}},
				Admit: func(ctx context.Context) error { return verification.AdmitDomain(ctx, db, runID) },
			}
			manifestOut, err := runner.Run(ctx, verification.VerifyRequest{
				RunID: runID, TaskID: taskID, AttemptID: attID, Workspace: repo, ProtectedRoot: protectedRoot,
				CandidateRef: "refs/vibe/checkpoints/" + runID + "/candidate", CandidateCommit: cand, BaselineCommit: base,
				Criteria: criteria, Policy: savedPolicy, Admission: adm,
			})
			if err != nil {
				t.Fatalf("runner: %v", err)
			}
			savedManifest, err := verification.SaveManifest(ctx, db, manifestOut)
			if err != nil {
				t.Fatalf("save manifest: %v", err)
			}
			if savedManifest.Status != verification.StatusPassed {
				t.Fatalf("manifest failed: %+v", savedManifest)
			}
			if _, err := verification.RecordAttestation(ctx, db, runID, adm.ProtectedTestsHash, adm.DependencyIdentity, adm.RuntimeIdentity); err != nil {
				t.Fatal(err)
			}
			in, err := orchestrator.BuildApprovalInput(ctx, db, taskID, attID, "architect")
			if err != nil || in.Functional == nil || !in.Functional.Complete || len(in.Functional.Rows) != 2 {
				t.Fatalf("task-local functional matrix incomplete: %+v err=%v", in.Functional, err)
			}
			for _, row := range in.Functional.Rows {
				if row.Satisfied || row.Status != "UNVERIFIED" || len(row.Proofs) != 0 {
					t.Fatalf("%s task approval falsely claimed integrated requirement proof: %+v", project, row)
				}
			}
			if err := orchestrator.ApplyTaskApproval(ctx, db, taskID, attID, 1, "architect", "owner", "c"); err != nil {
				t.Fatalf("%s functional approval rejected: %v", project, err)
			}
			// Requirement-level run-scope verification on the integrated candidate.
			runAdm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{
				RunID: runID, Scope: verification.ScopeRun, CandidateCommit: cand, BaselineCommit: base,
				RuntimeIdentity: "fake-v2/v1", DependencyIdentity: "deps/v2", ProtectedTestsHash: savedPolicy.Policy.ProtectedTestsHash,
			})
			if err != nil {
				t.Fatal(err)
			}
			integrated = true
			runManifestOut, err := runner.Run(ctx, verification.VerifyRequest{
				RunID: runID, Workspace: repo, ProtectedRoot: protectedRoot,
				CandidateRef: "refs/vibe/checkpoints/" + runID + "/candidate", CandidateCommit: cand, BaselineCommit: base,
				Criteria: criteria, Policy: savedPolicy, Admission: runAdm,
			})
			if err != nil {
				t.Fatalf("run runner: %v", err)
			}
			if runManifestOut.Status != verification.StatusPassed {
				t.Fatalf("run manifest failed: %+v", runManifestOut)
			}
			if _, err := verification.SaveManifest(ctx, db, runManifestOut); err != nil {
				t.Fatal(err)
			}
			if _, err := verification.RecordAttestation(ctx, db, runID, runAdm.ProtectedTestsHash, runAdm.DependencyIdentity, runAdm.RuntimeIdentity); err != nil {
				t.Fatal(err)
			}
			delivery, err := orchestrator.BuildDeliveryManifest(ctx, db, orchestrator.NewLocalLoopJournal(db), runID)
			if err != nil || len(delivery.Functional) != 2 {
				t.Fatalf("%s integrated delivery matrix missing: %+v err=%v", project, delivery.Functional, err)
			}
			for _, row := range delivery.Functional {
				if !row.Satisfied || row.Status != "VERIFIED" || len(row.Proofs) != 1 || row.Proofs[0].ProofOrigin != "verification_manifest" {
					t.Fatalf("%s row not verified from integrated manifest: %+v", project, row)
				}
			}
			dir := t.TempDir()
			if _, err := orchestrator.WriteDeliveryManifest(ctx, db, orchestrator.NewLocalLoopJournal(db), orchestrator.LoopConfig{RunID: runID, RunDir: dir, CorrelationID: "c"}); err != nil {
				t.Fatalf("%s integrated delivery rejected: %v", project, err)
			}
			// Exercise the T20 reader against real Go JSON, hashes and SQLite rows.
			cmd := exec.Command("python3", "-B", "-c", `
import json, sqlite3, sys
from pathlib import Path
sys.path.insert(0, "scripts/m5")
import run_t20_diagnostic as runner
with sqlite3.connect(Path(sys.argv[1]).as_uri()+"?mode=ro", uri=True) as db:
    db.row_factory = sqlite3.Row
    runner._verify_functional_delivery(db, json.loads(Path(sys.argv[2]).read_text()), sys.argv[3])
`, db.Path(), filepath.Join(dir, "delivery-manifest.json"), project)
			cmd.Dir = root
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("T20 rejected Go evidence: %v: %s", err, out)
			}
		})
	}
}
