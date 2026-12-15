package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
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
