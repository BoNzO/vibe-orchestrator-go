//nolint:testpackage // internal storage validation seam
package phaseb

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// GuestSettings must preserve the dedicated storage paths (they are VM-local,
// outside /fence) and the guest validation must accept them.
func TestGuestStorageConfigRoundTrip(t *testing.T) {
	cfg, _ := fixture(t)
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "graphroot")
	runroot := filepath.Join(base, "runroot")
	for _, dir := range []string{root, runroot} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cfg.PodmanStorageRoot = root
	cfg.PodmanRunRoot = runroot
	cfg.GatewayPort = 8080
	cfg.DomainRef = "domain-test"
	cfg.JournalRef = "journal-test"

	guest := cfg.GuestSettings()
	if guest.PodmanStorageRoot != root || guest.PodmanRunRoot != runroot {
		t.Fatalf("guest storage not preserved: %+v", guest)
	}
	raw, err := json.Marshal(guest)
	if err != nil {
		t.Fatal(err)
	}
	var loaded Config
	if err := json.Unmarshal(raw, &loaded); err != nil {
		t.Fatal(err)
	}
	if loaded.PodmanStorageRoot != root || loaded.PodmanRunRoot != runroot {
		t.Fatalf("guest storage roundtrip lost: %+v", loaded)
	}
	if err := loaded.validateGuest(); err != nil {
		t.Fatalf("valid guest storage rejected: %v", err)
	}
	if _, err := newGuestRuntime(loaded); err != nil {
		t.Fatalf("guest runtime rejected valid storage: %v", err)
	}
}

func TestGuestStorageConfigRejectsPartialOrRemote(t *testing.T) {
	cfg, _ := fixture(t)
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "graphroot")
	runroot := filepath.Join(base, "runroot")
	for _, dir := range []string{root, runroot} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cfg.GatewayPort = 8080

	partial := cfg
	partial.PodmanStorageRoot = root
	if err := partial.validateGuest(); err == nil {
		t.Fatal("partial guest storage accepted")
	}

	remote := cfg
	remote.PodmanStorageRoot = root
	remote.PodmanRunRoot = runroot
	remote.Connection = "dedicated"
	if err := remote.validateGuest(); err == nil {
		t.Fatal("remote guest storage accepted")
	}
	if _, err := newGuestRuntime(remote); err == nil {
		t.Fatal("guest runtime accepted remote storage")
	}

	missing := cfg
	missing.PodmanStorageRoot = filepath.Join(base, "missing")
	missing.PodmanRunRoot = runroot
	if err := missing.validateGuest(); err == nil {
		t.Fatal("missing guest storage directory accepted")
	}
}

func TestGuestSettingsUsesLinuxPodman(t *testing.T) {
	cfg := Config{Root: "/host/fixture", StateRoot: "/host/private", Podman: "/opt/homebrew/bin/podman", Connection: "host-connection"}
	guest := cfg.GuestSettings()
	if guest.Podman != "/usr/bin/podman" || guest.Connection != "" || guest.StateRoot != "" {
		t.Fatalf("guest inherited host runtime or state path: podman=%q connection=%q state=%q", guest.Podman, guest.Connection, guest.StateRoot)
	}
}

func TestGuestRunDirectoryRemapsToPrivateFencePath(t *testing.T) {
	cfg := Config{Root: "/host/fixture", RunDir: "/host/fixture/run-v14"}
	if got := cfg.GuestSettings().runDir(); got != "/fence/run-v14" {
		t.Fatalf("guest run directory = %q", got)
	}
	if got := cfg.runDir(); got != cfg.RunDir {
		t.Fatalf("host run directory = %q", got)
	}
}

func TestHostCompositionPinsDedicatedVerificationTransport(t *testing.T) {
	cfg, helper := fixture(t)
	cfg.PodmanStorageRoot = "/var/tmp/phaseb-test-storage"
	cfg.PodmanRunRoot = "/var/tmp/phaseb-test-runroot"
	comp, err := ComposeWithCommand(context.Background(), cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	scratch := filepath.Join(cfg.Root, "verification-scratch")
	info, err := os.Stat(scratch)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 {
		t.Fatal("private verification scratch not composed")
	}
	if comp.Verify == nil || comp.Verify.Identity() != "podman:"+cfg.VerifierImage {
		t.Fatal("dedicated verifier missing")
	}
}

func TestNetworkRecoveryRejectsMissingAuthorizedIntent(t *testing.T) {
	cfg, helper := fixture(t)
	comp, err := ComposeWithCommand(context.Background(), cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	if _, err := comp.ReconcileNetwork(context.Background()); err == nil {
		t.Fatal("network recovery accepted a missing intent")
	}
	if _, err := comp.ReconcileAbsentNetwork(context.Background(), ""); err == nil {
		t.Fatal("absent network recovery accepted a missing intent")
	}
	if _, err := comp.ReconcileAbsentRelay(context.Background()); err == nil {
		t.Fatal("absent relay recovery accepted a missing intent")
	}
}
