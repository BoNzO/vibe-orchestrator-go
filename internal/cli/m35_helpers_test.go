package cli_test

// Shared fixture helpers for the M3.5 campaign tests.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

func m35BuildRelay(t *testing.T, root, repo string) string {
	t.Helper()
	relay := filepath.Join(root, "relay")
	cmd := exec.Command("go", "build", "-o", relay, "./cmd/vibe-m2-relay")
	cmd.Dir = repo
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("relay build: %v %s", err, b)
	}
	return relay
}

func m35AttachRelay(t *testing.T, args []string, relayBinary string) []string {
	t.Helper()
	raw, err := os.ReadFile(relayBinary)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return append(args, "--m2-relay-binary", relayBinary, "--m2-relay-sha256", hex.EncodeToString(sum[:]))
}

func m35FixtureArgs(t *testing.T, root, upstream, keyFile, runID string) []string {
	t.Helper()
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, p := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	git := func(args ...string) string {
		b, err := exec.CommandContext(ctx, "git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
	base := git("rev-parse", "HEAD")
	runDir := filepath.Join(root, "run-"+runID)
	if err := os.Mkdir(runDir, 0o700); err != nil {
		t.Fatal(err)
	}
	prd, plan := filepath.Join(runDir, "prd.md"), filepath.Join(runDir, "plan.json")
	if err := os.WriteFile(prd, []byte("| FR-01 | Fixture | isolated edit |\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Fixture", AcceptanceCriteria: "isolated edit"}},
		Tasks: []contracts.PlanTask{{ID: "task", Title: "Fixture", Description: "isolated edit",
			RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"isolated edit"},
			ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}, DependsOn: []string{}}},
		Risks: []string{}, OpenQuestions: []string{}}
	body, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(plan, body, 0o600); err != nil {
		t.Fatal(err)
	}
	podman, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	return []string{"offline", "run-plan",
		"--db", filepath.Join(root, "state.db"), "--control", control, "--stages", stages, "--records", records, "--proofs", proofs,
		"--connection", "podman-machine-default", "--podman", podman, "--image-id", cliM2ImageID,
		"--m2-real-provider", "--m2-provider-upstream", upstream, "--m2-provider-key-file", keyFile,
		"--m2-real-ack", cli.M2RealAck, "--m2-max-requests", "4", "--m2-max-cost-usd", "1.00",
		"--run", runID, "--run-dir", runDir, "--plan", plan, "--prd", prd, "--approve-plan",
		"--workspace", source, "--baseline", base, "--agent", "build",
		"--model", "vibe-gateway/deepseek-v4.1-flash", "--message", "Write app.txt containing candidate newline using the write tool."}
}
