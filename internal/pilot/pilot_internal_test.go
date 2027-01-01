package pilot

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	_ "modernc.org/sqlite"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func makeBundle(t *testing.T, dir string, m Manifest) (ed25519.PrivateKey, Manifest) {
	t.Helper()
	for _, rel := range []string{"bin/vibe", "bin/vibe-pilot", "bin/m5-init-authority", "bin/vibe-phaseb", "bin/vibe-m2-relay"} {
		writeFile(t, filepath.Join(dir, rel), "binary-"+rel+"\n")
	}
	writeFile(t, filepath.Join(dir, "schema", "plan.schema.json"), `{"type":"object"}`+"\n")
	writeFile(t, filepath.Join(dir, "schema", "review.schema.json"), `{"type":"object"}`+"\n")
	writeFile(t, filepath.Join(dir, "templates", "vibe.yaml"), "version: 1\nstorage:\n  path: state.db\n")
	writeFile(t, filepath.Join(dir, "RUNBOOK.md"), "# runbook\n")
	key := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))
	m.Images = map[string]string{
		"developer": "registry.example/dev@sha256:" + strings.Repeat("a", 64),
		"verifier":  "registry.example/verify@sha256:" + strings.Repeat("d", 64),
	}
	m.ImageIDs = map[string]string{
		"developer": "sha256:" + strings.Repeat("b", 64),
		"verifier":  "sha256:" + strings.Repeat("c", 64),
	}
	built, err := BuildBundle(dir, m, key)
	if err != nil {
		t.Fatal(err)
	}
	return key, built
}

func trustedPilotKey() ed25519.PublicKey {
	return ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
}

func setupRunForTest(ctx context.Context, opts SetupOptions, probe EnvironmentProbe) (SetupResult, error) {
	result, err := PrepareRun(ctx, opts)
	if err != nil {
		return SetupResult{}, err
	}
	return FinalizeRun(ctx, result.StateRoot, probe)
}

func TestBundleManifestInstallAndTamper(t *testing.T) {
	t.Run("build verify install refuse existing", func(t *testing.T) {
		bundle := filepath.Join(t.TempDir(), "bundle")
		_, built := makeBundle(t, bundle, Manifest{
			Version: "0.9.0", Commit: "a50f0a818a793684b56d1c44382d42f83538bde8", SchemaVersion: 30,
			Images: map[string]string{"developer": "sha256:" + strings.Repeat("a", 64)},
		})
		if built.Signature == "" || len(built.Files) != 9 {
			t.Fatalf("manifest incomplete: %+v", built)
		}
		verified, err := VerifyBundle(bundle, trustedPilotKey())
		if err != nil || verified.Commit != built.Commit {
			t.Fatalf("verify: %v", err)
		}
		prefix := filepath.Join(t.TempDir(), "install")
		dest, m, err := Install(bundle, prefix, trustedPilotKey())
		if err != nil || m.Version != "0.9.0" {
			t.Fatalf("install: %v", err)
		}
		if !strings.HasSuffix(dest, "0.9.0-a50f0a818a79") {
			t.Fatalf("unexpected versioned install dir: %s", dest)
		}
		if _, err := VerifyBundle(dest, trustedPilotKey()); err != nil {
			t.Fatalf("installed bundle must stay verifiable: %v", err)
		}
		if _, _, err := Install(bundle, prefix, trustedPilotKey()); err == nil || !strings.Contains(err.Error(), "already installed") {
			t.Fatalf("occupied install accepted: %v", err)
		}
	})
	t.Run("tamper and invalid inputs", func(t *testing.T) {
		bundle := filepath.Join(t.TempDir(), "bundle")
		makeBundle(t, bundle, Manifest{Version: "0.9.0", Commit: strings.Repeat("a", 40), SchemaVersion: 30})
		writeFile(t, filepath.Join(bundle, "bin", "vibe"), "tampered\n")
		if _, err := VerifyBundle(bundle, trustedPilotKey()); err == nil || !strings.Contains(err.Error(), "digest mismatch") {
			t.Fatalf("tampered bundle accepted: %v", err)
		}
		if _, err := BuildBundle(bundle, Manifest{Version: "", Commit: strings.Repeat("a", 40)}, make([]byte, ed25519.PrivateKeySize)); err == nil {
			t.Fatal("manifest without version accepted")
		}
		if _, _, err := Install(bundle, "relative", trustedPilotKey()); err == nil {
			t.Fatal("relative prefix accepted")
		}
	})
}

type fakeProbe struct {
	identity EnvironmentIdentity
	err      error
	calls    int
}

func (f *fakeProbe) Probe(_ context.Context, _ phaseb.Config, _ string) (EnvironmentIdentity, error) {
	f.calls++
	return f.identity, f.err
}

func gitRepo(t *testing.T) (string, string) {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "source")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(repo, "go.mod"), "module example.invalid/trial\n\ngo 1.25.0\n")
	for _, args := range [][]string{
		{"-C", repo, "init", "-q"},
		{"-C", repo, "-c", "user.email=t@example.invalid", "-c", "user.name=T", "add", "go.mod"},
		{"-C", repo, "-c", "user.email=t@example.invalid", "-c", "user.name=T", "commit", "-qm", "base"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	head, err := exec.Command("git", "-C", repo, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	return repo, strings.TrimSpace(string(head))
}

func setupOptions(t *testing.T, dest, runID string, bundle, repo, baseline string) SetupOptions {
	t.Helper()
	base := t.TempDir()
	prd := filepath.Join(base, "prd.md")
	criteria := filepath.Join(base, "criteria.json")
	policy := filepath.Join(base, "policy.json")
	writeFile(t, prd, "# PRD\nFR-01\n")
	critRaw, _ := json.Marshal(verification.Criteria{Requirements: []verification.Criterion{{ID: "FR-01", Text: "req", Mandatory: true}}})
	writeFile(t, criteria, string(critRaw))
	polRaw, _ := json.Marshal(verification.Policy{ProtectedPaths: []string{"scripts/check"}, Checks: []verification.Check{{ID: "gate", Command: []string{"./scripts/check"}, Mandatory: true, Covers: []string{"FR-01"}, Scope: verification.ScopeTask}}})
	writeFile(t, policy, string(polRaw))
	key, err := ResolvePath(filepath.Join(base, "test-credential"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, key, "test-only\n")
	protected := filepath.Join(base, "protected")
	writeFile(t, filepath.Join(protected, "scripts", "check"), "#!/bin/sh\n")
	writeFile(t, filepath.Join(protected, "acceptance_test.go"), "package x\n")
	return SetupOptions{
		DestRoot: dest, RunID: runID, SourceRepo: repo, Baseline: baseline,
		PRDFile: prd, CriteriaFile: criteria, PolicyFile: policy,
		ProtectedDir: protected, BundleDir: bundle, TrustedKey: trustedPilotKey(),
		Config: phaseb.Config{
			Project: "pilot-trial", VMName: "vibe-trial-01", Podman: "/opt/homebrew/bin/podman",
			DeveloperImage: "sha256:" + strings.Repeat("b", 64), VerifierImage: "sha256:" + strings.Repeat("c", 64),
			ProviderMode: "real", ExecutionMode: "personal-v1", ProviderKeyFile: key,
			PlannerAgent: "plan", PlannerModel: "vibe-gateway/deepseek-v4.1-flash",
			ReviewerAgent: "plan", ReviewerModel: "vibe-gateway/deepseek-v4.1-flash",
			Agent: "build", Model: "vibe-gateway/deepseek-v4.1-flash", Message: "implement",
			ProviderMaxRequests: 20, ProviderMaxCostUSD: 3.21, MaxCostUSD: 10, RecoveryReserveUSD: 0.01,
			MaxInputTokens: 2000000, MaxOutputTokens: 100000, MaxAttempts: 1, MaxReplans: 0,
			MaxWallSeconds: 900, WallSemantics: storage.WallSemanticsActiveV2,
		},
	}
}

func TestSetupTwoDistinctRunsAndRefusals(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "bundle")
	makeBundle(t, bundle, Manifest{Version: "0.9.0", Commit: "a50f0a818a793684b56d1c44382d42f83538bde8", SchemaVersion: 30})
	repo, baseline := gitRepo(t)
	probe := &fakeProbe{identity: EnvironmentIdentity{MachineID: "machine-1", InstanceID: "instance-1"}}
	dest1 := filepath.Join(t.TempDir(), "run1")
	opts1 := setupOptions(t, dest1, "pilot-01", bundle, repo, baseline)
	res1, err := setupRunForTest(context.Background(), opts1, probe)
	if err != nil {
		t.Fatalf("setup run1: %v", err)
	}
	if res1.MachineID != "machine-1" || res1.Epoch != 1 {
		t.Fatalf("unexpected setup result: %+v", res1)
	}
	for _, path := range []string{res1.Lifecycle, res1.VibeConfig, filepath.Join(dest1, "host", "authority.json"), filepath.Join(dest1, "host", "continuity.json"), filepath.Join(dest1, "host", "state.db")} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm()&0077 != 0 {
			t.Fatalf("state file missing or not private: %s %v", path, err)
		}
	}
	for _, dir := range []string{filepath.Join(dest1, "share", "stages"), filepath.Join(dest1, "share", "stages", ".outputs"), filepath.Join(dest1, "share", "control"), filepath.Join(dest1, "share", "proofs"), filepath.Join(dest1, "share", "records")} {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
			t.Fatalf("canonical dir missing or wrong mode: %s %v", dir, err)
		}
		entries, _ := os.ReadDir(dir)
		if filepath.Base(dir) == "stages" {
			if len(entries) != 1 || entries[0].Name() != ".outputs" {
				t.Fatalf("stages must contain only .outputs: %s", dir)
			}
		} else if len(entries) != 0 {
			t.Fatalf("directory must be empty: %s", dir)
		}
	}
	if _, err := setupRunForTest(context.Background(), opts1, probe); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("occupied destination accepted: %v", err)
	}
	dest2 := filepath.Join(t.TempDir(), "run2")
	probe2 := &fakeProbe{identity: EnvironmentIdentity{MachineID: "machine-2", InstanceID: "instance-2"}}
	res2, err := setupRunForTest(context.Background(), setupOptions(t, dest2, "pilot-02", bundle, repo, baseline), probe2)
	if err != nil {
		t.Fatalf("setup run2: %v", err)
	}
	if res1.RunID == res2.RunID || res1.Root == res2.Root || res1.SetupMarker == res2.SetupMarker || res2.MachineID != "machine-2" {
		t.Fatalf("second setup reused identity or state: %+v %+v", res1, res2)
	}
}

func TestSetupRequiresMountAndIdentityBeforeAuthority(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "bundle")
	makeBundle(t, bundle, Manifest{Version: "0.9.0", Commit: "a50f0a818a793684b56d1c44382d42f83538bde8", SchemaVersion: 30})
	repo, baseline := gitRepo(t)
	for name, probe := range map[string]*fakeProbe{
		"stale mount": {err: errors.New("stale or missing /fence mount")},
		"no identity": {identity: EnvironmentIdentity{}},
	} {
		t.Run(name, func(t *testing.T) {
			dest := filepath.Join(t.TempDir(), "run")
			_, err := setupRunForTest(context.Background(), setupOptions(t, dest, "pilot-01", bundle, repo, baseline), probe)
			if err == nil {
				t.Fatal("setup succeeded without environment verification")
			}
			if _, statErr := os.Stat(filepath.Join(dest, "host", "authority.json")); !os.IsNotExist(statErr) {
				t.Fatalf("authority created before environment verification: %v", statErr)
			}
		})
	}
}

func setupForPreflight(t *testing.T) (phaseb.Config, string) {
	t.Helper()
	bundle := filepath.Join(t.TempDir(), "bundle")
	makeBundle(t, bundle, Manifest{Version: "0.9.0", Commit: "a50f0a818a793684b56d1c44382d42f83538bde8", SchemaVersion: 30})
	repo, baseline := gitRepo(t)
	dest := filepath.Join(t.TempDir(), "run")
	probe := &fakeProbe{identity: EnvironmentIdentity{MachineID: "machine-1", InstanceID: "instance-1"}}
	res, err := setupRunForTest(context.Background(), setupOptions(t, dest, "pilot-01", bundle, repo, baseline), probe)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(res.Lifecycle)
	if err != nil {
		t.Fatal(err)
	}
	var cfg phaseb.Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	return cfg, dest
}

func TestLocalPreflightNegativeCases(t *testing.T) {
	cfg, _ := setupForPreflight(t)
	good := PreflightRequest{
		Config:      cfg,
		Binaries:    []BinaryCheck{{Name: "vibe", Path: cfg.RelayBinary, SHA256: mustSum(t, cfg.RelayBinary)}},
		Images:      map[string]string{"developer": cfg.DeveloperImage},
		MinFreeByte: 10,
		InspectImage: func(_ context.Context, _ string) (string, error) {
			return cfg.DeveloperImage, nil
		},
		ProbeMount: func(_ context.Context, _ phaseb.Config) error { return nil },
		DiskFree:   func(_ string) (uint64, error) { return 100, nil },
	}
	res, err := RunPreflight(context.Background(), good)
	if err != nil || res.Status != "ok" || res.Scope != "local" || res.QuotaPreflight != "separate" {
		t.Fatalf("local preflight failed: %+v %v", res, err)
	}
	t.Run("stale mount", func(t *testing.T) {
		req := good
		req.ProbeMount = func(_ context.Context, _ phaseb.Config) error { return errors.New("stale mount") }
		if _, err := RunPreflight(context.Background(), req); err == nil || !strings.Contains(err.Error(), "mount") {
			t.Fatalf("stale mount accepted: %v", err)
		}
	})
	t.Run("image mismatch", func(t *testing.T) {
		req := good
		req.InspectImage = func(_ context.Context, _ string) (string, error) { return "sha256:" + strings.Repeat("f", 64), nil }
		if _, err := RunPreflight(context.Background(), req); err == nil || !strings.Contains(err.Error(), "digest mismatch") {
			t.Fatalf("mismatched image accepted: %v", err)
		}
	})
	t.Run("missing output root", func(t *testing.T) {
		req := good
		if err := os.RemoveAll(filepath.Join(cfg.Stages, ".outputs")); err != nil {
			t.Fatal(err)
		}
		if _, err := RunPreflight(context.Background(), req); err == nil || !strings.Contains(err.Error(), ".outputs") {
			t.Fatalf("missing output root accepted: %v", err)
		}
	})
	t.Run("binary digest and space", func(t *testing.T) {
		req := good
		req.Binaries = []BinaryCheck{{Name: "vibe", Path: cfg.RelayBinary, SHA256: "bad"}}
		if _, err := RunPreflight(context.Background(), req); err == nil {
			t.Fatal("bad binary digest accepted")
		}
		req = good
		req.DiskFree = func(_ string) (uint64, error) { return 1, nil }
		if _, err := RunPreflight(context.Background(), req); err == nil {
			t.Fatal("insufficient space accepted")
		}
		req = good
		req.InspectImage = nil
		if _, err := RunPreflight(context.Background(), req); err == nil {
			t.Fatal("missing image inspector accepted")
		}
	})
}

func mustSum(t *testing.T, path string) string {
	t.Helper()
	sum, err := fileSHA256(path)
	if err != nil {
		t.Fatal(err)
	}
	return sum
}

func createDB(t *testing.T, path string, schemaVersion int, expectedEffects int) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	stmts := []string{
		`CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`,
		`INSERT INTO schema_migrations(version, applied_at) VALUES(1, 't')`,
		`CREATE TABLE execution_effects(intent_id TEXT, kind TEXT, resource TEXT, state TEXT)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("db setup: %v", err)
		}
	}
	if schemaVersion != 1 {
		if _, err := db.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES(?, 't')`, schemaVersion); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < expectedEffects; i++ {
		if _, err := db.Exec(`INSERT INTO execution_effects VALUES('i','runtime','/x','expected')`); err != nil {
			t.Fatal(err)
		}
	}
}

func makeState(t *testing.T, expectedEffects int) (string, string) {
	t.Helper()
	state := filepath.Join(t.TempDir(), "host")
	share := filepath.Join(t.TempDir(), "share")
	lifecycle := map[string]string{"run_id": "pilot-01", "root": share}
	raw, _ := json.Marshal(lifecycle)
	writeFile(t, filepath.Join(state, "lifecycle.json"), string(raw))
	writeFile(t, filepath.Join(state, "vibe.yaml"), "version: 1\n")
	writeFile(t, filepath.Join(state, "authority.json"), `{"version":1}`+"\n")
	writeFile(t, filepath.Join(state, "continuity.json"), `{"version":1,"domains":[]}`+"\n")
	writeFile(t, filepath.Join(share, "run", "delivery-manifest.json"), `{"run_id":"pilot-01"}`+"\n")
	writeFile(t, filepath.Join(share, "proofs", "p1.json"), `{"proof":1}`+"\n")
	createDB(t, filepath.Join(state, "state.db"), 3, expectedEffects)
	return state, share
}

func TestBackupRestoreResumeAndReplayBlocked(t *testing.T) {
	state, _ := makeState(t, 0)
	dest := filepath.Join(t.TempDir(), "backup")
	res, err := CreateBackup(context.Background(), state, dest)
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if res.ReplayBlocked || res.Manifest.DBIntegrity != "ok" || res.Manifest.SchemaVersion != 3 {
		t.Fatalf("unexpected backup manifest: %+v", res.Manifest)
	}
	if !AdmissionsSuspended(state) {
		t.Fatal("backup did not suspend admissions")
	}
	if _, err := VerifyBackup(dest); err != nil {
		t.Fatalf("verify backup: %v", err)
	}
	if _, err := CreateBackup(context.Background(), state, dest); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("occupied backup destination accepted: %v", err)
	}
	restored := filepath.Join(t.TempDir(), "restored")
	if _, err := RestoreBackup(dest, restored); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if !AdmissionsSuspended(restored) {
		t.Fatal("restore must keep admissions suspended")
	}
	if _, err := os.Stat(filepath.Join(restored, "checkpoint", "evidence", "proofs", "p1.json")); err != nil {
		t.Fatalf("evidence not restored: %v", err)
	}
	if _, err := RestoreBackup(dest, restored); err == nil {
		t.Fatal("occupied restore destination accepted")
	}
	if err := ResumeAdmissions(restored); err == nil || !AdmissionsSuspended(restored) {
		t.Fatalf("restored archive became writable: %v", err)
	}
	if err := ResumeAdmissions(state); err != nil || AdmissionsSuspended(state) {
		t.Fatalf("clean original state did not resume: %v", err)
	}
	writeFile(t, filepath.Join(dest, "vibe.yaml"), "tampered\n")
	if _, err := VerifyBackup(dest); err == nil || !strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("tampered backup accepted: %v", err)
	}
}

func TestBackupUncertainEffectsBlocksReplay(t *testing.T) {
	state, _ := makeState(t, 1)
	dest := filepath.Join(t.TempDir(), "backup")
	res, err := CreateBackup(context.Background(), state, dest)
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if !res.ReplayBlocked || !res.Manifest.ReplayBlocked || res.Manifest.UncertainCount != 1 {
		t.Fatalf("uncertain effects not preserved as replay block: %+v", res.Manifest)
	}
	restored := filepath.Join(t.TempDir(), "restored")
	m, err := RestoreBackup(dest, restored)
	if err != nil || !m.ReplayBlocked || !AdmissionsSuspended(restored) {
		t.Fatalf("restore of uncertain backup must stay blocked: %+v %v", m, err)
	}
}

func TestRollbackSchemaCompatibility(t *testing.T) {
	prefix := filepath.Join(t.TempDir(), "install")
	newBundle := filepath.Join(t.TempDir(), "new")
	makeBundle(t, newBundle, Manifest{Version: "0.9.1", Commit: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", SchemaVersion: 3})
	oldBundle := filepath.Join(t.TempDir(), "old")
	makeBundle(t, oldBundle, Manifest{Version: "0.9.0", Commit: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", SchemaVersion: 2})
	if _, _, err := Install(newBundle, prefix, trustedPilotKey()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Install(oldBundle, prefix, trustedPilotKey()); err != nil {
		t.Fatal(err)
	}
	state, _ := makeState(t, 0)
	if _, err := Rollback(prefix, "0.9.0-aaaaaaaaaaaa", state, trustedPilotKey()); err == nil {
		t.Fatal("rollback without suspended admissions accepted")
	}
	if err := ResumeAdmissions(state); err != nil {
		t.Fatal(err)
	}
	if _, err := Rollback(prefix, "0.9.0-aaaaaaaaaaaa", state, trustedPilotKey()); err == nil || !strings.Contains(err.Error(), "suspend admissions") {
		t.Fatalf("suspended check failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(state, "ADMISSIONS_SUSPENDED"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Rollback(prefix, "0.9.0-aaaaaaaaaaaa", state, trustedPilotKey()); err == nil || !strings.Contains(err.Error(), "schema changed") {
		t.Fatalf("incompatible schema rollback accepted: %v", err)
	}
	active, err := Rollback(prefix, "0.9.1-bbbbbbbbbbbb", state, trustedPilotKey())
	if err != nil || !strings.HasSuffix(active, "0.9.1-bbbbbbbbbbbb") {
		t.Fatalf("compatible rollback failed: %v", err)
	}
	got, err := ActiveVersion(prefix)
	if err != nil || got != "0.9.1-bbbbbbbbbbbb" {
		t.Fatalf("active version mismatch: %q %v", got, err)
	}
	if _, err := Rollback(prefix, "missing", state, trustedPilotKey()); err == nil {
		t.Fatal("missing rollback target accepted")
	}
}

func TestProvisionImagesPinnedDigest(t *testing.T) {
	digest := "sha256:" + strings.Repeat("a", 64)
	var pulled []string
	if err := ProvisionImages(context.Background(), map[string]string{"developer": "registry.example/dev@" + digest}, func(_ context.Context, ref string) error {
		pulled = append(pulled, ref)
		return nil
	}); err != nil || len(pulled) != 1 || !strings.HasSuffix(pulled[0], "@"+digest) {
		t.Fatalf("pinned image not provisioned: %v %v", pulled, err)
	}
	if err := ProvisionImages(context.Background(), map[string]string{"developer": "latest"}, func(context.Context, string) error { return nil }); err == nil {
		t.Fatal("unpinned image accepted")
	}
	if err := ProvisionImages(context.Background(), nil, func(context.Context, string) error { return nil }); err == nil {
		t.Fatal("empty image set accepted")
	}
	if err := ProvisionImages(context.Background(), map[string]string{"developer": "registry.example/dev@" + digest}, nil); err == nil {
		t.Fatal("nil puller accepted")
	}
	if err := ProvisionImages(context.Background(), map[string]string{"developer": "registry.example/dev@" + digest}, func(context.Context, string) error { return errors.New("pull failed") }); err == nil {
		t.Fatal("pull failure swallowed")
	}
	if storage.SchemaVersion() < 30 {
		t.Fatalf("unexpected storage schema version %d", storage.SchemaVersion())
	}
}

func TestExecHooksAndPodmanProbe(t *testing.T) {
	script := filepath.Join(t.TempDir(), "fake-podman")
	body := `#!/bin/sh
case "$1" in
  machine) echo "sha256:` + strings.Repeat("d", 64) + `" ;;
  *) exit 9 ;;
esac
`
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := phaseb.Config{RunID: "pilot-01", VMName: "vibe-trial-01", Machine: "vibe-trial-01", Podman: script,
		PodmanStorageRoot: "/var/tmp/pilot-store", PodmanRunRoot: "/var/tmp/pilot-run"}
	digest, err := ExecImageInspector(cfg)(context.Background(), "developer")
	if err != nil || digest == "" {
		t.Fatalf("image inspector: %q %v", digest, err)
	}
	if free, err := ExecDiskFree(t.TempDir()); err != nil || free == 0 {
		t.Fatalf("disk free: %d %v", free, err)
	}

	observer := runtimeauthority.PodmanObserver{
		Run: func(_ context.Context, args ...string) ([]byte, error) {
			return []byte(`[{"Name":"vibe-trial-01","Created":"now","State":"running","ConfigDir":{"Path":"/tmp/cfg"}}]`), nil
		},
		Process: func(_ context.Context, _ string) (runtimeauthority.ProcessIdentity, error) {
			return runtimeauthority.ProcessIdentity{PID: 1, InstanceID: "inst-1", Alive: true}, nil
		},
		Socket:  func(context.Context, string) (bool, error) { return true, nil },
		Workers: func(context.Context, string) (int, error) { return 0, nil },
		Restart: func(context.Context, string) (bool, error) { return true, nil },
	}
	sshOK := func(_ context.Context, args ...string) ([]byte, error) {
		if len(args) < 2 || args[0] != "cat" {
			return nil, errors.New("unexpected ssh")
		}
		return []byte(`{"marker":"m1","run_id":"pilot-01"}`), nil
	}
	probe := PodmanEnvironmentProbe{Podman: "podman", Observer: observer, SSH: sshOK}
	id, err := probe.Probe(context.Background(), cfg, "m1")
	if err != nil || id.MachineID == "" || id.InstanceID != "inst-1" {
		t.Fatalf("podman probe: %+v %v", id, err)
	}
	probe.SSH = func(context.Context, ...string) ([]byte, error) {
		return []byte(`{"marker":"stale","run_id":"pilot-01"}`), nil
	}
	if _, err := probe.Probe(context.Background(), cfg, "m1"); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("stale /fence mount accepted: %v", err)
	}
	probe.SSH = func(context.Context, ...string) ([]byte, error) { return nil, errors.New("ssh failed") }
	if _, err := probe.Probe(context.Background(), cfg, "m1"); err == nil {
		t.Fatal("ssh failure accepted")
	}
}
