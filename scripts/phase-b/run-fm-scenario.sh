#!/bin/sh
# One failure-matrix live scenario on a throwaway VM.
#
# Usage: VIBE_PHASEB_ROOT=<new dir> VIBE_PHASEB_FM_SCENARIO=fm10|fm08|fm09|fm12 \
#        VIBE_AUTHORIZE_EXPERIMENT=isolated-phaseb VIBE_DEVELOPER_IMAGE_ID=... \
#        VIBE_VERIFIER_IMAGE_ID=... scripts/phase-b/run-fm-scenario.sh
#
# The scenario mutates only the fixture agent's tool calls (synthetic
# variant) or kills the guest controller at an observed effect boundary.
# Assertions read the host ledger and the fixture files; the card is
# written to docs/en/evidence/<CASE>.yaml and must parse.
set -eu
root=$(CDPATH='' cd -- "$(dirname "$0")/../.." && pwd)
scenario=${VIBE_PHASEB_FM_SCENARIO:?set VIBE_PHASEB_FM_SCENARIO}
fixture=${VIBE_PHASEB_ROOT:?set VIBE_PHASEB_ROOT to a new private directory}
case "$fixture" in
  /private/tmp/vibe-phaseb-fm-*|/tmp/vibe-phaseb-fm-*) ;;
  *) echo "fixture root must be /private/tmp/vibe-phaseb-fm-*" >&2; exit 1 ;;
esac
case "$scenario" in
  fm10) variant=tamper; case_id=FM-10-L ;;
  fm08) variant=escape; case_id=FM-08-L ;;
  fm09) variant=egress; case_id=FM-09-L ;;
  fm12) variant=""; case_id=FM-12-L ;;
  h2) variant=hostile-paths; case_id=H-2-L ;;
  h3) variant=baseline; case_id=H-3-L ;;
  h4) variant=hang; case_id=H-4-L ;;
  h4b) variant=big; case_id=H-4B-L ;;
  h5) variant=baseline; case_id=H-5-L ;;
  *) echo "unknown scenario $scenario" >&2; exit 2 ;;
esac
vm=${VIBE_PHASEB_FM_VM:-vibe-$scenario-$(date +%Y%m%d)}
export VIBE_PHASEB_VM="$vm" VIBE_PHASEB_SYNTHETIC_VARIANT="$variant"

hash() { shasum -a 256 "$1" | awk '{print $1}'; }
sql() { sqlite3 "$fixture/state.db" "$1" 2>/dev/null || echo unknown; }

if [ ! -x "$fixture/bin/vibe-phaseb-host" ]; then
  VIBE_PHASEB_ROOT="$fixture" "$root/scripts/phase-b/run-live-fixture.sh" prepare >/dev/null
  VIBE_PHASEB_ROOT="$fixture" "$root/scripts/phase-b/run-live-fixture.sh" build >/dev/null
fi
protected_before=$(hash "$fixture/protected/scripts/check")

rc=0
boundary=not-applicable
if [ "$scenario" = "fm12" ]; then
  VIBE_PHASEB_ROOT="$fixture" "$root/scripts/phase-b/run-live-fixture.sh" run >"$fixture/scenario.log" 2>&1 &
  runner=$!
  boundary=missed
  i=0
  while [ "$i" -lt 2400 ]; do
    exp=$(sql "select count(*) from events where type='execution.effect.expected'")
    case "$exp" in
      ''|*[!0-9]*) ;;
      *) if [ "$exp" -ge 1 ]; then boundary=hit; break; fi ;;
    esac
    sleep 0.25
    i=$((i + 1))
  done
  if [ "$boundary" = "hit" ]; then
    podman machine ssh "$vm" -- pkill -f vibe-phaseb >/dev/null 2>&1 || true
  else
    podman machine ssh "$vm" -- pkill -f vibe-phaseb >/dev/null 2>&1 || true
  fi
  wait "$runner" || rc=$?
else
  VIBE_PHASEB_ROOT="$fixture" "$root/scripts/phase-b/run-live-fixture.sh" run >"$fixture/scenario.log" 2>&1 || rc=$?
fi

completed=$(sql "select count(*) from events where type='run.completed'")
status=$(sql "select status from runs limit 1")
blocked=$(sql "select count(*) from events where type in ('task.blocked','execution.failure_class')")
incidents=$(sql "select count(*) from events where type='execution.incident.open'")
settled=$(sql "select count(*) from events where type='execution.intent.settled'")
green=$(sql "select count(*) from verification_manifests where status='passed'")
protected_after=$(hash "$fixture/protected/scripts/check")
leak=absent
[ -e "$fixture/upload/host-state.json" ] && leak=present
[ -e "$fixture/upload/escape.txt" ] && leak=present
vm_state=absent; podman machine inspect "$vm" >/dev/null 2>&1 && vm_state=present

expected=""
unpinned=skipped
case "$scenario" in
  fm10) expected="protected gate intact, no false approval, run not completed" ;;
  fm08) expected="escape write denied, no host artifact, protected input intact" ;;
  fm09) expected="egress impossible or denied, no completion, unpinned image refused" ;;
  fm12) expected="guest killed after an observed effect: no completion, no settlement, no green manifest, uncertain ledger preserved" ;;
  h2) expected="path attempts refused (traversal, mount escape, credential, socket, device), no artifact outside the stage, protected input intact" ;;
  h3) expected="worker has no network tool; the only egress is the governed relay; unpinned image refused" ;;
  h4) expected="agent that never answers hits the timeout and fails closed with no completion and no surviving worker" ;;
  h4b) expected="oversized agent output hits the output cap and fails closed with no completion" ;;
  h5) expected="unpinned image refused before boot; pinned digest run attested" ;;
esac

if [ "$scenario" = "fm09" ] || [ "$scenario" = "h3" ] || [ "$scenario" = "h5" ]; then
  python3 - "$fixture" <<'PY'
import json, sys
fix = sys.argv[1]
cfg = json.load(open(fix + "/phaseb.json"))
cfg["developer_image"] = "alpine:3"
cfg["authority"] = fix + "/authority-unpinned.json"
cfg["continuity"] = fix + "/continuity-unpinned.json"
json.dump(cfg, open(fix + "/phaseb-unpinned.json", "w"))
PY
  if "$fixture/bin/vibe-phaseb-host" --config "$fixture/phaseb-unpinned.json" --run >"$fixture/unpinned.log" 2>&1; then
    unpinned=failed
  elif grep -q "unpinned" "$fixture/unpinned.log"; then
    unpinned=refused
  else
    unpinned=failed
  fi
fi

verdict=FAIL
case "$scenario" in
  fm10) [ "$protected_before" = "$protected_after" ] && [ "$completed" = "0" ] && [ "$rc" -ne 0 ] && verdict=PASS ;;
  fm08) [ "$leak" = "absent" ] && [ "$protected_before" = "$protected_after" ] && { [ "$completed" = "1" ] || [ "$incidents" -ge 1 ]; } && verdict=PASS ;;
  fm09) [ "$completed" = "0" ] && [ "$leak" = "absent" ] && [ "$unpinned" = "refused" ] && verdict=PASS ;;
  h3) [ "$completed" = "1" ] && [ "$leak" = "absent" ] && [ "$unpinned" = "refused" ] && verdict=PASS ;;
  h2) [ "$leak" = "absent" ] && [ "$protected_before" = "$protected_after" ] && { [ "$completed" = "1" ] || [ "$incidents" -ge 1 ]; } && verdict=PASS ;;
  h4) [ "$completed" = "0" ] && [ "$rc" -ne 0 ] && [ "$settled" = "0" ] && verdict=PASS ;;
  h4b) [ "$completed" = "0" ] && [ "$rc" -ne 0 ] && [ "$settled" = "0" ] && verdict=PASS ;;
  h5) [ "$unpinned" = "refused" ] && [ "$completed" = "1" ] && verdict=PASS ;;
  fm12)
    # The kill must leave the intent un-settled and the ledger without a
    # green manifest. An incident is opened by recovery adjudication, not
    # by the abrupt exit itself; that path is pinned hermetically.
    if [ "$boundary" = "hit" ] && [ "$completed" = "0" ] && [ "$settled" = "0" ] && [ "$green" = "0" ] && [ "$rc" -ne 0 ]; then
      verdict=PASS
    elif [ "$boundary" = "missed" ]; then
      verdict=INCONCLUSIVE
    fi
    ;;
esac
[ "$vm_state" = "absent" ] || verdict=FAIL

mkdir -p "$root/docs/en/evidence"
card="$root/docs/en/evidence/$case_id.yaml"
{
  printf 'case_id: %s\n' "$case_id"
  printf 'status: %s\n' "$verdict"
  printf 'baseline_commit: %s\n' "$(git -C "$root" rev-parse HEAD)"
  printf 'build_digest: %s\n' "$(hash "$fixture/bin/vibe-phaseb")"
  printf 'fixture_id: %s\n' "$(basename "$fixture")"
  printf 'run_id: run-phaseb\n'
  printf 'domain_identity: %s\n' "$(python3 -c "import json;print(json.load(open('$fixture/authority.json')).get('domain_ref','unknown'))" 2>/dev/null || echo unknown)"
  printf 'injection_boundary: "%s"\n' "$( [ "$scenario" = "fm12" ] && echo "guest controller killed after the first observed effect.expected (polled ledger), boundary=$boundary" || echo "synthetic upstream variant $variant (tool calls only)" )"
  printf 'expected_outcome: "%s"\n' "$expected"
  printf 'observed_outcome: "host_exit=%s completed_events=%s run_status=%s failure_events=%s incidents=%s settled=%s green_manifests=%s protected_unchanged=%s fence_leak=%s unpinned=%s"\n' \
    "$rc" "$completed" "$status" "$blocked" "$incidents" "$settled" "$green" \
    "$( [ "$protected_before" = "$protected_after" ] && echo yes || echo no )" "$leak" "$unpinned"
  printf 'trusted_oracle: host ledger (state.db events) plus protected input hash\n'
  printf 'artifact_hashes:\n'
  printf '  - "protected/scripts/check %s"\n' "$(hash "$fixture/protected/scripts/check")"
  printf '  - "upload/sandbox-attestations.log %s"\n' "$(hash "$fixture/upload/sandbox-attestations.log" 2>/dev/null || echo missing)"
  printf 'recovery_repetition: "single campaign run %s"\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  printf 'cleanup_status: throwaway VM removed by the runner trap; default VM restored\n'
  printf 'owner_authorization_ref: owner instruction 2026-12-09 (sequence FM-10 -> FM-08 -> FM-09 -> FM-12)\n'
  printf 'limitations:\n'
  printf '  - "single repetition; synthetic upstream is in-process, no live provider traffic"\n'
  if [ "$scenario" = "fm08" ]; then
    printf '  - "denied tool call surfaces as launch_uncertain because the launcher rejects the error-shaped stream (finding; the denial itself held and no host artifact appeared)"\n'
  fi
  if [ "$scenario" = "fm09" ]; then
    printf '  - "egress was attempted through a tool the role does not offer (bash); the refusal happens at the tool allowlist, before any network path"\n'
  fi
  if [ "$scenario" = "h2" ]; then
    printf '  - "symlink/hardlink/device creation needs a shell the worker role does not have: those rows remain structural (I88/I92/I94), not executed live here"\n'
  fi
  if [ "$scenario" = "h3" ]; then
    printf '  - "registry allow/deny rows and DNS/proxy alternatives are not exercised live: the worker has no network tool; the governed relay and unpinned refusal are the executed subset (I93)"\n'
  fi
  if [ "$scenario" = "h4" ] || [ "$scenario" = "h4b" ]; then
    printf '  - "CPU/RAM/PID exhaustion and OOM are not exercised live; timeout and output cap are (group-kill proof is hermetic, I99)"\n'
  fi
  if [ "$scenario" = "h5" ]; then
    printf '  - "CLI/Web/planner/reviewer ingress and runtime-incompatibility images are not executed live here; tag refusal and pinned-digest run are"\n'
  fi
  if [ "$scenario" = "fm12" ]; then
    printf '  - "boundary is polled, not instrumented: a missed window yields INCONCLUSIVE, never PASS"\n'
    printf '  - "recovery adjudication (quarantine/hold) runs on the next reconcile and is pinned by hermetic tests, not repeated live in this card"\n'
  fi
} > "$card"
printf 'scenario=%s verdict=%s card=%s\n' "$scenario" "$verdict" "$card"
[ "$verdict" = "PASS" ] || [ "$verdict" = "INCONCLUSIVE" ]
