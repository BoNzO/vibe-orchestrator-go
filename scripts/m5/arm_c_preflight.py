#!/usr/bin/env python3
"""Preflight validator for frozen arm C per-project configurations.

Every P1..P5 config must bind the exact relay Linux ARM64 binary digest used
by the runner and the exact campaign ID. This runs before any slot admission
or provider call.
"""
import hashlib
import json
from pathlib import Path

PROJECTS = ("P1", "P2", "P3", "P4", "P5")


def file_sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def validate_configs(config_dir, expected_relay_sha256, expected_campaign_id):
    config_dir = Path(config_dir)
    errors = []
    if not expected_relay_sha256 or len(expected_relay_sha256) != 64:
        errors.append("expected relay SHA-256 is missing or malformed")
    for project in PROJECTS:
        path = config_dir / f"{project}.json"
        if not path.is_file():
            errors.append(f"missing arm C config: {path}")
            continue
        try:
            cfg = json.loads(path.read_text())
        except Exception as exc:
            errors.append(f"{project}.json unreadable: {exc}")
            continue
        if cfg.get("campaign_id") != expected_campaign_id:
            errors.append(f"{project}.json campaign_id={cfg.get('campaign_id')!r}, want {expected_campaign_id!r}")
        if cfg.get("relay_hash") != expected_relay_sha256:
            errors.append(f"{project}.json relay_hash={cfg.get('relay_hash')!r}, want {expected_relay_sha256!r}")
    return errors
