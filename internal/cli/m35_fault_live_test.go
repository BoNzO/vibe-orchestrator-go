package cli_test

// M3.5 fault injections: the sanctioned diagnostic upstream (loopback) is
// replaced by a scripted fault server, so each failure-mode row is exercised
// end-to-end with zero provider cost.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestLiveM35Faults(t *testing.T) {
	if os.Getenv("VIBE_M35_FAULT") == "" {
		t.Skip("fault injection not requested")
	}
	scenario := os.Getenv("VIBE_M35_FAULT")
	keyFile := os.Getenv("VIBE_M35_KEY_FILE")
	if !filepath.IsAbs(keyFile) || filepath.Clean(keyFile) != keyFile {
		t.Fatal("VIBE_M35_KEY_FILE must be absolute and clean")
	}
	attempts := 0
	var server *httptest.Server
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/v1/usage") {
			// The preventive meter read must succeed so the fault lands on
			// the inference request, not on admission.
			w.Header().Set("Content-Type", "application/json")
			meter := `{"status":"ok","percent":10,"resetsAt":"2026-12-10T00:00:00Z"}`
			_, _ = io.WriteString(w, `{"usage":{"rolling":`+meter+`,"weekly":`+meter+`,"monthly":`+meter+`}}`)
			return
		}
		attempts++
		switch scenario {
		case "429", "503":
			code, _ := strconv.Atoi(scenario)
			w.Header().Set("Retry-After", "1")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			_, _ = io.WriteString(w, `{"error":{"message":"injected"}}`)
		case "401":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":{"message":"injected"}}`)
		case "drop":
			// Read the request, then close without a response: the call
			// outcome is uncertain and must not be retried blindly.
			_, _ = io.Copy(io.Discard, r.Body)
			hj, _ := w.(http.Hijacker)
			conn, _, err := hj.Hijack()
			if err == nil {
				_ = conn.Close()
			}
		default:
			t.Fatalf("unknown scenario %q", scenario)
		}
	})
	server = httptest.NewServer(handler)
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	reclaim := func(args ...string) []string {
		out, _ := exec.Command("podman", append([]string{"--connection", "podman-machine-default"}, args...)...).Output()
		return strings.Fields(string(out))
	}
	for _, id := range reclaim("ps", "--all", "--filter", "label=io.vibe.managed", "--format", "{{.ID}}") {
		_, _ = exec.Command("podman", "--connection", "podman-machine-default", "rm", "-f", id).CombinedOutput()
	}
	repo, _ := filepath.Abs("../..")
	root, err := filepath.EvalSymlinks(mustTempDir(t, repo, ".vibe-m35-fault-"))
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("VIBE_M35_KEEP") != "1" {
		t.Cleanup(func() { _ = os.RemoveAll(root) })
	} else {
		t.Logf("evidence kept at %s", root)
	}
	relayBinary := filepath.Join(root, "relay")
	build := exec.CommandContext(ctx, "go", "build", "-o", relayBinary, "./cmd/vibe-m2-relay")
	build.Dir = repo
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("relay build: %v %s", err, b)
	}
	rawRelay, _ := os.ReadFile(relayBinary)
	relayHash := sha256.Sum256(rawRelay)
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, p := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.Mkdir(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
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
	runDir := filepath.Join(root, "fault-run")
	if err := os.Mkdir(runDir, 0o700); err != nil {
		t.Fatal(err)
	}
	prd, plan := filepath.Join(runDir, "prd.md"), filepath.Join(runDir, "plan.json")
	_ = os.WriteFile(prd, []byte("| FR-01 | Fixture | isolated edit |\n"), 0o600)
	p := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Fixture", AcceptanceCriteria: "isolated edit"}},
		Tasks: []contracts.PlanTask{{ID: "task", Title: "Fixture", Description: "isolated edit",
			RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"isolated edit"},
			ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}, DependsOn: []string{}}},
		Risks: []string{}, OpenQuestions: []string{}}
	body, _ := json.Marshal(p)
	_ = os.WriteFile(plan, body, 0o600)
	bin, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"offline", "run-plan",
		"--db", filepath.Join(root, "state.db"), "--control", control, "--stages", stages, "--records", records, "--proofs", proofs,
		"--connection", "podman-machine-default", "--podman", bin, "--image-id", cliM2ImageID,
		"--m2-real-provider", "--m2-provider-upstream", server.URL, "--m2-provider-key-file", keyFile,
		"--m2-real-ack", cli.M2RealAck, "--m2-max-requests", "4", "--m2-max-cost-usd", "1.00",
		"--m2-relay-binary", relayBinary, "--m2-relay-sha256", hex.EncodeToString(relayHash[:]),
		"--run", "fault-run", "--run-dir", runDir, "--plan", plan, "--prd", prd, "--approve-plan",
		"--workspace", source, "--baseline", base, "--agent", "build",
		"--model", "vibe-gateway/deepseek-v4.1-flash", "--message", "Write app.txt containing candidate newline using the write tool."}
	var out, errOut bytes.Buffer
	code := cli.RunOfflineFixture(root, args, &out, &errOut)
	t.Logf("scenario=%s exit=%d attempts=%d stderr=%s", scenario, code, attempts, errOut.String())
	if code == cli.ExitOK {
		t.Fatal("fault run reported success")
	}
	// No scenario may complete the intent or invent a green result.
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var settled, completed, observed int
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE type='execution.intent.settled'`).Scan(&settled); err != nil {
			return err
		}
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE type='run.completed'`).Scan(&completed); err != nil {
			return err
		}
		return conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE state='observed'`).Scan(&observed)
	}); err != nil {
		t.Fatal(err)
	}
	if settled != 0 || completed != 0 {
		t.Fatalf("fault completed: settled=%d completed=%d", settled, completed)
	}
	if attempts > 4 {
		t.Fatalf("retry storm: %d attempts", attempts)
	}
	if scenario != "drop" && observed != 0 {
		t.Fatalf("fault accounted as success: observed=%d", observed)
	}
}
