package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func verifyWorkspace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	prev, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(prev) })
	var out, errOut bytes.Buffer
	if code := Run([]string{"init"}, &out, &errOut); code != ExitOK {
		t.Fatalf("init: %d %s", code, errOut.String())
	}
	cfg, err := os.ReadFile("vibe.yaml")
	if err != nil {
		t.Fatal(err)
	}
	patched := strings.Replace(string(cfg), "storage: {}", "storage:\n  path: .vibe/state.db", 1)
	if patched == string(cfg) {
		t.Fatalf("could not configure a local state database")
	}
	if err := os.WriteFile("vibe.yaml", []byte(patched), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestVerifyRuntimeDefaultsFailClosed(t *testing.T) {
	verifyWorkspace(t)
	var out, errOut bytes.Buffer
	code := Run([]string{"verify", "task", "--run", "r", "--task", "t", "--attempt", "a", "--protected-root", ".", "--dependency", "d"}, &out, &errOut)
	if code != ExitError || !strings.Contains(errOut.String(), "no authorized verification runtime") {
		t.Fatalf("production runtime must fail closed: %d %s", code, errOut.String())
	}
}

func TestVerifyInitCreatesImmutableHardenedRun(t *testing.T) {
	verifyWorkspace(t)
	if err := os.WriteFile("prd.md", []byte("# PRD\nFR-01: do it\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := Run([]string{"verify", "init", "--run", "run-h", "--prd", "prd.md"}, &out, &errOut); code != ExitOK {
		t.Fatalf("init hardened: %d %s", code, errOut.String())
	}
	db, err := storage.Open(".vibe/state.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	run, err := db.GetRun(context.Background(), db, "run-h")
	if err != nil || !run.Hardened {
		t.Fatalf("hardened run: %+v %v", run, err)
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "init", "--run", "run-h", "--prd", "prd.md"}, &out, &errOut); code == ExitOK {
		t.Fatal("an existing run must not be re-created or converted")
	}
	if _, err := db.ExecContext(context.Background(), `UPDATE runs SET hardened=0 WHERE id='run-h'`); err == nil {
		t.Fatal("downgrade must be rejected")
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "init", "--run", "run-x", "--prd", "prd.md", "--actor", "agent"}, &out, &errOut); code == ExitOK {
		t.Fatal("no actor override flag is accepted")
	}
}

func TestVerifyCriteriaRequiresOwnerAuthorizationForMaterialChange(t *testing.T) {
	verifyWorkspace(t)
	if err := os.WriteFile("prd.md", []byte("# PRD\nFR-01: do it\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := Run([]string{"verify", "init", "--run", "run-c", "--prd", "prd.md"}, &out, &errOut); code != ExitOK {
		t.Fatalf("init: %s", errOut.String())
	}
	if err := os.WriteFile("criteria.json", []byte(`{"version":0,"requirements":[{"id":"C1","text":"must pass","mandatory":true}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "criteria", "--run", "run-c", "--file", "criteria.json"}, &out, &errOut); code != ExitOK {
		t.Fatalf("criteria v1: %s", errOut.String())
	}
	if err := os.WriteFile("criteria2.json", []byte(`{"version":0,"requirements":[{"id":"C1","text":"must pass","mandatory":true},{"id":"C2","text":"extra","mandatory":false}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "criteria", "--run", "run-c", "--file", "criteria2.json"}, &out, &errOut); code == ExitOK {
		t.Fatal("material change without authorization must fail")
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "criteria", "--run", "run-c", "--file", "criteria2.json", "--authorization", "owner-approved"}, &out, &errOut); code != ExitOK {
		t.Fatalf("authorized material change: %s", errOut.String())
	}
	if err := os.WriteFile("policy.json", []byte(`{"version":0,"criteria_version":2,"checks":[{"id":"trusted","command":["trusted-check"],"mandatory":true,"covers":["C1"]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	prevFactory := verificationRuntimeFactory
	verificationRuntimeFactory = func() (verification.Runtime, error) { return verification.FakeRuntime{Name: "fake/v1"}, nil }
	defer func() { verificationRuntimeFactory = prevFactory }()
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "policy", "--run", "run-c", "--file", "policy.json", "--protected-root", ".", "--dependency", "deps/v1"}, &out, &errOut); code != ExitOK {
		t.Fatalf("policy: %s", errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "attest", "--run", "run-c", "--protected-root", ".", "--dependency", "deps/v1"}, &out, &errOut); code != ExitOK {
		t.Fatalf("attest: %s", errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "status", "--run", "run-c", "--json"}, &out, &errOut); code != ExitOK {
		t.Fatalf("status: %s", errOut.String())
	}
	if !strings.Contains(out.String(), "no verification manifest") {
		t.Fatalf("status output: %s", out.String())
	}
}

func TestVerifyInitPathSafety(t *testing.T) {
	verifyWorkspace(t)
	if err := os.WriteFile("prd.md", []byte("# PRD\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	for _, bad := range []string{"../escape", "a/b", ".", ".."} {
		out.Reset()
		errOut.Reset()
		if code := Run([]string{"verify", "init", "--run", bad, "--prd", "prd.md"}, &out, &errOut); code == ExitOK {
			t.Fatalf("unsafe run id %q accepted", bad)
		}
	}
	if _, err := os.Stat("../escape"); !os.IsNotExist(err) {
		t.Fatal("path traversal must not create files outside the workspace")
	}
	if err := os.MkdirAll(".vibe/runs", 0o700); err != nil {
		t.Fatal(err)
	}
	existing := ".vibe/runs/existing"
	if err := os.Mkdir(existing, 0o700); err != nil {
		t.Fatal(err)
	}
	sentinel := existing + "/keep.txt"
	if err := os.WriteFile(sentinel, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "init", "--run", "existing", "--prd", "prd.md"}, &out, &errOut); code == ExitOK {
		t.Fatal("pre-existing run directory must be refused")
	}
	if data, err := os.ReadFile(sentinel); err != nil || string(data) != "keep" {
		t.Fatal("pre-existing artifacts must be preserved")
	}
	target := t.TempDir()
	if err := os.Symlink(target, ".vibe/runs/link"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "init", "--run", "link", "--prd", "prd.md"}, &out, &errOut); code == ExitOK {
		t.Fatal("symlinked run directory must be refused")
	}
	if entries, err := os.ReadDir(target); err != nil || len(entries) != 0 {
		t.Fatal("symlink target must be untouched")
	}
	prev := verifyCreateHardenedRun
	verifyCreateHardenedRun = func(context.Context, *storage.DB, string, string, string, string) error {
		return os.ErrPermission
	}
	defer func() { verifyCreateHardenedRun = prev }()
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"verify", "init", "--run", "partial", "--prd", "prd.md"}, &out, &errOut); code == ExitOK {
		t.Fatal("database failure must surface")
	}
	if _, err := os.Stat(".vibe/runs/partial/prd.md"); err != nil {
		t.Fatal("uncertain artifacts must be preserved")
	}
	db, err := storage.Open(".vibe/state.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.GetRun(context.Background(), db, "partial"); err == nil {
		t.Fatal("a partial failure must not create a run")
	}
}

func TestFenceCLIStatusAndRequest(t *testing.T) {
	dir := t.TempDir()
	journal := fenceJournalDB(t, dir)
	auth := dir + "/authority.json"
	cont := dir + "/continuity.json"
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(auth)
	store.ContinuityPath = cont
	rec, _, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i"})
	if err != nil {
		t.Fatal(err)
	}
	fenceAuthorityOverride, fenceContinuityOverride = auth, cont
	defer func() { fenceAuthorityOverride, fenceContinuityOverride = "", "" }()
	var out, errOut bytes.Buffer
	if code := Run([]string{"fence", "status", "--json"}, &out, &errOut); code != ExitOK {
		t.Fatalf("status: %s", errOut.String())
	}
	if !strings.Contains(out.String(), `"state":"active"`) {
		t.Fatalf("status body: %s", out.String())
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"fence", "request", "--epoch", "1", "--reason", "test", "--db", journal}, &out, &errOut); code != ExitOK {
		t.Fatalf("request: %s", errOut.String())
	}
	if !strings.Contains(out.String(), "fence_requested") {
		t.Fatalf("request body: %s", out.String())
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"fence", "request", "--epoch", "1", "--reason", "stale", "--db", journal}, &out, &errOut); code == ExitOK {
		t.Fatal("stale epoch accepted")
	}
	_ = rec
}

func fenceJournalDB(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "state.db")
	db, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background()); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

type fenceObserver struct {
	obs runtimeauthority.HostObservation
	err error
}

func (f fenceObserver) Observe(context.Context, string) (runtimeauthority.HostObservation, error) {
	return f.obs, f.err
}

func TestFenceCLITerminateAndRecoverBoundToProbe(t *testing.T) {
	dir := t.TempDir()
	journal := fenceJournalDB(t, dir)
	auth := filepath.Join(dir, "authority.json")
	cont := filepath.Join(dir, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(auth)
	store.ContinuityPath = cont
	rec, _, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i"})
	if err != nil {
		t.Fatal(err)
	}
	fenceAuthorityOverride, fenceContinuityOverride = auth, cont
	defer func() { fenceAuthorityOverride, fenceContinuityOverride, fenceBackendOverride = "", "", nil }()
	var out, errOut bytes.Buffer
	if code := Run([]string{"fence", "request", "--epoch", "1", "--reason", "test", "--db", journal}, &out, &errOut); code != ExitOK {
		t.Fatalf("request: %s", errOut.String())
	}
	out.Reset()
	errOut.Reset()
	fenceBackendOverride = fenceObserver{obs: runtimeauthority.HostObservation{VMName: "vm", MachineID: "m", InstanceID: "i", MachineState: "stopped"}}
	if code := Run([]string{"fence", "terminate", "--epoch", "2"}, &out, &errOut); code != ExitOK {
		t.Fatalf("terminate: %s", errOut.String())
	}
	if !strings.Contains(out.String(), "backend_terminated") {
		t.Fatalf("terminate body: %s", out.String())
	}
	out.Reset()
	errOut.Reset()
	fenceBackendOverride = fenceObserver{obs: runtimeauthority.HostObservation{VMName: "vm", MachineID: "m", InstanceID: "i2", MachineState: "running"}}
	if code := Run([]string{"fence", "recover", "--epoch", "2"}, &out, &errOut); code != ExitOK {
		t.Fatalf("recover: %s", errOut.String())
	}
	if !strings.Contains(out.String(), "recovery_hold") {
		t.Fatalf("recover body: %s", out.String())
	}
	_ = rec
}

func TestFenceCLIErrorPaths(t *testing.T) {
	dir := t.TempDir()
	journal := fenceJournalDB(t, dir)
	auth := filepath.Join(dir, "authority.json")
	cont := filepath.Join(dir, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(auth)
	store.ContinuityPath = cont
	if _, _, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i"}); err != nil {
		t.Fatal(err)
	}
	fenceAuthorityOverride, fenceContinuityOverride = auth, cont
	defer func() { fenceAuthorityOverride, fenceContinuityOverride, fenceBackendOverride = "", "", nil }()
	var out, errOut bytes.Buffer
	if code := Run([]string{"fence", "terminate"}, &out, &errOut); code == ExitOK {
		t.Fatal("terminate without epoch accepted")
	}
	if code := Run([]string{"fence", "recover"}, &out, &errOut); code == ExitOK {
		t.Fatal("recover without epoch accepted")
	}
	if code := Run([]string{"fence", "request", "--epoch", "1", "--reason", "test"}, &out, &errOut); code == ExitOK {
		t.Fatal("fence request without journal accepted")
	}
	if code := Run([]string{"fence", "request", "--epoch", "1", "--reason", "test", "--db", journal}, &out, &errOut); code != ExitOK {
		t.Fatal(errOut.String())
	}
	fenceBackendOverride = nil
	if code := Run([]string{"fence", "terminate", "--epoch", "2", "--podman", ""}, &out, &errOut); code == ExitOK {
		t.Fatal("terminate without trusted podman accepted")
	}
	fenceBackendOverride = fenceObserver{err: errors.New("probe failed")}
	if code := Run([]string{"fence", "terminate", "--epoch", "2"}, &out, &errOut); code == ExitOK {
		t.Fatal("failed probe accepted")
	}
	if code := Run([]string{"fence", "recover", "--epoch", "2"}, &out, &errOut); code == ExitOK {
		t.Fatal("failed recovery probe accepted")
	}
	if code := Run([]string{"fence", "terminate", "--epoch", "1"}, &out, &errOut); code == ExitOK {
		t.Fatal("stale termination accepted")
	}
	if code := Run([]string{"fence", "request", "--epoch", "2", "--reason", "x", "--db", filepath.Join(dir, "missing.db")}, &out, &errOut); code == ExitOK {
		t.Fatal("missing revocation journal accepted")
	}
}
