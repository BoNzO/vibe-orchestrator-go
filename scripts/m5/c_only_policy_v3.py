#!/usr/bin/env python3
"""C-only two-slot campaign caps, run-order and explicit-cause stop policy (v3).

Builds on the frozen R18 v2 policy without changing its historical digest.
I169 verification depends on the recorded admission passage of a lifecycle
intent in the slot's own journal (snapshot.admission_passed, computed from the
durable execution_intents row), never on a generic recovery word such as
"discovery:" that can also occur after admission. The broad "discovery:" audit
marker is removed; specific historical-audit causes still stop before slot 2.
A contained exit-0 worker stream ending with step reason "tool-calls" is still
an explicit contained stream failure.
"""
import json
import math
import sys

C_GLOBAL_CAP_USD = 1.00
C_PER_RUN_CAP_USD = 1.00

# Worst-case per-request reservations under explicit arm C ceilings (320 KiB
# request, 1 MiB normalized response, 8192 output tokens). Pinned by the Go
# podmanruntime tests and by tests/c_only_policy_test.go.
MODEL_REQUEST_BOUNDS_USD = {
    "claude-haiku-5-5": 0.557056,
    "deepseek-v4.1-flash": 0.1081344,
}

EXPECTED_ORDER = (
    {"slot": 1, "block": "P1-R1", "project": "P1", "repetition": 1, "position": 1, "arm": "C", "block_order": "C"},
    {"slot": 2, "block": "P2-R1", "project": "P2", "repetition": 1, "position": 1, "arm": "C", "block_order": "C"},
)

AUDIT_FAILURE_MARKERS = (
    "admission historical effects",
    "expected or observed container missing",
    "container outside current runtime domain",
)

INFRA_STOP_MARKERS = (
    "bad gateway: gateway relay: invalid response",
    "read-only launcher: attach failed",
    "offline launcher: attach failed",
    "gateway: deny",
    "gateway: campaign reserve denied",
    "budget exhausted",
    "launch_uncertain",
    "quarantine",
    "prep/run exception",
    "vm teardown failed",
    "capacity stop",
    "preflight failed",
    "preflight re-check failed",
    "offline remote journal",
    "runtimeauthority:",
    "sqlite",
    "no space left on device",
    "invalid config",
    "integrity",
    "digest drift",
    "digest mismatch",
    "relay hash",
    "podman preflight failed",
)

PRODUCT_FAILURE_MARKERS = (
    "orchestrator: plan failed",
    "stopped at blocked",
    "phaseb: guest run",
    "verification failed",
    "gate failed",
    "task failed",
    "review rejected",
    "role contract rejected",
    "planner output is not a valid plan",
)

CONTAINED_STREAM_MARKERS = (
    "exit 0 with last step tool-calls",
    "offline launcher: invalid event stream",
)


def _finite_positive(value):
    return isinstance(value, (int, float)) and not isinstance(value, bool) and math.isfinite(value) and value > 0


def validate_caps(global_cap, per_run_cap, bounds=None):
    """Return errors if the R16 caps do not cover every model reservation."""
    bounds = MODEL_REQUEST_BOUNDS_USD if bounds is None else bounds
    errors = []
    if not _finite_positive(global_cap):
        errors.append("global cap must be finite and positive")
    if not _finite_positive(per_run_cap):
        errors.append("per-run cap must be finite and positive")
    if _finite_positive(global_cap) and _finite_positive(per_run_cap) and per_run_cap > global_cap + 1e-12:
        errors.append(f"per-run cap {per_run_cap:g} exceeds global cap {global_cap:g}")
    if not isinstance(bounds, dict) or not bounds:
        errors.append("model reservation bounds are missing")
        return errors
    for model, bound in sorted(bounds.items()):
        if not _finite_positive(bound):
            errors.append(f"{model} reservation bound is invalid")
            continue
        if _finite_positive(global_cap) and bound > global_cap + 1e-12:
            errors.append(f"{model} per-request reservation {bound:g} exceeds global cap {global_cap:g}")
        if _finite_positive(per_run_cap) and bound > per_run_cap + 1e-12:
            errors.append(f"{model} per-request reservation {bound:g} exceeds per-run cap {per_run_cap:g}")
    return errors


def validate_order_rows(rows):
    """Validate the immutable R16 two-slot C-only order."""
    errors = []
    if not isinstance(rows, list) or len(rows) != len(EXPECTED_ORDER):
        return [f"expected exactly {len(EXPECTED_ORDER)} C-only slots"]
    fields = ("slot", "block", "project", "repetition", "position", "arm", "block_order")
    for index, expected in enumerate(EXPECTED_ORDER):
        row = rows[index]
        if not isinstance(row, dict):
            errors.append(f"slot row {index + 1} is not an object")
            continue
        for field in fields:
            got = row.get(field)
            if field in ("slot", "repetition", "position"):
                try:
                    got = int(got)
                except (TypeError, ValueError):
                    errors.append(f"slot row {index + 1} invalid {field}: {got!r}")
                    continue
            if got != expected[field]:
                errors.append(f"slot row {index + 1} {field}={got!r}, want {expected[field]!r}")
    return errors


def _rule_reasons(snapshot, markers):
    log = (snapshot.get("log") or "").lower()
    return [marker for marker in markers if marker in log]


def decide(phase, snapshot):
    """Classify slot evidence: continue/stop after slot 1, end after slot 2."""
    if phase not in ("slot1", "slot2"):
        raise ValueError(f"unknown phase {phase!r}")
    log = (snapshot.get("log") or "").lower()
    audit_hits = _rule_reasons(snapshot, AUDIT_FAILURE_MARKERS)
    infra_hits = _rule_reasons(snapshot, INFRA_STOP_MARKERS)
    stop_reasons = []
    if not snapshot.get("teardown_ok", False):
        stop_reasons.append("VM teardown failed")
    status = snapshot.get("run_status")
    if status not in ("completed", "failed"):
        stop_reasons.append(f"slot did not reach terminal status: {status!r}")
    if int(snapshot.get("unknown_calls", 0) or 0) != 0:
        stop_reasons.append("unknown cost present")
    if int(snapshot.get("open_incidents", 0) or 0) != 0:
        stop_reasons.append("open incident present")
    if int(snapshot.get("pending_intents", 0) or 0) != 0:
        stop_reasons.append("unsettled intent present")
    if audit_hits:
        stop_reasons.append("historical audit failure: " + audit_hits[0])
    if infra_hits:
        stop_reasons.append("infrastructure/budget failure: " + infra_hits[0])

    if phase == "slot2":
        recorded = snapshot.get("admission_passed")
        if recorded is None:
            recorded = int(snapshot.get("lifecycle_intents", 0) or 0) > 0
        verified = bool(recorded)
        if verified:
            reason = "I169 live verified: slot2 admission passage recorded for lifecycle execution-repo"
            later = [item for item in stop_reasons if not item.startswith("historical audit failure:")]
            if audit_hits:
                later.append("later audit-word marker recorded: " + audit_hits[0])
            if later:
                reason += "; distinct later defect recorded: " + "; ".join(later)
            elif status == "failed":
                reason += "; distinct later product failure recorded"
        elif audit_hits:
            reason = "I169 not verified: slot2 failed historical admission audit: " + audit_hits[0]
        elif not verified:
            reason = "I169 not verified: slot2 has no recorded admission passage for lifecycle execution-repo"
            if stop_reasons:
                reason += " (" + "; ".join(stop_reasons) + ")"
        return {"action": "end", "i169_verified": verified, "reason": reason}

    if stop_reasons:
        return {"action": "stop", "i169_verified": False, "reason": "; ".join(stop_reasons)}

    if int(snapshot.get("observed_containers", 0) or 0) <= 0:
        return {
            "action": "stop",
            "i169_verified": False,
            "reason": "slot1 left no observed container in its runtime domain; cross-domain history precondition missing",
        }
    product_markers = PRODUCT_FAILURE_MARKERS + CONTAINED_STREAM_MARKERS
    if status == "failed" and not any(marker in log for marker in product_markers):
        return {
            "action": "stop",
            "i169_verified": False,
            "reason": "slot1 failed without a recognized product/contained-stream marker; fail closed",
        }
    outcome = "product outcome recorded"
    stream_hits = _rule_reasons(snapshot, CONTAINED_STREAM_MARKERS)
    if stream_hits:
        outcome = f"contained stream failure recorded ({stream_hits[0]})"
    return {
        "action": "continue",
        "i169_verified": False,
        "reason": f"slot1 {outcome} with observed domain container; proceed to fresh-domain slot2",
    }


def main():
    payload = json.load(sys.stdin)
    op = payload.get("op")
    if op == "caps":
        bounds = payload.get("bounds")
        errors = validate_caps(payload.get("global_cap"), payload.get("per_run_cap"), bounds)
        result = {
            "errors": errors,
            "bounds": bounds if bounds is not None else MODEL_REQUEST_BOUNDS_USD,
            "max_single_reservation_usd": max((bounds if bounds is not None else MODEL_REQUEST_BOUNDS_USD).values()),
        }
    elif op == "order":
        result = {"errors": validate_order_rows(payload.get("rows", []))}
    elif op == "decide":
        result = decide(payload.get("phase"), payload.get("snapshot", {}))
    elif op == "resume":
        decision = payload.get("decision") or {}
        result = {"allowed": decision.get("action") == "continue"}
    else:
        result = {"error": f"unknown op {op!r}"}
        print(json.dumps(result, sort_keys=True))
        raise SystemExit(2)
    print(json.dumps(result, sort_keys=True))


if __name__ == "__main__":
    main()
