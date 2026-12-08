//go:build !windows

package contract_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func phaseBScript(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "scripts", "phase-b", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// The phase-B controller is cmd/vibe-phaseb, never the production cmd/vibe.
func TestPhaseBBuildsGuestController(t *testing.T) {
	script := phaseBScript(t, "build-controller.sh")
	if !strings.Contains(script, "./cmd/vibe-phaseb") {
		t.Fatal("build-controller.sh must build ./cmd/vibe-phaseb")
	}
	for i, line := range strings.Split(script, "\n") {
		if !strings.Contains(line, "go build") {
			continue
		}
		hasController := false
		for _, field := range strings.Fields(line) {
			if field == "./cmd/vibe" {
				t.Fatalf("build-controller.sh line %d still builds ./cmd/vibe", i+1)
			}
			if field == "./cmd/vibe-phaseb" {
				hasController = true
			}
		}
		if !hasController {
			t.Fatalf("build-controller.sh line %d does not build ./cmd/vibe-phaseb", i+1)
		}
	}
}

// The live fixture must be host-driven, upload only the allowlist, verify the
// single /fence mount and collect hashes/status rather than host state.
func TestPhaseBLiveFixtureIsHostDrivenAndAllowlisted(t *testing.T) {
	script := phaseBScript(t, "run-live-fixture.sh")

	if strings.Contains(script, `tar -C "$fixture" -cf - .`) {
		t.Fatal("live fixture must not upload the entire fixture")
	}
	if strings.Contains(script, `podman machine ssh "$vm" -- "$fixture/bin/vibe-phaseb"`) {
		t.Fatal("phaseb --run must not execute inside the VM")
	}
	if !strings.Contains(script, "vibe-phaseb-host") || !strings.Contains(script, "--run") {
		t.Fatal("the host must invoke phaseb --run on macOS")
	}

	for _, want := range []string{
		"source", "protected", "control", "stages", "records", "proofs",
		"review.schema.json", "guest-config.json", "vibe-m2-relay",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("upload allowlist is missing %q", want)
		}
	}

	if !strings.Contains(script, "/fence") || !strings.Contains(script, "Mounts") {
		t.Fatal("the script must verify the single /fence mount")
	}
	if !strings.Contains(script, "shasum -a 256") {
		t.Fatal("evidence collection must hash artifacts")
	}

	for i, line := range strings.Split(script, "\n") {
		if !phaseBTransferLine(line) {
			continue
		}
		for _, forbidden := range []string{"state.db", "authority.json", "continuity.json", "phaseb.json", "evidence"} {
			if strings.Contains(line, forbidden) {
				t.Fatalf("transfer line %d references host state %q: %s", i+1, forbidden, line)
			}
		}
	}
}

func TestPhaseBGuestBinaryUploadUsesVerifiedMountCopy(t *testing.T) {
	body := phaseBScriptFunc(t, phaseBScript(t, "run-live-fixture.sh"), "upload_guest")
	if strings.Contains(body, "cat > /var/tmp/vibe-phaseb") {
		t.Fatal("SSH stdin upload can leave an empty executable")
	}
	if !strings.Contains(body, "cp /fence/bin/vibe-phaseb /var/tmp/vibe-phaseb") || !strings.Contains(body, "sha256sum") {
		t.Fatal("guest executable must be copied from the allowlisted mount and hash verified")
	}
}

func TestPhaseBRunAcceptsSeparatePreparedHostConfig(t *testing.T) {
	script := phaseBScript(t, "run-live-fixture.sh")
	if !strings.Contains(script, "VIBE_PHASEB_CONFIG_INPUT") || !strings.Contains(script, "VIBE_PHASEB_HOST_BINARY") || !strings.Contains(script, "VIBE_PHASEB_GUEST_BINARY") || !strings.Contains(script, `"run_dir"`) || !strings.Contains(script, `"plan_schema"`) {
		t.Fatal("live run cannot select a preserved prepared config and current host binary")
	}
}

func TestPhaseBReuseFlushesGuestStorageBeforeStop(t *testing.T) {
	body := phaseBScriptFunc(t, phaseBScript(t, "run-live-fixture.sh"), "cleanup_reuse_vm")
	if !strings.Contains(body, `podman machine ssh "$vm" -- sync`) {
		t.Fatal("reuse VM must flush guest storage before stop")
	}
}

func TestPhaseBReuseVerifiesImageLayerPaths(t *testing.T) {
	body := phaseBScriptFunc(t, phaseBScript(t, "run-live-fixture.sh"), "verify_reuse_guest")
	if !strings.Contains(body, "GraphDriver.Data.LowerDir") || !strings.Contains(body, "GraphDriver.Data.UpperDir") {
		t.Fatal("image exists alone cannot attest usable overlay layers")
	}
}

func phaseBTransferLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "#") {
		return false
	}
	for _, marker := range []string{"tar ", "cp ", "rsync ", "scp ", "-v ", "--volume "} {
		if strings.Contains(line, marker) {
			return true
		}
	}
	return false
}

func phaseBScriptNames() []string {
	return []string{"build-controller.sh", "prepare-fixture.sh", "run-live-fixture.sh", "verify-images.sh"}
}

// phaseBScriptFunc extracts one POSIX shell function body for static checks.
func phaseBScriptFunc(t *testing.T, script, name string) string {
	t.Helper()
	marker := name + "() {"
	start := strings.Index(script, marker)
	if start < 0 {
		t.Fatalf("function %s not found", name)
	}
	rest := script[start+len(marker):]
	end := strings.Index(rest, "\n}\n")
	if end < 0 {
		t.Fatalf("function %s has no terminator", name)
	}
	return rest[:end]
}

// Reuse mode must touch only the existing experimental VM: no init/rm, a
// verified single /fence mount, rootless ARM64 Podman, pinned images inside
// the VM and the controller/relay artifacts.
func TestPhaseBReuseVMIsSafe(t *testing.T) {
	script := phaseBScript(t, "run-live-fixture.sh")
	if !strings.Contains(script, "VIBE_PHASEB_REUSE_VM") || !strings.Contains(script, "vibe-m2-exp-20261202") {
		t.Fatal("reuse mode or pinned VM identity missing")
	}
	for _, name := range []string{"start_reuse_vm", "verify_reuse_guest", "cleanup_reuse_vm"} {
		body := phaseBScriptFunc(t, script, name)
		for _, forbidden := range []string{"machine init", "machine rm"} {
			if strings.Contains(body, forbidden) {
				t.Fatalf("%s must not call %q", name, forbidden)
			}
		}
	}
	verify := phaseBScriptFunc(t, script, "verify_reuse_guest")
	for _, want := range []string{"uname -m", "id -u", "image inspect", "podman save", "podman load", "/fence", "vibe-m2-relay", "vibe-phaseb"} {
		if !strings.Contains(verify, want) {
			t.Fatalf("reuse verification missing %q", want)
		}
	}
	cleanup := phaseBScriptFunc(t, script, "cleanup_reuse_vm")
	if !strings.Contains(cleanup, "podman-machine-default") || !strings.Contains(cleanup, "machine start") {
		t.Fatal("reuse cleanup must restore the default VM")
	}
	if strings.Contains(cleanup, "machine rm") {
		t.Fatal("reuse cleanup must never remove the reuse VM")
	}
	if !strings.Contains(script, "verify_single_fence_mount") {
		t.Fatal("reuse path must verify the single /fence mount")
	}
}

// The reuse path must operate on a dedicated guest storage domain outside
// /fence, and every image/container command must carry --root/--runroot.
func TestPhaseBReuseUsesDedicatedStorage(t *testing.T) {
	script := phaseBScript(t, "run-live-fixture.sh")
	for _, want := range []string{
		"VIBE_PHASEB_STORAGE_ROOT", "VIBE_PHASEB_RUNROOT",
		"storage_root=", "storage_runroot=",
		"guest_podman", "prepare_reuse_storage", "preflight_reuse_storage",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("dedicated storage support missing %q", want)
		}
	}
	helper := phaseBScriptFunc(t, script, "guest_podman")
	for _, want := range []string{"podman machine ssh", "--root", "--runroot", "storage_root", "storage_runroot"} {
		if !strings.Contains(helper, want) {
			t.Fatalf("guest_podman missing %q", want)
		}
	}
	preflight := phaseBScriptFunc(t, script, "preflight_reuse_storage")
	for _, want := range []string{"Rootless", "GraphRoot", "RunRoot", "ps --all", "verify_single_fence_mount"} {
		if !strings.Contains(preflight, want) {
			t.Fatalf("preflight missing %q", want)
		}
	}
	verify := phaseBScriptFunc(t, script, "verify_reuse_guest")
	for _, want := range []string{"prepare_reuse_storage", "preflight_reuse_storage", "guest_podman image inspect", "guest_podman load"} {
		if !strings.Contains(verify, want) {
			t.Fatalf("reuse verification missing %q", want)
		}
	}
	// The dedicated storage defaults must not point at the /fence mount.
	for _, line := range strings.Split(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "storage_root=") || strings.HasPrefix(trimmed, "storage_runroot=") {
			if strings.Contains(line, "/fence") {
				t.Fatalf("dedicated storage must stay outside /fence: %s", line)
			}
		}
	}
}

// Destructive commands that would remove containers/images or reset the
// operational Podman domain must never appear in the reuse path.
func TestPhaseBReuseHasNoDestructiveCommands(t *testing.T) {
	script := phaseBScript(t, "run-live-fixture.sh")
	for _, name := range []string{"guest_podman", "prepare_reuse_storage", "preflight_reuse_storage", "verify_reuse_guest", "start_reuse_vm", "cleanup_reuse_vm"} {
		body := phaseBScriptFunc(t, script, name)
		for _, forbidden := range []string{"podman rm", "machine rm", "system reset", "machine rm -f"} {
			if strings.Contains(body, forbidden) {
				t.Fatalf("%s must not run %q", name, forbidden)
			}
		}
	}
}

// The reuse branch must keep the database, authority and continuity registry
// outside the /fence upload.
func TestPhaseBReuseKeepsHostStateOutsideFence(t *testing.T) {
	script := phaseBScript(t, "run-live-fixture.sh")
	upload := phaseBScriptFunc(t, script, "stage_upload")
	for _, forbidden := range []string{"state.db", "authority.json", "continuity.json"} {
		if strings.Contains(upload, "cp \""+forbidden) || strings.Contains(upload, "-v \"$fixture/"+forbidden) {
			t.Fatalf("stage_upload copies host state %q", forbidden)
		}
	}
	reuse := phaseBScriptFunc(t, script, "start_reuse_vm")
	for _, forbidden := range []string{"state.db", "authority.json", "continuity.json"} {
		if strings.Contains(reuse, forbidden) {
			t.Fatalf("reuse VM path references host state %q", forbidden)
		}
	}
}

// Every phase-B script must at least parse with the host POSIX shell and,
// when available, with bash -n as well.
func TestPhaseBScriptsParse(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not installed")
	}
	shells := []string{"sh"}
	if _, err := exec.LookPath("bash"); err == nil {
		shells = append(shells, "bash")
	}
	for _, shell := range shells {
		for _, name := range phaseBScriptNames() {
			path := filepath.Join("..", "scripts", "phase-b", name)
			if out, err := exec.Command(shell, "-n", path).CombinedOutput(); err != nil {
				t.Fatalf("%s: %s -n: %v\n%s", name, shell, err, out)
			}
		}
	}
}

// ShellCheck is optional on developer hosts; when present it must be clean.
func TestPhaseBScriptsShellcheck(t *testing.T) {
	shellcheck, err := exec.LookPath("shellcheck")
	if err != nil {
		t.Skip("shellcheck not installed")
	}
	for _, name := range phaseBScriptNames() {
		path := filepath.Join("..", "scripts", "phase-b", name)
		if out, err := exec.Command(shellcheck, "-S", "warning", path).CombinedOutput(); err != nil {
			t.Fatalf("%s: shellcheck: %v\n%s", name, err, out)
		}
	}
}

// Preparation stops before creating authority: only a live VM observation can
// supply the machine and incarnation IDs used by the host and guest configs.
func TestPhaseBPreparationDefersHostAuthorityUntilLiveVM(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	root := filepath.Join(t.TempDir(), "fixture")
	prepare := exec.Command("sh", filepath.Join("..", "scripts", "phase-b", "prepare-fixture.sh"), root)
	if out, err := prepare.CombinedOutput(); err != nil {
		t.Fatalf("prepare-fixture: %v\n%s", err, out)
	}
	if info, err := os.Stat(filepath.Join(root, "source", ".git")); err != nil || !info.IsDir() {
		t.Fatalf("fixture source missing: %v", err)
	}
	for _, name := range []string{"state.db", "authority.json", "continuity.json", "phaseb.json", "guest-config.json"} {
		if _, err := os.Lstat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Fatalf("%s created before live VM identity: %v", name, err)
		}
	}
}

func TestPhaseBStagePreservesExistingArtifacts(t *testing.T) {
	fixture, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	upload, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"source", "protected", "control", "stages", "records", "proofs", "bin"} {
		if err := os.MkdirAll(filepath.Join(fixture, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"source/app.txt", "review.schema.json", "guest-config.json", "bin/vibe-m2-relay", "bin/vibe-phaseb"} {
		if err := os.WriteFile(filepath.Join(fixture, file), []byte("new"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"f1-marker", "f2-client-sent", "f3-marker", "candidate/result", "bin/old-experiment", "proofs/retained"} {
		path := filepath.Join(upload, file)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("preserved"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	body := phaseBScriptFunc(t, phaseBScript(t, "run-live-fixture.sh"), "stage_upload")
	cmd := exec.Command("sh", "-eu", "-c", "fixture=$1\nupload=$2\nstage_upload() {\n"+body+"\n}\nstage_upload", "stage-test", fixture, upload)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("stage: %v %s", err, out)
	}
	for _, file := range []string{"f1-marker", "f2-client-sent", "f3-marker", "candidate/result", "bin/old-experiment", "proofs/retained"} {
		raw, err := os.ReadFile(filepath.Join(upload, file))
		if err != nil || string(raw) != "preserved" {
			t.Fatalf("artifact lost: %s (%v)", file, err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(upload, "source/app.txt"))
	if err != nil || string(raw) != "new" {
		t.Fatal("fixture not staged")
	}
	// Repeating staging must be safe; a changed retained input must fail before writes.
	if out, err := exec.Command(cmd.Path, cmd.Args[1:]...).CombinedOutput(); err != nil {
		t.Fatalf("repeat: %v %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(fixture, "source/app.txt"), []byte("conflicting"), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(cmd.Path, cmd.Args[1:]...).CombinedOutput(); err == nil || !strings.Contains(string(out), "overwrite retained artifact") {
		t.Fatalf("conflict not rejected: %v %s", err, out)
	}
	raw, err = os.ReadFile(filepath.Join(upload, "source/app.txt"))
	if err != nil || string(raw) != "new" {
		t.Fatal("conflict changed retained input")
	}
	if err := os.WriteFile(filepath.Join(fixture, "source/app.txt"), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(fixture, "source", "escape")); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(cmd.Path, cmd.Args[1:]...).CombinedOutput(); err == nil || !strings.Contains(string(out), "symlink") {
		t.Fatalf("symlink not rejected: %v %s", err, out)
	}
}

func TestPhaseBStageWaitsForRuntimeBoundConfig(t *testing.T) {
	fixture, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	upload, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"source", "protected", "control", "stages", "records", "proofs", "bin"} {
		if err := os.MkdirAll(filepath.Join(fixture, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"bin/vibe-m2-relay", "bin/vibe-phaseb"} {
		if err := os.WriteFile(filepath.Join(fixture, file), []byte("binary"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	body := phaseBScriptFunc(t, phaseBScript(t, "run-live-fixture.sh"), "stage_upload")
	cmd := exec.Command("sh", "-eu", "-c", "fixture=$1\nupload=$2\nstage_upload() {\n"+body+"\n}\nstage_upload", "stage-test", fixture, upload)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("early stage: %v %s", err, out)
	}
	for _, name := range []string{"guest-config.json", "review.schema.json", "state.db", "authority.json"} {
		if _, err := os.Lstat(filepath.Join(upload, name)); !os.IsNotExist(err) {
			t.Fatalf("%s staged before runtime identity: %v", name, err)
		}
	}
}

func TestPhaseBStagePreservesRefreshedGitIndex(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fixture, upload := filepath.Join(base, "fixture"), filepath.Join(base, "upload")
	for _, dir := range []string{"source", "protected", "control", "stages", "records", "proofs", "bin"} {
		if err := os.MkdirAll(filepath.Join(fixture, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"source/app.txt", "review.schema.json", "guest-config.json", "bin/vibe-m2-relay", "bin/vibe-phaseb"} {
		if err := os.WriteFile(filepath.Join(fixture, file), []byte("fixture\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(root string, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git: %v %s", err, out)
		}
	}
	source := filepath.Join(fixture, "source")
	git(source, "init", "-q")
	git(source, "add", "app.txt")
	git(source, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qm", "baseline")
	body := phaseBScriptFunc(t, phaseBScript(t, "run-live-fixture.sh"), "stage_upload")
	stage := func() error {
		cmd := exec.Command("sh", "-eu", "-c", "fixture=$1\nupload=$2\nstage_upload() {\n"+body+"\n}\nstage_upload", "stage-test", fixture, upload)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Log(string(out))
		}
		return err
	}
	if err := stage(); err != nil {
		t.Fatal(err)
	}
	guestSource := filepath.Join(upload, "source")
	git(guestSource, "update-index", "--refresh")
	index := filepath.Join(guestSource, ".git", "index")
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if err := stage(); err != nil {
		t.Fatalf("unchanged checkout with refreshed index rejected: %v", err)
	}
	after, err := os.ReadFile(index)
	if err != nil || string(after) != string(before) {
		t.Fatal("retained index overwritten")
	}
	if err := os.WriteFile(filepath.Join(guestSource, "app.txt"), []byte("changed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := stage(); err == nil {
		t.Fatal("changed checkout accepted")
	}
}

func TestPhaseBFixtureChecksExactControllerMarker(t *testing.T) {
	root := filepath.Join(t.TempDir(), "fixture")
	if raw, err := exec.Command("sh", filepath.Join("..", "scripts", "phase-b", "prepare-fixture.sh"), root).CombinedOutput(); err != nil {
		t.Fatalf("prepare: %v %s", err, raw)
	}
	work := t.TempDir()
	check := func() error {
		cmd := exec.Command("sh", filepath.Join(root, "protected", "scripts", "check"))
		cmd.Dir = work
		return cmd.Run()
	}
	if err := check(); err == nil {
		t.Fatal("missing artifact accepted")
	}
	if err := os.WriteFile(filepath.Join(work, "app.txt"), []byte("V1_CONTROLLER_IN_VM_OK\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := check(); err != nil {
		t.Fatalf("exact marker rejected: %v", err)
	}
	for _, body := range []string{"V1_CONTROLLER_IN_VM_OK", "V1_CONTROLLER_IN_VM_OK\nextra", "wrong\n"} {
		if err := os.WriteFile(filepath.Join(work, "app.txt"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if err := check(); err == nil {
			t.Fatalf("altered marker accepted: %q", body)
		}
	}
}

func TestPhaseBReuseImagesDoesNotRequireStoppedDefaultVM(t *testing.T) {
	body := phaseBScriptFunc(t, phaseBScript(t, "run-live-fixture.sh"), "save_pinned_images")
	script := `reuse=1
fixture=$1
VIBE_DEVELOPER_IMAGE_ID=pinned-dev
VIBE_VERIFIER_IMAGE_ID=pinned-verifier
podman() {
 if [ "$1" = machine ] && [ "$2" = list ]; then
  printf 'podman-machine-default* false\nvibe-m2-exp-20261202 false\n'
  return 0
 fi
 echo 'attempted operational image access' >&2
 return 9
}
save_pinned_images() {
` + body + "\n}\nsave_pinned_images"
	if raw, err := exec.Command("sh", "-eu", "-c", script, "fixture-test", t.TempDir()).CombinedOutput(); err != nil {
		t.Fatalf("reuse depends on stopped default: %v %s", err, raw)
	}
}

// The agentic fixture variant uploads the staged plan schema and can be
// selected without touching the deterministic default.
func TestPhaseBAgenticFixtureVariant(t *testing.T) {
	script := phaseBScript(t, "run-live-fixture.sh")
	for _, want := range []string{"plan.schema.json", "VIBE_PHASEB_AGENTIC"} {
		if !strings.Contains(script, want) {
			t.Fatalf("run-live-fixture.sh missing %q", want)
		}
	}
}

// podman image inspect prints the bare digest without the sha256: prefix, so
// the pinned-image check must compare against the stripped value.
func TestPhaseBVerifyImagesStripsDigestPrefix(t *testing.T) {
	script := phaseBScript(t, "verify-images.sh")
	if !strings.Contains(script, `"${id#sha256:}"`) {
		t.Fatal("verify-images.sh must strip the sha256: prefix before comparing")
	}
}

// The controller refuses a fixture without its runtime directories and review
// schema; prepare must create them before any live phase runs.
func TestPhaseBPrepareCreatesRuntimeLayout(t *testing.T) {
	script := phaseBScript(t, "prepare-fixture.sh")
	for _, want := range []string{"/control", "/stages", "/records", "/proofs", "review.schema.json", "plan.schema.json"} {
		if !strings.Contains(script, want) {
			t.Fatalf("prepare-fixture.sh missing %q", want)
		}
	}
}

// A failed isolated run must leave container logs behind: the VM is removed by
// the cleanup trap, so the logs cannot be read afterwards.
func TestPhaseBCleanupCapturesFailureLogs(t *testing.T) {
	script := phaseBScript(t, "run-live-fixture.sh")
	if !strings.Contains(script, "failure-logs.txt") || !strings.Contains(script, "logs --tail") {
		t.Fatal("cleanup must dump retained container logs")
	}
}

// A completed live run must leave per-container role/bind attestations before
// the VM is destroyed, so H.1 is verifiable after the fact.
func TestPhaseBRunWritesRoleAttestations(t *testing.T) {
	script := phaseBScript(t, "run-live-fixture.sh")
	for _, want := range []string{"attestations.txt", "upload/sandbox-attestations.log", "grants_unrevoked="} {
		if !strings.Contains(script, want) {
			t.Fatalf("run-live-fixture.sh missing %q", want)
		}
	}
}
