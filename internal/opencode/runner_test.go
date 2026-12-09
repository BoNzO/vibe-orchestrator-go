package opencode_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
)

func buildFake(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "fakecli")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, "./internal/opencode/testdata/fakecli")
	cmd.Dir = repoRoot(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fakecli: %v\n%s", err, out)
	}
	return bin
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	// internal/opencode -> repo root is two levels up from the package dir.
	root = filepath.Join(root, "..")
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("cannot locate repo root: %v", err)
	}
	return root
}

func baseConfig(bin string) opencode.RunConfig {
	return opencode.RunConfig{
		Executable:     bin,
		Agent:          "developer",
		Model:          "test/model",
		Timeout:        30 * time.Second,
		MaxOutputBytes: 1 << 20,
		Env:            []string{"PATH=/usr/bin:/bin"},
		CLIVersion:     "9.9.9-fake",
		Message:        "do the task",
	}
}

func TestRunSuccess(t *testing.T) {
	t.Parallel()
	bin := buildFake(t)
	cfg := baseConfig(bin)
	cfg.Env = append(cfg.Env, "FAKECLI_MODE=ok")
	var pid int
	cfg.OnStart = func(p int) { pid = p }
	out, err := opencode.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if out.PID <= 0 || out.PID != pid {
		t.Fatalf("pid not recorded: %+v", out)
	}
	if out.ExitCode != 0 || out.TimedOut || out.Cancelled {
		t.Fatalf("unexpected outcome: %+v", out)
	}
	if out.SessionID != "ses_fake_test" {
		t.Fatalf("session: %q", out.SessionID)
	}
	if out.Result.Text() != `{"schema_version": 1}` {
		t.Fatalf("text: %q", out.Result.Text())
	}
	if out.Result.Tokens.Input != 10 || out.Result.Cost != 0.002 {
		t.Fatalf("usage: %+v", out.Result.Tokens)
	}
	if out.OutputHash == "" || out.CLIVersion != "9.9.9-fake" {
		t.Fatalf("audit fields: %+v", out)
	}
}

func TestRunInvalidTolerated(t *testing.T) {
	t.Parallel()
	bin := buildFake(t)
	cfg := baseConfig(bin)
	cfg.Env = append(cfg.Env, "FAKECLI_MODE=invalid")
	out, err := opencode.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if out.Result.MalformedLines != 0 {
		t.Fatalf("channel noise counted as malformed: %+v", out.Result)
	}
	if out.SessionID == "" {
		t.Fatal("session lost through noise lines")
	}
}

// A JSON-shaped line that fails to decode stays a defect: tolerance for
// CLI chatter never legalizes a truncated event.
func TestRunMalformedJSONStillCounts(t *testing.T) {
	t.Parallel()
	bin := buildFake(t)
	cfg := baseConfig(bin)
	cfg.Env = append(cfg.Env, "FAKECLI_MODE=malformedjson")
	out, err := opencode.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if out.Result.MalformedLines != 1 {
		t.Fatalf("malformed JSON not counted: %+v", out.Result)
	}
}

func TestRunFailures(t *testing.T) {
	t.Parallel()
	bin := buildFake(t)
	for mode, want := range map[string]string{
		"empty":       "incomplete run",
		"nonzero":     "exit 3",
		"crash":       "exit 1",
		"error-event": "exit 1",
	} {
		cfg := baseConfig(bin)
		cfg.Env = append(cfg.Env, "FAKECLI_MODE="+mode)
		_, err := opencode.Run(context.Background(), cfg)
		if err == nil {
			t.Fatalf("%s: expected failure", mode)
		}
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: error %q should mention %q", mode, err, want)
		}
	}
}

func TestRunStderrTailOnFailure(t *testing.T) {
	t.Parallel()
	bin := buildFake(t)
	cfg := baseConfig(bin)
	cfg.Env = append(cfg.Env, "FAKECLI_MODE=nonzero")
	out, err := opencode.Run(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected failure")
	}
	if !strings.Contains(out.StderrTail, "bad model name") {
		t.Fatalf("stderr tail: %q", out.StderrTail)
	}
}

func TestRunOutputCap(t *testing.T) {
	t.Parallel()
	bin := buildFake(t)
	cfg := baseConfig(bin)
	cfg.Env = append(cfg.Env, "FAKECLI_MODE=big")
	cfg.MaxOutputBytes = 1024
	_, err := opencode.Run(context.Background(), cfg)
	if !errors.Is(err, opencode.ErrOutputCap) {
		t.Fatalf("expected output cap, got %v", err)
	}
}

func TestRunTimeout(t *testing.T) {
	t.Parallel()
	bin := buildFake(t)
	cfg := baseConfig(bin)
	cfg.Env = append(cfg.Env, "FAKECLI_MODE=hang")
	cfg.Timeout = 300 * time.Millisecond
	start := time.Now()
	out, err := opencode.Run(context.Background(), cfg)
	if err == nil || !out.TimedOut {
		t.Fatalf("expected timeout, got %+v %v", out, err)
	}
	if time.Since(start) > 30*time.Second {
		t.Fatal("timeout took too long: kill failed")
	}
}

func TestRunGrandchild(t *testing.T) {
	t.Parallel()
	bin := buildFake(t)
	cfg := baseConfig(bin)
	cfg.Env = append(cfg.Env, "FAKECLI_MODE=grandchild")
	cfg.Timeout = 60 * time.Second
	start := time.Now()
	out, err := opencode.Run(context.Background(), cfg)
	if elapsed := time.Since(start); elapsed > 25*time.Second {
		t.Fatalf("runner hung on escaped grandchild: %v", elapsed)
	}
	if err == nil {
		// Unix without detachment: the group kill reaps everything, so
		// the full stream is captured and the run succeeds.
		if out.SessionID != "ses_fake_test" || out.Result.Text() != `{"schema_version": 1}` {
			t.Fatalf("partial success: %+v", out)
		}
		return
	}
	// A grandchild that escaped the process group holds the pipe open:
	// the run must fail closed, never hang or claim a partial stream.
	if !strings.Contains(err.Error(), "grandchild") {
		t.Fatalf("fail-open error: %v", err)
	}
}

func TestBuildEnv(t *testing.T) {
	// No t.Parallel: Setenv forbids it.
	t.Setenv("VIBE_TEST_BUILD_KEEP", "yes")
	t.Setenv("VIBE_TEST_BUILD_DROP", "no")
	got := opencode.BuildEnv([]string{"VIBE_TEST_BUILD_KEEP"}, "EXTRA_ADDED=1", "VIBE_TEST_BUILD_KEEP=override")
	joined := strings.Join(got, "\n")
	if !strings.Contains(joined, "VIBE_TEST_BUILD_KEEP=yes") {
		t.Fatalf("allowlist lost: %v", got)
	}
	if strings.Contains(joined, "VIBE_TEST_BUILD_DROP") || strings.Contains(joined, "override") {
		t.Fatalf("leak or override: %v", got)
	}
	if !strings.Contains(joined, "EXTRA_ADDED=1") {
		t.Fatalf("extra missing: %v", got)
	}
}

func TestRunValidation(t *testing.T) {
	t.Parallel()
	bin := buildFake(t)
	cfg := baseConfig(bin)
	cfg.Agent = ""
	if _, err := opencode.Run(context.Background(), cfg); err == nil {
		t.Fatal("expected empty agent rejection")
	}
	cfg = baseConfig(bin)
	cfg.Env = nil
	if _, err := opencode.Run(context.Background(), cfg); err == nil {
		t.Fatal("expected nil environment rejection: fail closed, never inherit")
	}
	cfg = baseConfig(bin)
	cfg.WorkDir = filepath.Join(t.TempDir(), "missing")
	if _, err := opencode.Run(context.Background(), cfg); err == nil {
		t.Fatal("expected bad work dir rejection")
	}
	cfg = baseConfig(bin)
	cfg.Timeout = 0
	if _, err := opencode.Run(context.Background(), cfg); err == nil {
		t.Fatal("expected zero timeout rejection")
	}
}

func TestProbeVersion(t *testing.T) {
	t.Parallel()
	bin := buildFake(t)
	v, err := opencode.ProbeVersion(context.Background(), bin)
	if err != nil {
		t.Fatal(err)
	}
	if v != "9.9.9" {
		t.Fatalf("version: %q", v)
	}
	if _, err := opencode.ProbeVersion(context.Background(), filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected probe failure for missing binary")
	}
}

func TestFilterEnv(t *testing.T) {
	// No t.Parallel: Setenv forbids it.
	t.Setenv("VIBE_TEST_KEEP", "yes")
	t.Setenv("VIBE_TEST_DROP", "no")
	t.Setenv("OPENCODE_TEST_TOKEN", "s3cret")
	got := opencode.FilterEnv([]string{"PATH", "VIBE_TEST_KEEP", "OPENCODE_*"})
	joined := strings.Join(got, "\n")
	if !strings.Contains(joined, "VIBE_TEST_KEEP=yes") {
		t.Fatalf("keep missing: %v", got)
	}
	if !strings.Contains(joined, "OPENCODE_TEST_TOKEN=s3cret") {
		t.Fatalf("wildcard missing: %v", got)
	}
	if strings.Contains(joined, "VIBE_TEST_DROP") {
		t.Fatalf("drop leaked: %v", got)
	}
	for _, kv := range got {
		if strings.Contains(kv, "VIBE_TEST_DROP") {
			t.Fatalf("leaked: %q", kv)
		}
	}
}

func TestWritePromptFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path, hash1, err := opencode.WritePromptFile(dir, "prompts/t1.md", []byte("do work"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "do work" {
		t.Fatalf("content: %q %v", data, err)
	}
	fi, err := os.Stat(path)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("perm: %v %v", fi, err)
	}
	_, hash2, err := opencode.WritePromptFile(dir, "prompts/t1.md", []byte("do work"))
	if err != nil || hash1 != hash2 || hash1 == "" {
		t.Fatalf("hash unstable: %q %q %v", hash1, hash2, err)
	}
	if _, _, err := opencode.WritePromptFile(dir, "../escape.md", []byte("x")); err == nil {
		t.Fatal("expected traversal rejection")
	}
}

func TestCheckSupportedVersion(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"1.18.0", "1.18.34", "1.19.0", "2.0.0", "9.9.9", "1.18.0.1"} {
		if err := opencode.CheckSupported(v); err != nil {
			t.Errorf("version %s must be supported: %v", v, err)
		}
	}
	for _, v := range []string{"", "1.17.9", "0.9.0", "abc", "1.18", "1.18.0-beta"} {
		if err := opencode.CheckSupported(v); err == nil {
			t.Errorf("version %q must be rejected", v)
		}
	}
}
