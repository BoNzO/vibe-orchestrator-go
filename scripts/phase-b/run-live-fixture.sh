#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
action=${1:?usage: run-live-fixture.sh prepare|build|verify|run|evidence|negative|cleanup}
fixture=${VIBE_PHASEB_ROOT:?set VIBE_PHASEB_ROOT to a new private directory}
vm=${VIBE_PHASEB_VM:?set VIBE_PHASEB_VM to the experimental machine}
case "$fixture" in $HOME/*|/var/lib/*|*/.local/share/*) echo "unsafe fixture root" >&2; exit 1;; esac
case "$action" in
prepare)
  "$root/scripts/phase-b/prepare-fixture.sh" "$fixture"
  (cd "$root" && VIBE_PHASEB_ROOT_INIT="$fixture" VIBE_PHASEB_VM_INIT="$vm" VIBE_PHASEB_PODMAN_INIT="${VIBE_PODMAN_BIN:-/usr/bin/podman}" go test -count=1 -run '^TestInit$' ./tests/phasebinit/)
  ;;
build)
  "$root/scripts/phase-b/build-controller.sh" "$fixture/bin/vibe-phaseb"
  CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -o "$fixture/bin/vibe-m2-relay" ./cmd/vibe-m2-relay
  printf '%s  %s\n' "$(shasum -a 256 "$fixture/bin/vibe-m2-relay" | cut -d' ' -f1)" "$fixture/bin/vibe-m2-relay" > "$fixture/relay.sha256"
  ;;
verify)
  VIBE_DEVELOPER_IMAGE_ID=${VIBE_DEVELOPER_IMAGE_ID:?} VIBE_VERIFIER_IMAGE_ID=${VIBE_VERIFIER_IMAGE_ID:?} "$root/scripts/phase-b/verify-images.sh"
  ;;
run)
  [ "${VIBE_AUTHORIZE_EXPERIMENT:-}" = "isolated-phaseb" ] || { echo "set VIBE_AUTHORIZE_EXPERIMENT=isolated-phaseb" >&2; exit 1; }
  "$root/scripts/phase-b/run-live-fixture.sh" verify
  podman machine ssh "$vm" -- mkdir -p "$fixture"
  tar -C "$fixture" -cf - . | podman machine ssh "$vm" -- tar -C "$fixture" -xf -
  podman machine ssh "$vm" -- "$fixture/bin/vibe-phaseb" --config "$fixture/phaseb.json" --run
  ;;
evidence)
  mkdir -p "$fixture/evidence"
  tar -C "$fixture" -cf - state.db control records proofs stages run authority.json continuity.json phaseb.json 2>/dev/null | tar -C "$fixture/evidence" -xf - || true
  ;;
negative)
  "$root/scripts/phase-b/run-live-fixture.sh" prepare >/dev/null 2>&1 || true
  VIBE_PHASEB_ROOT=$HOME/operational "$root/scripts/phase-b/run-live-fixture.sh" run >/dev/null 2>&1 && exit 1 || true
  if go test -count=1 -run 'CompositionRefuses' ./internal/phaseb/; then :; else echo "negative composition checks failed" >&2; exit 1; fi
  ;;
cleanup)
  "$root/scripts/phase-b/run-live-fixture.sh" evidence
  case "$fixture" in /tmp/vibe-phaseb-*|/private/tmp/vibe-phaseb-*) rm -rf "$fixture";; *) echo "refusing to remove non-fixture root"; exit 1;; esac
  ;;
*) echo "unknown action" >&2; exit 2;;
esac
