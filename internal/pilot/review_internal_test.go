package pilot

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func TestPilotBackupRefusesLiveWriter(t *testing.T) {
	state, _ := makeState(t, 0)
	lease, err := workspace.Acquire(state)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lease.Release() }()
	if _, err := CreateBackup(context.Background(), state, filepath.Join(t.TempDir(), "checkpoint")); err == nil {
		t.Fatal("backup accepted state while lifecycle owns it")
	}
}

func TestPilotResumeRejectsUnsettledEffects(t *testing.T) {
	state, _ := makeState(t, 1)
	if _, err := CreateBackup(context.Background(), state, filepath.Join(t.TempDir(), "checkpoint")); err != nil {
		t.Fatal(err)
	}
	if err := ResumeAdmissions(state); err == nil {
		t.Fatal("resumed despite an unsettled execution effect")
	}
}

func TestPilotRejectsForeignBundleSigner(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "bundle")
	_, m := makeBundle(t, bundle, Manifest{Version: "0.9.0", Commit: strings.Repeat("a", 40), SchemaVersion: 30})
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildBundle(bundle, m, key); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyBundle(bundle, key.Public().(ed25519.PublicKey)); err != nil {
		t.Fatalf("fixture should be valid under its own key: %v", err)
	}
	if _, _, err := Install(bundle, t.TempDir(), trustedPilotKey()); err == nil {
		t.Fatal("foreign signer accepted")
	}
}

func TestPilotPrepareThenFinalizeAfterMount(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "bundle")
	makeBundle(t, bundle, Manifest{Version: "0.9.0", Commit: strings.Repeat("a", 40), SchemaVersion: 30})
	repo, baseline := gitRepo(t)
	opts := setupOptions(t, filepath.Join(t.TempDir(), "run"), "pilot-01", bundle, repo, baseline)
	prepared, err := PrepareRun(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(prepared.StateRoot, "state.db")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("prepare created durable state: %v", err)
	}
	stale := &fakeProbe{err: errors.New("stale mount")}
	if _, err := FinalizeRun(context.Background(), prepared.StateRoot, stale); err == nil {
		t.Fatal("finalize accepted stale mount")
	}
	probe := &fakeProbe{identity: EnvironmentIdentity{MachineID: "m", InstanceID: "i"}}
	active, err := FinalizeRun(context.Background(), prepared.StateRoot, probe)
	if err != nil || active.Lifecycle == "" {
		t.Fatalf("could not finish the same prepared run after mount repair: %+v %v", active, err)
	}
	if _, err := FinalizeRun(context.Background(), prepared.StateRoot, probe); err == nil {
		t.Fatal("finalize regenerated authority")
	}
}

func TestPilotBackupRejectsManifestOmissions(t *testing.T) {
	state, _ := makeState(t, 0)
	dest := filepath.Join(t.TempDir(), "checkpoint")
	result, err := CreateBackup(context.Background(), state, dest)
	if err != nil {
		t.Fatal(err)
	}
	for i, entry := range result.Manifest.Files {
		if entry.Path == "state.db" {
			result.Manifest.Files = append(result.Manifest.Files[:i], result.Manifest.Files[i+1:]...)
			break
		}
	}
	raw, err := json.Marshal(result.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dest, backupManifest), string(raw))
	if _, err := VerifyBackup(dest); err == nil {
		t.Fatal("backup accepted unlisted state DB")
	}
}

func TestPilotPublicKeyFile(t *testing.T) {
	key := filepath.Join(t.TempDir(), "pilot-key.pub")
	writeFile(t, key, hex.EncodeToString(trustedPilotKey())+"\n")
	if got, err := ReadPublicKey(key); err != nil || !bytes.Equal(got, trustedPilotKey()) {
		t.Fatalf("public key: %v", err)
	}
	writeFile(t, key, "invalid")
	if _, err := ReadPublicKey(key); err == nil {
		t.Fatal("malformed public key accepted")
	}
}

func TestPilotBackupPreservesCandidateRepository(t *testing.T) {
	state, share := makeState(t, 0)
	repo, baseline := gitRepo(t)
	candidateRepo := filepath.Join(share, "run", "execution-repo")
	if err := cloneAtBaseline(context.Background(), repo, candidateRepo, baseline); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "checkpoint")
	result, err := CreateBackup(context.Background(), state, dest)
	if err != nil || len(result.ManifestSHA256) != 64 {
		t.Fatalf("checkpoint: %+v %v", result, err)
	}
	bundle := filepath.Join(dest, "evidence", "candidate.bundle")
	out, err := exec.Command("git", "bundle", "list-heads", bundle).Output()
	if err != nil || !strings.Contains(string(out), baseline) {
		t.Fatalf("missing candidate in bundle: %s %v", out, err)
	}
	if _, err := VerifyBackup(dest); err != nil {
		t.Fatal(err)
	}
}

func TestPilotSignedTaggedImagePullsByDigest(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "bundle")
	key, m := makeBundle(t, bundle, Manifest{Version: "0.9.0", Commit: strings.Repeat("a", 40), SchemaVersion: 30})
	digest := "sha256:" + strings.Repeat("d", 64)
	m.Images["verifier"] = "docker.io/library/golang:1.27.5-bookworm@" + digest
	m.Images["developer"] = "registry.example:5000/team/dev@" + digest
	if _, err := BuildBundle(bundle, m, key); err != nil {
		t.Fatalf("valid tagged and digest-pinned images refused: %v", err)
	}
	signed, err := VerifyBundle(bundle, trustedPilotKey())
	if err != nil || signed.Images["verifier"] != m.Images["verifier"] {
		t.Fatalf("signed bundle lost the declared verifier reference: %v", err)
	}
	var pulled []string
	if err := ProvisionImages(context.Background(), signed.Images, func(_ context.Context, ref string) error {
		pulled = append(pulled, ref)
		return nil
	}); err != nil || len(pulled) != 2 || pulled[0] != m.Images["developer"] ||
		pulled[1] != "docker.io/library/golang@"+digest {
		t.Fatalf("expected digest-only pulls with registry port preserved: %v %v", pulled, err)
	}
	for _, ref := range []string{
		"docker.io/library/golang:1.27.5-bookworm",
		"docker.io/library/golang:@" + digest,
		"docker.io/library/golang:bad/tag:bad:tag@" + digest,
		"docker.io/library/golang:1.27.5-bookworm@sha256:abcd",
	} {
		calls := 0
		err := ProvisionImages(context.Background(), map[string]string{"verifier": ref}, func(context.Context, string) error {
			calls++
			return nil
		})
		if err == nil || calls != 0 {
			t.Errorf("invalid reference reached pull: %q, %d calls", ref, calls)
		}
	}
}

func TestPilotImageInspectorCanonicalID(t *testing.T) {
	hexID := strings.Repeat("9e252243", 8)
	canonical := "sha256:" + hexID
	for _, tc := range []struct {
		name, output string
		want         string
	}{
		{name: "bare Podman ID", output: hexID, want: canonical},
		{name: "prefixed ID", output: canonical, want: canonical},
		{name: "truncated ID", output: hexID[:12]},
		{name: "wrong algorithm", output: "sha512:" + hexID},
		{name: "two IDs", output: hexID + "\n" + hexID},
		{name: "empty output"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			podman := filepath.Join(t.TempDir(), "fake-podman")
			body := "#!/bin/sh\n" + "printf '%s\\n' '" + tc.output + "'\n"
			if err := os.WriteFile(podman, []byte(body), 0o700); err != nil {
				t.Fatal(err)
			}
			cfg := phaseb.Config{Machine: "pilot-test", VMName: "pilot-test", Podman: podman,
				PodmanStorageRoot: "/var/tmp/pilot-store", PodmanRunRoot: "/var/tmp/pilot-run"}
			got, err := ExecImageInspector(cfg)(context.Background(), canonical)
			if got != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("image inspect returned %q, err=%v, want %q", got, err, tc.want)
			}
		})
	}
}
