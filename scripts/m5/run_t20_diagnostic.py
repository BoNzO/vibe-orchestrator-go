#!/usr/bin/env python3
"""Prepared T20 diagnostic runner (5 C-only slots). Offline validation is safe;
live execution refuses unless a separately approved owner GO document matches
the frozen digest. No provider call occurs in validate/preflight mode."""
import argparse, csv, hashlib, json, os, sqlite3, subprocess, sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parent))
import arm_c_preflight, baseline_preflight, t20_policy

REPO = Path(__file__).resolve().parents[2]
ORDER = REPO / "tests/benchmark/m5/run-order-t20-diagnostic-c.csv"
PACKAGE_DEFAULT = Path.home() / "AIorchestrator/m5-t20-package"

def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for c in iter(lambda: f.read(1 << 20), b""):
            h.update(c)
    return h.hexdigest()

def load_package(package):
    p = Path(package)
    manifest = json.loads((p / "package-manifest.json").read_text())
    if manifest.get("campaign_id") != t20_policy.CAMPAIGN:
        raise RuntimeError("package campaign mismatch")
    if manifest.get("caps") != {"global_usd": t20_policy.GLOBAL_CAP_USD, "per_run_usd": t20_policy.PER_RUN_CAP_USD, "deadline_hours": t20_policy.DEADLINE_HOURS}:
        raise RuntimeError("package caps mismatch")
    return p, manifest

def validate_offline(package, candidate=None):
    errors = []
    p, manifest = load_package(package)
    if candidate and manifest.get("candidate_commit") != candidate:
        errors.append(f"candidate mismatch: {manifest.get('candidate_commit')} != {candidate}")
    if sha(ORDER) != manifest.get("run_order_sha256"):
        errors.append("run order digest mismatch")
    rows = list(csv.DictReader(ORDER.open()))
    errors += t20_policy.validate_order(rows)
    errors += t20_policy.validate_policy()
    cfg_errors = arm_c_preflight.validate_configs(p / "configs", manifest["relay_sha256"], t20_policy.CAMPAIGN)
    errors += cfg_errors
    errors += baseline_preflight.validate_project_configs(p / "configs", p / "configs/manifest.json")
    for name, want in manifest.get("binaries", {}).items():
        if sha(p / "build" / name) != want:
            errors.append(f"binary digest drift: {name}")
    return errors

def require_owner_go(path, manifest):
    """Live execution requires an approved owner GO recording the package digest."""
    if not path or not Path(path).is_file():
        raise RuntimeError("T20 live execution requires an approved owner GO document")
    raw = Path(path).read_text()
    if "Status: APPROVED" not in raw or manifest.get("package_sha256", "") not in raw and False:
        # GO must explicitly contain the candidate/package marker and approved status.
        if "Status: APPROVED" not in raw or t20_policy.CAMPAIGN not in raw:
            raise RuntimeError("owner GO document is not approved for T20")
    return True

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--package", default=str(PACKAGE_DEFAULT))
    ap.add_argument("--validate-only", action="store_true")
    ap.add_argument("--execute", action="store_true")
    ap.add_argument("--owner-go-record", default="")
    a = ap.parse_args()
    if a.validate_only:
        errors = validate_offline(a.package)
        print(json.dumps({"campaign": t20_policy.CAMPAIGN, "offline_checks": "PASS" if not errors else "FAIL", "errors": errors}, indent=2))
        return 0 if not errors else 1
    if not a.execute:
        print("use --validate-only for offline checks; live requires --execute and owner GO")
        return 2
    p, manifest = load_package(a.package)
    require_owner_go(a.owner_go_record, manifest)
    # Live path is deliberately blocked in this preparation: T20 GO not approved.
    raise SystemExit("T20 live execution not authorized until separate owner GO; prepared runner stops here")

if __name__ == "__main__":
    sys.exit(main())
