#!/usr/bin/env python3
"""Operational ADR 0050/0051 historical isolation preflight for T20 (offline)."""
import hashlib, os, sqlite3, stat
from pathlib import Path
R69_UNKNOWN_RESERVED_USD = 0.557056
HISTORICAL_CAMPAIGNS = ("m5-measured-r69-qualification", "m5-measured-r68-qualification", "m5-measured-r67-qualification")
CAMPAIGN = "m5-t20-diagnostic-r16"
EXPECTED_SLOTS = [(1, "P3", 1, "C"), (2, "P4", 1, "C"), (3, "P5", 1, "C")]

def _canon(p):
    return Path(p).resolve() if Path(p).exists() else Path(os.path.abspath(p))

def _historical_process_errors(ps_text):
    errors = []
    if not isinstance(ps_text, str) or not ps_text.strip():
        return ["process inventory unavailable"]
    low = ps_text.lower()
    for marker in ("m5-measured-r69-qualification", "m5-measured-r68-qualification", "m5-measured-r67-qualification"):
        if marker in low:
            errors.append(f"active historical process/writer detected for {marker}")
    for forbidden in ("authority-r69", "continuity-r69"):
        if forbidden in low:
            errors.append(f"historical authority reuse detected: {forbidden}")
    return errors

def _machine_errors(machines):
    errors = []
    if not isinstance(machines, list):
        return ["podman machine inventory structure invalid"]
    for m in machines:
        if not isinstance(m, dict):
            errors.append("podman machine inventory entry invalid")
            continue
        name = m.get("Name") or m.get("name")
        if not isinstance(name, str) or not name:
            errors.append("podman machine inventory entry missing name")
            continue
        if name.startswith(("vibe-m5r69", "vibe-m5r68", "vibe-m5r67")):
            errors.append(f"historical VM listed: {name} (must not be reused/active)")
    return errors

def _common_errors(new_root, package_root, historical_root, ps_text, machines):
    errors = []
    if ps_text is None:
        errors.append("process inventory unavailable")
    else:
        errors += _historical_process_errors(ps_text)
    errors += _machine_errors(machines)
    new_root, package_root, historical_root = _canon(new_root), _canon(package_root), _canon(historical_root)
    if new_root == historical_root or historical_root in new_root.parents or new_root in historical_root.parents:
        errors.append("new root overlaps historical root")
    if package_root in new_root.parents or new_root in package_root.parents:
        errors.append("new root overlaps package")
    if (package_root / "state.db").exists():
        errors.append("package contains a live state.db")
    return errors

def check_pre_init(new_root, package_root, historical_root, ps_text="", machines=None, new_campaign=CAMPAIGN):
    errors = []
    if new_campaign in HISTORICAL_CAMPAIGNS or new_campaign != CAMPAIGN:
        errors.append("campaign ID is historical or not the frozen T20 ID")
    errors += _common_errors(new_root, package_root, historical_root, ps_text, machines)
    new_root = Path(new_root)
    if new_root.exists() and (not new_root.is_dir() or any(new_root.iterdir())):
        errors.append("new root is not fresh/empty or is not a directory")
    if new_root.is_symlink():
        errors.append("new root must not be a symlink")
    return errors

def check_static(new_root, package_root, historical_root, ps_text="", machines=None, new_campaign=CAMPAIGN):
    return check_pre_init(new_root, package_root, historical_root, ps_text, machines, new_campaign)

def check_pre_slot(root, package_root, historical_root, campaign_id, expected_protocol_sha, expected_order_sha, db_identity, ps_text="", machines=None, slot=None):
    """Verify an initialized current-campaign root before admitting a slot."""
    errors = []
    root = _canon(root)
    package_root = _canon(package_root)
    historical_root = _canon(historical_root)
    if campaign_id in HISTORICAL_CAMPAIGNS or campaign_id != CAMPAIGN:
        errors.append("campaign ID invalid/historical")
    errors += _common_errors(root, package_root, historical_root, ps_text, machines)
    try:
        st = os.lstat(root)
        if not stat.S_ISDIR(st.st_mode) or stat.S_ISLNK(st.st_mode):
            errors.append("pre-slot root not a real directory")
        if st.st_mode & 0o077:
            errors.append("pre-slot root permissions too broad")
    except FileNotFoundError:
        errors.append("pre-slot root missing")
        return errors
    db = root / "state.db"
    if not db.is_file() or db.is_symlink():
        errors.append("pre-slot state.db missing or symlink")
        return errors
    try:
        st = os.lstat(db)
        if db_identity and (st.st_dev, st.st_ino) != tuple(db_identity):
            errors.append("pre-slot state.db replaced/changed identity")
    except FileNotFoundError:
        errors.append("pre-slot state.db disappeared")
        return errors
    order = root / "order.csv"
    if not order.is_file() or order.is_symlink():
        errors.append("pre-slot order.csv missing/symlink")
    else:
        h = hashlib.sha256(order.read_bytes()).hexdigest()
        if h != expected_order_sha:
            errors.append("pre-slot run order digest mismatch")
    if not root.joinpath("logs").is_dir():
        errors.append("pre-slot logs directory missing")
    try:
        con = sqlite3.connect(f"file:{db}?mode=ro", uri=True, timeout=10)
        con.row_factory = sqlite3.Row
        try:
            camp = con.execute("select id,protocol_sha256,status,global_cap_usd,per_run_cap_usd from campaigns where id=?", (campaign_id,)).fetchone()
            if camp is None:
                errors.append("pre-slot campaign identity missing in state.db")
            else:
                if camp["protocol_sha256"] != expected_protocol_sha:
                    errors.append("pre-slot campaign protocol digest mismatch")
                if camp["status"] != "open":
                    errors.append(f"pre-slot campaign not open: {camp['status']!r}")
                if abs(camp["global_cap_usd"] - 5.0) > 1e-9 or abs(camp["per_run_cap_usd"] - 1.0) > 1e-9:
                    errors.append("pre-slot campaign caps mismatch")
            rows = list(con.execute("select slot,project,repetition,arm,status,run_id from campaign_runs where campaign_id=? order by slot", (campaign_id,)))
            got = [(int(r["slot"]), r["project"], int(r["repetition"]), r["arm"]) for r in rows]
            if got != EXPECTED_SLOTS:
                errors.append("pre-slot campaign order mismatch")
            if slot is not None:
                target = [r for r in rows if int(r["slot"]) == int(slot)]
                if len(target) != 1 or target[0]["status"] != "pending" or target[0]["run_id"] not in (None, ""):
                    errors.append(f"pre-slot {slot} not pending/fresh")
            qp = con.execute("select ttl_seconds,min_free_percent from campaign_provider_quota_policy where campaign_id=?", (campaign_id,)).fetchone()
            if qp is None or int(qp["ttl_seconds"]) != 900 or int(qp["min_free_percent"]) != 10:
                errors.append("pre-slot mandatory quota policy missing/mismatched")
        finally:
            con.close()
    except sqlite3.Error as exc:
        errors.append(f"pre-slot state.db unreadable: {exc}")
    return errors

def check_r69_preserved(r69_db_path):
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
        finally:
            con.close()
    except sqlite3.Error as exc:
        errors.append(f"R69 database unreadable: {exc}")
    return errors
