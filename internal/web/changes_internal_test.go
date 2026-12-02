package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func gitCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.invalid",
		"GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.invalid", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func changesFixture(t *testing.T) (*storage.DB, string, string, string) {
	t.Helper()
	ctx := context.Background()
	repo := t.TempDir()
	gitCmd(t, repo, "init", "-q")
	if err := os.WriteFile(filepath.Join(repo, "app.txt"), []byte("base\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "secret.txt"), []byte("base secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, repo, "add", ".")
	gitCmd(t, repo, "commit", "-qm", "base")
	base := gitCmd(t, repo, "rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(repo, "app.txt"), []byte("candidate\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "secret.txt"), []byte("unrelated secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, repo, "add", ".")
	gitCmd(t, repo, "commit", "-qm", "candidate")
	cand := gitCmd(t, repo, "rev-parse", "HEAD")

	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-1", "running", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-1", Text: "t", AcceptanceCriteria: "a"}},
		Tasks:         []contracts.PlanTask{{ID: "t-1", Title: "one", Description: "d", DependsOn: []string{}, RequirementIDs: []string{"FR-1"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}}},
		Risks:         []string{}, OpenQuestions: []string{},
	}
	if err := db.CreatePlanVersion(ctx, db, "pv-1", "run-1", 1, plan); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, "run-1", "pv-1", "approved", plan.Tasks); err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateRun(ctx, db, "run-1", "running", "pv-1", ""); err != nil {
		t.Fatal(err)
	}
	intent, err := db.PrepareExecutionIntent(ctx, "intent-1", "run-1", repo)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, "intent-1", intent.Revision, "refs/vibe/checkpoints/run-1/cp", base)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.AuthorizeExecutionIntent(ctx, "intent-1", intent.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, "intent-1", intent.Revision, "authorized", "reconciled", strings.Repeat("e", 64)); err != nil {
		t.Fatal(err)
	}
	if err := db.BindExecutionResult(ctx, storage.ExecutionResult{
		IntentID: "intent-1", CandidateRef: "refs/vibe/checkpoints/run-1/candidate",
		CandidateCommit: cand, OutputHash: strings.Repeat("c", 64), Evidence: strings.Repeat("e", 64),
	}); err != nil {
		t.Fatal(err)
	}
	return db, repo, base, cand
}

func webPolicy(t *testing.T, db *storage.DB) (verification.CriteriaVersion, verification.PolicyVersion) {
	t.Helper()
	ctx := context.Background()
	criteria, err := verification.SaveCriteria(ctx, db, "run-1", "", verification.Criteria{Requirements: []verification.Criterion{{ID: "C1", Text: "must pass", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	policy, err := verification.SavePolicy(ctx, db, "run-1", verification.Policy{CriteriaVersion: criteria.Criteria.Version, Checks: []verification.Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"C1"}}}, ProtectedTestsHash: verification.HashBytes([]byte("p")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1"})
	if err != nil {
		t.Fatal(err)
	}
	return criteria, policy
}

func saveWebManifest(t *testing.T, db *storage.DB, base, cand string, files []string) {
	t.Helper()
	ctx := context.Background()
	criteria, policy := webPolicy(t, db)
	adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{
		RunID: "run-1", Scope: verification.ScopeRun, CandidateCommit: cand, BaselineCommit: base,
		RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1", ProtectedTestsHash: verification.HashBytes([]byte("p")),
	})
	if err != nil {
		t.Fatal(err)
	}
	m := verification.Manifest{
		AdmissionID: adm.ID, Scope: verification.ScopeRun, RunID: "run-1",
		CandidateRef: "refs/vibe/checkpoints/run-1/candidate", CandidateCommit: cand, BaselineCommit: base,
		CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash,
		PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash,
		RuntimeIdentity: adm.RuntimeIdentity, DependencyIdentity: adm.DependencyIdentity,
		ProtectedTestsHash: adm.ProtectedTestsHash,
		ChangedFiles:       files, Status: verification.StatusPassed,
		Results: []verification.CheckResult{{ID: "trusted", CommandHash: verification.CommandHash(policy.Policy.Checks[0].Command), Passed: true}},
	}
	if _, err := verification.SaveManifest(ctx, db, m); err != nil {
		t.Fatal(err)
	}
}

func TestChangesIsBoundedToAuthorizedFiles(t *testing.T) {
	db, _, base, cand := changesFixture(t)
	saveWebManifest(t, db, base, cand, []string{"app.txt"})
	view, err := buildChanges(context.Background(), db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if !view.Available || view.CandidateCommit != cand || view.BaselineCommit != base {
		t.Fatalf("view: %+v", view)
	}
	if len(view.Files) != 1 || view.Files[0].Path != "app.txt" || view.Files[0].Status != "M" {
		t.Fatalf("files: %+v", view.Files)
	}
	if !strings.Contains(view.Diff, "app.txt") || !strings.Contains(view.Diff, "+candidate") {
		t.Fatalf("diff missing authorized change: %s", view.Diff)
	}
	if strings.Contains(view.Diff, "secret.txt") || strings.Contains(view.Diff, "unrelated secret") {
		t.Fatalf("diff leaked an unauthorized path: %s", view.Diff)
	}
	if !view.EvidenceApplicable {
		t.Fatalf("full attested evidence should be applicable: %+v", view)
	}
}

func TestChangesRejectsUnsafePathsAndMissingCandidate(t *testing.T) {
	db, _, base, cand := changesFixture(t)
	saveWebManifest(t, db, base, cand, []string{"../secret.txt", "/etc/passwd", "app.txt"})
	view, err := buildChanges(context.Background(), db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(view.AuthorizedFiles) != 1 || view.AuthorizedFiles[0] != "app.txt" {
		t.Fatalf("unsafe paths must be dropped: %+v", view.AuthorizedFiles)
	}
	if strings.Contains(view.Diff, "secret.txt") {
		t.Fatal("unsafe path reached git")
	}
	if err := db.CreateRun(context.Background(), db, "run-2", "running", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	empty, err := buildChanges(context.Background(), db, "run-2")
	if err != nil || empty.Available || empty.Reason != "no candidate commit" {
		t.Fatalf("run without candidate: %+v %v", empty, err)
	}
}

func TestChangesTruncatesLargeDiff(t *testing.T) {
	db, repo, base, _ := changesFixture(t)
	if err := os.WriteFile(filepath.Join(repo, "big.txt"), []byte(strings.Repeat("x", changesDiffCap+4096)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, repo, "add", ".")
	gitCmd(t, repo, "commit", "-qm", "big")
	cand := gitCmd(t, repo, "rev-parse", "HEAD")
	saveWebManifest(t, db, base, cand, []string{"big.txt"})
	view, err := buildChanges(context.Background(), db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if !view.Available || !view.DiffTruncated || len(view.Diff) > changesDiffCap {
		t.Fatalf("truncation: available=%v truncated=%v len=%d", view.Available, view.DiffTruncated, len(view.Diff))
	}
}

func TestChangesRouteAndUnknownRun(t *testing.T) {
	db, _, base, cand := changesFixture(t)
	saveWebManifest(t, db, base, cand, []string{"app.txt"})
	s := &Server{db: db}
	s.routes()
	rec := httptest.NewRecorder()
	s.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/runs/run-1/changes", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var view ChangesView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil || !view.Available {
		t.Fatalf("body: %s %v", rec.Body.String(), err)
	}
	rec = httptest.NewRecorder()
	s.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/runs/missing/changes", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing run status=%d", rec.Code)
	}
}
