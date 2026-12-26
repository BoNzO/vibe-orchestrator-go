#!/usr/bin/env python3
"""Render frozen T20 diagnostic arm C configs (offline; no provider call)."""
import argparse, hashlib, json, sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parent))
import arm_c_preflight, baseline_preflight, t20_policy
import render_r69_qualification_configs as frozen_render

def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()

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
