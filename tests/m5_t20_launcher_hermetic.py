#!/usr/bin/env python3
"""Hermetic tests for the T20 session-independent launcher and monitor."""
import hashlib, importlib.util, json, os, signal, sqlite3, stat, subprocess, sys, tempfile, time
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]
LAUNCHER = ROOT / "scripts/m5/t20_launcher.py"
RUNNER = ROOT / "scripts/m5/run_t20_diagnostic.py"

def sha(p):
    return hashlib.sha256(Path(p).read_bytes()).hexdigest()

def run(cmd, **kw):
    return subprocess.run([sys.executable, str(LAUNCHER), *cmd], capture_output=True, text=True, timeout=kw.pop("timeout", 30), **kw)

def fake_launchctl(td):
    log = Path(td) / "launchctl.log"
    fake = Path(td) / "launchctl"
    fake.write_text(f'''#!/bin/sh
echo "$@" >> "{log}"
exit 0
''')
    fake.chmod(0o755)
    return fake, log

def make_state(td, state="running", exit_code=None):
    sd = Path(td) / "state"; sd.mkdir(parents=True, exist_ok=True)
    doc = {"schema_version": 1, "state": state, "label": "test.job", "wrapper_pid": os.getpid(),
           "child_pid": 99999999, "started_at_utc": "2026-12-27T00:00:00+00:00",
           "last_update_utc": "2026-12-27T00:00:01+00:00", "exit_code": exit_code,
           "log_path": str(Path(td) / "job.log"), "lock_path": str(Path(td) / "job.lock")}
    if state in ("completed", "failed"):
        doc["finished_at_utc"] = "2026-12-27T00:00:02+00:00"
    (sd / "launcher-status.json").write_text(json.dumps(doc, indent=2, sort_keys=True) + "\n")
    lock = Path(td) / "job.lock"
    if not lock.exists():
        lock.write_text(json.dumps({"campaign_id": "m5-t20-diagnostic-r4", "attempt_id": "att-test"}, sort_keys=True) + "\n")
        lock.chmod(0o600)
    return sd

def make_db(path):
    con = sqlite3.connect(path)
    con.executescript('''
    CREATE TABLE campaigns(id TEXT PRIMARY KEY, protocol_sha256 TEXT, global_cap_usd REAL, per_run_cap_usd REAL, deadline_at TEXT, status TEXT, created_at TEXT);
    CREATE TABLE campaign_runs(campaign_id TEXT, slot INTEGER, block TEXT, project TEXT, repetition INTEGER, position INTEGER, arm TEXT, run_id TEXT, status TEXT, started_at TEXT, stopped_at TEXT);
    CREATE TABLE tasks(id TEXT PRIMARY KEY, run_id TEXT, plan_version_id TEXT, seq INTEGER, title TEXT, description TEXT, status TEXT, requirement_ids TEXT, expected_files TEXT, verification TEXT, acceptance_criteria TEXT, attempt_count INTEGER, created_at TEXT, updated_at TEXT);
    CREATE TABLE attempts(id TEXT PRIMARY KEY, run_id TEXT, task_id TEXT, n INTEGER, status TEXT, exit_code INTEGER, started_at TEXT, ended_at TEXT);
    CREATE TABLE campaign_calls(campaign_id TEXT, run_id TEXT, call_id TEXT, arm TEXT, model TEXT, state TEXT, reserved_cost_usd REAL, cost_usd REAL, cost_provenance TEXT, input_tokens INTEGER, output_tokens INTEGER, allowance_usd REAL, billing_source TEXT, created_at TEXT, updated_at TEXT);
    CREATE TABLE campaign_provider_quota_checks(campaign_id TEXT, observed_at TEXT, status TEXT, reason TEXT, min_free_percent INTEGER, ttl_seconds INTEGER);
    CREATE TABLE execution_incidents(id TEXT, status TEXT);
    CREATE TABLE execution_intents(id TEXT PRIMARY KEY, run_id TEXT, phase TEXT);
    CREATE TABLE reviews(id TEXT PRIMARY KEY, run_id TEXT, task_id TEXT, reviewer TEXT, verdict TEXT);
    CREATE TABLE verification_manifests(id TEXT PRIMARY KEY, run_id TEXT, task_id TEXT, status TEXT);
    INSERT INTO campaigns VALUES('m5-t20-diagnostic-r4','x',5.0,1.0,'2030-01-01T00:00:00Z','open','2026-01-01T00:00:00Z');
    INSERT INTO campaign_runs VALUES('m5-t20-diagnostic-r4',1,'P1-R1','P1',1,1,'C','t20-s01-p1-r1-c','running','2026-01-01T00:00:00Z','');
    INSERT INTO tasks VALUES('task1','t20-s01-p1-r1-c','pv',0,'T','D','verifying','[]','[]','[]','[]',1,'now','now');
    INSERT INTO attempts VALUES('att1','t20-s01-p1-r1-c','task1',1,'running',NULL,'2026-01-01T00:00:01Z','');
    INSERT INTO campaign_calls VALUES('m5-t20-diagnostic-r4','t20-s01-p1-r1-c','c1','C','m','observed',0.1,0.05,'measured',1,1,0.03,'go','now','now');
    INSERT INTO campaign_provider_quota_checks VALUES('m5-t20-diagnostic-r4','2026-01-01T00:00:00Z','quota_available','ok',10,900);
    ''')
    con.commit(); con.close()

def test_main():
    failures = []
    def check(name, cond, detail=""):
        if not cond: failures.append(f"{name}: {detail}")
    if not LAUNCHER.is_file():
        print("T20_LAUNCHER_HERMETIC_TESTS_FAIL")
        print("missing launcher: scripts/m5/t20_launcher.py")
        return 1
    with tempfile.TemporaryDirectory() as td:
        td = Path(td)
        fake, fakelog = fake_launchctl(td)
        # 1. start canary via fake launchd: lock atomic 0600, plist properties, short return
        sd = td / "s1"; lock = td / "s1.lock"; hb = td / "s1.heartbeat.json"
        r = run(["start", "--state-dir", str(sd), "--lock", str(lock), "--campaign-id", "canary-r4",
                 "--label", "com.vibe.t20.test.s1", "--canary-seconds", "2", "--heartbeat-file", str(hb),
                 "--heartbeat-interval", "0.2", "--launchctl", str(fake), "--ready-timeout", "0.2"])
        check("start_exit", r.returncode == 0, r.stdout + r.stderr)
        check("lock_exists", lock.is_file(), str(lock))
        if lock.is_file():
            check("lock_mode", stat.S_IMODE(lock.stat().st_mode) == 0o600, oct(stat.S_IMODE(lock.stat().st_mode)))
            meta = json.loads(lock.read_text())
            for k in ("timestamp_utc", "pid", "campaign_id", "attempt_id", "package_manifest_digest", "owner_go_digest"):
                check("lock_field_"+k, k in meta, str(meta))
        plist = sd / "launchd.plist"
        check("plist_exists", plist.is_file(), str(plist))
        if plist.is_file():
            txt = plist.read_text()
            check("plist_keepalive_false", "<key>KeepAlive</key>\n\t<false/>" in txt or "<key>KeepAlive</key><false/>" in txt, txt[:500])
            check("plist_no_interval", "StartInterval" not in txt and "StartCalendarInterval" not in txt)
            check("plist_abs_program", str(LAUNCHER) in txt)
            check("plist_not_launchagents", "Library/LaunchAgents" not in txt)
            check("plist_no_secret", "provider.key" not in txt and "sk-" not in txt)
            check("plist_not_background_qos", "<key>ProcessType</key>" not in txt and "Background" not in txt, txt[:800])
        calls_before = len(fakelog.read_text().splitlines()) if fakelog.is_file() else 0
        check("launchctl_called_once", calls_before == 1, str(calls_before))
        # 2. duplicate concurrent request rejected, no second launchd call
        r2 = run(["start", "--state-dir", str(td/"s1b"), "--lock", str(lock), "--campaign-id", "canary-r4",
                  "--label", "com.vibe.t20.test.s1b", "--canary-seconds", "2", "--heartbeat-file", str(td/"s1b.hb"),
                  "--heartbeat-interval", "0.2", "--launchctl", str(fake), "--ready-timeout", "0.2"])
        check("duplicate_rejected", r2.returncode != 0 and "lock" in (r2.stdout + r2.stderr).lower(), r2.stdout + r2.stderr)
        calls_after = len(fakelog.read_text().splitlines()) if fakelog.is_file() else 0
        check("duplicate_no_second_launch", calls_after == calls_before, f"{calls_before}->{calls_after}")
        check("lock_not_deleted", lock.is_file())
        # 3. production validations refuse before lock/launchd: missing GO, invalid GO, altered package, initialized root
        for name, go_setup, pkg_setup, root_setup in [
            ("missing_go", None, None, None),
            ("invalid_go", "invalid", None, None),
            ("altered_package", "invalid", "altered", None),
            ("initialized_root", "invalid", "altered", "nonempty"),
        ]:
            st = td / f"neg-{name}"; lk = td / f"neg-{name}.lock"; root = td / f"neg-{name}-root"
            go = td / f"neg-{name}-go.json"
            pkg = td / "fake-package"; pkg.mkdir(exist_ok=True)
            if go_setup == "invalid": go.write_text("{bad json")
            if pkg_setup == "altered": (pkg/"package-manifest.json").write_text('{"campaign_id":"wrong"}\n')
            if root_setup == "nonempty":
                root.mkdir(); (root/"state.db").write_text("already initialized")
            cmd = ["start", "--state-dir", str(st), "--lock", str(lk), "--campaign-id", "m5-t20-diagnostic-r4",
                   "--runner", str(RUNNER), "--package", str(pkg), "--root", str(root),
                   "--owner-go-record", str(go), "--launchctl", str(fake), "--ready-timeout", "0.2"]
            rr = run(cmd)
            check("neg_"+name+"_rejected", rr.returncode != 0, rr.stdout + rr.stderr)
            check("neg_"+name+"_no_lock", not lk.exists(), str(lk))
        # 4. pre-existing lock refusal
        lkpre = td / "pre.lock"; lkpre.write_text("{}"); lkpre.chmod(0o600)
        rr = run(["start", "--state-dir", str(td/"s-pre"), "--lock", str(lkpre), "--campaign-id", "canary-r4",
                  "--label", "com.vibe.t20.test.pre", "--canary-seconds", "1", "--heartbeat-file", str(td/"pre.hb"),
                  "--launchctl", str(fake), "--ready-timeout", "0.2"])
        check("preexisting_lock_rejected", rr.returncode != 0, rr.stdout + rr.stderr)
        # 5. wrapper exit nonzero + partial output + lock preserved
        sd2 = td / "s2"; lk2 = td / "s2.lock"; lk2.write_text('{"campaign_id":"canary-r4"}\n'); lk2.chmod(0o600)
        log2 = td / "s2.log"; done2 = td / "s2.done.json"
        r3 = subprocess.run([sys.executable, str(LAUNCHER), "run-supervised", "--state-dir", str(sd2), "--lock", str(lk2),
                             "--label", "com.vibe.t20.test.s2", "--uid", str(os.getuid()), "--log-file", str(log2),
                             "--result-file", str(done2), "--workdir", str(td), "--no-caffeinate", "--",
                             "/bin/sh", "-c", "printf partial-output; exit 7"], capture_output=True, text=True, timeout=20)
        st2 = json.loads((sd2/"launcher-status.json").read_text())
        check("wrapper_exit_nonzero", st2.get("exit_code") == 7 and st2.get("state") == "failed", str(st2))
        check("wrapper_partial_output", log2.is_file() and "partial-output" in log2.read_text(), log2.read_text() if log2.is_file() else "")
        check("wrapper_lock_preserved", lk2.is_file())
        check("wrapper_result_file", done2.is_file() and json.loads(done2.read_text()).get("exit_code") == 7)
        # 6. SIGTERM to wrapper forwards, exits nonzero, lock preserved, no child left
        sd3 = td / "s3"; lk3 = td / "s3.lock"; lk3.write_text('{"campaign_id":"canary-r4"}\n'); lk3.chmod(0o600)
        log3 = td / "s3.log"
        wp = subprocess.Popen([sys.executable, str(LAUNCHER), "run-supervised", "--state-dir", str(sd3), "--lock", str(lk3),
                               "--label", "com.vibe.t20.test.s3", "--uid", str(os.getuid()), "--log-file", str(log3),
                               "--workdir", str(td), "--no-caffeinate", "--",
                               sys.executable, "-u", "-c", "import time,sys; print('child-start',flush=True); time.sleep(30)"],
                              stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        status_ok = False
        for _ in range(50):
            try:
                sdoc = json.loads((sd3/"launcher-status.json").read_text())
                if sdoc.get("state") == "running" and sdoc.get("child_pid"):
                    status_ok = True; break
            except Exception: pass
            time.sleep(0.1)
        wp.send_signal(signal.SIGTERM)
        try: wp.wait(timeout=10)
        except subprocess.TimeoutExpired: wp.kill(); failures.append("wrapper_sigterm_hung")
        st3 = json.loads((sd3/"launcher-status.json").read_text())
        check("sigterm_status", status_ok and st3.get("state") == "failed" and st3.get("signal_received") == "SIGTERM" and st3.get("exit_code") != 0, str(st3))
        check("sigterm_lock_preserved", lk3.is_file())
        # 7. monitor read-only, independent, no mutation; completed without final evidence not verified
        db = td / "state.db"; make_db(db)
        sd4 = make_state(td)
        before = sha(db), sha(sd4/"launcher-status.json")
        rr = run(["status", "--state-dir", str(sd4), "--db", str(db), "--campaign", "m5-t20-diagnostic-r4", "--vm-prefix", "nonexistent-prefix-"])
        check("status_exit", rr.returncode == 0, rr.stdout + rr.stderr)
        try: mon = json.loads(rr.stdout)
        except Exception: mon = {}
        check("status_fields", mon.get("launcher", {}).get("state") == "running" and mon.get("campaign_status") == "open" and mon.get("observed_calls") == 1 and mon.get("deadline_remaining_seconds") is not None, str(mon)[:1000])
        check("status_readonly_hash", (sha(db), sha(sd4/"launcher-status.json")) == before)
        # completed process without final evidence is not verified completed
        sd5 = make_state(td/ "s5", state="completed", exit_code=0)
        rr = run(["status", "--state-dir", str(sd5), "--db", str(db), "--campaign", "m5-t20-diagnostic-r4", "--vm-prefix", "nonexistent-prefix-"])
        mon5 = json.loads(rr.stdout or "{}")
        check("completed_without_evidence_rejected", mon5.get("completion_verified") is False and mon5.get("effective_state") != "completed", str(mon5)[:600])
        # 8. state unreadable/corrupt DB reported explicitly
        bad = td / "bad-state"; bad.mkdir()
        rr = run(["status", "--state-dir", str(bad), "--db", str(db), "--campaign", "m5-t20-diagnostic-r4", "--vm-prefix", "nonexistent-prefix-"])
        try: mb = json.loads(rr.stdout)
        except Exception: mb = {}
        check("status_missing_explicit", rr.returncode != 0 and mb.get("state_read_error"), rr.stdout + rr.stderr)
        corrupt = td / "corrupt.db"; corrupt.write_bytes(b"not sqlite")
        sd6 = make_state(td/"s6")
        rr = run(["status", "--state-dir", str(sd6), "--db", str(corrupt), "--campaign", "m5-t20-diagnostic-r4", "--vm-prefix", "nonexistent-prefix-"])
        try: mc = json.loads(rr.stdout)
        except Exception: mc = {}
        check("status_corrupt_explicit", rr.returncode != 0 and mc.get("state_read_error"), rr.stdout + rr.stderr)
        # 9. deadline expired helper refuses (existing frozen coordinator deadline behavior)
        rmod_spec = importlib.util.spec_from_file_location("t20r_deadline", RUNNER)
        rm = importlib.util.module_from_spec(rmod_spec); rmod_spec.loader.exec_module(rm)
        try:
            rm.arm_c_timeout_seconds("2020-01-01T00:00:00Z")
            check("deadline_expired_rejected", False, "past deadline accepted")
        except RuntimeError as exc:
            check("deadline_expired_rejected", "expired" in str(exc), str(exc))
        # 10. no auto restart timer/keepalive fields in plist source generated again
        plist_txt = plist.read_text() if plist.is_file() else ""
        check("no_auto_restart_settings", "KeepAlive" in plist_txt and ("<false/>" in plist_txt) and "StartInterval" not in plist_txt and "StartCalendarInterval" not in plist_txt)
    if failures:
        print("T20_LAUNCHER_HERMETIC_TESTS_FAIL")
        for f in failures:
            print("-", f)
        return 1
    print("T20_LAUNCHER_HERMETIC_TESTS_OK")
    return 0

if __name__ == "__main__":
    sys.exit(test_main())
