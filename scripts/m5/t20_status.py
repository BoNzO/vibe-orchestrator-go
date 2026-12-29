#!/usr/bin/env python3
"""Read-only T20 campaign observability from existing SQLite DB/logs.
No provider call. Shows slot/project/task/attempt/phase/gate/accounting/quota/
incidents/pending intents/disk/time/deadline/stop reason from existing tables."""
import argparse, json, os, shutil, sqlite3, time
from pathlib import Path

def status(db_path, campaign, log_path=None):
    out = {"campaign": campaign, "db": str(db_path), "slots": [], "accounting": {}, "quota": None,
           "incidents": 0, "pending_intents": 0, "disk_free_bytes": shutil.disk_usage(Path(db_path).parent).free,
           "observed_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "stop_reason": None}
    if not Path(db_path).exists():
        out["stop_reason"] = "state_db_absent"
        return out
    con = sqlite3.connect(db_path, timeout=10)
    con.row_factory = sqlite3.Row
    try:
        c = con.execute("select status,deadline_at,global_cap_usd,per_run_cap_usd from campaigns where id=?", (campaign,)).fetchone()
        if not c:
            out["stop_reason"] = "campaign_absent"
            return out
        out["campaign_status"] = c["status"]
        out["deadline_at"] = c["deadline_at"]
        out["global_cap_usd"] = c["global_cap_usd"]
        out["per_run_cap_usd"] = c["per_run_cap_usd"]
        for r in con.execute("select slot,project,status,run_id,started_at,stopped_at from campaign_runs where campaign_id=? order by slot", (campaign,)):
            slot = dict(r)
            rid = slot.get("run_id") or ""
            slot["tasks"] = []
            if rid:
                try:
                    for t in con.execute("select id,status from tasks where run_id=? order by seq", (rid,)):
                        slot["tasks"].append(dict(t))
                except sqlite3.Error:
                    pass
                try:
                    row = con.execute("select id,status from attempts where run_id=? order by rowid desc limit 1", (rid,)).fetchone()
                    slot["latest_attempt"] = dict(row) if row else None
                except sqlite3.Error:
                    slot["latest_attempt"] = None
            out["slots"].append(slot)
        rows = con.execute("select state,count(*) n,coalesce(sum(case when state='observed' and cost_usd is not null then cost_usd else reserved_cost_usd end),0) exposure from campaign_calls where campaign_id=? group by state", (campaign,)).fetchall()
        acc = {r["state"]: {"calls": r["n"], "usd": r["exposure"]} for r in rows}
        out["accounting"] = acc
        out["unknown_calls"] = acc.get("unknown", {}).get("calls", 0)
        out["expected_calls"] = acc.get("expected", {}).get("calls", 0)
        out["observed_calls"] = acc.get("observed", {}).get("calls", 0)
        out["reserved_usd"] = sum(v["usd"] for k, v in acc.items() if k in ("expected", "unknown"))
        out["observed_cost_usd"] = acc.get("observed", {}).get("usd", 0)
        out["budget_remaining_usd"] = max(0.0, (c["global_cap_usd"] or 0) - out["observed_cost_usd"] - out["reserved_usd"])
        try:
            q = con.execute("select observed_at,status,reason,min_free_percent,ttl_seconds from campaign_provider_quota_checks where campaign_id=? order by id desc limit 1", (campaign,)).fetchone()
            out["quota"] = dict(q) if q else {"status": "quota_unknown", "reason": "no observation"}
        except sqlite3.Error:
            out["quota"] = {"status": "unavailable"}
        try:
            out["incidents"] = con.execute("select count(*) from execution_incidents where status='open'").fetchone()[0]
        except sqlite3.Error:
            pass
        try:
            out["pending_intents"] = con.execute("select count(*) from execution_intents where phase<>'settled' and run_id in (select run_id from campaign_runs where campaign_id=?)", (campaign,)).fetchone()[0]
        except sqlite3.Error:
            pass
        for key in ("unknown_calls", "expected_calls", "incidents", "pending_intents"):
            if int(out.get(key, 0) or 0) > 0:
                out["stop_reason"] = key
        if out["stop_reason"] is None and out["quota"] and out["quota"].get("status") != "quota_available":
            out["stop_reason"] = "quota_" + str(out["quota"].get("status"))
    finally:
        con.close()
    if log_path and Path(log_path).is_file():
        tail = Path(log_path).read_text(errors="replace").splitlines()[-20:]
        for line in reversed(tail):
            if "stop" in line.lower() or "fail" in line.lower():
                out["stop_reason"] = out["stop_reason"] or line.strip()
                break
    return out

if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--db", required=True)
    ap.add_argument("--campaign", default="m5-t20-diagnostic-r22")
    ap.add_argument("--log", default="")
    a = ap.parse_args()
    print(json.dumps(status(a.db, a.campaign, a.log), indent=2, sort_keys=True))
