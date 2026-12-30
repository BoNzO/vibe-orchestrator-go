#!/usr/bin/env python3
"""Frozen T20 diagnostic C-only policy (offline package; no live execution).

T20 diagnostic R36: P1-P5 once each, arm C with frozen recipes, no A/B, no reuse of
historical campaigns/requests/DB/journal/VM/budget, separate 5.00 USD global / 1.00 USD per-run caps, 5-hour deadline,
provider quota policy mandatory, ADR 0050 replica bounds, fail-closed stop rules.
"""
import math

CAMPAIGN = "m5-t20-diagnostic-r45"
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

P1_PUBLIC_CHECK = ("internal/cli/m5_public_test.go", "e6059cdd7b1dfb400f4735eeaf322f6fe784441b5877bc78c317f6e7af187295")
P2_PUBLIC_CHECK = ("internal/api/m5_public_test.go", "d9a6b213521b85ba0b97f9dea632bb5bd81b590f465f9dc13f8ddf20dea0a02a")
P5_PUBLIC_CHECK = ("cmd/api/m5_public_test.go", "9bf6836d36cf268612b07638012fddf7209d7a25142364809d6008f5dc17b333")
P3_PUBLIC_CHECK = ("internal/cli/m5_public_test.go", "0aa10d0ffe0897c7e0773552fe1506e6e2cd00992999804c5fce95e0bad86edc")

EXPECTED_ORDER = tuple(
    {"slot": i, "block": f"P{i}-R1", "project": f"P{i}",
     "repetition": 1, "position": i, "arm": "C", "block_order": "C"}
    for i in range(1, 6)
)
TOTAL_SLOTS = len(EXPECTED_ORDER)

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
        return ["expected exactly 5 C-only diagnostic slots P1-R1..P5-R1"]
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


def check_replica_policy(original_roots, replica_roots, original_invalid_proof, slot, campaign_replicas, logical_slots=TOTAL_SLOTS):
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


BOOL_CRITERIA = (
    "public_gates_green", "verification_review_complete", "delivery_manifests_valid",
    "accounting_verified", "budget_respected", "teardown_ok",
    "independent_diagnostic_evaluation",
)
INT_CRITERIA = (
    "slots_completed", "unknown_unresolved", "incidents_unresolved",
    "pending_intents", "critical_regressions",
)
REQUIRED_CRITERIA = set(BOOL_CRITERIA) | set(INT_CRITERIA)
ALLOWED_CRITERIA = REQUIRED_CRITERIA | {"replica_count", "diagnostic_score_transferred_to_t21"}


def _is_int(v):
    return type(v) is int


def _is_bool(v):
    return type(v) is bool


def diagnostic_success(criteria):
    """Strictly validate frozen T20 diagnostic criteria (no bool('false') coercion)."""
    errors = []
    if not isinstance(criteria, dict):
        return ["criteria must be an object"]
    for key in criteria:
        if key not in ALLOWED_CRITERIA:
            errors.append(f"unknown criteria field {key!r}")
    for key in sorted(REQUIRED_CRITERIA):
        if key not in criteria:
            errors.append(f"missing criteria field {key!r}")
    for key in BOOL_CRITERIA:
        if key in criteria and not _is_bool(criteria[key]):
            errors.append(f"{key} must be JSON boolean, got {type(criteria[key]).__name__}")
    for key in INT_CRITERIA:
        if key in criteria:
            v = criteria[key]
            if not _is_int(v):
                errors.append(f"{key} must be JSON integer, got {type(v).__name__}")
            elif v < 0:
                errors.append(f"{key} must be non-negative")
    if "replica_count" in criteria:
        v = criteria["replica_count"]
        if not _is_int(v) or v < 0 or v > REPLICA_MAX_PER_CAMPAIGN:
            errors.append("replica_count must be integer 0..2")
    if "diagnostic_score_transferred_to_t21" in criteria and not _is_bool(criteria["diagnostic_score_transferred_to_t21"]):
        errors.append("diagnostic_score_transferred_to_t21 must be JSON boolean")
    if errors:
        return errors
    if criteria["slots_completed"] != TOTAL_SLOTS:
        errors.append(f"slots_completed must be {TOTAL_SLOTS}")
    for key in ("unknown_unresolved", "incidents_unresolved", "pending_intents", "critical_regressions"):
        if criteria[key] != 0:
            errors.append(f"{key} must be 0")
    for key in BOOL_CRITERIA:
        if criteria[key] is not True:
            errors.append(f"{key} must be true")
    if criteria.get("diagnostic_score_transferred_to_t21", False) is not False:
        errors.append("T20 diagnostic results cannot transfer to T21 score")
    return errors


def derive_diagnostic_criteria(evidence):
    """Derive diagnostic criteria only from strict observed evidence rows.
    Returns (criteria, errors); any missing/incompatible evidence fails closed."""
    errors = []
    if not isinstance(evidence, dict):
        return {}, ["evidence must be object"]
    required = {"slots", "public_gates", "verification_reviews", "delivery_manifests",
                "unknown_calls", "open_incidents", "pending_intents", "accounting_verified",
                "budget_respected", "teardown_ok", "evaluator_completed",
                "evaluator_critical_regressions", "replica_count", "score_transferred_to_t21"}
    for key in sorted(required):
        if key not in evidence:
            errors.append(f"missing evidence field {key!r}")
    if errors:
        return {}, errors
    slots = evidence["slots"]
    if not isinstance(slots, list):
        errors.append("slots evidence must list")
        slots = []
    completed = 0
    seen = []
    for row in slots:
        if not isinstance(row, dict) or not isinstance(row.get("slot"), int) or not isinstance(row.get("project"), str) or not isinstance(row.get("status"), str):
            errors.append("invalid slot evidence row")
            continue
        seen.append((row["slot"], row["project"]))
        if row["status"] == "completed":
            completed += 1
    expected_seen = [(w["slot"], w["project"]) for w in EXPECTED_ORDER]
    if len(seen) != TOTAL_SLOTS or seen != expected_seen:
        errors.append("slot evidence must cover the frozen P1-R1..P5-R1 slots exactly once")
    gates = evidence["public_gates"]
    gates_ok = isinstance(gates, list) and len(gates) == TOTAL_SLOTS and all(type(g) is bool for g in gates) and all(gates)
    if not gates_ok:
        errors.append("public gate evidence incomplete or failing")
    def _yes(v):
        return type(v) is bool and v
    vr = evidence["verification_reviews"]
    vr_ok = isinstance(vr, list) and len(vr) == TOTAL_SLOTS and all(isinstance(x, dict) and _yes(x.get("verification_passed")) and _yes(x.get("review_approved")) for x in vr)
    if not vr_ok:
        errors.append("verification/review evidence incomplete")
    dm = evidence["delivery_manifests"]
    dm_ok = isinstance(dm, list) and len(dm) == TOTAL_SLOTS and all(isinstance(x, dict) and isinstance(x.get("sha256"), str) and len(x["sha256"]) == 64 and _yes(x.get("binding_valid")) for x in dm)
    if not dm_ok:
        errors.append("delivery manifest evidence incomplete/invalid")
    for key in ("unknown_calls", "open_incidents", "pending_intents", "evaluator_critical_regressions", "replica_count"):
        if not _is_int(evidence[key]) or evidence[key] < 0:
            errors.append(f"{key} must be non-negative integer")
    for key in ("accounting_verified", "budget_respected", "teardown_ok", "evaluator_completed"):
        if not _is_bool(evidence[key]):
            errors.append(f"{key} must be JSON boolean")
    if not _is_bool(evidence["score_transferred_to_t21"]):
        errors.append("score_transferred_to_t21 must be JSON boolean")
    if errors:
        return {}, errors
    criteria = {
        "slots_completed": completed,
        "public_gates_green": gates_ok,
        "verification_review_complete": vr_ok,
        "delivery_manifests_valid": dm_ok,
        "unknown_unresolved": evidence["unknown_calls"],
        "incidents_unresolved": evidence["open_incidents"],
        "pending_intents": evidence["pending_intents"],
        "accounting_verified": evidence["accounting_verified"],
        "budget_respected": evidence["budget_respected"],
        "teardown_ok": evidence["teardown_ok"],
        "independent_diagnostic_evaluation": evidence["evaluator_completed"],
        "critical_regressions": evidence["evaluator_critical_regressions"],
        "replica_count": evidence["replica_count"],
        "diagnostic_score_transferred_to_t21": evidence["score_transferred_to_t21"],
    }
    return criteria, diagnostic_success(criteria)
