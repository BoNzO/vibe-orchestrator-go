package gates_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gates"
)

func TestValidateGateCommand(t *testing.T) {
	t.Parallel()
	if err := gates.ValidateGateCommand([]string{"go", "version"}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]string{nil, {}, {"go", ""}} {
		if err := gates.ValidateGateCommand(bad); err == nil {
			t.Fatalf("expected rejection of %q", bad)
		}
	}
}

func TestValidateMandatoryGateCommand(t *testing.T) {
	t.Parallel()
	for _, cmd := range [][]string{{"./scripts/check"}, {"scripts/check"}} {
		if err := gates.ValidateMandatoryGateCommand(cmd); err != nil {
			t.Fatalf("valid mandatory gate rejected: %v", err)
		}
	}
	for _, cmd := range [][]string{nil, {"go", "version"}, {"sh", "-c", "./scripts/check"}, {"./scripts/check", "--fast"}, {"./scripts/check", "unexpected"}} {
		if err := gates.ValidateMandatoryGateCommand(cmd); err == nil {
			t.Fatalf("accepted bypass: %q", cmd)
		}
	}
}

func TestCheckVerificationAllowlist(t *testing.T) {
	t.Parallel()
	for _, ok := range [][]string{
		{"go", "test", "./..."},
		{"go", "vet", "./..."},
		{"gofmt", "-l", "."},
		{"./scripts/check"},
		{"go", "version"},
	} {
		if err := gates.CheckVerificationAllowlist(ok); err != nil {
			t.Errorf("%q should be allowlisted: %v", ok, err)
		}
	}
	for _, bad := range [][]string{
		{"curl", "https://x"},
		{"go", "install", "./..."},
		{"sh", "-c", "go test ./..."},
		{"git", "push"},
		{"go"},
	} {
		if err := gates.CheckVerificationAllowlist(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestSplitVerification(t *testing.T) {
	t.Parallel()
	argv, err := gates.SplitVerification("go test ./... -run TestX")
	if err != nil {
		t.Fatal(err)
	}
	if len(argv) != 5 || argv[0] != "go" || argv[4] != "TestX" {
		t.Fatalf("argv: %q", argv)
	}
	for _, bad := range []string{"", "  ", "go test; rm -rf /", "go test $(x)", "a\nb", "go `test`"} {
		if _, err := gates.SplitVerification(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestRunGateSuccess(t *testing.T) {
	t.Parallel()
	out, err := gates.RunGate(context.Background(), gates.GateRequest{
		Command: []string{"go", "version"},
		WorkDir: t.TempDir(),
		Timeout: time.Minute,
		Env:     []string{"PATH=/usr/bin:/bin", "HOME=" + tempHome(t), "GOTELEMETRY=off"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Passed || out.ExitCode != 0 || out.TimedOut {
		t.Fatalf("outcome: %+v", out)
	}
	if out.OutputHash == "" || !strings.Contains(out.Excerpt, "go version") {
		t.Fatalf("evidence: %+v", out)
	}
}

func TestRunGateFailure(t *testing.T) {
	t.Parallel()
	out, err := gates.RunGate(context.Background(), gates.GateRequest{
		Command: []string{"go", "list", "./does-not-exist-xyz"},
		WorkDir: t.TempDir(),
		Timeout: time.Minute,
		Env:     []string{"PATH=/usr/bin:/bin", "HOME=" + tempHome(t), "GOTELEMETRY=off"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Passed || out.ExitCode == 0 {
		t.Fatalf("expected failure: %+v", out)
	}
}

func TestRunGateTimeout(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("sleep not available")
	}
	out, err := gates.RunGate(context.Background(), gates.GateRequest{
		Command: []string{"sleep", "30"},
		WorkDir: t.TempDir(),
		Timeout: 300 * time.Millisecond,
		Env:     []string{"PATH=/usr/bin:/bin"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !out.TimedOut || out.Passed {
		t.Fatalf("expected timeout: %+v", out)
	}
}

func initGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "HOME="+dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "test")
	if err := os.WriteFile(filepath.Join(dir, "base.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "baseline")
	return dir
}

func TestCollectChanges(t *testing.T) {
	t.Parallel()
	dir := initGitRepo(t)
	changes, err := gates.CollectChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes.All()) != 0 {
		t.Fatalf("clean repo: %+v", changes)
	}
	if err := os.WriteFile(filepath.Join(dir, "base.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "deep.txt"), []byte("d\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	changes, err = gates.CollectChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := changes.All()
	want := []string{"base.txt", "new.txt", "sub/deep.txt"}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
	if err := os.Remove(filepath.Join(dir, "base.txt")); err != nil {
		t.Fatal(err)
	}
	changes, err = gates.CollectChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range changes.Deleted {
		if p == "base.txt" {
			found = true
		}
	}
	if !found {
		t.Fatalf("deleted not reported: %+v", changes)
	}
	if _, err := gates.CollectChanges(t.TempDir()); err == nil {
		t.Fatal("expected error outside a git repo")
	}
}

func TestSnapshotChangesDetectsIgnoredFiles(t *testing.T) {
	t.Parallel()
	dir := initGitRepo(t)
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".env\n.vibe/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("before\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".vibe"), 0o700); err != nil {
		t.Fatal(err)
	}
	baseline, err := gates.SnapshotChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("after\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	after, err := gates.SnapshotChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	changes := gates.ChangesSince(baseline, after)
	if len(changes.All()) != 1 || changes.All()[0] != ".env" {
		t.Fatalf("ignored user file must be audited: %+v", changes)
	}
	if err := gates.ValidateDiff(dir, changes, nil, []string{"base.txt"}); err == nil {
		t.Fatal("undeclared edit to ignored .env must be rejected")
	}
	if err := os.WriteFile(filepath.Join(dir, ".vibe", "state.db"), []byte("changed state"), 0o600); err != nil {
		t.Fatal(err)
	}
	withState, err := gates.SnapshotChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	stateChanges := gates.ChangesSince(after, withState)
	if len(stateChanges.All()) != 1 || stateChanges.All()[0] != ".vibe/state.db" {
		t.Fatalf("agent edits to service state must be audited: %+v", stateChanges)
	}
	if err := gates.ValidateDiff(dir, stateChanges, nil, nil); err == nil {
		t.Fatal("edit to service state must be rejected")
	}
}

func TestValidateDiff(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	changes := gates.WorktreeChanges{
		Modified:  []string{"a.go"},
		Untracked: []string{"b.txt"},
	}
	if err := gates.ValidateDiff(dir, changes, []string{"a.go", "b.txt"}, []string{"a.go", "b.txt"}); err != nil {
		t.Fatalf("exact match rejected: %v", err)
	}
	if err := gates.ValidateDiff(dir, changes, []string{"a.go"}, []string{"a.go", "b.txt"}); err == nil {
		t.Fatal("expected undeclared change rejection")
	}
	if err := gates.ValidateDiff(dir, changes, []string{"a.go", "b.txt", "c.go"}, []string{"a.go", "b.txt", "c.go"}); err == nil {
		t.Fatal("expected missing file rejection")
	}
	if err := gates.ValidateDiff(dir, changes, []string{"a.go", "b.txt"}, []string{"a.go"}); err == nil {
		t.Fatal("expected unexpected-file rejection: b.txt is not in expected_files")
	}
	if err := gates.ValidateDiff(dir, changes, []string{"./a.go", "./b.txt"}, []string{"a.go", "b.txt"}); err != nil {
		t.Fatalf("./-prefixed claims should normalize: %v", err)
	}
	evil := gates.WorktreeChanges{Untracked: []string{"../escape.txt"}}
	if err := gates.ValidateDiff(dir, evil, []string{"../escape.txt"}, []string{"../escape.txt"}); err == nil {
		t.Fatal("expected traversal rejection")
	}
	reserved := gates.WorktreeChanges{Untracked: []string{".git/hooks/x"}}
	if err := gates.ValidateDiff(dir, reserved, []string{".git/hooks/x"}, []string{".git/hooks/x"}); err == nil {
		t.Fatal("expected reserved dir rejection")
	}
}

func TestCheckVerificationAllowlistRejectsWrites(t *testing.T) {
	t.Parallel()
	if err := gates.CheckVerificationAllowlist([]string{"go", "fmt", "./..."}); err == nil {
		t.Fatal("go fmt runs gofmt -w and must be rejected")
	}
	if err := gates.CheckVerificationAllowlist([]string{"gofmt", "-w", "."}); err == nil {
		t.Fatal("gofmt -w must be rejected: verification runs after diff validation")
	}
	if err := gates.CheckVerificationAllowlist([]string{"gofmt", "-l", "."}); err != nil {
		t.Fatalf("gofmt -l must stay allowed: %v", err)
	}
}

func TestRunGateEmptyEnvRejected(t *testing.T) {
	t.Parallel()
	_, err := gates.RunGate(context.Background(), gates.GateRequest{
		Command: []string{"go", "version"},
		WorkDir: t.TempDir(),
		Timeout: time.Minute,
	})
	if err == nil {
		t.Fatal("expected empty env rejection: fail closed, never inherit secrets")
	}
}

func TestGateGrandchildSpawner(t *testing.T) {
	if os.Getenv("VIBE_TEST_SPAWNER") == "" {
		t.Skip("grandchild spawner helper")
	}
	self, serr := os.Executable()
	if serr != nil {
		os.Exit(2)
	}
	child := exec.Command(self, "-test.run=^TestGrandchildHolder$")
	child.Env = append(os.Environ(), "VIBE_TEST_GRANDCHILD=1")
	child.Stdout = os.Stdout
	child.Stderr = os.Stderr
	detachGrandchild(child)
	if err := child.Start(); err != nil {
		os.Exit(2)
	}
	// Exit promptly while the grandchild keeps the pipe open.
	fmt.Println("done")
}

func TestGrandchildHolder(t *testing.T) {
	if os.Getenv("VIBE_TEST_GRANDCHILD") == "" {
		t.Skip("grandchild holder helper")
	}
	time.Sleep(30 * time.Second)
}

func TestRunGateGrandchild(t *testing.T) {
	t.Parallel()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	out, err := gates.RunGate(context.Background(), gates.GateRequest{
		Command: []string{self, "-test.run=^TestGateGrandchildSpawner$"},
		WorkDir: t.TempDir(),
		Timeout: 60 * time.Second,
		Env:     []string{"PATH=/usr/bin:/bin", "VIBE_TEST_SPAWNER=1"},
	})
	if time.Since(start) > 25*time.Second {
		t.Fatal("gate hung on escaped grandchild")
	}
	if err != nil {
		t.Fatalf("unexpected infra error: %v", err)
	}
	if out.Passed {
		// The group kill reaped the whole tree: full stream captured.
		if !strings.Contains(out.Excerpt, "done") {
			t.Fatalf("missing output: %+v", out)
		}
		return
	}
	// The grandchild escaped the process group: the only safe answer is
	// a capped failure, never a hang and never a green gate.
	if !out.OutputCapped {
		t.Fatalf("expected capped failure, got %+v", out)
	}
}

func TestRunGateOutputCapIsFailure(t *testing.T) {
	t.Parallel()
	out, err := gates.RunGate(context.Background(), gates.GateRequest{
		Command:   []string{"go", "version"},
		WorkDir:   t.TempDir(),
		Timeout:   time.Minute,
		MaxOutput: 10,
		Env:       []string{"PATH=/usr/bin:/bin", "HOME=" + tempHome(t), "GOTELEMETRY=off"},
	})
	if err != nil {
		t.Fatalf("cap must be a gate failure, not an infra error: %v", err)
	}
	if out.Passed || !out.OutputCapped {
		t.Fatalf("expected capped failure: %+v", out)
	}
}

func TestCollectChangesIgnoresGitDirEnv(t *testing.T) {
	// No t.Parallel: Setenv forbids it.
	dir := initGitRepo(t)
	t.Setenv("GIT_DIR", filepath.Join(dir, ".git", "nonexistent"))
	changes, err := gates.CollectChanges(dir)
	if err != nil {
		t.Fatalf("GIT_DIR must not redirect inspection: %v", err)
	}
	if len(changes.All()) != 0 {
		t.Fatalf("clean repo: %+v", changes)
	}
}

func TestCollectChangesIgnoresGitWorkTreeEnv(t *testing.T) {
	// No t.Parallel: Setenv forbids it.
	dir := initGitRepo(t)
	other := initGitRepo(t)
	if err := os.WriteFile(filepath.Join(other, "foreign.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_WORK_TREE", other)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(other, ".git", "index"))
	t.Setenv("GIT_OBJECT_DIRECTORY", filepath.Join(other, ".git", "objects"))
	changes, err := gates.CollectChanges(dir)
	if err != nil {
		t.Fatalf("GIT_* overrides must not redirect inspection: %v", err)
	}
	for _, p := range changes.All() {
		if p == "foreign.txt" {
			t.Fatalf("inspected the wrong worktree: %+v", changes.All())
		}
	}
}

// tempHome returns a hermetic HOME for spawning the real go toolchain.
// The toolchain writes telemetry files asynchronously even with
// GOTELEMETRY=off, so this must not be a t.TempDir: a late write would
// fail its automatic cleanup and fail the test. Best-effort removal
// instead: leftover telemetry in /tmp is harmless.
func tempHome(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "vibe-test-home-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func TestStateDBExclusions(t *testing.T) {
	t.Parallel()
	dir := initGitRepo(t)
	dbPath := filepath.Join(dir, ".vibe", "state.db")
	got := gates.StateDBExclusions(dir, dbPath)
	want := []string{
		".vibe/state.db-wal",
		".vibe/state.db-shm",
		".vibe/state.db-journal",
	}
	if len(got) != len(want) {
		t.Fatalf("exclusions: %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("exclusions: %+v, want %+v", got, want)
		}
	}
	if out := gates.StateDBExclusions(dir, ""); len(out) != 0 {
		t.Fatalf("empty db path must yield no exclusions: %+v", out)
	}
	if out := gates.StateDBExclusions(dir, filepath.Join(t.TempDir(), "other.db")); len(out) != 0 {
		t.Fatalf("outside db must yield no exclusions: %+v", out)
	}
}

func TestSnapshotIgnoresStateDBSidecars(t *testing.T) {
	t.Parallel()
	dir := initGitRepo(t)
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".vibe/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dbDir := filepath.Join(dir, ".vibe")
	if err := os.MkdirAll(dbDir, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dbDir, "state.db")
	if err := os.WriteFile(dbPath, []byte("sqlite\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	excl := gates.StateDBExclusions(dir, dbPath)
	before, err := gates.SnapshotChanges(dir, excl...)
	if err != nil {
		t.Fatal(err)
	}
	// Concurrent readers and writers only touch the sidecars; the main
	// file changes only on agent tampering or checkpoints.
	for _, p := range []string{"state.db-wal", "state.db-shm"} {
		if err := os.WriteFile(filepath.Join(dbDir, p), []byte("frame\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	after, err := gates.SnapshotChanges(dir, excl...)
	if err != nil {
		t.Fatal(err)
	}
	if diff := gates.ChangesSince(before, after).All(); len(diff) != 0 {
		t.Fatalf("sidecar churn must be invisible: %+v", diff)
	}
	if err := os.WriteFile(dbPath, []byte("tampered\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	after, err = gates.SnapshotChanges(dir, excl...)
	if err != nil {
		t.Fatal(err)
	}
	if diff := gates.ChangesSince(before, after).All(); len(diff) != 1 || diff[0] != ".vibe/state.db" {
		t.Fatalf("main db tampering must be detected: %+v", diff)
	}
}

func TestSnapshotSkipsDependencyDirs(t *testing.T) {
	t.Parallel()
	dir := initGitRepo(t)
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".env\nnode_modules/\n.venv/\ndist/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{".env", "node_modules/pkg/index.js", "src/node_modules/x.js", ".venv/lib/mod.py", "dist/vibe"} {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	snap, err := gates.SnapshotChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := snap[".env"]; !ok {
		t.Fatal("ignored user files must stay fingerprinted")
	}
	for _, p := range []string{"node_modules/pkg/index.js", "src/node_modules/x.js", ".venv/lib/mod.py"} {
		if _, ok := snap[p]; ok {
			t.Fatalf("dependency file must not be fingerprinted: %s", p)
		}
	}
	// Build outputs stay fingerprinted: they can be legitimate agent
	// deliverables, and gate writes there must fail loudly instead of
	// being silently ignored.
	if _, ok := snap["dist/vibe"]; !ok {
		t.Fatal("build output must stay fingerprinted: dist/vibe")
	}
}

func TestValidateDiffRequiresRealChange(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	empty := gates.WorktreeChanges{}
	if err := gates.ValidateDiff(dir, empty, []string{}, []string{"y.txt"}); err == nil {
		t.Fatal("empty diff with expected files must not validate")
	}
	if err := gates.ValidateDiff(dir, empty, []string{}, nil); err != nil {
		t.Fatalf("tasks without expected files keep the old behavior: %v", err)
	}
}

// A rework may find the task already done by a previous attempt: the
// per-attempt baseline then shows no change even though the expected
// file is correct. The no-op is accepted only when every expected file
// exists and every claimed file is one of them; inventing or idling
// through a missing file still fails.
func TestValidateDiffAcceptsNoOpRework(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	empty := gates.WorktreeChanges{}
	if err := os.WriteFile(filepath.Join(dir, "greeting.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := gates.ValidateDiff(dir, empty, []string{"greeting.txt"}, []string{"greeting.txt"}); err != nil {
		t.Fatalf("no-op rework on an existing expected file must validate: %v", err)
	}
	if err := gates.ValidateDiff(dir, empty, []string{"other.txt"}, []string{"greeting.txt"}); err == nil {
		t.Fatal("no-op with a claim outside the expected set must not validate")
	}
	if err := gates.ValidateDiff(dir, empty, []string{"missing.txt"}, []string{"missing.txt"}); err == nil {
		t.Fatal("no-op with a missing expected file must not validate")
	}
	if err := gates.ValidateDiff(dir, empty, []string{"../escape.txt"}, []string{"greeting.txt"}); err == nil {
		t.Fatal("no-op with a forbidden claim must not validate")
	}
}

// A rename must keep both sides: the destination is a modification and
// the source is a deletion, so neither escapes the diff allowlist and a
// claim naming the old path is not rejected as missing.
func TestCollectChangesReportsRenameBothSides(t *testing.T) {
	t.Parallel()
	dir := initGitRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "old.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "HOME="+dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("add", "-A")
	run("-c", "user.email=t@t", "-c", "user.name=t", "commit", "-qm", "old")
	run("mv", "old.txt", "new.txt")

	changes, err := gates.CollectChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	all := changes.All()
	if len(all) != 2 || all[0] != "new.txt" || all[1] != "old.txt" {
		t.Fatalf("rename must report both sides, got %v", all)
	}
	// Claiming the old path is legitimate now: it is part of the diff.
	if err := gates.ValidateDiff(dir, changes, []string{"new.txt", "old.txt"}, []string{"new.txt", "old.txt"}); err != nil {
		t.Fatalf("rename with both sides claimed must validate: %v", err)
	}
}

// A quoted-looking path (space, non-ASCII) is no longer C-quoted with -z
// and must round-trip unchanged.
func TestCollectChangesHandlesUnusualNames(t *testing.T) {
	t.Parallel()
	dir := initGitRepo(t)
	name := "caffè notes.txt"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	changes, err := gates.CollectChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes.Untracked) != 1 || changes.Untracked[0] != name {
		t.Fatalf("unusual name mangled: %v", changes.Untracked)
	}
}

func TestVerificationArgumentGrammar(t *testing.T) {
	for _, step := range []string{
		"go build -o /tmp/outside ./...",
		"go build -o bin .",
		"go test -exec ./x.sh",
		"go test --exec=./x.sh",
		"go build -toolexec x .",
		"go vet -vettool x ./...",
		"go test ./... -args -exec x",
		"go test -coverprofile ../out",
		"go test -c .",
		"go test -C ..",
		"go list -f x",
		"go test ../other",
		"go test ./a/../../other",
		"go test /tmp/foo",
		"go test ./... --toolexec x",
		"go test -run -exec ./x.sh",
		"go version -m /tmp/bin",
		"gofmt --write .",
		"gofmt -w=true .",
		"gofmt -l ../bad.go",
		"./scripts/check --fast",
	} {
		if gates.CheckVerificationAllowlist(strings.Fields(step)) == nil {
			t.Errorf("accepted %q", step)
		}
	}
	for _, step := range []string{
		"go build ./...",
		"go test -race ./...",
		"go test -v -count 1 -run TestFoo ./internal/cli",
		"go list ./...",
		"go vet ./...",
		"go version",
		"gofmt -l .",
		"gofmt -d internal/foo.go",
		"./scripts/check",
	} {
		argv, err := gates.SplitVerification(step)
		if err != nil || gates.CheckVerificationAllowlist(argv) != nil {
			t.Errorf("rejected %q", step)
		}
	}
}
