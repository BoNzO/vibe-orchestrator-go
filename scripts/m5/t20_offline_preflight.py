#!/usr/bin/env python3
"""Offline T20 preflight: candidate/package/config/quota/isolation/capacity checks.
No provider call, probe, VM launch or live campaign mutation."""
import argparse, csv, hashlib, json, os, shutil, subprocess, sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parent))
import arm_c_preflight, baseline_preflight, t20_policy, t20_capacity, functional_preflight
import run_t20_diagnostic as runner

REPO = Path(__file__).resolve().parents[2]
HOME = Path.home()
BASE = HOME / "AIorchestrator"

def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for c in iter(lambda: f.read(1 << 20), b""):
            h.update(c)
    return h.hexdigest()

def offline_preflight(package):
    errors, evidence = [], {}
    p = Path(package)
    # worktree clean and candidate ancestry/product-tree pin
    st = subprocess.run(["git", "-C", str(REPO), "status", "--porcelain"], capture_output=True, text=True, check=True).stdout.strip()
    evidence["worktree_clean"] = st == ""
    if st:
        errors.append("worktree not clean")
    manifest = json.loads((p / "package-manifest.json").read_text())
    cand = manifest["candidate_commit"]
    head = subprocess.run(["git", "-C", str(REPO), "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    evidence["head"] = head
    evidence["candidate_commit"] = cand
    if subprocess.run(["git", "-C", str(REPO), "merge-base", "--is-ancestor", cand, head]).returncode != 0:
        errors.append("candidate is not an ancestor of HEAD")
    diff = subprocess.run(["git", "-C", str(REPO), "diff", "--name-only", cand, head], capture_output=True, text=True, check=True).stdout.splitlines()
    allowed = ("docs/", "scripts/m5/", "tests/benchmark/m5/", "tests/m5_t20")
    bad = [x for x in diff if not x.startswith(allowed)]
    if bad:
        errors.append(f"non-packaging changes after candidate: {bad}")
    evidence["post_candidate_changes"] = diff
    # runner offline validation (order/caps/configs/binaries/baselines)
    errors += runner.validate_offline(package)
    # versioned functional v2 policy package and rendered binding coverage
    functional_manifest = REPO / "tests/benchmark/m5/functional-v2/manifest.json"
    errors += functional_preflight.validate_manifest(functional_manifest, REPO)
    if manifest.get("functional_manifest_sha256") != sha(functional_manifest):
        errors.append("functional manifest digest mismatch")
    if manifest.get("functional_package_identity") != "m5-functional-v2":
        errors.append("functional package identity mismatch")
    import render_t20_diagnostic_configs as renderer
    errors += renderer.validate_rendered_functional_configs(p / "configs", REPO)
    # quota policy & accounting/migration presence
    errors += t20_policy.validate_policy()
    evidence["quota_policy"] = {"require": True, "ttl_seconds": t20_policy.QUOTA_TTL_SECONDS, "min_free_percent": t20_policy.QUOTA_MIN_FREE_PERCENT}
    # source checks for production integration markers
    required_files = {
        "migrations_quota": REPO / "internal/storage/migrations/0029_campaign_provider_quota.sql",
        "migrations_reconciliation": REPO / "internal/storage/migrations/0030_campaign_reconciliation_authority.sql",
        "recipes_embed": REPO / "verification-recipes/embed.go",
        "recipe_manifest": REPO / "verification-recipes/manifest.json",
        "run_order": REPO / "tests/benchmark/m5/run-order-t20-diagnostic-r43.csv",
        "protocol": REPO / "docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R43.md",
        "launcher": REPO / "scripts/m5/t20_launcher.py",
    }
    for name, path in required_files.items():
        if not path.is_file():
            errors.append(f"missing required file {name}: {path}")
        else:
            evidence[name] = sha(path)
    # recipes integrity via Go loader is covered by make check; verify manifest self-digests here.
    recipes = json.loads((REPO / "verification-recipes/manifest.json").read_text())
    for entry in recipes.get("recipes", []):
        rp = REPO / "verification-recipes" / entry["path"]
        if not rp.is_file() or sha(rp) != entry["sha256"]:
            errors.append(f"recipe digest mismatch: {entry.get('id')}")
    # persistent inputs presence/digests from package manifest
    for name, want in manifest.get("inputs", {}).items():
        paths = {
            "opencode": BASE / "m5-runtime/opencode-1.18.34/node_modules/.bin/opencode",
            "helper": BASE / "m5-freeze-inputs/m5-init-authority",
            "image_golang": BASE / "m5-runtime/images/golang.tar",
            "image_opencode": BASE / "m5-runtime/images/opencode.tar",
            "protected_seal": BASE / "m5-protected/seal/manifest.sha256",
        }
        path = paths.get(name)
        if path is None or not path.is_file():
            errors.append(f"missing persistent input {name}")
        elif sha(path) != want:
            errors.append(f"persistent input digest drift {name}")
        else:
            evidence[f"input_{name}"] = want
    # disk capacity policy (hardlink-aware limits frozen in t20_capacity) and isolation
    target = BASE if BASE.exists() else HOME
    ok_cap, free = t20_capacity.check_preflight(target)
    evidence["free_bytes"] = free
    evidence["capacity_policy"] = t20_capacity.policy_snapshot()
    evidence["offline_min_free_bytes"] = t20_capacity.OFFLINE_MIN_FREE_BYTES
    if not ok_cap:
        errors.append(f"insufficient disk for preflight: free={free} < {t20_capacity.PREFLIGHT_MIN_FREE_BYTES}")
    if manifest.get("capacity_policy") != t20_capacity.policy_snapshot():
        errors.append("package capacity policy mismatch")
    evidence["historical_roots_present"] = (BASE / "m5-measured-r69-qualification").exists()
    evidence["independent_db_required"] = not (p / "state.db").exists()
    if evidence["independent_db_required"] is False:
        errors.append("T20 package must not contain a live campaign DB before GO")
    evidence["package_manifest_sha256"] = sha(p / "package-manifest.json")
    evidence["relay_sha256"] = manifest.get("relay_sha256")
    evidence["configs_manifest_sha256"] = manifest.get("configs_manifest_sha256")
    evidence["protocol_sha256"] = evidence.get("protocol", "")
    return errors, evidence

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--package", default=str(runner.PACKAGE_DEFAULT))
    a = ap.parse_args()
    errors, evidence = offline_preflight(a.package)
    print(json.dumps({"offline_preflight": "PASS" if not errors else "FAIL", "errors": errors, "evidence": evidence}, indent=2, sort_keys=True))
    return 0 if not errors else 1

if __name__ == "__main__":
    sys.exit(main())
