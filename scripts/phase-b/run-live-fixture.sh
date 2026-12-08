#!/bin/sh
# Phase-B isolated live fixture.
#
# Safety model:
#   * the host runs phaseb --run on macOS;
#   * phaseb starts the guest controller inside the VM over SSH;
#   * the VM receives only the explicit upload allowlist through a single
#     /fence mount.
# The host database, runtime authority, continuity registry, host config and
# evidence never enter the VM. Evidence is hashes/status only.
set -eu

root=$(CDPATH='' cd -- "$(dirname "$0")/../.." && pwd)
action=${1:?usage: run-live-fixture.sh prepare|build|verify|run|evidence|negative|cleanup}
fixture=${VIBE_PHASEB_ROOT:?set VIBE_PHASEB_ROOT to a new private directory}
config_input=${VIBE_PHASEB_CONFIG_INPUT:-$fixture/phaseb.json}
host_binary=${VIBE_PHASEB_HOST_BINARY:-$fixture/bin/vibe-phaseb-host}
guest_binary=${VIBE_PHASEB_GUEST_BINARY:-$fixture/bin/vibe-phaseb}
case "$config_input" in "$fixture"/*) ;; *) echo "host config input outside fixture" >&2; exit 1 ;; esac
case "$host_binary" in "$fixture"/bin/*) ;; *) echo "host executable outside fixture bin" >&2; exit 1 ;; esac
case "$guest_binary" in "$fixture"/bin/*) ;; *) echo "guest executable outside fixture bin" >&2; exit 1 ;; esac
reuse=${VIBE_PHASEB_REUSE_VM:-0}
reuse_vm_id=${VIBE_PHASEB_REUSE_VM_ID:-vibe-m2-exp-20261202}
case "$reuse" in
  0|1) ;;
  *) echo "VIBE_PHASEB_REUSE_VM must be 0 or 1" >&2; exit 1 ;;
esac
if [ "$reuse" = "1" ]; then
  # Reuse the existing experimental VM instead of creating/removing one. The
  # identity is pinned by default so a typo cannot touch another machine.
  vm=${VIBE_PHASEB_VM:-$reuse_vm_id}
  [ "$vm" = "$reuse_vm_id" ] || {
    echo "reuse mode is pinned to $reuse_vm_id, got $vm" >&2
    exit 1
  }
else
  vm=${VIBE_PHASEB_VM:?set VIBE_PHASEB_VM to a dedicated experimental machine}
fi
upload="$fixture/upload"
if [ "${VIBE_PHASEB_REUSE_VM:-0}" = "1" ] && [ -n "${VIBE_PHASEB_REUSE_MOUNT:-}" ]; then
  upload="$VIBE_PHASEB_REUSE_MOUNT"
fi
evidence=${VIBE_PHASEB_EVIDENCE:-"$fixture-evidence"}
# Dedicated guest storage. It lives outside the /fence mount so the operational
# Podman graphroot/runroot is never touched. The reuse VM must use this domain
# for every image inspect, save/load and container command.
storage_root=${VIBE_PHASEB_STORAGE_ROOT:-/var/tmp/vibe-phaseb-storage}
storage_runroot=${VIBE_PHASEB_RUNROOT:-/var/tmp/vibe-phaseb-runroot}
case "$storage_root" in
  /fence|/fence/*) echo "guest storage root must be outside /fence" >&2; exit 1 ;;
esac
case "$storage_runroot" in
  /fence|/fence/*) echo "guest storage runroot must be outside /fence" >&2; exit 1 ;;
esac

case "$fixture" in
  /|"$HOME"|"$HOME"/*|/var/lib/*|*/.local/share/*)
    echo "unsafe fixture root" >&2
    exit 1
    ;;
esac
case "$vm" in
  ""|podman-machine-default|default)
    echo "refusing the operational/default VM; set VIBE_PHASEB_VM to a dedicated experimental machine" >&2
    exit 1
    ;;
esac
case "$evidence" in
  "$fixture"|"$fixture"/*)
    echo "evidence must live outside the fixture root" >&2
    exit 1
    ;;
esac

hash_file() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1"
  else
    sha256sum "$1"
  fi
}

require_auth() {
  [ "${VIBE_AUTHORIZE_EXPERIMENT:-}" = "isolated-phaseb" ] || {
    echo "set VIBE_AUTHORIZE_EXPERIMENT=isolated-phaseb" >&2
    exit 1
  }
}

machine_config() {
  printf '%s\n' "${VIBE_PODMAN_MACHINE_CONFIG:-$HOME/.config/containers/podman/machine/libkrun/$vm.json}"
}

# Every guest Podman command must use the dedicated storage domain. Images and
# containers in the default domain are never inspected, loaded or removed.
guest_podman() {
  podman machine ssh "$vm" -- podman --root "$storage_root" --runroot "$storage_runroot" "$@"
}

# Create the dedicated storage directories in the reuse VM, outside /fence and
# with private permissions. They are created only if missing.
prepare_reuse_storage() {
  case "$storage_root" in
    /fence|/fence/*) echo "guest storage root must be outside /fence" >&2; exit 1 ;;
  esac
  case "$storage_runroot" in
    /fence|/fence/*) echo "guest storage runroot must be outside /fence" >&2; exit 1 ;;
  esac
  podman machine ssh "$vm" -- mkdir -p "$storage_root" "$storage_runroot"
  podman machine ssh "$vm" -- chmod 700 "$storage_root" "$storage_runroot"
}

# Attest the dedicated domain before any image or container work: rootless
# Podman, the requested graphroot/runroot, an empty container set and the
# single /fence mount. A mismatch or stray container fails closed.
preflight_reuse_storage() {
  rootless=$(podman machine ssh "$vm" -- podman info --format '{{.Host.Security.Rootless}}')
  [ "$rootless" = "true" ] || {
    echo "reuse VM Podman is not rootless" >&2
    exit 1
  }
  graph=$(guest_podman info --format '{{.Store.GraphRoot}}')
  run=$(guest_podman info --format '{{.Store.RunRoot}}')
  [ "$graph" = "$storage_root" ] || {
    echo "reuse VM graphroot is $graph, want $storage_root" >&2
    exit 1
  }
  [ "$run" = "$storage_runroot" ] || {
    echo "reuse VM runroot is $run, want $storage_runroot" >&2
    exit 1
  }
  containers=$(guest_podman ps --all --quiet --no-trunc)
  [ -z "$containers" ] || {
    echo "dedicated guest storage is not empty" >&2
    exit 1
  }
  verify_single_fence_mount
}

# Upload allowlist. The host database, authority, continuity registry, host
# config and evidence are deliberately absent.
stage_upload() {
  # Merge only allowlisted inputs. Existing runtime evidence and unrelated
  # experiments remain in place; conflicting immutable inputs fail closed.
  python3 - "$fixture" "$upload" "${guest_binary:-$fixture/bin/vibe-phaseb}" <<'PY'
import filecmp
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

fixture, upload = map(Path, sys.argv[1:3])
upload.mkdir(parents=True, exist_ok=True)
for name in ("review.schema.json", "plan.schema.json"):
    if (fixture / name).exists():
        shutil.copy2(fixture / name, upload / name)
guest_binary = Path(sys.argv[3])
dirs = ("source", "protected", "control", "stages", "records", "proofs")
files = {"review.schema.json": "review.schema.json",
         "guest-config.json": "guest-config.json",
         "bin/vibe-m2-relay": "vibe-m2-relay",
         "bin/vibe-phaseb": "bin/vibe-phaseb"}

def check_path(path):
    if any(p.is_symlink() for p in (path, *path.parents)):
        raise SystemExit("refusing symlink in staging path: %s" % path)

def forbidden(path):
    return (path.name.startswith(("state.db", "authority.json", "continuity.json"))
            or path.name in ("phaseb.json", "evidence"))

def same_checkout_index():
    def git(root, *args):
        return subprocess.check_output(
            ["git", "--no-optional-locks", "-C", str(root), *args],
            stderr=subprocess.DEVNULL)
    src, dst = fixture / "source", upload / "source"
    try:
        for args in (("rev-parse", "--verify", "HEAD"),
                     ("ls-files", "--stage", "-z")):
            if git(src, *args) != git(dst, *args):
                return False
        git(dst, "diff", "--no-ext-diff", "--no-textconv", "--quiet", "HEAD", "--")
        return True
    except subprocess.CalledProcessError:
        return False

check_path(fixture)
check_path(upload)
if fixture == upload or upload in fixture.parents:
    raise SystemExit("upload overlaps fixture inputs")
if upload.exists() and not upload.is_dir():
    raise SystemExit("upload is not a directory")
if upload.exists():
    for path in upload.rglob("*"):
        if forbidden(path):
            raise SystemExit("host state already present in upload: %s" % path)

planned_dirs = []
planned_files = []
for name in dirs:
    source = fixture / name
    check_path(source)
    if not source.is_dir():
        raise SystemExit("fixture directory missing: %s" % source)
    for path in [source, *source.rglob("*")]:
        check_path(path)
        if forbidden(path):
            raise SystemExit("refusing to upload host state: %s" % path)
        target = upload / path.relative_to(fixture)
        check_path(target)
        if path.is_dir():
            if target.exists() and not target.is_dir():
                raise SystemExit("staging directory conflict: %s" % target)
            planned_dirs.append(target)
        elif path.is_file():
            if target.exists():
                if not target.is_file() or not filecmp.cmp(path, target, shallow=False):
                    # Git refreshes inode/stat data when the same checkout is
                    # accessed in the VM. Preserve its index only if its
                    # entries, HEAD and working tree still match the fixture.
                    if (path.relative_to(fixture).as_posix() == "source/.git/index"
                            and target.is_file() and same_checkout_index()):
                        continue
                    raise SystemExit("staging would overwrite retained artifact: %s" % target)
            else:
                planned_files.append((path, target))
        else:
            raise SystemExit("unsupported fixture input: %s" % path)
for source_name, target_name in files.items():
    source, target = (guest_binary if source_name == "bin/vibe-phaseb" else fixture / source_name), upload / target_name
    check_path(source)
    check_path(target)
    if source_name in ("review.schema.json", "guest-config.json") and not source.exists():
        if target.exists():
            raise SystemExit("stale staged fixture config: %s" % target)
        continue
    if not source.is_file() or (target.exists() and not target.is_file()):
        raise SystemExit("invalid staging file: %s" % source)
    if target.parent.exists() and not target.parent.is_dir():
        raise SystemExit("invalid staging parent: %s" % target.parent)
    planned_files.append((source, target))

# All validation precedes writes. Atomic replacement avoids writing through
# an existing hard link for the explicitly refreshable config/binary files.
upload.mkdir(mode=0o700, parents=True, exist_ok=True)
for target in planned_dirs:
    target.mkdir(mode=0o700, parents=True, exist_ok=True)
for source, target in planned_files:
    target.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    fd, temporary = tempfile.mkstemp(prefix=".phaseb-stage-", dir=target.parent)
    os.close(fd)
    try:
        shutil.copy2(source, temporary)
        os.replace(temporary, target)
    finally:
        if os.path.exists(temporary):
            os.unlink(temporary)
PY
}

# Verify that the experimental VM has exactly one mount and that it is the
# allowlisted upload directory at /fence. Extra or host-home mounts fail closed.
verify_single_fence_mount() {
  command -v python3 >/dev/null 2>&1 || { echo "python3 is required to verify the /fence mount" >&2; exit 1; }
  python3 - "$(machine_config)" "$upload" <<'PY'
import json
import os
import sys

config, upload = sys.argv[1], sys.argv[2]
try:
    with open(config) as handle:
        data = json.load(handle)
except OSError as exc:
    raise SystemExit("cannot read machine config %s: %s" % (config, exc))
mounts = data.get("Mounts") or []
sources = [m.get("Source", "") for m in mounts]
targets = [m.get("Target", "") for m in mounts]
if len(mounts) != 1:
    raise SystemExit("expected exactly one /fence mount, got %r" % (mounts,))
if targets != ["/fence"]:
    raise SystemExit("expected /fence mount target, got %r" % (targets,))
if [os.path.realpath(source) for source in sources] != [os.path.realpath(upload)]:
    raise SystemExit("unexpected mount source %r, want %r" % (sources, upload))
print("mounts=1 target=/fence source=%s" % upload)
PY
}

cleanup_isolated_vm() {
  rc=$?
  set +e
  if [ "${vm_started:-0}" -eq 1 ]; then
    # Retained container logs are the only crash evidence once the VM is
    # removed; capture them before the machine disappears.
    {
      for cid in $(guest_podman ps -a --format '{{.ID}}' 2>/dev/null); do
        echo "=== container $cid"
        guest_podman inspect --format 'exit={{.State.ExitCode}} oom={{.State.OOMKilled}} mem={{.HostConfig.Memory}} timeout={{.HostConfig.Timeout}}' "$cid" 2>&1
        guest_podman logs --tail 120 "$cid" 2>&1
      done
      for f in $(podman machine ssh "$vm" -- sh -lc "find '${storage_runroot}' -name 'ctr.log' 2>/dev/null" || true); do
        echo "=== $f"
        podman machine ssh "$vm" -- sh -lc "cat '$f'" 2>&1 || true
      done
    } >"$fixture/failure-logs.txt" 2>&1 || true
    podman machine stop "$vm" >/dev/null 2>&1
  fi
  if [ "${vm_created:-0}" -eq 1 ]; then
    podman machine rm -f "$vm" >/dev/null 2>&1
  fi
  if [ "${default_running:-0}" -eq 1 ]; then
    podman machine start podman-machine-default >/dev/null 2>&1
  fi
  exit "$rc"
}

# Create a throwaway libkrun VM with only the /fence mount. The operational
# default machine is stopped only when it is the sole running machine and is
# restored on exit.
start_isolated_vm() {
  require_auth
  command -v podman >/dev/null 2>&1 || { echo "podman is required" >&2; exit 1; }
  command -v python3 >/dev/null 2>&1 || { echo "python3 is required" >&2; exit 1; }

  default_running=0
  vm_created=0
  vm_started=0
  running=$(podman machine list --format '{{.Name}} {{.Running}}' 2>/dev/null | awk '$2=="true"{print $1}' | sed 's/\*$//')
  for name in $running; do
    case "$name" in
      podman-machine-default) default_running=1 ;;
      "$vm") echo "experimental VM already running: $vm" >&2; exit 1 ;;
      *) echo "refusing to compete with running VM: $name" >&2; exit 1 ;;
    esac
  done
  if [ "$default_running" -eq 1 ]; then
    podman machine stop podman-machine-default
  fi
  if podman machine inspect "$vm" >/dev/null 2>&1; then
    echo "experimental VM already exists: $vm (remove it explicitly before a live run)" >&2
    exit 1
  fi
  trap cleanup_isolated_vm EXIT INT TERM
  podman machine init "$vm" --provider libkrun --cpus 2 --memory 2048 --disk-size 20 -v "$upload:/fence"
  vm_created=1
  verify_single_fence_mount
  podman machine start "$vm"
  vm_started=1
  verify_single_fence_mount
}

# save_pinned_images captures the two pinned images into the host fixture while
# the operational default VM is still available. The archive is later loaded
# into the dedicated guest storage; no host/default Podman lookup is needed
# after the default VM is stopped.
save_pinned_images() {
  [ "$reuse" = "1" ] || return 0
  # Existing pinned images in the experimental storage need no host export.
  # Do not start or query an operational container store when its VM is off.
  if ! podman machine list --format '{{.Name}} {{.Running}}' | awk '$1 ~ /^podman-machine-default[*]?$/ && $2 == "true" { found=1 } END { exit !found }'; then
    return 0
  fi
  mkdir -p "$fixture/images"
  chmod 700 "$fixture/images"
  : "${VIBE_DEVELOPER_IMAGE_ID:?set VIBE_DEVELOPER_IMAGE_ID}"
  : "${VIBE_VERIFIER_IMAGE_ID:?set VIBE_VERIFIER_IMAGE_ID}"
  podman save -o "$fixture/images/developer.tar" "$VIBE_DEVELOPER_IMAGE_ID"
  podman save -o "$fixture/images/verifier.tar" "$VIBE_VERIFIER_IMAGE_ID"
}

# verify_reuse_guest attests the existing experimental VM without creating or
# removing it: ARM64, rootless Podman, the pinned images and the controller /
# relay artifacts. Images are transferred only when they are absent inside the
# VM; host state never crosses the /fence mount.
verify_reuse_guest() {
  # Controller and relay are checked after upload: /fence/bin/vibe-phaseb and
  # /fence/vibe-m2-relay. The dedicated storage is attested with
  # guest_podman image inspect / image inspect semantics before any workload.
  # Image archives are produced by podman save before the VM switch.
  : "${VIBE_DEVELOPER_IMAGE_ID:?set VIBE_DEVELOPER_IMAGE_ID}"
  : "${VIBE_VERIFIER_IMAGE_ID:?set VIBE_VERIFIER_IMAGE_ID}"
  for _ in $(seq 1 30); do
    podman machine ssh "$vm" -- podman info >/dev/null 2>&1 && break
    sleep 1
  done
  podman machine ssh "$vm" -- podman info >/dev/null 2>&1 || {
    echo "reuse VM Podman did not become ready" >&2
    exit 1
  }
  podman machine ssh "$vm" -- test -d /fence || {
    echo "reuse VM /fence mount missing" >&2
    exit 1
  }
  arch=$(podman machine ssh "$vm" -- uname -m)
  case "$arch" in
    arm64|aarch64) ;;
    *) echo "reuse VM is not ARM64: $arch" >&2; exit 1 ;;
  esac
  uid=$(podman machine ssh "$vm" -- id -u)
  [ "$uid" != "0" ] || {
    echo "reuse VM Podman is not rootless" >&2
    exit 1
  }
  prepare_reuse_storage
  preflight_reuse_storage
  for id in "$VIBE_DEVELOPER_IMAGE_ID" "$VIBE_VERIFIER_IMAGE_ID"; do
    # Inspect and load only the dedicated storage domain, never the default.
    if ! guest_podman image exists "$id" 2>/dev/null; then
      case "$id" in
        "$VIBE_DEVELOPER_IMAGE_ID") tar_file="$fixture/images/developer.tar" ;;
        "$VIBE_VERIFIER_IMAGE_ID") tar_file="$fixture/images/verifier.tar" ;;
        *) echo "unknown pinned image: $id" >&2; exit 1 ;;
      esac
      [ -f "$tar_file" ] || { echo "missing host image archive: $tar_file" >&2; exit 1; }
      guest_podman load < "$tar_file"
    fi
    ok=0
    for _ in $(seq 1 20); do
      if guest_podman image exists "$id" 2>/dev/null; then
        ok=1
        break
      fi
      sleep 1
    done
    [ "$ok" -eq 1 ] || {
      echo "pinned image missing inside reuse VM: $id" >&2
      exit 1
    }
    # Podman can retain an image record while its overlay metadata is
    # incomplete. Inspect every layer path before admitting a workload.
    lower_dirs=$(guest_podman image inspect --format '{{.GraphDriver.Data.LowerDir}}' "$id")
    upper_dir=$(guest_podman image inspect --format '{{.GraphDriver.Data.UpperDir}}' "$id")
    case "$upper_dir" in "$storage_root"/overlay/*/diff) ;; *) echo "image upper layer outside dedicated storage" >&2; exit 1 ;; esac
    podman machine ssh "$vm" -- test -d "$upper_dir" || { echo "image upper layer missing" >&2; exit 1; }
    (
      IFS=:
      for layer in $lower_dirs; do
        case "$layer" in "$storage_root"/overlay/*/diff) ;; *) echo "image lower layer outside dedicated storage" >&2; exit 1 ;; esac
        podman machine ssh "$vm" -- test -d "$layer" || { echo "image lower layer missing" >&2; exit 1; }
      done
    )
  done

}

# start_reuse_vm uses the existing experimental VM. It never runs machine init
# or machine rm. The operational default machine is stopped only when needed
# and is restored on exit; a VM we started is stopped again.
start_reuse_vm() {
  require_auth
  command -v podman >/dev/null 2>&1 || { echo "podman is required" >&2; exit 1; }
  command -v python3 >/dev/null 2>&1 || { echo "python3 is required" >&2; exit 1; }
  podman machine inspect "$vm" >/dev/null 2>&1 || { echo "reuse VM missing: $vm" >&2; exit 1; }
  default_running=0
  vm_was_running=0
  vm_started=0
  running=$(podman machine list --format '{{.Name}} {{.Running}}' 2>/dev/null | awk '$2=="true"{print $1}' | sed 's/\*$//')
  for name in $running; do
    case "$name" in
      podman-machine-default) default_running=1 ;;
      "$vm") vm_was_running=1 ;;
      *) echo "refusing to compete with running VM: $name" >&2; exit 1 ;;
    esac
  done
  if [ "$default_running" -eq 1 ] && [ "$vm_was_running" -eq 1 ]; then
    echo "refusing to stop the default VM while the reuse VM is already running" >&2
    exit 1
  fi
  if [ "$default_running" -eq 1 ]; then
    podman machine stop podman-machine-default
  fi
  if [ "$vm_was_running" -eq 0 ]; then
    podman machine start "$vm"
    vm_started=1
  fi
  trap cleanup_reuse_vm EXIT INT TERM
  verify_single_fence_mount
  verify_reuse_guest
}

cleanup_reuse_vm() {
  rc=$?
  set +e
  # Restore only the operational default; never remove the reuse VM.
  if [ "${vm_started:-0}" -eq 1 ]; then
    podman machine ssh "$vm" -- sync >/dev/null 2>&1
    podman machine stop "$vm" >/dev/null 2>&1
  fi
  if [ "${default_running:-0}" -eq 1 ]; then
    podman machine start podman-machine-default >/dev/null 2>&1
  fi
  exit "$rc"
}

# The guest binary goes to a writable VM path; the guest config is read from
# /fence. Host state must be absent from the mount.
upload_guest() {
  podman machine ssh "$vm" -- cp /fence/bin/vibe-phaseb /var/tmp/vibe-phaseb
  podman machine ssh "$vm" -- chmod 700 /var/tmp/vibe-phaseb
  podman machine ssh "$vm" -- sync /var/tmp/vibe-phaseb
  local_hash=$(shasum -a 256 "$guest_binary" | awk '{print $1}')
  guest_hash=$(podman machine ssh "$vm" -- sha256sum /var/tmp/vibe-phaseb | awk '{print $1}')
  [ "$local_hash" = "$guest_hash" ] || { echo 'guest executable hash mismatch' >&2; exit 1; }
  podman machine ssh "$vm" -- test -r /fence/guest-config.json
  podman machine ssh "$vm" -- test -x /var/tmp/vibe-phaseb
  podman machine ssh "$vm" -- test ! -e /fence/state.db
  podman machine ssh "$vm" -- test ! -e /fence/host
  podman machine ssh "$vm" -- test ! -e /fence/authority.json
  podman machine ssh "$vm" -- test ! -e /fence/continuity.json
  podman machine ssh "$vm" -- test ! -e /fence/evidence
}

# Evidence is hashes and status only: never a copy of the database, authority,
# continuity registry or host configuration.
collect_evidence() {
  mkdir -p "$evidence"
  : >"$evidence/artifact-hashes.txt"
  : >"$evidence/status.txt"
  for item in source protected control stages records proofs; do
    if [ -e "$fixture/$item" ]; then
      find "$fixture/$item" -type f -print 2>/dev/null | sort | while IFS= read -r file; do
        hash_file "$file"
      done >>"$evidence/artifact-hashes.txt"
    fi
  done
  for item in review.schema.json guest-config.json bin/vibe-phaseb bin/vibe-m2-relay; do
    if [ -f "$fixture/$item" ]; then
      hash_file "$fixture/$item" >>"$evidence/artifact-hashes.txt"
    fi
  done
  {
    printf 'machine=%s\n' "$vm"
    printf 'collected_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    if [ -f "$(machine_config)" ]; then
      python3 - "$(machine_config)" <<'PY'
import json
import sys

with open(sys.argv[1]) as handle:
    data = json.load(handle)
mounts = data.get("Mounts") or []
print("mounts=%d" % len(mounts))
for mount in mounts:
    print("mount_target=%s mount_source=%s" % (mount.get("Target", ""), mount.get("Source", "")))
PY
    else
      echo "mounts=unavailable"
    fi
    for item in state.db authority.json continuity.json; do
      if [ -e "$fixture/$item" ] || ls "$fixture/$item"* >/dev/null 2>&1; then
        printf '%s=present\n' "$item"
      else
        printf '%s=absent\n' "$item"
      fi
    done
    if podman machine inspect "$vm" >/dev/null 2>&1; then
      podman machine inspect "$vm" | python3 -c 'import json,sys; d=json.load(sys.stdin); m=d[0] if isinstance(d,list) else d; print("vm_state=%s" % m.get("State","unknown"))' 2>/dev/null || echo "vm_state=unavailable"
    else
      echo "vm_state=absent"
    fi
  } >"$evidence/status.txt"
  printf 'evidence=%s\n' "$evidence"
}

case "$action" in
prepare)
  "$root/scripts/phase-b/prepare-fixture.sh" "$fixture"
  ;;
build)
  "$root/scripts/phase-b/build-controller.sh" "$fixture/bin/vibe-phaseb"
  (cd "$root" && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -o "$fixture/bin/vibe-m2-relay" ./cmd/vibe-m2-relay)
  (cd "$root" && go build -trimpath -buildvcs=false -o "$fixture/bin/vibe-phaseb-host" ./cmd/vibe-phaseb)
  if [ -n "${VIBE_RELAY_HASH:-}" ]; then
    got=$(hash_file "$fixture/bin/vibe-m2-relay" | awk '{print $1}')
    [ "$got" = "$VIBE_RELAY_HASH" ] || { echo "relay hash mismatch: $got" >&2; exit 1; }
  fi
  ;;
verify)
  VIBE_DEVELOPER_IMAGE_ID=${VIBE_DEVELOPER_IMAGE_ID:?} VIBE_VERIFIER_IMAGE_ID=${VIBE_VERIFIER_IMAGE_ID:?} "$root/scripts/phase-b/verify-images.sh"
  ;;
run)
  require_auth
  [ ! -e "$fixture/authority.json" ] || { echo "fixture authority already exists; refusing to rebind it" >&2; exit 1; }
  if [ "$reuse" = "1" ]; then
    # Reuse an existing VM that already has the pinned images. The VM is
    # verified inside itself; no host image check is assumed.
    stage_upload
    save_pinned_images
    start_reuse_vm
  else
    "$root/scripts/phase-b/run-live-fixture.sh" verify
    stage_upload
    # Archives are produced while the operational VM still serves the pinned
    # images; the isolated guest storage starts empty.
    mkdir -p "$fixture/images"
    podman save -o "$fixture/images/developer.tar" "$VIBE_DEVELOPER_IMAGE_ID"
    podman save -o "$fixture/images/verifier.tar" "$VIBE_VERIFIER_IMAGE_ID"
    start_isolated_vm
    prepare_reuse_storage
    for tab in developer verifier; do
      case "$tab" in developer) id="$VIBE_DEVELOPER_IMAGE_ID" ;; *) id="$VIBE_VERIFIER_IMAGE_ID" ;; esac
      if ! guest_podman image exists "$id" 2>/dev/null; then
        guest_podman load < "$fixture/images/$tab.tar" >/dev/null
      fi
      guest_podman image exists "$id" >/dev/null || { echo "pinned image not loaded into isolated storage: $id" >&2; exit 1; }
    done
  fi
  relay_hash=$(hash_file "$fixture/bin/vibe-m2-relay" | awk '{print $1}')
  (cd "$root" && VIBE_PHASEB_ROOT_INIT="$fixture" VIBE_PHASEB_VM_INIT="$vm" VIBE_PHASEB_PODMAN_INIT="${VIBE_PODMAN_BIN:-$(command -v podman)}" VIBE_RELAY_HASH="$relay_hash" VIBE_PHASEB_AGENTIC="${VIBE_PHASEB_AGENTIC:-0}" VIBE_PHASEB_STORAGE_ROOT="$storage_root" VIBE_PHASEB_RUNROOT="$storage_runroot" go test -count=1 -run '^TestInit$' ./tests/phasebinit/)
  stage_upload
  upload_guest
  [ -x "$host_binary" ] || { echo "host controller missing; run build first" >&2; exit 1; }
  # Host state stays at $fixture; artifacts live in the allowlisted upload.
  python3 - "$config_input" "$fixture/host-run.json" "$fixture" "$upload" "$storage_root" "$storage_runroot" "$reuse" <<'PY'
import json, os, sys
src, dst, fixture, upload, storage_root, storage_runroot, reuse = sys.argv[1:8]
cfg = json.load(open(src))
cfg["root"] = upload
cfg["state_root"] = fixture
import shutil
cfg["podman"] = os.environ.get("VIBE_PODMAN_BIN") or shutil.which("podman") or cfg.get("podman", "")
for key in ("source", "control", "stages", "records", "proofs", "protected", "review_schema", "plan_schema", "run_dir"):
    value = cfg.get(key, "")
    if value:
        rel = os.path.relpath(value, fixture)
        cfg[key] = os.path.join(upload, rel)
if cfg.get("relay_binary"):
    cfg["relay_binary"] = os.path.join(upload, "vibe-m2-relay")
    import hashlib
    cfg["relay_hash"] = hashlib.sha256(open(cfg["relay_binary"], "rb").read()).hexdigest()
# The reuse VM keeps its dedicated graphroot/runroot, outside /fence. The guest
# config carries the same paths so no command can fall back to the default
# operational Podman domain.
if reuse == "1":
    cfg["podman_storage_root"] = storage_root
    cfg["podman_run_root"] = storage_runroot
# Force the host composition to regenerate the guest config with the actual
# random loopback gateway port. The file is written inside the /fence mount.
cfg["guest_config"] = ""
with open(dst, "w") as handle:
    json.dump(cfg, handle, indent=2)
os.chmod(dst, 0o600)
PY
  # Host invocation: the guest is started by phaseb itself over SSH.
  "$host_binary" --config "$fixture/host-run.json" --run
  # Isolated-role attestations are read from inspect while the VM is alive.
  {
    echo "run=completed"
    for cid in $(guest_podman ps -a --format '{{.ID}}' 2>/dev/null); do
      role=$(guest_podman inspect --format '{{index .Config.Labels "io.vibe.role"}}' "$cid" 2>/dev/null)
      rw=$(guest_podman inspect --format '{{range .Mounts}}{{if eq .Destination "/workspace"}}{{.RW}}{{end}}{{end}}' "$cid" 2>/dev/null)
      leak=$(guest_podman inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "$cid" 2>/dev/null | grep -c '^OPENCODE_CONFIG_CONTENT=' || true)
      printf 'container=%s role=%s rw=%s envleak=%s\n' "$cid" "${role:-worker}" "${rw:-none}" "${leak:-0}"
    done
  } >"$fixture/attestations.txt"
  printf 'attestations=%s\n' "$fixture/attestations.txt"
  ;;
evidence)
  collect_evidence
  ;;
negative)
  "$root/scripts/phase-b/run-live-fixture.sh" prepare >/dev/null 2>&1 || true
  VIBE_PHASEB_ROOT=$HOME/operational "$root/scripts/phase-b/run-live-fixture.sh" run >/dev/null 2>&1 && exit 1 || true
  if go test -count=1 -run '^TestValidateRejectsIncompleteConfiguration$' ./internal/phaseb/; then :; else echo "negative composition checks failed" >&2; exit 1; fi
  ;;
cleanup)
  collect_evidence
  case "$fixture" in
    /tmp/vibe-phaseb-*|/private/tmp/vibe-phaseb-*) rm -rf "$fixture" ;;
    *) echo "refusing to remove non-fixture root" >&2; exit 1 ;;
  esac
  ;;
*)
  echo "unknown action" >&2
  exit 2
  ;;
esac
