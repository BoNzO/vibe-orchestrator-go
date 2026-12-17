package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestM5CommandHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_M5_HELPER") != "1" {
		return
	}
	for _, key := range []string{"VIBE_M5_DB", "VIBE_M5_CAMPAIGN", "VIBE_M5_RUN_ID", "VIBE_M5_SLOT", "VIBE_M5_ARM"} {
		if os.Getenv(key) == "" {
			os.Exit(2)
		}
	}
	if os.Getenv("M5_REQUIRE_OPENCODE_CONFIG") == "1" && os.Getenv("OPENCODE_CONFIG_CONTENT") == "" {
		os.Exit(6)
	}
	if os.Getenv("VIBE_M5_FAIL") == "1" {
		os.Exit(7)
	}
	os.Exit(0)
}

func runM5CLI(args ...string) (int, string, string) {
	var out, err bytes.Buffer
	c := &command{out: &out, err: &err}
	code := c.cmdM5(args)
	return code, out.String(), err.String()
}

func m5Snapshot(t *testing.T, dbPath, campaignID string) campaign.Snapshot {
	t.Helper()
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	ledger, err := campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := ledger.Snapshot(context.Background(), campaignID)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func TestM5CLIInitDryRunRunAndReport(t *testing.T) {
	t.Setenv("GO_WANT_M5_HELPER", "1")
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	order := filepath.Join(dir, "run-order.csv")
	csv := "slot,block,project,repetition,position,arm,block_order\n1,P1-R1,P1,1,1,A,ABC\n2,P1-R1,P1,1,2,B,ABC\n"
	if err := os.WriteFile(order, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	protocol := strings.Repeat("a", 64)
	code, out, _ := runM5CLI("init", "--db", dbPath, "--campaign", "m5", "--protocol", protocol, "--run-order", order, "--timeout", "1h")
	if code != ExitOK || !strings.Contains(out, `"campaign_id": "m5"`) {
		t.Fatalf("init: code=%d out=%q", code, out)
	}
	helper := []string{"--", os.Args[0], "-test.run=^TestM5CommandHelperProcess$"}
	if res, out, _ := runM5CLI("run", "--db", dbPath, "--campaign", "m5", "--slot", "1", "--run-id", "run-a", "--dry-run", helper[0], helper[1], helper[2]); res != ExitOK || !strings.Contains(out, `"status": "dry_run_ok"`) {
		t.Fatalf("dry-run: code=%d out=%q", res, out)
	}
	snap := m5Snapshot(t, dbPath, "m5")
	if snap.Runs[0].Status != campaign.RunPending || len(snap.Calls) != 0 {
		t.Fatalf("dry-run mutated ledger: %+v", snap)
	}
	if res, out, _ := runM5CLI("run", "--db", dbPath, "--campaign", "m5", "--slot", "1", "--run-id", "run-a", "--", os.Args[0], "-test.run=^TestM5CommandHelperProcess$"); res != ExitOK || !strings.Contains(out, `"status": "completed"`) {
		t.Fatalf("run slot 1: code=%d out=%q", res, out)
	}
	snap = m5Snapshot(t, dbPath, "m5")
	if snap.Runs[0].Status != campaign.RunCompleted || snap.Runs[0].RunID != "run-a" {
		t.Fatalf("slot 1 state: %+v", snap.Runs[0])
	}
	t.Setenv("VIBE_M5_FAIL", "1")
	if res, out, _ := runM5CLI("run", "--db", dbPath, "--campaign", "m5", "--slot", "2", "--run-id", "run-b", "--", os.Args[0], "-test.run=^TestM5CommandHelperProcess$"); res != ExitError || !strings.Contains(out, `"status": "failed"`) {
		t.Fatalf("run slot 2 failure: code=%d out=%q", res, out)
	}
	snap = m5Snapshot(t, dbPath, "m5")
	if snap.Runs[1].Status != campaign.RunFailed {
		t.Fatalf("slot 2 state: %+v", snap.Runs[1])
	}
	code, report, _ := runM5CLI("report", "--db", dbPath, "--campaign", "m5")
	if code != ExitOK || !strings.Contains(report, "# M5 campaign m5") || !strings.Contains(report, "completed") || !strings.Contains(report, "failed") {
		t.Fatalf("report: code=%d report=%q", code, report)
	}
	reportPath := filepath.Join(dir, "report.md")
	code, stdout, _ := runM5CLI("report", "--db", dbPath, "--campaign", "m5", "--out", reportPath)
	if code != ExitOK || stdout != "" {
		t.Fatalf("report to file: code=%d stdout=%q", code, stdout)
	}
	if raw, err := os.ReadFile(reportPath); err != nil || !strings.Contains(string(raw), "# M5 campaign m5") {
		t.Fatalf("report file: %q %v", string(raw), err)
	}
}

func TestM5CLIReportAllTerminalSlots(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("../../tests/benchmark/m5/run-order.csv")
	if err != nil {
		t.Fatal(err)
	}
	slots, err := campaign.LoadRunOrder(f)
	_ = f.Close()
	if err != nil || len(slots) != 45 {
		t.Fatalf("load run order: len=%d err=%v", len(slots), err)
	}
	ledger, err := campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	const campaignID = "m5-report"
	if err := ledger.Start(ctx, campaign.Config{
		ID: campaignID, ProtocolSHA256: strings.Repeat("a", 64),
		GlobalCapUSD: 10.70, PerRunCapUSD: 3.21,
		Deadline: time.Now().UTC().Add(time.Hour), Slots: slots,
	}); err != nil {
		t.Fatal(err)
	}
	for i, slot := range slots {
		runID := fmt.Sprintf("run-%02d", slot.Slot)
		if err := ledger.AdmitRun(ctx, campaignID, slot.Slot, runID); err != nil {
			t.Fatal(err)
		}
		cost := 0.001 * float64(i+1)
		if err := ledger.ReserveCall(ctx, campaignID, runID, "call-1", "deepseek-v4.1-flash", 0.05); err != nil {
			t.Fatal(err)
		}
		if err := ledger.ObserveCall(ctx, campaignID, runID, "call-1", campaign.Usage{CostUSD: &cost, Provenance: campaign.ProvenanceMeasured, InputTokens: 1, OutputTokens: 1}); err != nil {
			t.Fatal(err)
		}
		status := campaign.RunCompleted
		if slot.Arm == "C" {
			status = campaign.RunFailed
		}
		if err := ledger.CompleteRun(ctx, campaignID, runID, status); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reportPath := filepath.Join(dir, "report.md")
	code, stdout, errOut := runM5CLI("report", "--db", dbPath, "--campaign", campaignID, "--out", reportPath)
	if code != ExitOK || stdout != "" {
		t.Fatalf("report: code=%d stdout=%q err=%q", code, stdout, errOut)
	}
	raw, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	report := string(raw)
	for _, want := range []string{
		"# M5 campaign m5-report",
		"- Calls: 45",
		"- Observed: 45",
		"- Unknown: 0",
		"| 45 |", "`failed`", "`completed`", "| run-45 | call-1 |",
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("report missing %q", want)
		}
	}
	if got := strings.Count(report, "\n| "); got < 45+45 {
		t.Fatalf("report truncated: table rows=%d", got)
	}
}

func TestM5CLIInitMinFreeBytesGuard(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	order := filepath.Join(dir, "order.csv")
	csv := "slot,block,project,repetition,position,arm,block_order\n1,P1-R1,P1,1,1,A,ABC\n"
	if err := os.WriteFile(order, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	protocol := strings.Repeat("a", 64)
	huge := fmt.Sprintf("%d", uint64(1)<<62)
	if code, _, _ := runM5CLI("init", "--db", dbPath, "--campaign", "m5", "--protocol", protocol, "--run-order", order, "--min-free-bytes", huge); code == ExitOK {
		t.Fatal("preflight accepted insufficient disk space")
	}
	code, out, errOut := runM5CLI("init", "--db", dbPath, "--campaign", "m5", "--protocol", protocol, "--run-order", order, "--min-free-bytes", "1")
	if code != ExitOK || !strings.Contains(out, `"min_free_bytes": 1`) {
		t.Fatalf("init min-free: code=%d out=%q err=%q", code, out, errOut)
	}
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	var stored uint64
	if err := db.QueryRowContext(context.Background(), `SELECT min_free_bytes FROM campaign_disk_limits WHERE campaign_id='m5'`).Scan(&stored); err != nil || stored != 1 {
		t.Fatalf("stored min_free_bytes=%d err=%v", stored, err)
	}
	if _, err := db.ExecContext(context.Background(), `UPDATE campaign_disk_limits SET min_free_bytes=? WHERE campaign_id='m5'`, uint64(1)<<62); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runM5CLI("run", "--db", dbPath, "--campaign", "m5", "--slot", "1", "--run-id", "run-a", "--", os.Args[0], "-test.run=^TestM5CommandHelperProcess$"); code == ExitOK {
		t.Fatal("admission ran with insufficient disk space")
	}
	snap := m5Snapshot(t, dbPath, "m5")
	if snap.Runs[0].Status != campaign.RunPending {
		t.Fatalf("blocked slot not pending: %+v", snap.Runs[0])
	}
}

func TestM5CLIRefusals(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	order := filepath.Join(dir, "order.csv")
	csv := "slot,block,project,repetition,position,arm,block_order\n1,P1-R1,P1,1,1,A,ABC\n"
	if err := os.WriteFile(order, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	protocol := strings.Repeat("a", 64)
	cases := [][]string{
		{},
		{"unknown"},
		{"init"},
		{"init", "--db", dbPath, "--campaign", "m5", "--protocol", protocol, "--run-order", order, "--timeout", "0s"},
		{"init", "--db", dbPath, "--campaign", "m5", "--protocol", protocol, "--run-order", filepath.Join(dir, "missing.csv")},
		{"init", "--db", dbPath, "--campaign", "m5", "--protocol", protocol, "--run-order", order, "extra"},
		{"run"},
		{"run", "--db", dbPath, "--campaign", "m5", "--slot", "1", "--run-id", "run-a"},
		{"report"},
		{"report", "--db", dbPath, "--campaign", "m5", "extra"},
	}
	for _, args := range cases {
		if code, _, _ := runM5CLI(args...); code == ExitOK {
			t.Fatalf("refusal accepted: %v", args)
		}
	}
	badCSV := filepath.Join(dir, "bad.csv")
	if err := os.WriteFile(badCSV, []byte("slot,block\n1,x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runM5CLI("init", "--db", dbPath, "--campaign", "m5", "--protocol", protocol, "--run-order", badCSV); code == ExitOK {
		t.Fatal("malformed run order accepted")
	}
	if code, _, _ := runM5CLI("init", "--db", dbPath, "--campaign", "m5", "--protocol", protocol, "--run-order", order); code != ExitOK {
		t.Fatal("valid init failed")
	}
	if code, _, _ := runM5CLI("init", "--db", dbPath, "--campaign", "m5", "--protocol", protocol, "--run-order", order); code == ExitOK {
		t.Fatal("duplicate campaign accepted")
	}
	if code, _, _ := runM5CLI("run", "--db", dbPath, "--campaign", "m5", "--slot", "2", "--run-id", "run-a", "--", os.Args[0], "-test.run=^TestM5CommandHelperProcess$"); code == ExitOK {
		t.Fatal("missing slot accepted")
	}
	if code, _, _ := runM5CLI("run", "--db", dbPath, "--campaign", "missing", "--slot", "1", "--run-id", "run-a", "--dry-run", "--", os.Args[0], "-test.run=^TestM5CommandHelperProcess$"); code == ExitOK {
		t.Fatal("missing campaign run accepted")
	}
	if code, _, _ := runM5CLI("report", "--db", dbPath, "--campaign", "missing"); code == ExitOK {
		t.Fatal("missing campaign report accepted")
	}
	blocker := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runM5CLI("init", "--db", filepath.Join(blocker, "state.db"), "--campaign", "m5", "--protocol", protocol, "--run-order", order); code == ExitOK {
		t.Fatal("unwritable database accepted")
	}
}

func writeM5ArmCTestConfig(t *testing.T) (string, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"source", "control", "stages", "records", "proofs", "protected", "run"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"relay", "review.json"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("fixture\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cfg := map[string]any{
		"root": root, "run_id": "run-c", "campaign_id": "m5", "domain_ref": "fixture-cli",
		"source": filepath.Join(root, "source"), "control": filepath.Join(root, "control"),
		"stages": filepath.Join(root, "stages"), "records": filepath.Join(root, "records"),
		"proofs": filepath.Join(root, "proofs"), "protected": filepath.Join(root, "protected"),
		"dependency_paths": []string{"go.mod"}, "podman": "/usr/bin/podman",
		"remote_controller": "/var/tmp/vibe-phaseb", "developer_image": "sha256:" + strings.Repeat("a", 64),
		"verifier_image": "sha256:" + strings.Repeat("b", 64),
		"relay_binary":   filepath.Join(root, "relay"), "relay_hash": strings.Repeat("c", 64),
		"synthetic_upstream": "http://127.0.0.1:9",
		"machine":            "vm", "vm_name": "vm", "machine_id": "m", "instance_id": "i",
		"epoch": 1, "guest_token": "token", "review_schema": filepath.Join(root, "review.json"),
		"gate_command": []string{"./scripts/check"}, "baseline": strings.Repeat("d", 40),
		"prd": "# PRD\nFR-01: app\n",
		"plan": map[string]any{
			"schema_version": 1,
			"requirements":   []map[string]any{{"id": "FR-01", "text": "app", "acceptance_criteria": "app"}},
			"tasks": []map[string]any{{
				"id": "t1", "title": "A", "description": "do A", "depends_on": []string{},
				"requirement_ids": []string{"FR-01"}, "acceptance_criteria": []string{"A"},
				"expected_files": []string{"a.txt"}, "verification": []string{"go version"},
			}},
			"risks": []string{}, "open_questions": []string{},
		},
		"criteria": map[string]any{"requirements": []map[string]any{{"id": "C1", "text": "trusted", "mandatory": true}}},
		"policy": map[string]any{
			"checks":          []map[string]any{{"id": "trusted", "command": []string{"trusted"}, "mandatory": true, "covers": []string{"C1"}, "scope": "run"}},
			"protected_paths": []string{"scripts/check"},
		},
		"agent": "build", "model": "vibe-fixture/synthetic", "message": "implement",
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(root, "phaseb.json")
	if err := os.WriteFile(configPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return root, configPath
}

func TestM5ArmABLimitsPreserveRawAndCostBounds(t *testing.T) {
	limits := m5ArmLimits(8192)
	if limits.MaxRequests != 100 || limits.MaxRequestBytes != 1<<20 || limits.MaxResponseBytes != 2<<20 ||
		limits.MaxOutputTokens != 8192 || limits.MaxRequestCostUSD != 0.25 || limits.MaxCostUSD != 0 ||
		limits.Timeout != 2*time.Minute || !limits.StrictRequest || !limits.RequireIncludedAllowance || !limits.RequireSession {
		t.Fatalf("arm A/B limits drift: %+v", limits)
	}
}

func TestM5ArmCPropagatesCoordinatorDeadline(t *testing.T) {
	root, configPath := writeM5ArmCTestConfig(t)
	old := m5ProductMainContext
	defer func() { m5ProductMainContext = old }()
	var got context.Context
	m5ProductMainContext = func(ctx context.Context, args []string, _ io.Reader, _, _ io.Writer) int {
		got = ctx
		if len(args) == 0 || args[len(args)-1] != "--check" {
			t.Errorf("unexpected lifecycle args: %v", args)
		}
		return 1
	}
	deadline := time.Now().Add(30 * time.Minute).UTC()
	runCtx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	err := runM5ArmC(runCtx, nil, filepath.Join(root, "state.db"), "m5", "run-c", configPath, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "lifecycle --check failed") {
		t.Fatalf("arm C setup: %v", err)
	}
	if got == nil {
		t.Fatal("arm C did not call the product lifecycle")
	}
	dl, ok := got.Deadline()
	if !ok || dl.UnixNano() != deadline.UnixNano() {
		t.Fatalf("arm C lost coordinator deadline: %v ok=%v want %v", dl, ok, deadline)
	}
}

func TestM5CLIArmCRegistersRootBeforeRun(t *testing.T) {
	root, configPath := writeM5ArmCTestConfig(t)
	dbPath := filepath.Join(root, "state.db")
	order := filepath.Join(root, "order.csv")
	csv := "slot,block,project,repetition,position,arm,block_order\n1,P1-R1,P1,1,1,C,ABC\n"
	if err := os.WriteFile(order, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runM5CLI("init", "--db", dbPath, "--campaign", "m5", "--protocol", strings.Repeat("a", 64), "--run-order", order); code != ExitOK {
		t.Fatalf("init failed: %s", errOut)
	}
	old := m5ProductMainContext
	defer func() { m5ProductMainContext = old }()
	m5ProductMainContext = func(context.Context, []string, io.Reader, io.Writer, io.Writer) int { return 0 }
	if code, _, _ := runM5CLI("run", "--db", dbPath, "--campaign", "m5", "--slot", "1", "--run-id", "run-c", "--arm", "C", "--phaseb-config", configPath); code == ExitOK {
		t.Fatal("arm C without plan approval unexpectedly succeeded")
	}
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	rows, err := db.CampaignAuthorizedRoots(context.Background(), "m5")
	if err != nil || len(rows) != 1 || rows[0].RunID != "run-c" || rows[0].Slot != 1 || rows[0].Root != root || rows[0].FixtureIdentity != "fixture-cli" {
		t.Fatalf("registered campaign roots: %+v %v", rows, err)
	}
}

func TestM5HelpersAndArmConfig(t *testing.T) {
	if normalizeM5Model("opencode-go/deepseek-v4.1-flash") != "deepseek-v4.1-flash" || normalizeM5Model("vibe-gateway/claude-haiku-5-5") != "claude-haiku-5-5" || normalizeM5Model("x") != "x" {
		t.Fatal("model normalization mismatch")
	}
	raw, err := m5OpenCodeConfig("http://127.0.0.1:1234/openai/v1", "tok", "intent", "deepseek-v4.1-flash", "DeepSeek", 1024)
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg["model"] != "vibe-gateway/deepseek-v4.1-flash" {
		t.Fatalf("opencode config model: %v", cfg["model"])
	}
	if _, err := m5NewProviderGateway([]byte("provider-key"), &fakeGuard{}); err != nil {
		t.Fatalf("default provider gateway constructor: %v", err)
	}
}

type fakeGuard struct{}

func (f *fakeGuard) Reserve(context.Context, string, string, float64) (string, error) {
	return "call", nil
}
func (f *fakeGuard) Release(context.Context, string, string) error                { return nil }
func (f *fakeGuard) Observe(context.Context, string, string, gateway.Usage) error { return nil }
func (f *fakeGuard) ObserveUnknown(context.Context, string, string) error         { return nil }

func TestM5CLIArmABExecutionAndRefusals(t *testing.T) {
	t.Setenv("GO_WANT_M5_HELPER", "1")
	t.Setenv("M5_REQUIRE_OPENCODE_CONFIG", "1")
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	order := filepath.Join(dir, "order.csv")
	csv := "slot,block,project,repetition,position,arm,block_order\n1,P1-R1,P1,1,1,A,ABC\n2,P1-R1,P1,1,2,B,ABC\n3,P1-R1,P1,1,3,C,ABC\n"
	if err := os.WriteFile(order, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, _ := runM5CLI("init", "--db", dbPath, "--campaign", "m5", "--protocol", strings.Repeat("a", 64), "--run-order", order)
	if code != ExitOK {
		t.Fatal("init failed")
	}
	keyDir, err := os.MkdirTemp("", "m5-cli-key-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(keyDir) })
	keyDir, err = filepath.EvalSymlinks(keyDir)
	if err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(keyDir, "provider.key")
	if err := os.WriteFile(keyPath, []byte("provider-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	workspace := filepath.Join(dir, "workspace")
	if err := os.MkdirAll(filepath.Join(workspace, "scripts", "m5"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "scripts", "m5", "arm-b-visible-check.sh"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	oldGateway := m5NewProviderGateway
	defer func() { m5NewProviderGateway = oldGateway }()
	m5NewProviderGateway = func(providerKey []byte, guard gateway.CampaignGuard) (*gateway.Gateway, error) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[]}`))
		}))
		t.Cleanup(server.Close)
		g, err := gateway.New(server.URL, providerKey, server.Client().Transport)
		if err != nil {
			return nil, err
		}
		g.SetCampaignGuard(guard)
		return g, nil
	}
	if code, out, errOut := runM5CLI("run", "--db", dbPath, "--campaign", "m5", "--slot", "1", "--run-id", "run-a", "--arm", "A", "--provider-key-file", keyPath, "--workspace", workspace, "--", os.Args[0], "-test.run=^TestM5CommandHelperProcess$"); code != ExitOK || !strings.Contains(out, `"status": "completed"`) {
		t.Fatalf("arm A run: code=%d out=%q err=%q", code, out, errOut)
	}
	if code, out, errOut := runM5CLI("run", "--db", dbPath, "--campaign", "m5", "--slot", "2", "--run-id", "run-b", "--arm", "B", "--provider-key-file", keyPath, "--workspace", workspace, "--", os.Args[0], "-test.run=^TestM5CommandHelperProcess$"); code != ExitOK || !strings.Contains(out, `"status": "completed"`) {
		t.Fatalf("arm B run: code=%d out=%q err=%q", code, out, errOut)
	}
	if code, out, _ := runM5CLI("run", "--db", dbPath, "--campaign", "m5", "--slot", "3", "--run-id", "run-c", "--arm", "C", "--phaseb-config", filepath.Join(dir, "missing.json")); code == ExitOK || !strings.Contains(out, `"status": "failed"`) {
		t.Fatalf("arm C missing config: code=%d out=%q", code, out)
	}
	baseEnv := []string{"VIBE_M5_DB=" + dbPath, "VIBE_M5_CAMPAIGN=m5", "VIBE_M5_RUN_ID=run-x", "VIBE_M5_SLOT=1", "VIBE_M5_ARM=A"}
	if err := runM5ArmAB(context.Background(), nil, "m5", "run-x", "A", "missing-model", keyPath, workspace, []string{os.Args[0]}, baseEnv, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("unknown model accepted")
	}
	ledger, storageDB, err := openM5Ledger(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = storageDB.Close() }()
	if err := runM5ArmAB(context.Background(), ledger, "m5", "missing-run", "A", "deepseek-v4.1-flash", keyPath, workspace, []string{os.Args[0], "-test.run=^TestM5CommandHelperProcess$"}, baseEnv, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("unknown run accepted")
	}
	if err := runM5ArmAB(context.Background(), ledger, "m5", "run-a", "B", "deepseek-v4.1-flash", keyPath, filepath.Join(dir, "missing"), []string{os.Args[0]}, baseEnv, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("missing workspace accepted")
	}
	if err := runM5ArmAB(context.Background(), ledger, "m5", "run-a", "A", "deepseek-v4.1-flash", filepath.Join(dir, "missing.key"), workspace, []string{os.Args[0]}, baseEnv, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("missing provider key accepted")
	}
	for _, args := range [][]string{
		{"run", "--db", dbPath, "--campaign", "m5", "--slot", "1", "--run-id", "x", "--arm", "D", "--", "x"},
		{"run", "--db", dbPath, "--campaign", "m5", "--slot", "1", "--run-id", "x", "--arm", "A", "--dry-run", "--provider-key-file", keyPath, "--", "x"},
		{"run", "--db", dbPath, "--campaign", "m5", "--slot", "1", "--run-id", "x", "--arm", "C"},
		{"run", "--db", dbPath, "--campaign", "m5", "--slot", "1", "--run-id", "x", "--arm", "C", "--phaseb-config", filepath.Join(dir, "missing.json")},
	} {
		if res, _, _ := runM5CLI(args...); res == ExitOK {
			t.Fatalf("invalid arm args accepted: %v", args)
		}
	}
}
