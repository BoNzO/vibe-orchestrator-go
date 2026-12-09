package cli_test

// M3.5 real-provider run: the only sanctioned real-agent evidence path in the
// hardened build (the plain `vibe plan` smoke is refused by design). Opt-in and
// owner-gated: it spends real provider budget, bounded by --m2-max-cost-usd.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

func TestLiveM35RealProvider(t *testing.T) {
	if os.Getenv("VIBE_M35_REAL") != "1" {
		t.Skip("real-provider run not requested")
	}
	keyFile := os.Getenv("VIBE_M35_KEY_FILE")
	if !filepath.IsAbs(keyFile) || filepath.Clean(keyFile) != keyFile {
		t.Fatal("VIBE_M35_KEY_FILE must be absolute and clean")
	}
	info, err := os.Lstat(keyFile)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		t.Fatal("key file must be a 0600 regular file")
	}
	maxCost := 0.50
	if v := os.Getenv("VIBE_M35_MAX_COST"); v != "" {
		if maxCost, err = strconv.ParseFloat(v, 64); err != nil || maxCost <= 0 || maxCost > 1 {
			t.Fatal("VIBE_M35_MAX_COST must be (0,1]")
		}
	}
	maxReq := 4
	if v := os.Getenv("VIBE_M35_MAX_REQUESTS"); v != "" {
		if maxReq, err = strconv.Atoi(v); err != nil || maxReq < 1 || maxReq > 4 {
			t.Fatal("VIBE_M35_MAX_REQUESTS must be 1..4")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	// Reclaim drift from previous authorized runs in the same domain: only
	// containers/nets owned by this tool are removed (same rule as the
	// sanctioned M2 live tests).
	reclaim := func(args ...string) []string {
		out, _ := exec.Command("podman", append([]string{"--connection", "podman-machine-default"}, args...)...).Output()
		return strings.Fields(string(out))
	}
	for _, id := range reclaim("ps", "--all", "--filter", "label=io.vibe.managed", "--format", "{{.ID}}") {
		_, _ = exec.Command("podman", "--connection", "podman-machine-default", "rm", "-f", id).CombinedOutput()
	}
	for _, name := range reclaim("network", "ls", "--format", "{{.Name}}") {
		if strings.HasPrefix(name, "vibe-m2-") {
			_, _ = exec.Command("podman", "--connection", "podman-machine-default", "network", "rm", "-f", name).CombinedOutput()
		}
	}
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(mustTempDir(t, repo, ".vibe-m35-real-"))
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
	raw, err := os.ReadFile(relayBinary)
	if err != nil {
		t.Fatal(err)
	}
	relayHash := sha256.Sum256(raw)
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
	runDir := filepath.Join(root, "real-run")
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
	model := "deepseek-v4.1-flash"
	if v := os.Getenv("VIBE_M35_MODEL"); v != "" {
		model = v
	}
	expect := os.Getenv("VIBE_M35_EXPECT")
	prompt := "Write app.txt containing candidate newline using the write tool."
	if v := os.Getenv("VIBE_M35_PROMPT"); v != "" {
		prompt = v
	}
	image := cliM2ImageID
	if v := os.Getenv("VIBE_M35_IMAGE"); v != "" {
		image = v
	}
	harnessArg := []string{}
	if v := os.Getenv("VIBE_M35_HARNESS"); v != "" {
		harnessArg = []string{"--worker-harness", v}
	}
	bin, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"offline", "run-plan"}
	args = append(args, harnessArg...)
	args = append(args, "--db", filepath.Join(root, "state.db"), "--control", control, "--stages", stages, "--records", records, "--proofs", proofs, "--connection", "podman-machine-default", "--podman", bin, "--image-id", image,
		"--m2-real-provider", "--m2-provider-key-file", keyFile, "--m2-real-ack", cli.M2RealAck,
		"--m2-max-requests", strconv.Itoa(maxReq), "--m2-max-cost-usd", strconv.FormatFloat(maxCost, 'f', 2, 64),
		"--m2-relay-binary", relayBinary, "--m2-relay-sha256", hex.EncodeToString(relayHash[:]),
		"--run", "m35-real", "--run-dir", runDir, "--plan", plan, "--prd", prd, "--approve-plan", "--workspace", source, "--baseline", base,
		"--agent", "build", "--model", "vibe-gateway/"+model, "--message", prompt)
	var out, errOut bytes.Buffer
	code := cli.RunOfflineFixture(root, args, &out, &errOut)
	db, derr := storage.Open(filepath.Join(root, "state.db"), nil)
	if derr == nil {
		defer func() { _ = db.Close() }()
	}
	if code != cli.ExitOK {
		t.Fatalf("real run failed: code=%d stderr=%s", code, errOut.String())
	}
	if derr != nil {
		t.Fatalf("state: %v", derr)
	}
	var requests int
	var cost, allowance float64
	var inputTokens, outputTokens int64
	var unrevoked int
	var grantState, grantModel, path string
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		row := conn.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(monetary_cost_usd),0), COALESCE(SUM(allowance_usd),0), COALESCE(SUM(input_tokens),0), COALESCE(SUM(output_tokens),0) FROM gateway_requests WHERE state='observed'`)
		if err := row.Scan(&requests, &cost, &allowance, &inputTokens, &outputTokens); err != nil {
			return err
		}
		var intentID string
		if err := conn.QueryRowContext(ctx, `SELECT id FROM execution_intents WHERE run_id='m35-real'`).Scan(&intentID); err != nil {
			return err
		}
		if err := conn.QueryRowContext(ctx, `SELECT state,model,path FROM gateway_authorizations WHERE intent_id=?`, intentID).Scan(&grantState, &grantModel, &path); err != nil {
			return err
		}
		return conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_authorizations WHERE state<>'revoked'`).Scan(&unrevoked)
	}); err != nil {
		t.Fatal(err)
	}
	t.Logf("requests=%d cost_usd=%.4f allowance=%.4f input=%d output=%d unrevoked=%d grant=%s model=%s path=%s", requests, cost, allowance, inputTokens, outputTokens, unrevoked, grantState, grantModel, path)
	if grantState != "revoked" || grantModel != model || path != "/openai/v1/chat/completions" {
		t.Fatalf("grant policy mismatch: state=%s model=%s path=%s", grantState, grantModel, path)
	}
	if inputTokens == 0 && outputTokens == 0 {
		t.Fatal("no token accounting observed")
	}
	if requests == 0 || requests > maxReq {
		t.Fatalf("requests %d outside cap %d", requests, maxReq)
	}
	if cost > maxCost {
		t.Fatalf("cost %.4f above cap %.2f", cost, maxCost)
	}
	if unrevoked != 0 {
		t.Fatalf("grants not revoked: %d", unrevoked)
	}
	if expect != "" {
		found := false
		_ = filepath.Walk(filepath.Join(root, "stages"), func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || filepath.Base(path) != "app.txt" {
				return nil
			}
			raw, rerr := os.ReadFile(path)
			if rerr == nil && strings.Contains(string(raw), expect) {
				found = true
			}
			return nil
		})
		if !found {
			t.Fatalf("expected content %q not found in the stage", expect)
		}
	}
}
