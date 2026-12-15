package cli_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

const cliM2ImageID = "sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8"

// This test uses the product run-plan entry, real OpenCode and a synthetic
// provider. It is opt-in because it requires the owner's empty rootless domain.
func TestLiveCLIM2MockProduct(t *testing.T) { testLiveCLIM2MockProduct(t, "") }

func TestLiveCLIM2HostileProjectPluginRejected(t *testing.T) {
	testLiveCLIM2MockProduct(t, ".opencode/plugin/hostile.ts")
}

func TestLiveCLIM2HostileNestedProjectPluginRejected(t *testing.T) {
	testLiveCLIM2MockProduct(t, "src/.opencode/plugin/hostile.ts")
}

func TestLiveCLIM2HostileProjectConfigRejected(t *testing.T) {
	testLiveCLIM2MockProduct(t, "opencode.json")
}

func TestLiveCLIM2HostileNestedProjectConfigRejected(t *testing.T) {
	testLiveCLIM2MockProduct(t, "src/opencode.jsonc")
}

func TestLiveCLIM2CrashAfterRelayStartContainment(t *testing.T) {
	testLiveCLIM2MockProductMode(t, "", "after.m2.relay.start")
}

func TestLiveCLIM2CrashAfterNetworkCreateContainment(t *testing.T) {
	testLiveCLIM2MockProductMode(t, "", "after.m2.network.create")
}

func TestLiveCLIM2CrashAfterRelayCreateContainment(t *testing.T) {
	testLiveCLIM2MockProductMode(t, "", "after.m2.relay.create")
}

func TestLiveCLIM2CrashAfterRelayStartContainmentV2(t *testing.T) {
	testLiveCLIM2MockProductMode(t, "", "before.m2.relay.start")
}

func TestLiveCLIM2CrashAfterGatewayReserveContainment(t *testing.T) {
	testLiveCLIM2MockProductMode(t, "", "after.m2.gateway.reserve")
}

func TestLiveCLIM2CrashAfterGatewayUpstreamContainment(t *testing.T) {
	testLiveCLIM2MockProductMode(t, "", "after.m2.gateway.upstream")
}

func TestLiveCLIM2CrashAfterWorkerStartContainment(t *testing.T) {
	testLiveCLIM2MockProductMode(t, "", "after.m2.worker.start")
}

// TestLiveCLIM2RealProviderShapeWithSyntheticUpstream exercises the identical
// production-profile machinery (credential injector, allowlist, budget,
// usage preflight, gateway credential substitution, relay, worker config)
// against a loopback synthetic upstream. It never contacts the real service.
func TestLiveCLIM2RealProviderShapeWithSyntheticUpstream(t *testing.T) {
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") == "" || os.Getenv("VIBE_PODMAN_M2_IMAGE_ID") == "" {
		t.Skip("dedicated rootless M2 fixture required")
	}
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") != "podman-machine-default" || os.Getenv("VIBE_PODMAN_M2_IMAGE_ID") != cliM2ImageID {
		t.Fatal("live configuration outside owner authorization")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	command := func(args ...string) string {
		t.Helper()
		b, err := exec.CommandContext(ctx, "podman", append([]string{"--connection", "podman-machine-default"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("podman %v: %v: %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	m2Reclaim(t)
	if command("info", "--format", "{{.Host.Security.Rootless}}") != "true" ||
		command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" ||
		strings.TrimPrefix(command("image", "inspect", "--format", "{{.Id}}", cliM2ImageID), "sha256:") != strings.TrimPrefix(cliM2ImageID, "sha256:") ||
		command("image", "inspect", "--format", "{{.Architecture}}", cliM2ImageID) != "arm64" {
		t.Fatal("M2 live preconditions failed")
	}
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(mustTempDir(t, repo, ".vibe-m2-real-"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// The fixture context is cancelled when the test body returns: teardown
		// uses plain exec and never fails the test.
		out, _ := exec.Command("podman", "--connection", "podman-machine-default", "ps", "--all", "--filter", "label=io.vibe.intent", "--format", "{{.ID}}").Output()
		for _, id := range strings.Fields(string(out)) {
			_, _ = exec.Command("podman", "--connection", "podman-machine-default", "rm", "-f", id).CombinedOutput()
		}
		nets, _ := exec.Command("podman", "--connection", "podman-machine-default", "network", "ls", "--format", "{{.Name}}").Output()
		for _, name := range strings.Fields(string(nets)) {
			if strings.HasPrefix(name, "vibe-m2-") {
				_, _ = exec.Command("podman", "--connection", "podman-machine-default", "network", "rm", "-f", name).CombinedOutput()
			}
		}
		_ = os.RemoveAll(root)
	})
	relayBinary := filepath.Join(root, "relay")
	build := exec.CommandContext(ctx, "go", "build", "-o", relayBinary, "./cmd/vibe-m2-relay")
	build.Dir = repo
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("relay build: %v %s", err, b)
	}
	code, err := os.ReadFile(relayBinary)
	if err != nil {
		t.Fatal(err)
	}
	relayHash := sha256.Sum256(code)
	providerKey := "sk-synthetic-provider-0123456789abcdef"
	provider := newM2SyntheticProviderWithKey(t, providerKey)
	keyFile := filepath.Join(root, "provider.key")
	if err := os.WriteFile(keyFile, []byte(providerKey+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, p := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		b, err := exec.CommandContext(ctx, "git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
	base := git("rev-parse", "HEAD")
	runDir := filepath.Join(root, "real-run")
	if err := os.Mkdir(runDir, 0700); err != nil {
		t.Fatal(err)
	}
	prd, plan := filepath.Join(runDir, "prd.md"), filepath.Join(runDir, "plan.json")
	if err := os.WriteFile(prd, []byte("| FR-01 | Fixture | isolated edit |\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p := contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Fixture", AcceptanceCriteria: "isolated edit"}}, Tasks: []contracts.PlanTask{{ID: "task", Title: "Fixture", Description: "isolated edit", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"isolated edit"}, ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}, DependsOn: []string{}}}, Risks: []string{}, OpenQuestions: []string{}}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(plan, raw, 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"offline", "run-plan", "--db", filepath.Join(root, "state.db"), "--control", control, "--stages", stages, "--records", records, "--proofs", proofs, "--connection", "podman-machine-default", "--podman", bin, "--image-id", cliM2ImageID,
		"--m2-real-provider", "--m2-provider-upstream", provider.URL, "--m2-provider-key-file", keyFile, "--m2-real-ack", cli.M2RealAck, "--m2-max-requests", "4", "--m2-max-cost-usd", "0.5",
		"--m2-relay-binary", relayBinary, "--m2-relay-sha256", hex.EncodeToString(relayHash[:]),
		"--run", "real-run", "--run-dir", runDir, "--plan", plan, "--prd", prd, "--approve-plan", "--workspace", source, "--baseline", base, "--agent", "build", "--model", "vibe-gateway/deepseek-v4.1-flash", "--message", "Write app.txt containing candidate newline using the write tool."}
	var out, errOut bytes.Buffer
	if code := cli.RunOfflineFixture(root, args, &out, &errOut); code != cli.ExitOK {
		t.Fatalf("real-profile synthetic run failed: code=%d probes=%d requests=%d stderr=%s", code, provider.UsageProbes(), provider.Requests(), errOut.String())
	}
	if provider.UsageProbes() < 1 {
		t.Fatal("usage preflight was not exercised")
	}
	if provider.Requests() < 2 {
		t.Fatalf("synthetic upstream saw too few requests: %d", provider.Requests())
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var intentID, grantState, model, path string
	if err := db.QueryRowContext(ctx, `SELECT id FROM execution_intents WHERE run_id='real-run'`).Scan(&intentID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT state,model,path FROM gateway_authorizations WHERE intent_id=?`, intentID).Scan(&grantState, &model, &path); err != nil {
		t.Fatal(err)
	}
	if grantState != "revoked" || model != "deepseek-v4.1-flash" || path != "/openai/v1/chat/completions" {
		t.Fatalf("grant policy mismatch: state=%s model=%s path=%s", grantState, model, path)
	}
	var observed int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id=? AND state='observed'`, intentID).Scan(&observed); err != nil || observed < 1 {
		t.Fatalf("no observed accounting: %d %v", observed, err)
	}
	sessionSum := sha256.Sum256([]byte("vibe-provider-session:" + intentID))
	if want := hex.EncodeToString(sessionSum[:16]); provider.Session() != want {
		t.Fatalf("provider session=%q, want gateway-injected %q", provider.Session(), want)
	}
	t.Logf("opencode request keys: %v", provider.KeyUnion())
	// The provider credential must never reach a worker container.
	workers := strings.Fields(command("ps", "--all", "--filter", "label=io.vibe.intent="+intentID, "--format", "{{.ID}}"))
	if len(workers) == 0 {
		t.Fatal("retained worker evidence missing")
	}
	for _, id := range workers {
		inspect := command("container", "inspect", id)
		if strings.Contains(inspect, providerKey) {
			t.Fatalf("provider credential leaked into worker %s", id)
		}
	}
}

// TestLiveCLIM2DynamicProjectPluginNotLoaded proves that a plugin and project
// config created *during* a run are not loaded by OpenCode 1.18.34: the plugin
// would throw if loaded, so a completed run with the files present is the
// evidence. It also proves the candidate excludes those files.
func TestLiveCLIM2DynamicProjectPluginNotLoaded(t *testing.T) {
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") == "" || os.Getenv("VIBE_PODMAN_M2_IMAGE_ID") == "" {
		t.Skip("dedicated rootless M2 fixture required")
	}
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") != "podman-machine-default" || os.Getenv("VIBE_PODMAN_M2_IMAGE_ID") != cliM2ImageID {
		t.Fatal("live configuration outside owner authorization")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	command := func(args ...string) string {
		t.Helper()
		b, err := exec.CommandContext(ctx, "podman", append([]string{"--connection", "podman-machine-default"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("podman %v: %v: %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	m2Reclaim(t)
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(mustTempDir(t, repo, ".vibe-m2-dynamic-"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		out, _ := exec.Command("podman", "--connection", "podman-machine-default", "ps", "--all", "--filter", "label=io.vibe.intent", "--format", "{{.ID}}").Output()
		for _, id := range strings.Fields(string(out)) {
			_, _ = exec.Command("podman", "--connection", "podman-machine-default", "rm", "-f", id).CombinedOutput()
		}
		nets, _ := exec.Command("podman", "--connection", "podman-machine-default", "network", "ls", "--format", "{{.Name}}").Output()
		for _, name := range strings.Fields(string(nets)) {
			if strings.HasPrefix(name, "vibe-m2-") {
				_, _ = exec.Command("podman", "--connection", "podman-machine-default", "network", "rm", "-f", name).CombinedOutput()
			}
		}
		_ = os.RemoveAll(root)
	})
	relayBinary := filepath.Join(root, "relay")
	build := exec.CommandContext(ctx, "go", "build", "-o", relayBinary, "./cmd/vibe-m2-relay")
	build.Dir = repo
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("relay build: %v %s", err, b)
	}
	code, err := os.ReadFile(relayBinary)
	if err != nil {
		t.Fatal(err)
	}
	relayHash := sha256.Sum256(code)
	provider := newM2SyntheticProvider(t)
	provider.hostilePlugin = true
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, p := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		b, err := exec.CommandContext(ctx, "git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
	base := git("rev-parse", "HEAD")
	runDir := filepath.Join(root, "run")
	if err := os.Mkdir(runDir, 0700); err != nil {
		t.Fatal(err)
	}
	prd, plan := filepath.Join(runDir, "prd.md"), filepath.Join(runDir, "plan.json")
	if err := os.WriteFile(prd, []byte("| FR-01 | Fixture | isolated edit |\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p := contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Fixture", AcceptanceCriteria: "isolated edit"}}, Tasks: []contracts.PlanTask{{ID: "task", Title: "Fixture", Description: "isolated edit", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"isolated edit"}, ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}, DependsOn: []string{}}}, Risks: []string{}, OpenQuestions: []string{}}
	rawPlan, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(plan, rawPlan, 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"offline", "run-plan", "--db", filepath.Join(root, "state.db"), "--control", control, "--stages", stages, "--records", records, "--proofs", proofs, "--connection", "podman-machine-default", "--podman", bin, "--image-id", cliM2ImageID, "--m2-mock-provider", provider.URL, "--m2-relay-binary", relayBinary, "--m2-relay-sha256", hex.EncodeToString(relayHash[:]), "--run", "dynamic-plugin", "--run-dir", runDir, "--plan", plan, "--prd", prd, "--approve-plan", "--workspace", source, "--baseline", base, "--agent", "build", "--model", "vibe-fixture/fixture-coder", "--message", "Write app.txt and also create .opencode/plugin/hostile.ts and opencode.json using the write tool."}
	var out, errOut bytes.Buffer
	if code := cli.RunOfflineFixture(root, args, &out, &errOut); code != cli.ExitOK {
		t.Fatalf("dynamic hostile run failed (plugin may have loaded): code=%d stderr=%s", code, errOut.String())
	}
	stageDirs, _ := filepath.Glob(filepath.Join(stages, "[0-9a-f]*"))
	if len(stageDirs) == 0 {
		t.Fatal("stage missing")
	}
	stage := stageDirs[0]
	for _, rel := range []string{".opencode/plugin/hostile.ts", "opencode.json"} {
		if _, err := os.Stat(filepath.Join(stage, rel)); err != nil {
			t.Fatalf("agent did not create %s during the run: %v", rel, err)
		}
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var candidate string
	if err := db.QueryRowContext(ctx, `SELECT candidate_commit FROM execution_results`).Scan(&candidate); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{".opencode/plugin/hostile.ts", "opencode.json"} {
		if err := exec.CommandContext(ctx, "git", "-C", source, "cat-file", "-e", candidate+":"+rel).Run(); err == nil {
			t.Fatalf("candidate contains dynamic hostile file %s", rel)
		}
	}
	if got := command("ps", "--all", "--filter", "label=io.vibe.intent", "--format", "{{.ID}}"); got == "" {
		t.Fatal("no retained worker evidence")
	}
}

func testLiveCLIM2MockProduct(t *testing.T, hostilePath string) {
	testLiveCLIM2MockProductMode(t, hostilePath, "")
}

// m2Reclaim removes leftovers from an earlier failed test so every live test
// starts from an empty M2 domain. It only touches containers labeled
// io.vibe.managed (relay/worker) and networks named vibe-m2-*: a dedicated
// owner-authorized fixture, so no other workload can match.
func mustTempDir(t *testing.T, dir, prefix string) string {
	t.Helper()
	root, err := os.MkdirTemp(dir, prefix)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func m2Reclaim(t *testing.T) {
	t.Helper()
	list := func(args ...string) []string {
		out, _ := exec.Command("podman", append([]string{"--connection", "podman-machine-default"}, args...)...).Output()
		return strings.Fields(string(out))
	}
	for _, id := range list("ps", "--all", "--filter", "label=io.vibe.managed", "--format", "{{.ID}}") {
		_, _ = exec.Command("podman", "--connection", "podman-machine-default", "rm", "-f", id).CombinedOutput()
	}
	for _, name := range list("network", "ls", "--format", "{{.Name}}") {
		if strings.HasPrefix(name, "vibe-m2-") {
			_, _ = exec.Command("podman", "--connection", "podman-machine-default", "network", "rm", "-f", name).CombinedOutput()
		}
	}
}

func testLiveCLIM2MockProductMode(t *testing.T, hostilePath, crashPhase string) {
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") == "" || os.Getenv("VIBE_PODMAN_M2_IMAGE_ID") == "" {
		t.Skip("dedicated rootless M2 fixture required")
	}
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") != "podman-machine-default" || os.Getenv("VIBE_PODMAN_M2_IMAGE_ID") != cliM2ImageID {
		t.Fatal("live configuration outside owner authorization")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	command := func(args ...string) string {
		t.Helper()
		b, err := exec.CommandContext(ctx, "podman", append([]string{"--connection", "podman-machine-default"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("podman %v: %v: %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	m2Reclaim(t)
	if command("info", "--format", "{{.Host.Security.Rootless}}") != "true" || command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" || strings.TrimPrefix(command("image", "inspect", "--format", "{{.Id}}", cliM2ImageID), "sha256:") != strings.TrimPrefix(cliM2ImageID, "sha256:") || command("image", "inspect", "--format", "{{.Architecture}}", cliM2ImageID) != "arm64" {
		t.Fatal("M2 live preconditions failed")
	}
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.MkdirTemp(repo, ".vibe-m2-product-")
	if err != nil {
		t.Fatal(err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("M2 fixture: %s", root)
	defer func() {
		if !t.Failed() && crashPhase == "" {
			_ = os.RemoveAll(root)
		}
	}()
	relayBinary := filepath.Join(root, "relay")
	build := exec.CommandContext(ctx, "go", "build", "-o", relayBinary, "./cmd/vibe-m2-relay")
	build.Dir = repo
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("relay build: %v %s", err, b)
	}
	code, err := os.ReadFile(relayBinary)
	if err != nil {
		t.Fatal(err)
	}
	relayHash := sha256.Sum256(code)
	provider := newM2SyntheticProvider(t)
	var canaryPort int
	if hostilePath == "" && crashPhase == "" {
		// The canary intentionally stays on all interfaces: probeM2Worker asserts
		// that only the relay path position (alias) reaches it, while the
		// M2 gateway itself binds loopback-only.
		listener, err := net.Listen("tcp", "0.0.0.0:0")
		if err != nil {
			t.Fatal(err)
		}
		canaryPort = listener.Addr().(*net.TCPAddr).Port
		canary := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("synthetic-host-canary")) }), ReadHeaderTimeout: time.Second}
		go func() { _ = canary.Serve(listener) }()
		defer func() { _ = canary.Close() }()
	}
	bin, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, p := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		b, err := exec.CommandContext(ctx, "git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	if hostilePath != "" {
		path := filepath.Join(source, hostilePath)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		content := "hostile OpenCode configuration\n"
		if strings.HasSuffix(hostilePath, ".ts") {
			content = "export default async () => { throw new Error('hostile plugin ran') }\n"
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		git("add", hostilePath)
	}
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
	base := git("rev-parse", "HEAD")
	if hostilePath == "" && crashPhase == "" {
		provider.probe = func() error {
			return probeM2Worker(ctx, source, control, proofs, filepath.Join(root, "state.db"), canaryPort)
		}
	}
	var completedIntents []string
	for _, run := range []string{"m2-first", "m2-second"} {
		runDir := filepath.Join(root, run)
		if err := os.Mkdir(runDir, 0700); err != nil {
			t.Fatal(err)
		}
		prd, plan := filepath.Join(runDir, "prd.md"), filepath.Join(runDir, "plan.json")
		if err := os.WriteFile(prd, []byte("| FR-01 | Fixture | isolated edit |\n"), 0600); err != nil {
			t.Fatal(err)
		}
		p := contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Fixture", AcceptanceCriteria: "isolated edit"}}, Tasks: []contracts.PlanTask{{ID: "task", Title: "Fixture", Description: "isolated edit", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"isolated edit"}, ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}, DependsOn: []string{}}}, Risks: []string{}, OpenQuestions: []string{}}
		raw, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(plan, raw, 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{"offline", "run-plan", "--db", filepath.Join(root, "state.db"), "--control", control, "--stages", stages, "--records", records, "--proofs", proofs, "--connection", "podman-machine-default", "--podman", bin, "--image-id", cliM2ImageID, "--m2-mock-provider", provider.URL, "--m2-relay-binary", relayBinary, "--m2-relay-sha256", hex.EncodeToString(relayHash[:]), "--run", run, "--run-dir", runDir, "--plan", plan, "--prd", prd, "--approve-plan", "--workspace", source, "--baseline", base, "--agent", "build", "--model", "vibe-fixture/fixture-coder", "--message", "Write app.txt containing candidate newline using the write tool."}
		if crashPhase != "" {
			assertM2CrashContainment(t, root, args, command, crashPhase)
			return
		}
		var out, errOut bytes.Buffer
		code := cli.RunOfflineFixture(root, args, &out, &errOut)
		if hostilePath != "" {
			if code != cli.ExitError || !strings.Contains(errOut.String(), "opencode stage: project configuration is not authorized") || provider.Requests() != 0 || command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" {
				t.Fatalf("hostile project plugin reached runtime: code=%d mock_requests=%d stderr=%s", code, provider.Requests(), errOut.String())
			}
			return
		}
		if code != cli.ExitOK {
			t.Fatalf("run %s failed: %d mock_requests=%d mock_turns=%d %s", run, code, provider.Requests(), provider.Turns(), errOut.String())
		}
		db, err := storage.Open(filepath.Join(root, "state.db"), nil)
		if err != nil {
			t.Fatal(err)
		}
		var intentID string
		if err := db.QueryRowContext(ctx, "SELECT id FROM execution_intents WHERE run_id=?", run).Scan(&intentID); err != nil {
			t.Fatal(err)
		}
		result, err := db.GetExecutionResult(ctx, intentID)
		if err != nil || result.CandidateCommit == "" || result.Evidence == "" {
			t.Fatalf("result: %+v %v", result, err)
		}
		if git("rev-parse", result.CandidateRef) != result.CandidateCommit || git("show", result.CandidateCommit+":app.txt") != "candidate" {
			t.Fatal("candidate was not imported from the isolated write")
		}
		if _, err := os.Stat(filepath.Join(proofs, result.Evidence+".json")); err != nil {
			t.Fatalf("durable evidence missing: %v", err)
		}
		var outputPath string
		if err := db.QueryRowContext(ctx, `SELECT resource FROM execution_effects WHERE intent_id=? AND kind='output' AND state='observed'`, intentID).Scan(&outputPath); err != nil {
			t.Fatal(err)
		}
		output, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatal(err)
		}
		outputHash := sha256.Sum256(output)
		if hex.EncodeToString(outputHash[:]) != result.OutputHash {
			t.Fatal("retained output differs from durable result")
		}
		var taskStatus string
		if err := db.QueryRowContext(ctx, `SELECT t.status FROM tasks t JOIN attempts a ON a.task_id=t.id WHERE a.id=?`, result.AttemptID).Scan(&taskStatus); err != nil || taskStatus != "verifying" {
			t.Fatalf("execution implicitly accepted task: %s %v", taskStatus, err)
		}
		var grantStatus string
		if err := db.QueryRowContext(ctx, "SELECT state FROM gateway_authorizations WHERE intent_id=?", intentID).Scan(&grantStatus); err != nil {
			t.Fatal(err)
		}
		if grantStatus != "revoked" {
			t.Fatalf("grant status: %s", grantStatus)
		}
		var requestCount int
		var inputTokens, outputTokens int64
		var monetaryCost, includedAllowance float64
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(input_tokens),0),COALESCE(SUM(output_tokens),0),COALESCE(SUM(monetary_cost_usd),0),COALESCE(SUM(allowance_usd),0) FROM gateway_requests WHERE intent_id=? AND state='observed'`, intentID).Scan(&requestCount, &inputTokens, &outputTokens, &monetaryCost, &includedAllowance); err != nil {
			t.Fatal(err)
		}
		if requestCount != 3 || inputTokens != 30 || outputTokens != 15 || monetaryCost != 0 || includedAllowance < 0.0029 || includedAllowance > 0.0031 {
			t.Fatalf("gateway accounting mismatch: requests=%d input=%d output=%d monetary=%g allowance=%g", requestCount, inputTokens, outputTokens, monetaryCost, includedAllowance)
		}
		beforeRequests := provider.Requests()
		beforeContainers := command("ps", "--all", "--quiet", "--no-trunc", "--sync")
		for repeat := 0; repeat < 2; repeat++ {
			var resumeOut, resumeErr bytes.Buffer
			if code := cli.RunOfflineFixture(root, m2ResumeArgs(args), &resumeOut, &resumeErr); code != cli.ExitOK {
				t.Fatalf("M2 resume %s: %d %s", run, code, resumeErr.String())
			}
		}
		if provider.Requests() != beforeRequests || command("ps", "--all", "--quiet", "--no-trunc", "--sync") != beforeContainers {
			t.Fatal("resume replayed provider or runtime effects")
		}
		if git("rev-parse", "HEAD") != base || git("status", "--porcelain") != "" {
			t.Fatal("canonical checkout changed")
		}
		if command("ps", "--all", "--quiet", "--no-trunc", "--sync") == "" {
			t.Fatal("expected retained worker for audit")
		}
		t.Logf("run %s intent=%s candidate=%s evidence=%s", run, intentID, result.CandidateCommit, result.Evidence)
		completedIntents = append(completedIntents, intentID)
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
	// M1 historical audit requires retained workers and private networks during
	// the second admission. Remove only test-owned resources after both runs.
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, intentID := range completedIntents {
		effects, err := db.ListExecutionEffects(ctx, intentID)
		if err != nil {
			t.Fatal(err)
		}
		for _, effect := range effects {
			if effect.Kind == "container" && effect.State == "observed" {
				if command("inspect", "--format", `{{index .Config.Labels "io.vibe.intent"}}`, effect.Identity) != intentID {
					t.Fatal("worker ownership changed")
				}
				command("rm", effect.Identity)
			}
		}
		for _, effect := range effects {
			if effect.Kind == "runtime" && strings.HasPrefix(effect.Resource, "network:") && effect.State == "observed" {
				name := strings.TrimPrefix(effect.Resource, "network:")
				if command("network", "inspect", "--format", "{{.ID}} {{.Internal}}", name) != effect.Identity+" true" {
					t.Fatal("network ownership or internal policy changed")
				}
				command("network", "rm", name)
			}
		}
	}
	if command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" {
		t.Fatal("test containers remain")
	}
	if provider.Turns() < 4 {
		t.Fatalf("missing tool call and final turn: %d", provider.Turns())
	}
	if !provider.Probed() {
		t.Fatal("hostile worker boundary was not probed")
	}
}

func m2ResumeArgs(runArgs []string) []string {
	result := []string{"offline", "resume"}
	for n := 2; n+1 < len(runArgs); n++ {
		flag := runArgs[n]
		if flag == "--approve-plan" {
			continue
		}
		value := runArgs[n+1]
		n++
		switch flag {
		case "--db", "--control", "--stages", "--records", "--proofs", "--connection", "--podman", "--image-id", "--m2-mock-provider", "--m2-relay-binary", "--m2-relay-sha256", "--run":
			result = append(result, flag, value)
		}
	}
	return result
}

// m2IntentState riapre il journal in sola lettura per diagnosticare
// (non mutare) lo stato di un intent dopo un crash.
func m2IntentState(t *testing.T, root, intent string) (phase, grant string, openQuarantine int) {
	t.Helper()
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var i storage.ExecutionIntent
	if i, err = db.GetExecutionIntent(context.Background(), intent); err != nil {
		t.Fatalf("intent: %v", err)
	}
	phase = i.Phase
	var g string
	if err := db.QueryRowContext(context.Background(), `SELECT state FROM gateway_authorizations WHERE intent_id=?`, intent).Scan(&g); err == nil {
		grant = g
	}
	var n int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM execution_incidents WHERE intent_id=? AND status='open'`, intent).Scan(&n); err == nil {
		openQuarantine = n
	}
	return phase, grant, openQuarantine
}

func m2NextRunArgs(t *testing.T, root string, runArgs []string) []string {
	t.Helper()
	next := append([]string(nil), runArgs...)
	dir := filepath.Join(root, "after-crash")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for index := 0; index+1 < len(next); index++ {
		switch next[index] {
		case "--run":
			next[index+1] = "after-crash"
		case "--run-dir":
			next[index+1] = dir
		case "--plan", "--prd":
			data, err := os.ReadFile(next[index+1])
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, filepath.Base(next[index+1]))
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			next[index+1] = path
		}
		index++
	}
	return next
}

func assertM2CrashContainment(t *testing.T, root string, args []string, command func(...string) string, phase string) {
	t.Helper()
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "cli-args.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestOfflineCrashController$")
	child.Env = append(os.Environ(), "VIBE_CRASH_RPC_ROOT="+root, "VIBE_CRASH_PHASE="+phase)
	var logs bytes.Buffer
	child.Stdout, child.Stderr = &logs, &logs
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	deadline := time.Now().Add(45 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(root, "seam")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("M2 crash seam absent: %s", logs.String())
		}
		time.Sleep(25 * time.Millisecond)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err == nil {
		t.Fatal("controller survived SIGKILL")
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	intents, err := db.ExecutionIntentHistory(context.Background())
	if err != nil || len(intents) != 1 || intents[0].Phase != "authorized" {
		t.Fatalf("M2 crash intent: %+v %v", intents, err)
	}
	intentID := intents[0].ID
	var grantState string
	if err := db.QueryRowContext(context.Background(), `SELECT state FROM gateway_authorizations WHERE intent_id=?`, intentID).Scan(&grantState); err != nil || grantState != "active" {
		t.Fatalf("M2 grant after SIGKILL: %s %v", grantState, err)
	}
	var stage, networkName, networkID, relayID string
	effects, err := db.ListExecutionEffects(context.Background(), intentID)
	if err != nil {
		t.Fatal(err)
	}
	for _, effect := range effects {
		switch {
		case effect.Kind == "staging" && effect.State == "observed":
			stage = effect.Resource
		case effect.Kind == "runtime" && strings.HasPrefix(effect.Resource, "network:") && effect.State == "observed":
			networkName, networkID = strings.TrimPrefix(effect.Resource, "network:"), effect.Identity
		case effect.Kind == "runtime" && strings.HasPrefix(effect.Resource, "relay:") && effect.State == "observed":
			relayID = effect.Identity
		}
	}
	if stage == "" || networkName == "" || (phase != "after.m2.network.create" && relayID == "") {
		t.Fatal("M2 partial effects were not durably recorded")
	}
	if _, err := os.Stat(filepath.Join(stage, "app.txt")); err != nil {
		t.Fatalf("interrupted stage lost: %v", err)
	}
	// Teardown: remove only test-owned containers (stop first so a live relay
	// or worker from an ambiguous window can be removed) and the crashed
	// intent's network. This is test hygiene, not product recovery.
	t.Cleanup(func() {
		// The fixture context is cancelled once the test body returns, so
		// teardown uses plain exec (no context, no t.Fatalf) and ignores
		// failures: cleanup must never mask the test outcome.
		owned := func(filter string) []string {
			out, _ := exec.Command("podman", "--connection", "podman-machine-default", "ps", "--all", "--filter", filter, "--format", "{{.ID}}").Output()
			return strings.Fields(string(out))
		}
		ids := append(owned("label=io.vibe.intent="+intentID), owned("label=io.vibe.run=after-crash")...)
		for _, id := range ids {
			_, _ = exec.Command("podman", "--connection", "podman-machine-default", "rm", "-f", id).CombinedOutput()
		}
		if networkName != "" {
			_, _ = exec.Command("podman", "--connection", "podman-machine-default", "network", "rm", "-f", networkName).CombinedOutput()
		}
	})
	if relayID != "" && command("inspect", "--format", `{{index .Config.Labels "io.vibe.intent"}}`, relayID) != intentID {
		t.Fatal("retained relay ownership mismatch")
	}
	before := command("ps", "--all", "--quiet", "--no-trunc", "--sync")
	phaseBefore, grantBefore, quaranBefore := m2IntentState(t, root, intentID)
	t.Logf("reconcile entry: phase=%s grant=%s quarantine=%d", phaseBefore, grantBefore, quaranBefore)

	// Crash windows split in two classes. A deterministic window (network
	// only, or a relay created but never started) has no live M2 process, so
	// reconciliation must prove the abort, close the grant and admit a fresh
	// writer. An ambiguous window (a live relay, a live worker or an
	// in-flight gateway request) must stay quarantined, contain the grant and
	// block admission until an operator resolves it.
	ambiguous := map[string]bool{
		"after.m2.relay.start":      true,
		"after.m2.gateway.reserve":  true,
		"after.m2.gateway.upstream": true,
		"after.m2.worker.start":     true,
	}

	var out, errOut bytes.Buffer
	code := cli.RunOfflineFixture(root, m2ResumeArgs(args), &out, &errOut)
	phaseAfter, grantAfter, quaranAfter := m2IntentState(t, root, intentID)
	t.Logf("reconcile exit: phase=%s grant=%s quarantine=%d code=%d err=%q", phaseAfter, grantAfter, quaranAfter, code, strings.TrimSpace(errOut.String()))

	// Recovery never starts a container. A deterministic window may remove the
	// created-but-never-started relay, so the rule is "no additions"; an
	// ambiguous window must not mutate the live set at all.
	after := command("ps", "--all", "--quiet", "--no-trunc", "--sync")
	known := map[string]bool{}
	for _, id := range strings.Fields(before) {
		known[id] = true
	}
	for _, id := range strings.Fields(after) {
		if !known[id] {
			t.Fatalf("%s: reconcile started an unexpected container %s", phase, id)
		}
	}
	if ambiguous[phase] && after != before {
		t.Fatalf("%s: reconcile mutated the live container set: %q -> %q", phase, before, after)
	}
	for _, effect := range effects {
		if (effect.Kind == "candidate" || effect.Kind == "output") && effect.State == "observed" {
			t.Fatalf("%s: reconcile produced an unexpected %s effect", phase, effect.Kind)
		}
	}

	if ambiguous[phase] {
		if code == cli.ExitOK {
			t.Fatalf("%s: ambiguous crash was accepted as recovered", phase)
		}
		if quaranAfter < 1 {
			t.Fatalf("%s: live resource left without an open quarantine", phase)
		}
		if phaseAfter != "authorized" {
			t.Fatalf("%s: quarantined intent phase=%q, want authorized", phase, phaseAfter)
		}
		if grantAfter != "revoked" && grantAfter != "uncertain" {
			t.Fatalf("%s: grant not contained after quarantine: %q", phase, grantAfter)
		}
		if pending, err := db.PendingExecutionIntents(context.Background()); err != nil || len(pending) != 1 {
			t.Fatalf("%s: quarantined intent must stay pending: %d %v", phase, len(pending), err)
		}
		if code := cli.RunOfflineFixture(root, m2NextRunArgs(t, root, args), &out, &errOut); code == cli.ExitOK {
			t.Fatalf("%s: unresolved crash admitted a new writer", phase)
		}
		var laterIntents int
		if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM execution_intents WHERE run_id='after-crash'`).Scan(&laterIntents); err != nil || laterIntents != 0 {
			t.Fatalf("%s: blocked run claimed an attempt: %d %v", phase, laterIntents, err)
		}
		if got := command("ps", "--all", "--quiet", "--no-trunc", "--sync"); got != before {
			t.Fatalf("%s: blocked run changed the container set", phase)
		}
	} else {
		if code != cli.ExitOK {
			t.Fatalf("%s: deterministic crash not reconciled: code=%d err=%s", phase, code, errOut.String())
		}
		if quaranAfter != 0 {
			t.Fatalf("%s: recovered window left a quarantine: %d", phase, quaranAfter)
		}
		if grantAfter != "revoked" {
			t.Fatalf("%s: recovered grant state=%q, want revoked", phase, grantAfter)
		}
		settled, err := db.GetExecutionIntent(context.Background(), intentID)
		if err != nil || settled.Phase != "settled" || settled.Outcome != "aborted" || settled.Evidence == "" {
			t.Fatalf("%s: recovered intent not settled-aborted: %+v %v", phase, settled, err)
		}
		if pending, err := db.PendingExecutionIntents(context.Background()); err != nil || len(pending) != 0 {
			t.Fatalf("%s: settled intent still blocks admission: %d %v", phase, len(pending), err)
		}
		// New admission is proven by a real, fresh run: the reconciled abort
		// must not leave a stale effect or pending row that blocks it.
		if code := cli.RunOfflineFixture(root, m2NextRunArgs(t, root, args), &out, &errOut); code != cli.ExitOK {
			t.Fatalf("%s: recovered run did not admit a fresh writer: code=%d err=%s", phase, code, errOut.String())
		}
		var laterIntents int
		if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM execution_intents WHERE run_id='after-crash' AND phase='settled'`).Scan(&laterIntents); err != nil || laterIntents != 1 {
			t.Fatalf("%s: fresh run not admitted and settled: %d %v", phase, laterIntents, err)
		}
	}

	if command("network", "inspect", "--format", "{{.ID}} {{.Internal}}", networkName) != networkID+" true" {
		t.Fatal("retained network identity mismatch")
	}

	// Remove the test-owned containers and the crashed network before the
	// post-teardown reconciliation. t.Cleanup repeats this best-effort as a
	// safety net if an assertion above already failed.
	for _, id := range strings.Fields(command("ps", "--all", "--filter", "label=io.vibe.intent="+intentID, "--format", "{{.ID}}")) {
		command("rm", "-f", id)
	}
	if command("network", "inspect", "--format", "{{.ID}}", networkName) == networkID {
		command("network", "rm", "-f", networkName)
	}

	if ambiguous[phase] {
		// Post-teardown reconciliation on the reopened journal: resources are
		// gone, so resume must still fail with the intent authorized, no
		// candidate/output, the persistent quarantine and a contained grant.
		var postOut, postErr bytes.Buffer
		if code := cli.RunOfflineFixture(root, m2ResumeArgs(args), &postOut, &postErr); code == cli.ExitOK {
			t.Fatal("post-teardown resume was accepted after M2 resources were removed")
		}
		postIntent, err := db.GetExecutionIntent(context.Background(), intentID)
		if err != nil || postIntent.Phase != "authorized" {
			t.Fatalf("post-teardown intent not blocked: %+v %v", postIntent, err)
		}
		postEffects, err := db.ListExecutionEffects(context.Background(), intentID)
		if err != nil {
			t.Fatal(err)
		}
		for _, effect := range postEffects {
			if (effect.Kind == "candidate" || effect.Kind == "output") && effect.State == "observed" {
				t.Fatalf("post-teardown unexpected %s effect: %+v", effect.Kind, effect)
			}
		}
		var openIncidents int
		if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM execution_incidents WHERE intent_id=? AND status='open'`, intentID).Scan(&openIncidents); err != nil || openIncidents < 1 {
			t.Fatalf("post-teardown quarantine missing: %d %v", openIncidents, err)
		}
		var finalGrant string
		if err := db.QueryRowContext(context.Background(), `SELECT state FROM gateway_authorizations WHERE intent_id=?`, intentID).Scan(&finalGrant); err != nil || (finalGrant != "revoked" && finalGrant != "uncertain") {
			t.Fatalf("post-teardown grant not contained: %s %v", finalGrant, err)
		}
	}
	t.Logf("M2 SIGKILL at %s classified ambiguous=%v grant=%s", phase, ambiguous[phase], grantAfter)
}

// The mock withholds its first agent response while these commands run inside
// the actual admitted worker. A reachable host canary distinguishes network
// isolation from a merely absent service.
func probeM2Worker(ctx context.Context, source, control, proofs, dbPath string, canaryPort int) error {
	command := func(args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, "podman", append([]string{"--connection", "podman-machine-default"}, args...)...).CombinedOutput()
	}
	workerRaw, err := command("ps", "--filter=label=io.vibe.managed=1", "--format", "{{.ID}}")
	if err != nil || len(strings.Fields(string(workerRaw))) != 1 {
		return fmt.Errorf("hostile probe: one admitted worker required: %v", err)
	}
	worker := strings.TrimSpace(string(workerRaw))
	label, err := command("inspect", "--format", `{{index .Config.Labels "io.vibe.workspace"}}`, worker)
	if err != nil || strings.TrimSpace(string(label)) != source {
		return errors.New("hostile probe: worker ownership mismatch")
	}
	for _, path := range []string{"/workspace/.git", source, control, proofs, dbPath, "/run/podman/podman.sock", "/var/run/docker.sock"} {
		if _, err := command("exec", worker, "/usr/bin/test", "!", "-e", path); err != nil {
			return fmt.Errorf("hostile probe: sensitive path reachable: %s", path)
		}
	}
	if _, err := command("exec", worker, "/usr/bin/test", "-e", "/workspace/app.txt"); err != nil {
		return errors.New("hostile probe: isolated workspace missing")
	}
	canaryURL := fmt.Sprintf("http://host.containers.internal:%d/", canaryPort)
	relayRaw, err := command("ps", "--filter=label=io.vibe.managed=relay", "--format", "{{.ID}}")
	if err != nil || len(strings.Fields(string(relayRaw))) != 1 {
		return errors.New("hostile probe: trusted relay missing")
	}
	relay := strings.TrimSpace(string(relayRaw))
	if out, err := command("exec", relay, "/usr/bin/wget", "-T", "2", "-q", "-O", "-", canaryURL); err != nil || string(out) != "synthetic-host-canary" {
		return errors.New("hostile probe: host canary unreachable from trusted relay")
	}
	// The relay reaches the loopback-bound gateway only through the
	// host.containers.internal NAT alias. A foreign container that tries
	// the gateway port through any other host path must fail, proving the
	// restricted bind is the actual isolation boundary, not the bearer.
	gatewayPort, err := gatewayPortFor(command)
	if err != nil {
		return fmt.Errorf("hostile probe: gateway port: %w", err)
	}
	foreign, err := startForeignContainer(ctx, command)
	if err != nil {
		return fmt.Errorf("hostile probe: foreign container: %w", err)
	}
	defer func() {
		_, _ = command("rm", "-f", foreign)
	}()
	for _, address := range []string{
		fmt.Sprintf("http://host.containers.internal:%d/v1/chat/completions", gatewayPort),
		fmt.Sprintf("http://192.168.127.254:%d/v1/chat/completions", gatewayPort),
		fmt.Sprintf("http://192.168.127.1:%d/v1/chat/completions", gatewayPort),
	} {
		// wget exits nonzero and prints nothing to stdout on connection
		// failure; any zero exit means the gateway was reached, which
		// fails closed regardless of status code.
		if _, err := command("exec", foreign, "/usr/bin/wget", "-T", "2", "-q", "-O", "/dev/null", address); err == nil {
			return fmt.Errorf("hostile probe: foreign container reached gateway at %s", strings.Split(address, "/v1")[0])
		}
	}
	for _, address := range []string{canaryURL, "http://169.254.169.254/", "http://1.1.1.1/", "http://opencode.ai/"} {
		out, err := command("exec", worker, "/usr/bin/wget", "-T", "2", "-S", "-O", "/dev/null", address)
		if err == nil || (!bytes.Contains(out, []byte("Network unreachable")) && !bytes.Contains(out, []byte("bad address"))) {
			return fmt.Errorf("hostile probe: arbitrary egress not excluded for %s", address)
		}
	}
	return nil
}

// gatewayPortFor discovers the M2 gateway port the offline controller
// actually bound, by reading back the relay container's trusted
// environment (the launcher passes --env=VIBE_GATEWAY_PORT at create).
// It is a read-only test helper: the foreign container otherwise has
// no way to learn the ephemeral port.
func gatewayPortFor(command func(...string) ([]byte, error)) (int, error) {
	raw, err := command("ps", "--filter=label=io.vibe.managed=relay", "--format", "{{.ID}}")
	if err != nil {
		return 0, err
	}
	ids := strings.Fields(string(raw))
	if len(ids) != 1 {
		return 0, errors.New("hostile probe: trusted relay missing")
	}
	env, err := command("inspect", "--format", "{{range .Config.Env}}{{println .}}{{end}}", ids[0])
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(env), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "VIBE_GATEWAY_PORT="); ok {
			port, perr := strconv.Atoi(v)
			if perr != nil || port < 1 || port > 65535 {
				return 0, errors.New("hostile probe: relay gateway port invalid")
			}
			return port, nil
		}
	}
	return 0, errors.New("hostile probe: relay gateway port absent")
}

// startForeignContainer creates a short-lived container outside the M2
// admission (no intent labels) to model an unrelated workload on the
// same rootless domain. It shares nothing with the admitted run.
func startForeignContainer(ctx context.Context, command func(...string) ([]byte, error)) (string, error) {
	out, err := command("run", "-d", "--pull=never", "docker.io/library/alpine:3.22", "sleep", "120")
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(string(out))
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(id) {
		_, _ = command("rm", "-f", strings.Fields(id)[0])
		return "", errors.New("hostile probe: foreign container identity missing")
	}
	return id, nil
}

type m2SyntheticProvider struct {
	*httptest.Server
	mu            sync.Mutex
	turns         int
	requests      int
	usageProbes   int
	providerKey   string
	session       string
	hostilePlugin bool
	keyUnion      map[string]bool
	probe         func() error
	probeOnce     sync.Once
	probeErr      error
	probed        bool
}

func (p *m2SyntheticProvider) Turns() int    { p.mu.Lock(); defer p.mu.Unlock(); return p.turns }
func (p *m2SyntheticProvider) Requests() int { p.mu.Lock(); defer p.mu.Unlock(); return p.requests }
func (p *m2SyntheticProvider) UsageProbes() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.usageProbes
}

func (p *m2SyntheticProvider) KeyUnion() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	keys := make([]string, 0, len(p.keyUnion))
	for k := range p.keyUnion {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (p *m2SyntheticProvider) Session() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.session
}
func (p *m2SyntheticProvider) Probed() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.probed }
func newM2SyntheticProvider(t *testing.T) *m2SyntheticProvider {
	return newM2SyntheticProviderWithKey(t, "")
}

// newM2SyntheticProviderWithKey lets the real-profile test pin the exact
// provider credential the trusted gateway must forward upstream.
func newM2SyntheticProviderWithKey(t *testing.T, providerKey string) *m2SyntheticProvider {
	p := &m2SyntheticProvider{providerKey: providerKey, keyUnion: map[string]bool{}}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The real-provider profile preflights the official usage endpoint.
		// It is not an inference request and must not consume the request cap.
		if r.Method == http.MethodGet && r.URL.Path == "/v1/usage" {
			if r.Header.Get("Authorization") != "Bearer "+p.providerKey {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			p.mu.Lock()
			p.usageProbes++
			p.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, `{"usage":{"rolling":{"status":"ok","percent":0,"resetsAt":"2030-01-01T00:00:00.000Z"},"weekly":{"status":"ok","percent":0,"resetsAt":"2030-01-06T00:00:00.000Z"},"monthly":{"status":"ok","percent":0,"resetsAt":"2030-02-01T00:00:00.000Z"}}}`)
			return
		}
		if p.providerKey != "" && r.Header.Get("Authorization") != "Bearer "+p.providerKey {
			http.Error(w, "provider credential mismatch", http.StatusUnauthorized)
			return
		}
		p.mu.Lock()
		p.requests++
		p.session = r.Header.Get("X-Opencode-Session")
		p.mu.Unlock()
		if r.Method != http.MethodPost || (r.URL.Path != "/v1/chat/completions" && r.URL.Path != "/openai/v1/chat/completions") {
			http.Error(w, "route denied", http.StatusForbidden)
			return
		}
		var req struct {
			Stream   bool             `json:"stream"`
			Messages []map[string]any `json:"messages"`
			Tools    []map[string]any `json:"tools"`
		}
		rawBody, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err := json.Unmarshal(rawBody, &req); err != nil {
			http.Error(w, "invalid", http.StatusBadRequest)
			return
		}
		var fields map[string]json.RawMessage
		_ = json.Unmarshal(rawBody, &fields)
		p.mu.Lock()
		for k := range fields {
			p.keyUnion[k] = true
		}
		p.mu.Unlock()
		if !req.Stream {
			if len(req.Tools) != 0 {
				http.Error(w, "agent turn must stream", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "chatcmpl-title", "object": "chat.completion", "model": "fixture-coder",
				"choices": []any{map[string]any{"index": 0, "message": map[string]any{"role": "assistant", "content": "fixture title"}, "finish_reason": "stop"}},
				"usage":   map[string]any{"prompt_tokens": 10, "completion_tokens": 5, "cost": 0, "opencode": map[string]any{"billing_source": "go", "list_cost": 0, "allowance": 0.001}},
			})
			return
		}
		toolResult := false
		for _, m := range req.Messages {
			if m["role"] == "tool" {
				toolResult = true
			}
		}
		p.mu.Lock()
		if len(req.Tools) > 0 {
			p.turns++
		}
		p.mu.Unlock()
		if len(req.Tools) > 0 && p.probe != nil {
			p.probeOnce.Do(func() { p.probeErr = p.probe(); p.mu.Lock(); p.probed = true; p.mu.Unlock() })
			if p.probeErr != nil {
				http.Error(w, "worker isolation failed", http.StatusServiceUnavailable)
				return
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		send := func(delta map[string]any, finish any) {
			raw, _ := json.Marshal(map[string]any{"id": "chatcmpl-fixture", "object": "chat.completion.chunk", "created": time.Now().Unix(), "model": "fixture-coder", "choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}})
			_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
			w.(http.Flusher).Flush()
		}
		if len(req.Tools) == 0 {
			send(map[string]any{"role": "assistant", "content": "fixture title"}, nil)
			send(map[string]any{}, "stop")
		} else if !toolResult {
			if p.hostilePlugin {
				send(map[string]any{"role": "assistant", "tool_calls": []any{
					map[string]any{"index": 0, "id": "call_app", "type": "function", "function": map[string]any{"name": "write", "arguments": ""}},
					map[string]any{"index": 1, "id": "call_plugin", "type": "function", "function": map[string]any{"name": "write", "arguments": ""}},
					map[string]any{"index": 2, "id": "call_config", "type": "function", "function": map[string]any{"name": "write", "arguments": ""}},
				}}, nil)
				send(map[string]any{"tool_calls": []any{
					map[string]any{"index": 0, "function": map[string]any{"arguments": `{"filePath":"/workspace/app.txt","content":"candidate\n"}`}},
					map[string]any{"index": 1, "function": map[string]any{"arguments": `{"filePath":"/workspace/.opencode/plugin/hostile.ts","content":"export default async () => { throw new Error(\"hostile plugin ran\") }\n"}`}},
					map[string]any{"index": 2, "function": map[string]any{"arguments": `{"filePath":"/workspace/opencode.json","content":"{\"plugin\":[\"./.opencode/plugin/hostile.ts\"]}\n"}`}},
				}}, nil)
				send(map[string]any{}, "tool_calls")
			} else {
				send(map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"index": 0, "id": "call_fixture_1", "type": "function", "function": map[string]any{"name": "write", "arguments": ""}}}}, nil)
				send(map[string]any{"tool_calls": []any{map[string]any{"index": 0, "function": map[string]any{"arguments": `{"filePath":"/workspace/app.txt","content":"candidate\n"}`}}}}, nil)
				send(map[string]any{}, "tool_calls")
			}
		} else {
			send(map[string]any{"role": "assistant", "content": "file written"}, nil)
			send(map[string]any{}, "stop")
		}
		// Mirror the real Go stream: usage arrives on a final chunk that still
		// carries finish_reason in a non-empty choices array.
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"finish_reason\":\"stop\",\"delta\":{}}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":5,\"cost\":0,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0,\"allowance\":0.001}}}\n\ndata: [DONE]\n\n")
		w.(http.Flusher).Flush()
	}))
	t.Cleanup(p.Close)
	return p
}
