#!/usr/bin/env python3
"""Render frozen arm C per-project configs from a base set and the actual relay binary.

This is the tracked source of truth for R15+ configs: relay_hash is derived
from the relay Linux ARM64 binary that the runner will launch, never copied
from a previous campaign. Outputs P1..P5.json, manifest.json, manifest.sha256.
"""
import argparse
import hashlib
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import arm_c_preflight


def render(base_dir, out_dir, campaign_id, relay_binary, protocol_version):
    base = Path(base_dir)
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    relay_sha = arm_c_preflight.file_sha256(relay_binary)
    manifest_path = base / "manifest.json"
    manifest = json.loads(manifest_path.read_text())
    manifest["campaign_id"] = campaign_id
    manifest["protocol_version"] = protocol_version
    lines = []
    for project in arm_c_preflight.PROJECTS:
        cfg = json.loads((base / f"{project}.json").read_text())
        cfg["campaign_id"] = campaign_id
        cfg["relay_hash"] = relay_sha
        data = json.dumps(cfg, indent=2, sort_keys=True) + "\n"
        (out / f"{project}.json").write_text(data)
        digest = hashlib.sha256(data.encode()).hexdigest()
        manifest["projects"][project]["config_sha256"] = digest
        lines.append((f"{project}.json", digest))
    manifest_data = json.dumps(manifest, indent=2, sort_keys=True) + "\n"
    (out / "manifest.json").write_text(manifest_data)
    lines.append(("manifest.json", hashlib.sha256(manifest_data.encode()).hexdigest()))
    lines.sort()
    (out / "manifest.sha256").write_text("".join(f"{h}  {n}\n" for n, h in lines))
    errors = arm_c_preflight.validate_configs(out, relay_sha, campaign_id)
    if errors:
        raise SystemExit("rendered configs invalid: " + "; ".join(errors))
    print(relay_sha)


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--campaign", required=True)
    ap.add_argument("--relay", required=True)
    ap.add_argument("--protocol-version", required=True)
    a = ap.parse_args()
    render(a.base, a.out, a.campaign, a.relay, a.protocol_version)
