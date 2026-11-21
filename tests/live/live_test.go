//go:build !windows

package live_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
)

// TestRealCLIContract drives the real OpenCode binary against a scripted
// mock provider and asserts, through the production parser, that the
// whole contract holds: provider config, SSE streaming, a tool-call
// round trip executed in the workdir, a session id, and a terminal
// step_finish("stop").
//
// What the hermetic suite cannot prove and this does: the CLI flags
// resolve, the provider block is read, the stream shapes parse, and
// config-driven agent permissions let a tool run unattended.
func TestRealCLIContract(t *testing.T) {
	if os.Getenv("VIBE_LIVE") != "1" {
		t.Skip("live tier disabled; run `make check-live` (needs the opencode binary)")
	}
	// VIBE_LIVE=1 means the caller asked for this tier: a missing or
	// unsupported CLI is a failure, never a skip. A release gate that
	// silently skips is a gate that proves nothing.
	bin, err := exec.LookPath("opencode")
	if err != nil {
		t.Fatalf("VIBE_LIVE=1 but opencode is not installed: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()

	version, err := opencode.ProbeVersion(ctx, bin)
	if err != nil {
		t.Fatalf("probe version: %v", err)
	}
	if err := opencode.CheckSupported(version); err != nil {
		t.Fatalf("VIBE_LIVE=1 but the CLI is outside the supported matrix: %v", err)
	}
	t.Logf("opencode %s at %s", version, bin)

	marker := "marker-from-mock.txt"
	mock := newMockProvider(t, "bash",
		fmt.Sprintf(`{"command":"printf 'from-mock' > %s"}`, marker),
		"live contract ok")

	root := t.TempDir()
	home := filepath.Join(root, "home")
	work := filepath.Join(root, "work")
	dataDir := filepath.Join(home, ".local", "share")
	for _, dir := range []string{
		filepath.Join(dataDir, "opencode"),
		filepath.Join(home, ".config"),
		filepath.Join(home, ".cache"),
		filepath.Join(work, ".opencode", "agents"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	// Auth: the proven recipe. The key value itself is never used by the
	// mock, but the env reference keeps the secret out of the config.
	writeFile(t, filepath.Join(dataDir, "opencode", "auth.json"),
		`{"mock":{"type":"api","key":"{env:MOCK_API_KEY}"}}`)

	writeFile(t, filepath.Join(work, "opencode.json"), providerConfig(mock.BaseURL()))

	// Permissions come from the agent config, exactly as in production:
	// no --auto flag is involved.
	// mode: subagent mirrors production: the CLI is invoked with an agent
	// name that resolves to a subagent definition, and this tier is the
	// only place that contract is exercised.
	writeFile(t, filepath.Join(work, ".opencode", "agents", "developer.md"), `---
description: Live-tier developer (permissive, test workdir only).
mode: subagent
permission:
    edit: allow
    bash:
        "*": allow
---
Live contract probe. Follow the task instructions exactly.
`)

	env := []string{
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_DATA_HOME=" + dataDir,
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"PATH=" + os.Getenv("PATH"),
		"TERM=dumb",
		"NO_COLOR=1",
		"MOCK_API_KEY=live-contract-test",
	}

	out, err := opencode.Run(ctx, opencode.RunConfig{
		Executable: bin,
		Agent:      "developer",
		Model:      "mock/" + mockModel,
		WorkDir:    work,
		Message:    "Create the file the task requires, then stop.",
		Timeout:    5 * time.Minute,
		Env:        env,
	})
	if err != nil {
		t.Fatalf("run failed: %v\nstderr tail:\n%s", err, out.StderrTail)
	}
	t.Logf("agent_turns=%d aux_calls=%d exit=%d session=%q reason=%q texts=%q errors=%+v",
		mock.AgentTurns(), mock.AuxCalls(), out.ExitCode, out.Result.SessionID,
		out.Result.TerminalReason, out.Result.Text(), out.Result.Errors)
	t.Logf("tool result: %q", mock.ToolResult())

	if out.Result.SessionID == "" {
		t.Errorf("no session id captured from the real CLI")
	}
	if out.Result.TerminalReason != "stop" {
		t.Errorf("terminal reason = %q, want stop", out.Result.TerminalReason)
	}
	if !strings.Contains(out.Result.Text(), "live contract ok") {
		t.Errorf("assistant text %q does not carry the scripted answer", out.Result.Text())
	}
	if got := mock.AgentTurns(); got < 2 {
		for _, req := range mock.Requests() {
			t.Logf("request %s", req)
		}
		t.Errorf("agent turns = %d, want >= 2 (a tool-call round trip)", got)
	}
	if result := mock.ToolResult(); result == "" {
		t.Errorf("no tool result reached the model")
	}
	got, err := os.ReadFile(filepath.Join(work, marker))
	if err != nil {
		t.Fatalf("agent did not create %s: %v\nstderr tail:\n%s", marker, err, out.StderrTail)
	}
	if strings.TrimSpace(string(got)) != "from-mock" {
		t.Errorf("%s = %q, want from-mock", marker, string(got))
	}
}

func providerConfig(baseURL string) string {
	cfg := map[string]any{
		"$schema": "https://opencode.ai/config.json",
		"provider": map[string]any{
			"mock": map[string]any{
				"npm":     "@ai-sdk/openai-compatible",
				"name":    "Mock",
				"options": map[string]any{"baseURL": baseURL},
				"models": map[string]any{
					mockModel: map[string]any{
						"name":  "Mock Model",
						"limit": map[string]any{"context": 40960, "output": 4096},
					},
				},
			},
		},
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(b)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
