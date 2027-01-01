package verification

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir}, args...)
	cmd := exec.Command("git", full...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.invalid",
		"GIT_CONFIG_NOSYSTEM=1",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestRestoreProtectedExecutableCheck(t *testing.T) {
	source, dest := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(source, "scripts"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "scripts", "check"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := restoreProtected(source, dest, []string{"scripts/check"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dest, "scripts", "check"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0700 {
		t.Fatalf("protected check mode = %04o, want 0700", info.Mode().Perm())
	}
}

func candidateRepo(t *testing.T) (string, string, string) {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scripts", "check"), []byte("weak project check\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.txt"), []byte("base\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "base")
	base := git(t, dir, "rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(dir, "scripts", "check"), []byte("agent weakened the check\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.txt"), []byte("candidate\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "candidate")
	cand := git(t, dir, "rev-parse", "HEAD")
	return dir, base, cand
}

func protectedRoot(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scripts", "check"), []byte("trusted acceptance check\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runnerPolicy(t *testing.T, criteria CriteriaVersion, protected bool) PolicyVersion {
	t.Helper()
	paths := []string(nil)
	if protected {
		paths = []string{"scripts/check"}
	}
	p := Policy{
		CriteriaVersion:    criteria.Criteria.Version,
		Checks:             []Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"C1"}}},
		ProtectedPaths:     paths,
		ProtectedTestsHash: HashBytes([]byte("protected")), RuntimeIdentity: "fake-runtime/v1", DependencyIdentity: "deps/sha256:test",
	}
	p.Version = criteria.Criteria.Version
	return PolicyVersion{Policy: p, Hash: PolicyHash(p)}
}

func admitFor(db *storage.DB) func(context.Context) error {
	return func(ctx context.Context) error { return AdmitDomain(ctx, db, testRun) }
}

func runnerAdmission(t *testing.T, db *storage.DB, protectedRoot, base, cand string, policy PolicyVersion) Admission {
	t.Helper()
	hash, err := ProtectedIdentity(protectedRoot, policy.Policy.ProtectedPaths)
	if err != nil {
		t.Fatal(err)
	}
	adm, err := AdmitVerification(context.Background(), db, AdmitRequest{
		RunID: testRun, Scope: ScopeTask, TaskID: testTask, AttemptID: testAtt,
		CandidateCommit: cand, BaselineCommit: base,
		RuntimeIdentity: "fake-runtime/v1", DependencyIdentity: "deps/sha256:test", ProtectedTestsHash: hash,
	})
	if err != nil {
		t.Fatal(err)
	}
	return adm
}

func runnerRequest(ws, protected, base, cand string, criteria CriteriaVersion, policy PolicyVersion, adm Admission) VerifyRequest {
	return VerifyRequest{
		RunID: testRun, TaskID: testTask, AttemptID: testAtt,
		Workspace: ws, ProtectedRoot: protected,
		CandidateRef: "refs/vibe/checkpoints/run-1/candidate", CandidateCommit: cand, BaselineCommit: base,
		Criteria: criteria, Policy: policy, ChangedFiles: []string{"app.txt"}, Admission: adm,
	}
}

func TestRunnerRestoresProtectedTestsAndLeavesSourceUntouched(t *testing.T) {
	ws, base, cand := candidateRepo(t)
	prot := protectedRoot(t)
	criteria := CriteriaVersion{Criteria: Criteria{Version: 1, Requirements: []Criterion{{ID: "C1", Text: "trusted", Mandatory: true}}}}
	criteria.Hash = CriteriaHash(criteria.Criteria)
	policy := runnerPolicy(t, criteria, true)
	before, err := TreeHash(ws)
	if err != nil {
		t.Fatal(err)
	}
	var sawDisposable bool
	db, _ := fixture(t)
	adm := runnerAdmission(t, db, prot, base, cand, policy)
	r := Runner{Admit: admitFor(db), Runtime: FakeRuntime{Handler: func(req RuntimeRequest) (RuntimeOutcome, error) {
		check, err := os.ReadFile(filepath.Join(req.WorkDir, "scripts", "check"))
		if err != nil {
			return RuntimeOutcome{}, err
		}
		app, err := os.ReadFile(filepath.Join(req.WorkDir, "app.txt"))
		if err != nil {
			return RuntimeOutcome{}, err
		}
		if string(check) != "trusted acceptance check\n" || string(app) != "candidate\n" {
			return RuntimeOutcome{ExitCode: 1, Stdout: "tampered"}, nil
		}
		sawDisposable = true
		if err := os.WriteFile(filepath.Join(req.WorkDir, "gate.log"), []byte("ran"), 0o600); err != nil {
			return RuntimeOutcome{}, err
		}
		return RuntimeOutcome{ExitCode: 0}, nil
	}}}
	m, err := r.Run(context.Background(), runnerRequest(ws, prot, base, cand, criteria, policy, adm))
	if err != nil {
		t.Fatal(err)
	}
	if !sawDisposable || m.Status != StatusPassed || len(m.Results) != 1 || !m.Results[0].Passed {
		t.Fatalf("manifest: %+v", m)
	}
	if m.ProtectedTestsHash == "" || m.CandidateCommit != cand || m.BaselineCommit != base {
		t.Fatalf("identities: %+v", m)
	}
	if err := ValidateManifest(m); err != nil {
		t.Fatal(err)
	}
	after, err := TreeHash(ws)
	if err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Fatal("authoritative source tree changed")
	}
	if got := git(t, ws, "show", cand+":scripts/check"); got != "agent weakened the check" {
		t.Fatalf("source candidate was modified: %q", got)
	}
	if _, err := os.Stat(filepath.Join(ws, "gate.log")); !os.IsNotExist(err) {
		t.Fatal("gate side effect leaked into the authoritative workspace")
	}
}

func TestRunnerRestoresRunOnlyProtectedTestOnlyAtRunScope(t *testing.T) {
	ws, base, _ := candidateRepo(t)
	rel := "internal/cli/m5_public_test.go"
	if err := os.MkdirAll(filepath.Dir(filepath.Join(ws, rel)), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, rel), []byte("candidate copy"), 0600); err != nil {
		t.Fatal(err)
	}
	git(t, ws, "add", rel)
	git(t, ws, "commit", "-qm", "tracked run-only test")
	cand := git(t, ws, "rev-parse", "HEAD")
	prot := protectedRoot(t)
	if err := os.MkdirAll(filepath.Join(prot, "internal", "cli"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prot, "internal", "cli", "m5_public_test.go"), []byte("package cli\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	criteria := CriteriaVersion{Criteria: Criteria{Version: 1, Requirements: []Criterion{{ID: "C1", Text: "t", Mandatory: true}}}}
	criteria.Hash = CriteriaHash(criteria.Criteria)
	policy := runnerPolicy(t, criteria, true)
	policy.Policy.ProtectedPaths = []string{"scripts/check", "internal/cli/m5_public_test.go"}
	policy.Policy.RunOnlyProtectedPaths = []string{"internal/cli/m5_public_test.go"}
	policy.Hash = PolicyHash(policy.Policy)
	if err := ValidatePolicy(policy.Policy, &criteria.Criteria); err != nil {
		t.Fatal(err)
	}
	db, _ := fixture(t)
	for _, scope := range []string{ScopeTask, ScopeRun} {
		task, attempt := testTask, testAtt
		if scope == ScopeRun {
			task, attempt = "", ""
		}
		hash, err := ProtectedIdentity(prot, policy.Policy.ProtectedPaths)
		if err != nil {
			t.Fatal(err)
		}
		adm, err := AdmitVerification(context.Background(), db, AdmitRequest{
			RunID: testRun, Scope: scope, TaskID: task, AttemptID: attempt,
			CandidateCommit: cand, BaselineCommit: base,
			RuntimeIdentity: "fake-runtime/v1", DependencyIdentity: "deps/sha256:test", ProtectedTestsHash: hash,
		})
		if err != nil {
			t.Fatal(err)
		}
		sawPublic := false
		r := Runner{Admit: admitFor(db), Runtime: FakeRuntime{Handler: func(req RuntimeRequest) (RuntimeOutcome, error) {
			check, err := os.ReadFile(filepath.Join(req.WorkDir, "scripts", "check"))
			if err != nil || string(check) != "trusted acceptance check\n" {
				return RuntimeOutcome{ExitCode: 1, Stdout: "protected check missing"}, nil
			}
			data, statErr := os.ReadFile(filepath.Join(req.WorkDir, rel))
			if scope == ScopeRun && string(data) != "package cli\n" {
				t.Error("run did not restore trusted source")
			}
			sawPublic = statErr == nil
			return RuntimeOutcome{ExitCode: 0}, nil
		}}}
		req := runnerRequest(ws, prot, base, cand, criteria, policy, adm)
		req.TaskID, req.AttemptID = task, attempt
		if scope == ScopeRun {
			req.TaskID, req.AttemptID = "", ""
		}
		m, err := r.Run(context.Background(), req)
		if err != nil || m.Status != StatusPassed {
			t.Fatalf("scope %s manifest=%+v err=%v", scope, m, err)
		}
		if scope == ScopeTask && sawPublic {
			t.Fatal("task scope saw run-only public test")
		}
		if scope == ScopeRun && !sawPublic {
			t.Fatal("run scope missing run-only public test")
		}
		if m.ProtectedTestsHash != hash {
			t.Fatalf("scope %s protected hash = %s want %s", scope, m.ProtectedTestsHash, hash)
		}
	}
}

func TestRunnerMandatoryFailureAndNoHostFallback(t *testing.T) {
	ws, base, cand := candidateRepo(t)
	prot := protectedRoot(t)
	criteria := CriteriaVersion{Criteria: Criteria{Version: 1, Requirements: []Criterion{{ID: "C1", Text: "t", Mandatory: true}}}}
	criteria.Hash = CriteriaHash(criteria.Criteria)
	policy := runnerPolicy(t, criteria, false)
	db, _ := fixture(t)
	adm := runnerAdmission(t, db, prot, base, cand, policy)
	r := Runner{Admit: admitFor(db), Runtime: FakeRuntime{Handler: func(RuntimeRequest) (RuntimeOutcome, error) {
		return RuntimeOutcome{ExitCode: 1, Stdout: "red"}, nil
	}}}
	m, err := r.Run(context.Background(), runnerRequest(ws, prot, base, cand, criteria, policy, adm))
	if err != nil {
		t.Fatal(err)
	}
	if m.Status != StatusFailed || m.Results[0].Passed {
		t.Fatalf("mandatory red must fail: %+v", m)
	}
	noRuntime := Runner{}
	if _, err := noRuntime.Run(context.Background(), runnerRequest(ws, prot, base, cand, criteria, policy, adm)); err == nil {
		t.Fatal("a runner without an isolated runtime must fail closed")
	}
	r.Runtime = FakeRuntime{Handler: func(RuntimeRequest) (RuntimeOutcome, error) { return RuntimeOutcome{ExitCode: 0}, nil }}
	req := runnerRequest(ws, prot, base, cand, criteria, policy, adm)
	req.CandidateCommit = "not-a-commit"
	if _, err := r.Run(context.Background(), req); err == nil {
		t.Fatal("invalid commit must be rejected")
	}
}

func TestRunnerRecordsBoundedRedactedCheckFinding(t *testing.T) {
	ws, base, cand := candidateRepo(t)
	prot := protectedRoot(t)
	criteria := CriteriaVersion{Criteria: Criteria{Version: 1, Requirements: []Criterion{{ID: "C1", Text: "t", Mandatory: true}}}}
	criteria.Hash = CriteriaHash(criteria.Criteria)
	policy := runnerPolicy(t, criteria, false)
	db, _ := fixture(t)
	adm := runnerAdmission(t, db, prot, base, cand, policy)
	r := Runner{Admit: admitFor(db), Runtime: FakeRuntime{Handler: func(RuntimeRequest) (RuntimeOutcome, error) {
		return RuntimeOutcome{ExitCode: 1, Stdout: "public PRD check failed: DUPLICATE_INPUT missing token=supersecret\n" + strings.Repeat("x", 5000)}, nil
	}}}
	m, err := r.Run(context.Background(), runnerRequest(ws, prot, base, cand, criteria, policy, adm))
	if err != nil {
		t.Fatal(err)
	}
	if m.Status != StatusFailed || len(m.Results) != 1 || m.Results[0].Passed {
		t.Fatalf("manifest: %+v", m)
	}
	excerpt := m.Results[0].OutputExcerpt
	if !strings.Contains(excerpt, "DUPLICATE_INPUT") {
		t.Fatalf("public finding missing from excerpt: %q", excerpt)
	}
	if strings.Contains(excerpt, "supersecret") {
		t.Fatalf("secret leaked into excerpt: %q", excerpt)
	}
	if runes := []rune(excerpt); len(runes) > maxCheckOutputExcerpt+1 {
		t.Fatalf("excerpt not bounded: %d runes", len(runes))
	}
	if err := ValidateManifest(m); err != nil {
		t.Fatalf("manifest with excerpt invalid: %v", err)
	}
}

func TestRunnerExcerptPrefersFailureLinesOverEarlyPackageNoise(t *testing.T) {
	ws, base, cand := candidateRepo(t)
	prot := protectedRoot(t)
	criteria := CriteriaVersion{Criteria: Criteria{Version: 1, Requirements: []Criterion{{ID: "C1", Text: "t", Mandatory: true}}}}
	criteria.Hash = CriteriaHash(criteria.Criteria)
	policy := runnerPolicy(t, criteria, false)
	db, _ := fixture(t)
	adm := runnerAdmission(t, db, prot, base, cand, policy)
	noise := strings.Repeat("ok  \tgithub.com/example/pkg\t0.001s\n", 200)
	fail := "--- FAIL: TestM5PublicMissingRoomRejected (0.00s)\n    m5_public_test.go:50: missing room = 201, want 4xx token=supersecret\n" + "FA" + "IL\n" + "FAIL\tbooking-system/internal/api\t0.004s\n"
	r := Runner{Admit: admitFor(db), Runtime: FakeRuntime{Handler: func(RuntimeRequest) (RuntimeOutcome, error) {
		return RuntimeOutcome{ExitCode: 1, Stdout: noise + fail}, nil
	}}}
	m, err := r.Run(context.Background(), runnerRequest(ws, prot, base, cand, criteria, policy, adm))
	if err != nil {
		t.Fatal(err)
	}
	excerpt := m.Results[0].OutputExcerpt
	for _, want := range []string{"TestM5PublicMissingRoomRejected", "missing room = 201, want 4xx"} {
		if !strings.Contains(excerpt, want) {
			t.Fatalf("failure detail %q missing from excerpt: %q", want, excerpt)
		}
	}
	if strings.Contains(excerpt, "supersecret") {
		t.Fatalf("secret leaked: %q", excerpt)
	}
	if runes := []rune(excerpt); len(runes) > maxCheckOutputExcerpt+1 {
		t.Fatalf("excerpt not bounded: %d runes", len(runes))
	}
}

func TestRunnerDetectsAuthoritativeMutation(t *testing.T) {
	ws, base, cand := candidateRepo(t)
	prot := protectedRoot(t)
	criteria := CriteriaVersion{Criteria: Criteria{Version: 1, Requirements: []Criterion{{ID: "C1", Text: "t", Mandatory: true}}}}
	criteria.Hash = CriteriaHash(criteria.Criteria)
	policy := runnerPolicy(t, criteria, false)
	db, _ := fixture(t)
	adm := runnerAdmission(t, db, prot, base, cand, policy)
	r := Runner{Admit: admitFor(db), Runtime: FakeRuntime{Handler: func(RuntimeRequest) (RuntimeOutcome, error) {
		return RuntimeOutcome{ExitCode: 0}, os.WriteFile(filepath.Join(ws, "rogue.txt"), []byte("x"), 0o600)
	}}}
	if _, err := r.Run(context.Background(), runnerRequest(ws, prot, base, cand, criteria, policy, adm)); err == nil || !strings.Contains(err.Error(), "authoritative source changed") {
		t.Fatalf("side effect must be detected: %v", err)
	}
}

func TestSafeRelativePath(t *testing.T) {
	for _, good := range []string{"app.txt", "scripts/check", "docs/a.md"} {
		if !SafeRelativePath(good) {
			t.Fatalf("%q should be safe", good)
		}
	}
	for _, bad := range []string{"", "/etc/passwd", "../x", "a/../../x", "a\\b", "a//b", "./a", "a/./b"} {
		if SafeRelativePath(bad) {
			t.Fatalf("%q should be unsafe", bad)
		}
	}
}

func TestRunnerRespectsQuarantine(t *testing.T) {
	db, _ := fixture(t)
	ctx := context.Background()
	ws, base, cand := candidateRepo(t)
	prot := protectedRoot(t)
	criteria := CriteriaVersion{Criteria: Criteria{Version: 1, Requirements: []Criterion{{ID: "C1", Text: "t", Mandatory: true}}}}
	criteria.Hash = CriteriaHash(criteria.Criteria)
	policy := runnerPolicy(t, criteria, false)
	adm := runnerAdmission(t, db, prot, base, cand, policy)
	if _, err := db.ExecContext(ctx, `INSERT INTO execution_domain_incidents(key, code, status, revision, created_at, updated_at)
		VALUES('dom-v','manual','open',1,'2026-12-01T00:00:00Z','2026-12-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	called := false
	r := Runner{Admit: admitFor(db), Runtime: FakeRuntime{Handler: func(RuntimeRequest) (RuntimeOutcome, error) {
		called = true
		return RuntimeOutcome{ExitCode: 0}, nil
	}}}
	if _, err := r.Run(ctx, runnerRequest(ws, prot, base, cand, criteria, policy, adm)); !errors.Is(err, ErrQuarantined) {
		t.Fatalf("quarantine must block: %v", err)
	}
	if called {
		t.Fatal("runtime must not be invoked while quarantined")
	}
}

func TestExtractCandidatePreservesSafeBaselineSymlink(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	if err := os.MkdirAll(filepath.Join(dir, "skills", ".agents"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "skills", ".agents", "note"), []byte("ok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".agents"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../skills/.agents", filepath.Join(dir, ".agents", "skills")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "baseline")
	commit := git(t, dir, "rev-parse", "HEAD")
	dest := t.TempDir()
	if err := extractCandidate(context.Background(), dir, commit, dest, 1<<20); err != nil {
		t.Fatal(err)
	}
	target, err := os.Readlink(filepath.Join(dest, ".agents", "skills"))
	if err != nil {
		t.Fatal(err)
	}
	if target != "../skills/.agents" {
		t.Fatalf("link target = %q", target)
	}
}

func TestExtractCandidateRejectsEscapingSymlink(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	if err := os.MkdirAll(filepath.Join(dir, ".agents"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../outside", filepath.Join(dir, ".agents", "skills")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "unsafe")
	commit := git(t, dir, "rev-parse", "HEAD")
	if err := extractCandidate(context.Background(), dir, commit, t.TempDir(), 1<<20); err == nil {
		t.Fatal("escaping symlink accepted")
	}
}
