"""Offline advisory comparison of a failed check. Never authorizes a run."""
import json
import re
import sys

ORDER = (("baseline", 1), ("candidate", 1), ("baseline", 2), ("candidate", 2))
FIELDS = {"side", "round", "source", "test", "test_digest", "environment",
          "outcome", "signature", "evidence"}


def digest(value):
    return isinstance(value, str) and re.fullmatch("[0-9a-f]{64}", value) is not None


def comparable(rows):
    if not isinstance(rows, list) or len(rows) != len(ORDER):
        return False
    for row, (side, index) in zip(rows, ORDER):
        if not isinstance(row, dict) or set(row) != FIELDS:
            return False
        if type(row["round"]) is not int or (row["side"], row["round"]) != (side, index):
            return False
        if not isinstance(row["test"], str) or not row["test"].strip():
            return False
        if not all(digest(row[k]) for k in ("source", "test_digest", "environment", "evidence")):
            return False
        if row["outcome"] == "fail":
            if not digest(row["signature"]):
                return False
        elif row["outcome"] != "pass" or row["signature"] != "":
            return False
    return (all(len({r[k] for r in rows}) == 1 for k in ("test", "test_digest", "environment"))
            and len({r["evidence"] for r in rows}) == 4
            and rows[0]["source"] == rows[2]["source"] != rows[1]["source"] == rows[3]["source"]
            and len({r["signature"] for r in rows if r["signature"]}) == 1)


def classify(rows, *, outside_scope=None, independence_proven=False, regression_proven=False):
    """Reviewed scope and causal evidence are external inputs, never inferred from paths."""
    result = dict(gate="BLOCKED", classification="BLOCKED", observations=rows)
    if not all(type(flag) is bool for flag in (outside_scope, independence_proven, regression_proven)):
        return result
    if not comparable(rows) or (regression_proven and independence_proven):
        return result
    base = sum(r["outcome"] == "fail" for r in rows[::2])
    candidate = sum(r["outcome"] == "fail" for r in rows[1::2])
    if regression_proven and candidate:
        result["classification"] = "FAIL"
    elif base and candidate and outside_scope and independence_proven:
        result["classification"] = "BASELINE_FLAKY_CONFIRMED" if base == 1 else "BASELINE_DEFECT"
    elif candidate and not base and not outside_scope:
        result["classification"] = "REWORK"
    return result


def compare(capture, **review):
    """Two symmetric pairs, no retry-until-green. Caller owns isolation and persistence."""
    return classify([capture(side, index) for side, index in ORDER], **review)


def unique(items):
    if len(dict(items)) != len(items):
        raise ValueError("duplicate key")
    return dict(items)


if __name__ == "__main__":
    try:
        doc = json.load(sys.stdin, object_pairs_hook=unique)
        report = classify(**doc)
        if not comparable(report["observations"]):
            raise ValueError("invalid observations")
    except (TypeError, ValueError):
        report = {"gate": "BLOCKED", "classification": "BLOCKED"}
    print(json.dumps(report, sort_keys=True))
    sys.exit(1)  # No classification authorizes a green gate.
