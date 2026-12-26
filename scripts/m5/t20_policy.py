#!/usr/bin/env python3
"""Frozen T20 diagnostic C-only policy (offline package; no live execution).

T20 diagnostic: exactly 5 logical C slots P1..P5 once, frozen candidate, no
A/B, no reuse of historical campaigns/requests/DB/journal/VM/budget, separate
5.00 USD global / 1.00 USD per-run caps, 5-hour deadline, provider quota policy
mandatory, ADR 0050 replica bounds, fail-closed stop rules.
"""
import math

CAMPAIGN = "m5-t20-diagnostic"
PROTOCOL_VERSION = "M5-T20-DIAGNOSTIC"
GLOBAL_CAP_USD = 5.00
PER_RUN_CAP_USD = 1.00
DEADLINE_HOURS = 5
MAX_ATTEMPTS = 2
MAX_REPLANS = 0
QUOTA_REQUIRE = True
QUOTA_TTL_SECONDS = 15 * 60
QUOTA_MIN_FREE_PERCENT = 10
REPLICA_MAX_PER_SLOT = 1
REPLICA_MAX_PER_CAMPAIGN = 2

EXPECTED_ORDER = tuple(
    {"slot": i + 1, "block": f"P{i + 1}-R1", "project": f"P{i + 1}",
     "repetition": 1, "position": 1, "arm": "C", "block_order": "C"}
    for i in range(5)
)

STOP_REASONS = (
    "unknown_cost", "open_incident", "pending_intent", "quota_insufficient",
    "quota_unknown", "quota_stale", "rate_limited", "auth_failed", "timeout",
    "connection_reset", "refused_before_send", "potentially_received",
    "budget_exhausted", "deadline", "vm_teardown_failed", "digest_drift",
    "historical_campaign_contamination", "global_quarantine", "provider_429",
)


def _positive(v):
    return isinstance(v, (int, float)) and not isinstance(v, bool) and math.isfinite(v) and v > 0


def validate_policy(global_cap=GLOBAL_CAP_USD, per_run=PER_RUN_CAP_USD, deadline_hours=DEADLINE_HOURS,
                    bounds=None, replicas=True, quota_require=QUOTA_REQUIRE,
                    quota_ttl=QUOTA_TTL_SECONDS, quota_free=QUOTA_MIN_FREE_PERCENT):
    bounds = bounds or {"deepseek-v4.1-flash": 0.1081344, "claude-haiku-5-5": 0.557056}
    errors = []
    if not _positive(global_cap) or not _positive(per_run) or per_run > global_cap + 1e-12:
        errors.append("invalid global/per-run caps")
    if not _positive(deadline_hours):
        errors.append("invalid deadline")
    for model, bound in sorted(bounds.items()):
        if not _positive(bound) or bound > per_run + 1e-12 or bound > global_cap + 1e-12:
            errors.append(f"{model} worst-case reservation exceeds cap")
    if not quota_require:
        errors.append("provider quota policy must be mandatory for T20")
    if not (0 < quota_ttl <= DEADLINE_HOURS * 3600) or not (0 <= quota_free <= 100):
        errors.append("invalid quota TTL/margin")
    if not replicas:
        errors.append("ADR 0050 replica policy must be declared")
    return errors


def validate_order(rows):
    errors = []
    if not isinstance(rows, list) or len(rows) != len(EXPECTED_ORDER):
        return ["expected exactly 5 C-only diagnostic slots P1..P5"]
    fields = ("slot", "block", "project", "repetition", "position", "arm", "block_order")
    for idx, want in enumerate(EXPECTED_ORDER):
        row = rows[idx] if idx < len(rows) else {}
        if not isinstance(row, dict):
            errors.append(f"slot row {idx + 1} not object")
            continue
        for field in fields:
            got = row.get(field)
            if field in ("slot", "repetition", "position"):
                try:
                    got = int(got)
                except Exception:
                    errors.append(f"slot row {idx + 1} invalid {field}")
                    continue
            if got != want[field]:
                errors.append(f"slot row {idx + 1} {field}={got!r} want {want[field]!r}")
    return errors


def check_replica_policy(original_roots, replica_roots, original_invalid_proof, slot, campaign_replicas, logical_slots=5):
    """Validate proposed replica against ADR 0050 bounds and fresh domain."""
    errors = []
    if slot < 1 or slot > logical_slots:
        errors.append("replica slot outside campaign")
    if campaign_replicas >= REPLICA_MAX_PER_CAMPAIGN:
        errors.append("replica limit per qualification reached (2)")
    if not original_invalid_proof:
        errors.append("original infrastructure-invalid proof missing")
    new_roots = set(replica_roots) - set(original_roots)
    if len(new_roots) != len(replica_roots) or not replica_roots:
        errors.append("replica root must be new and distinct")
    return errors


def diagnostic_success(criteria):
    """Evaluate the frozen T20 diagnostic pass-to-T21 criteria (no score transfer)."""
    required = {
        "slots_completed": 5,
        "public_gates_green": True,
        "verification_review_complete": True,
        "delivery_manifests_valid": True,
        "unknown_unresolved": 0,
        "incidents_unresolved": 0,
        "pending_intents": 0,
        "accounting_verified": True,
        "budget_respected": True,
        "teardown_ok": True,
        "independent_diagnostic_evaluation": True,
        "critical_regressions": 0,
    }
    errors = []
    for key, want in required.items():
        got = criteria.get(key)
        if isinstance(want, bool):
            if bool(got) != want:
                errors.append(f"{key}={got!r}, want {want}")
        else:
            if got != want:
                errors.append(f"{key}={got!r}, want {want}")
    if criteria.get("replica_count", 0) > REPLICA_MAX_PER_CAMPAIGN:
        errors.append("replica count exceeds ADR 0050 limit")
    if criteria.get("diagnostic_score_transferred_to_t21", False):
        errors.append("T20 diagnostic results cannot transfer to T21 score")
    return errors
