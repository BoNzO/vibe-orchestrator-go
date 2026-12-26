#!/usr/bin/env python3
"""Operational ADR 0050/0051 historical isolation preflight for T20 (offline)."""
import hashlib, os, sqlite3
from pathlib import Path
R69_UNKNOWN_RESERVED_USD = 0.557056
HISTORICAL_CAMPAIGNS = ("m5-measured-r69-qualification", "m5-measured-r68-qualification", "m5-measured-r67-qualification")
CAMPAIGN = "m5-t20-diagnostic"

def _canon(p):
    return Path(p).resolve() if Path(p).exists() else Path(os.path.abspath(p))

def check_static(new_root, package_root, historical_root, ps_text="", machines=None, new_campaign=CAMPAIGN):
    errors = []
    new_root, package_root = _canon(new_root), _canon(package_root)
    historical_root = _canon(historical_root)
    if new_campaign in HISTORICAL_CAMPAIGNS or new_campaign != CAMPAIGN:
        errors.append("campaign ID is historical or not the frozen T20 ID")
    if new_root == historical_root or historical_root in new_root.parents or new_root in historical_root.parents:
        errors.append("new root overlaps historical root")
    if package_root in new_root.parents or new_root in package_root.parents:
        errors.append("new root overlaps package")
    if new_root.exists() and any(new_root.iterdir()):
        errors.append("new root is not fresh/empty")
    if (package_root / "state.db").exists():
        errors.append("package contains a live state.db")
    low = (ps_text or "").lower()
    for marker in ("m5-measured-r69-qualification", "m5-measured-r68-qualification", "m5-measured-r67-qualification"):
        if marker in low:
            errors.append(f"active historical process/writer detected for {marker}")
    # no reuse of historical VM names: T20 names must be fresh and not historical
    for m in machines or []:
        name = m.get("Name") or m.get("name") if isinstance(m, dict) else ""
        if isinstance(name, str) and (name.startswith("vibe-m5r69") or name.startswith("vibe-m5r68") or name.startswith("vibe-m5r67")):
            errors.append(f"historical VM listed: {name} (must not be reused/active)")
    # no reuse of R69 authority/continuity paths
    for forbidden in ("authority-r69", "continuity-r69"):
        if forbidden in low:
            errors.append(f"historical authority reuse detected: {forbidden}")
    return errors

def check_r69_preserved(r69_db_path):
    """Read-only verify R69 original unknown/reservation/pending intent remain."""
    errors = []
    p = Path(r69_db_path)
    if not p.is_file():
        return [f"R69 historical database missing: {p}"]
    try:
        con = sqlite3.connect(f"file:{p}?mode=ro", uri=True, timeout=10)
        con.row_factory = sqlite3.Row
        try:
            row = con.execute("select count(*) n, coalesce(sum(reserved_cost_usd),0) r from campaign_calls where campaign_id=? and state='unknown'", ("m5-measured-r69-qualification",)).fetchone()
            if row is None or row["n"] < 1 or abs(row["r"] - R69_UNKNOWN_RESERVED_USD) > 1e-6:
                errors.append(f"R69 unknown/reservation changed: {dict(row) if row else None}")
            pending = con.execute("select count(*) from execution_intents where run_id in (select run_id from campaign_runs where campaign_id='m5-measured-r69-qualification' and run_id is not null) and phase!='settled'").fetchone()[0]
            if pending < 1:
                errors.append("R69 pending intent not preserved")
            # read-only connection cannot mutate; check journal mode untouched
        finally:
            con.close()
    except sqlite3.Error as exc:
        errors.append(f"R69 database unreadable: {exc}")
    return errors
