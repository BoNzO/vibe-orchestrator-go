package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type continuityFile struct {
	Version int `json:"version"`
	Domains []struct {
		DB     string `json:"db"`
		Status string `json:"status"`
	} `json:"domains"`
}

func continuityRead(t *testing.T, path string) continuityFile {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var reg continuityFile
	if err := json.Unmarshal(raw, &reg); err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestOfflineDomainResetCannotBypassQuarantine(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"control", "stages", "stages/.outputs", "records", "proofs", "source", "run"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	dbPath := filepath.Join(root, "state.db")
	image := "sha256:" + strings.Repeat("a", 64)
	base := strings.Repeat("b", 40)
	common := []string{"--db", dbPath, "--control", filepath.Join(root, "control"), "--stages", filepath.Join(root, "stages"), "--records", filepath.Join(root, "records"), "--proofs", filepath.Join(root, "proofs"), "--connection", "podman-machine-default", "--podman", "/usr/bin/podman", "--image-id", image}
	var out, errOut bytes.Buffer
	// Create the domain and journal (the action fails on the missing attempt).
	if code := cli.RunOfflineFixture(root, append([]string{"offline", "recover-result"}, append(common, "--intent", "missing", "--attempt", "missing")...), &out, &errOut); code == cli.ExitOK {
		t.Fatal("missing attempt unexpectedly recovered")
	}
	regPath := filepath.Join(root, ".vibe-execution-continuity.json")
	if reg := continuityRead(t, regPath); len(reg.Domains) != 1 || reg.Domains[0].Status != "clean" {
		t.Fatalf("fresh domain not clean: %+v", reg)
	}

	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.QuarantineDomain(context.Background(), "manual", "unresolved"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(context.Background(), "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	// Trusted containment records the journal as unresolved without touching it.
	out.Reset()
	errOut.Reset()
	if code := cli.RunOfflineFixture(root, []string{"offline", "contain", "--db", dbPath}, &out, &errOut); code != cli.ExitOK {
		t.Fatalf("contain failed: %d %s", code, errOut.String())
	}
	if reg := continuityRead(t, regPath); reg.Domains[0].Status != "unresolved" {
		t.Fatalf("containment not recorded: %+v", reg)
	}

	// A normal domain reset must not bypass the block.
	if err := os.RemoveAll(filepath.Join(root, "authority")); err != nil {
		t.Fatal(err)
	}
	prd := filepath.Join(root, "prd.md")
	plan := filepath.Join(root, "plan.json")
	if err := os.WriteFile(prd, []byte("| FR-01 | Fixture | edit |\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(plan, []byte(`{"schema_version":1,"requirements":[],"tasks":[],"risks":[],"open_questions":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	newDB := filepath.Join(root, "state2.db")
	runDir := filepath.Join(root, "run")
	newCommon := []string{"--db", newDB, "--control", filepath.Join(root, "control"), "--stages", filepath.Join(root, "stages"), "--records", filepath.Join(root, "records"), "--proofs", filepath.Join(root, "proofs"), "--connection", "podman-machine-default", "--podman", "/usr/bin/podman", "--image-id", image}
	args := append([]string{"offline", "run-plan"}, append(newCommon, "--run", "new-run", "--run-dir", runDir, "--plan", plan, "--prd", prd, "--approve-plan", "--workspace", filepath.Join(root, "source"), "--baseline", base, "--agent", "build", "--model", "vibe-fixture/coder", "--message", "synthetic")...)
	out.Reset()
	errOut.Reset()
	if code := cli.RunOfflineFixture(root, args, &out, &errOut); code != cli.ExitError || !strings.Contains(errOut.String(), "quarantined") || !strings.Contains(errOut.String(), dbPath) {
		t.Fatalf("reset bypassed the quarantine: code=%d stderr=%q", code, errOut.String())
	}
	if _, err := os.Stat(newDB); !os.IsNotExist(err) {
		t.Fatalf("blocked run-plan created the new database: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "authority")); !os.IsNotExist(err) {
		t.Fatalf("blocked run-plan created a new authority: %v", err)
	}

	// Containment never mutates the journal.
	db, err = storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var open int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM execution_domain_incidents WHERE status='open'`).Scan(&open); err != nil || open != 1 {
		t.Fatalf("containment mutated the journal: open=%d err=%v", open, err)
	}
}
