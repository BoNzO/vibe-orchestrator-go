#!/usr/bin/env python3
"""Render frozen T20 diagnostic arm C configs (offline; no provider call)."""
import argparse, hashlib, json, sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parent))
import arm_c_preflight, baseline_preflight, t20_policy
import render_r69_qualification_configs as frozen_render

def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()

def bind_p1_check(cfg, entry):
    rule = ("Public CLI check: reconcile --fail-on-duplicates must expose the exact "
            "DUPLICATE_INPUT diagnostic without writing output, preserve duplicate-free parity "
            "and keep existing diagnostics; test through the real router.")
    bind_run_check(cfg, entry, "p1", t20_policy.P1_PUBLIC_CHECK, rule)


def bind_p2_check(cfg, entry):
    rule = ("Public booking check: missing room_id must be rejected, cancellation must free "
            "both room and stylist and be refused twice, and a later booking in the freed slot "
            "must succeed through the real API routes.")
    bind_run_check(cfg, entry, "p2", t20_policy.P2_PUBLIC_CHECK, rule)


def bind_p3_check(cfg, entry):
    rule = ("Public CLI check: reindex --json and idx must report incremental counts "
            "like text output. Same-size same-mtime edits count as updated, unchanged "
            "notes as neither added nor updated. Check CLI and binary tests.")
    bind_run_check(cfg, entry, "p3", t20_policy.P3_PUBLIC_CHECK, rule)


def bind_p5_check(cfg, entry):
    rule = ("Public stock detail check: GET /api/v1/stocks/{id} must return numeric "
            "capacity, occupied, reserved and remaining inside data, including zeros. "
            "Keep used_capacity equal to product occupancy. Test via the router. "
            "Return reservation id on create. DELETE /api/v1/stocks/{id}/reservations/{reservation_id} "
            "restores capacity once (2xx). Wrong stock or repeated release must return 4xx without mutation.")
    bind_run_check(cfg, entry, "p5", t20_policy.P5_PUBLIC_CHECK, rule)


def bind_run_check(cfg, entry, project, binding, rule):
    target, digest = binding
    source = Path(__file__).resolve().parents[2] / "tests/benchmark/m5/public" / project / "m5_public_test.go.txt"
    policy = cfg["policy"]
    checks = [c for c in policy["checks"] if c["id"] == f"{project}-go-test"]
    if (len(checks) != 1 or checks[0]["scope"] != "run"
            or checks[0]["mandatory"] is not True or sha(source) != digest):
        raise RuntimeError(f"invalid {project} public run check")
    for key in ("protected_paths", "run_only_protected_paths"):
        policy[key] = list(dict.fromkeys([*policy.get(key, []), target]))
    if rule not in cfg["message"]:
        cfg["message"] = cfg["message"].rstrip() + "\n" + rule
    entry.update(public_test_path=target, public_test_sha256=digest, public_check_scope="run",
                 run_only_protected_paths=policy["run_only_protected_paths"],
                 message_sha256=hashlib.sha256(cfg["message"].encode()).hexdigest())


def render(base_dir, out_dir, relay_binary, baseline_root=None):
    baseline_root = baseline_preflight.PERSISTENT_BASELINE_ROOT if baseline_root is None else str(baseline_root)
    out = Path(out_dir)
    # Reuse frozen renderer for public-check/task-run split and manifest format.
    frozen_render.render(base_dir, out, t20_policy.CAMPAIGN, relay_binary, t20_policy.PROTOCOL_VERSION, baseline_root=baseline_root)
    manifest_path = out / "manifest.json"
    manifest = json.loads(manifest_path.read_text())
    lines = []
    for project in arm_c_preflight.PROJECTS:
        path = out / f"{project}.json"
        cfg = json.loads(path.read_text())
        cfg["campaign_id"] = t20_policy.CAMPAIGN
        cfg["project"] = project
        cfg["protocol_version"] = t20_policy.PROTOCOL_VERSION
        cfg["max_cost_usd"] = t20_policy.PER_RUN_CAP_USD
        cfg["provider_max_cost_usd"] = t20_policy.PER_RUN_CAP_USD
        cfg["max_wall_seconds"] = t20_policy.DEADLINE_HOURS * 3600
        cfg["max_attempts"] = t20_policy.MAX_ATTEMPTS
        cfg["max_replans"] = t20_policy.MAX_REPLANS
        if project == "P1":
            bind_p1_check(cfg, manifest["projects"][project])
        if project == "P2":
            bind_p2_check(cfg, manifest["projects"][project])
        if project == "P3":
            bind_p3_check(cfg, manifest["projects"][project])
        if project == "P5":
            bind_p5_check(cfg, manifest["projects"][project])
        data = json.dumps(cfg, indent=2, sort_keys=True) + "\n"
        path.write_text(data)
        manifest["projects"][project]["config_sha256"] = hashlib.sha256(data.encode()).hexdigest()
        lines.append((path.name, sha(path)))
    manifest["campaign_id"] = t20_policy.CAMPAIGN
    manifest["protocol_version"] = t20_policy.PROTOCOL_VERSION
    manifest["t20_quota_policy"] = {
        "require_provider_quota": t20_policy.QUOTA_REQUIRE,
        "ttl_seconds": t20_policy.QUOTA_TTL_SECONDS,
        "min_free_percent": t20_policy.QUOTA_MIN_FREE_PERCENT,
    }
    manifest_data = json.dumps(manifest, indent=2, sort_keys=True) + "\n"
    manifest_path.write_text(manifest_data)
    lines.append(("manifest.json", sha(manifest_path)))
    lines.sort()
    (out / "manifest.sha256").write_text("".join(f"{h}  {n}\n" for n, h in lines))
    errors = arm_c_preflight.validate_configs(out, sha(relay_binary), t20_policy.CAMPAIGN)
    errors += baseline_preflight.validate_project_configs(out, manifest_path, baseline_root)
    if errors:
        raise RuntimeError("T20 config invalid: " + "; ".join(errors))
    return {"relay_sha256": sha(relay_binary), "manifest_sha256": sha(manifest_path), "manifest_sha_file": sha(out / "manifest.sha256")}

if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--relay", required=True)
    ap.add_argument("--baseline-root", default=baseline_preflight.PERSISTENT_BASELINE_ROOT)
    a = ap.parse_args()
    print(json.dumps(render(a.base, a.out, a.relay, a.baseline_root), sort_keys=True))
