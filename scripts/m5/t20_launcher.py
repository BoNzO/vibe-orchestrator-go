#!/usr/bin/env python3
"""Session-independent T20 launcher, supervised wrapper and read-only monitor.

The start command is short-lived and asks macOS launchd (user GUI domain) to
supervise the campaign wrapper. The launchd job lives in a temporary per-attempt
state directory (never ~/Library/LaunchAgents), has RunAtLoad=true with
KeepAlive=false, no timers, no restart and no automatic login/reboot start.
The wrapper runs caffeinate around the frozen T20 runner, streams output to a
persistent file (no pipes), records heartbeat/exit status atomically, preserves
the single-use lock on success/failure/interruption and never deletes it.
"""
import argparse, datetime, errno, hashlib, importlib.util, json, os, plistlib, shutil
import signal, sqlite3, subprocess, sys, time
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
SCRIPTS = REPO / "scripts/m5"
DEFAULT_RUNNER = SCRIPTS / "run_t20_diagnostic.py"
LAUNCHCTL = "/bin/launchctl"
CAFFEINATE = "/usr/bin/caffeinate"
LAUNCHER_VERSION = 1
DEFAULT_PATH = "/opt/homebrew/bin:/opt/homebrew/sbin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"

def utc_now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()

def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()

def atomic_write_json(path, doc):
    path = Path(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    tmp = path.with_name(path.name + f".tmp.{os.getpid()}")
    data = (json.dumps(doc, indent=2, sort_keys=True) + "\n").encode()
    fd = os.open(str(tmp), os.O_CREAT | os.O_WRONLY | os.O_TRUNC, 0o600)
    try:
        os.write(fd, data)
        os.fsync(fd)
    finally:
        os.close(fd)
    os.replace(tmp, path)
    os.chmod(path, 0o600)

def read_json(path):
    try:
        return json.loads(Path(path).read_text())
    except Exception:
        return None

def acquire_lock(lock_path, metadata):
    lock_path = Path(lock_path)
    lock_path.parent.mkdir(parents=True, exist_ok=True)
    try:
        fd = os.open(str(lock_path), os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    except FileExistsError:
        raise RuntimeError(f"lock already exists (single-use attempt consumed or concurrent request): {lock_path}")
    try:
        data = (json.dumps(metadata, indent=2, sort_keys=True) + "\n").encode()
        os.write(fd, data)
        os.fsync(fd)
    finally:
        os.close(fd)
    os.chmod(lock_path, 0o600)

def minimal_env():
    env = {
        "PATH": DEFAULT_PATH,
        "HOME": str(Path.home()),
        "USER": os.environ.get("USER", ""),
        "LOGNAME": os.environ.get("LOGNAME", os.environ.get("USER", "")),
        "LANG": "C.UTF-8",
        "LC_ALL": "C.UTF-8",
        "PYTHONUNBUFFERED": "1",
        "GOTOOLCHAIN": "go1.27.5",
    }
    tmpdir = os.environ.get("TMPDIR")
    if tmpdir:
        env["TMPDIR"] = tmpdir
    return {k: v for k, v in env.items() if v != ""}

def load_runner_module(runner_path):
    runner_path = Path(runner_path).resolve()
    spec = importlib.util.spec_from_file_location("t20_runner_for_launcher", runner_path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module

def validate_production_request(args):
    runner = Path(args.runner)
    package = Path(args.package)
    go = Path(args.owner_go_record)
    root = Path(args.root)
    for name, p in (("runner", runner), ("package", package), ("owner-go-record", go)):
        if not p.exists():
            raise RuntimeError(f"{name} missing: {p}")
        if not p.is_absolute():
            raise RuntimeError(f"{name} must be an absolute path: {p}")
    if not root.is_absolute():
        raise RuntimeError(f"root must be an absolute path: {root}")
    if root.exists():
        if not root.is_dir():
            raise RuntimeError(f"root exists and is not a directory: {root}")
        try:
            if any(root.iterdir()):
                raise RuntimeError(f"campaign root already exists/non-empty (already initialized or concurrent): {root}")
        except PermissionError as exc:
            raise RuntimeError(f"campaign root unreadable: {exc}")
    # Validate owner GO + package/offline integrity before any lock/launch effect.
    try:
        raw = go.read_text()
        json.loads(raw)
    except Exception as exc:
        raise RuntimeError(f"owner GO invalid JSON: {exc}")
    try:
        mod = load_runner_module(runner)
        doc, errors = mod.load_owner_go(str(go), str(package), repo=mod.REPO)
        if errors:
            raise RuntimeError("owner GO rejected: " + "; ".join(errors))
        offline_errors = mod.validate_offline(str(package), repo=mod.REPO)
        if offline_errors:
            raise RuntimeError("package offline validation failed: " + "; ".join(offline_errors))
        # Run after integrity validation, before consuming the single-use lock.
        env = minimal_env()
        if not shutil.which("krunkit", path=env["PATH"]):
            raise RuntimeError("VM preflight: krunkit unavailable on launcher PATH")
        machines, error = mod.t20_vm_lifecycle.host_preflight(
            lambda cmd: subprocess.run(cmd, env=env, capture_output=True, text=True, timeout=15))
        if error or machines is None:
            raise RuntimeError(f"VM preflight: {error or 'inventory unavailable'}")
        for machine in machines:
            if machine.get("VMType", "libkrun") == "libkrun" and (
                    machine.get("Running") or machine.get("Starting")):
                raise RuntimeError("VM preflight: vm_conflict; existing machine preserved")
        return doc
    except RuntimeError:
        raise
    except Exception as exc:
        raise RuntimeError(f"owner GO/package validation failed: {exc}")

def build_program_args(args):
    py = str(Path(args.python).resolve()) if args.python else sys.executable
    if args.canary_seconds is not None:
        cmd = [py, "-u", str(Path(__file__).resolve()), "canary-worker",
               "--seconds", str(args.canary_seconds),
               "--heartbeat-file", str(Path(args.heartbeat_file).resolve()),
               "--interval", str(args.heartbeat_interval),
               "--result-file", str(Path(args.state_dir) / "canary-result.json")]
    else:
        cmd = [py, "-u", str(Path(args.runner).resolve()), "--execute",
               "--owner-go-record", str(Path(args.owner_go_record).resolve()),
               "--root", str(Path(args.root).resolve()),
               "--package", str(Path(args.package).resolve())]
    if args.caffeinate:
        cmd = [args.caffeinate, "-dimsu"] + cmd
    return cmd

def write_plist(path, label, program_args, workdir, log_file, env, launchctl):
    # launchd stdout/stderr for the wrapper itself; child output goes to log_file.
    doc = {
        "Label": label,
        "ProgramArguments": program_args,
        "WorkingDirectory": str(workdir),
        "EnvironmentVariables": env,
        "RunAtLoad": True,
        "KeepAlive": False,
        # No ProcessType=Background: launchd then applies background QoS/I/O
        # throttling to the wrapper, guest controller and Podman VM, making
        # verifier checks several times slower. Default Standard QoS keeps the
        # approved 600 s check timeout and fail-closed quarantine unchanged.
        "StandardOutPath": str(log_file) + ".launchd.log",
        "StandardErrorPath": str(log_file) + ".launchd.log",
    }
    path = Path(path)
    raw = plistlib.dumps(doc, fmt=plistlib.FMT_XML, sort_keys=True)
    path.write_bytes(raw)
    os.chmod(path, 0o600)

def cmd_start(args):
    state_dir = Path(args.state_dir).resolve()
    lock_path = Path(args.lock).resolve()
    campaign = args.campaign_id
    if not campaign:
        raise RuntimeError("--campaign-id is required")
    if args.canary_seconds is None:
        validate_production_request(args)
    else:
        if not args.heartbeat_file:
            raise RuntimeError("--heartbeat-file is required for canary mode")
    if state_dir.exists() and any(state_dir.iterdir()):
        raise RuntimeError(f"launcher state dir already exists/non-empty: {state_dir}")
    go_digest = sha256_file(args.owner_go_record) if args.owner_go_record and Path(args.owner_go_record).is_file() else ""
    pkg_manifest = Path(args.package) / "package-manifest.json" if args.package else None
    pkg_digest = sha256_file(pkg_manifest) if pkg_manifest and pkg_manifest.is_file() else ""
    timestamp = utc_now()
    attempt_id = args.attempt_id or f"{campaign}-{timestamp.replace(':', '').replace('-', '').replace('+', '')}-{os.getpid()}"
    label = args.label or f"com.vibe.t20.{campaign}.{attempt_id}".replace(" ", "_").replace("/", "_")
    phase = "canary" if args.canary_seconds is not None else "production"
    metadata = {
        "campaign_id": campaign,
        "attempt_id": attempt_id,
        "mode": phase,
        "pid": os.getpid(),
        "timestamp_utc": timestamp,
        "owner_go_digest": go_digest,
        "package_manifest_digest": pkg_digest,
        "launcher_sha256": sha256_file(Path(__file__).resolve()),
        "runner_sha256": sha256_file(args.runner) if args.runner and Path(args.runner).is_file() else "",
        "root": str(Path(args.root).resolve()) if args.root else "",
        "state_dir": str(state_dir),
        "label": label,
    }
    acquire_lock(lock_path, metadata)
    # From here on the lock is consumed and never deleted, even on error.
    state_dir.mkdir(parents=True, mode=0o700, exist_ok=True)
    os.chmod(state_dir, 0o700)
    log_file = state_dir / (args.log_file_name or "runner.log")
    result_file = state_dir / "runner-result-launcher.json"
    program_args = build_program_args(args)
    workdir = Path(args.workdir).resolve() if args.workdir else REPO.resolve()
    launchctl = str(Path(args.launchctl).resolve()) if args.launchctl else LAUNCHCTL
    if not Path(launchctl).exists():
        raise RuntimeError(f"launchctl missing: {launchctl}")
    wrapper_args = [sys.executable, "-u", str(Path(__file__).resolve()), "run-supervised",
                    "--state-dir", str(state_dir), "--lock", str(lock_path), "--label", label,
                    "--uid", str(os.getuid()), "--log-file", str(log_file), "--result-file", str(result_file),
                    "--workdir", str(workdir), "--launchctl", launchctl, "--"] + program_args
    # The wrapper gets its own minimal entry; launchd supplies environment.
    plist_path = state_dir / "launchd.plist"
    env = minimal_env()
    write_plist(plist_path, label, wrapper_args, workdir, log_file, env, launchctl)
    initial = {
        "schema_version": LAUNCHER_VERSION, "state": "launch_requested", "mode": phase,
        "campaign_id": campaign, "attempt_id": attempt_id, "label": label,
        "lock_path": str(lock_path), "state_dir": str(state_dir),
        "root": str(Path(args.root).resolve()) if args.root else "",
        "log_path": str(log_file), "result_file": str(result_file), "plist_path": str(plist_path),
        "created_at_utc": timestamp, "last_update_utc": timestamp,
        "requesting_pid": os.getpid(), "wrapper_pid": None, "child_pid": None,
        "exit_code": None, "signal_received": "", "reason": "",
    }
    atomic_write_json(state_dir / "launcher-status.json", initial)
    uid = os.getuid()
    domain = f"gui/{uid}"
    rc = subprocess.run([launchctl, "bootstrap", domain, str(plist_path)], capture_output=True, text=True, timeout=30)
    boot_ok = rc.returncode == 0
    if boot_ok and args.ready_timeout > 0:
        deadline = time.monotonic() + args.ready_timeout
        while time.monotonic() < deadline:
            cur = read_json(state_dir / "launcher-status.json") or {}
            if cur.get("state") in ("running", "completed", "failed"):
                break
            time.sleep(0.1)
    final = read_json(state_dir / "launcher-status.json") or initial
    out = {
        "schema_version": LAUNCHER_VERSION, "started": boot_ok, "label": label,
        "campaign_id": campaign, "attempt_id": attempt_id, "lock_path": str(lock_path),
        "state_dir": str(state_dir), "plist_path": str(plist_path), "log_path": str(log_file),
        "status_path": str(state_dir / "launcher-status.json"), "launcher_state": final.get("state"),
        "wrapper_pid": final.get("wrapper_pid"), "child_pid": final.get("child_pid"),
        "bootstrap_exit": rc.returncode, "bootstrap_stderr": (rc.stderr or "").strip()[:500],
    }
    if not boot_ok:
        initial.update({"state": "failed", "reason": "launchctl_bootstrap_failed", "exit_code": rc.returncode,
                        "last_update_utc": utc_now(), "bootstrap_stderr": (rc.stderr or "").strip()[:500]})
        atomic_write_json(state_dir / "launcher-status.json", initial)
        print(json.dumps(out, indent=2, sort_keys=True))
        return 1
    print(json.dumps(out, indent=2, sort_keys=True))
    return 0

def _signal_name(signum):
    try:
        return signal.Signals(signum).name
    except Exception:
        return str(signum)

def cmd_run_supervised(args, child_cmd):
    if not child_cmd:
        raise RuntimeError("run-supervised requires a command after --")
    state_dir = Path(args.state_dir).resolve()
    state_dir.mkdir(parents=True, mode=0o700, exist_ok=True)
    os.chmod(state_dir, 0o700)
    log_file = Path(args.log_file).resolve()
    log_file.parent.mkdir(parents=True, exist_ok=True)
    status_path = state_dir / "launcher-status.json"
    existing = read_json(status_path) or {}
    lock_doc = read_json(args.lock) or {}
    status = {
        "schema_version": LAUNCHER_VERSION, "state": "starting", "mode": existing.get("mode", lock_doc.get("mode", "production")),
        "campaign_id": existing.get("campaign_id", lock_doc.get("campaign_id", "")),
        "attempt_id": existing.get("attempt_id", lock_doc.get("attempt_id", "")),
        "label": args.label, "wrapper_pid": os.getpid(), "child_pid": None,
        "lock_path": str(Path(args.lock).resolve()), "state_dir": str(state_dir),
        "root": existing.get("root", lock_doc.get("root", "")), "log_path": str(log_file),
        "result_file": str(Path(args.result_file).resolve()) if args.result_file else "",
        "started_at_utc": utc_now(), "last_update_utc": utc_now(),
        "exit_code": None, "signal_received": "", "reason": "", "child_argv": child_cmd,
        "plist_path": existing.get("plist_path", ""),
    }
    atomic_write_json(status_path, status)
    signals_seen = []
    proc = None
    def handler(signum, frame):
        signals_seen.append(signum)
        if proc is not None and proc.poll() is None:
            try:
                os.killpg(os.getpgid(proc.pid), signum)
            except Exception:
                try: proc.send_signal(signum)
                except Exception: pass
    old_handlers = {}
    for sig in (signal.SIGTERM, signal.SIGINT, signal.SIGHUP):
        try:
            old_handlers[sig] = signal.signal(sig, handler)
        except Exception:
            pass
    env = minimal_env()
    log_fd = None
    try:
        log_fd = os.open(str(log_file), os.O_CREAT | os.O_WRONLY | os.O_APPEND, 0o600)
        os.chmod(log_file, 0o600)
        proc = subprocess.Popen(child_cmd, cwd=str(Path(args.workdir).resolve()), env=env,
                                stdin=subprocess.DEVNULL, stdout=log_fd, stderr=subprocess.STDOUT,
                                close_fds=True, start_new_session=True)
        status.update({"state": "running", "child_pid": proc.pid, "last_update_utc": utc_now()})
        atomic_write_json(status_path, status)
        while proc.poll() is None:
            status["last_update_utc"] = utc_now()
            atomic_write_json(status_path, status)
            if signals_seen and proc.poll() is None:
                time.sleep(0.1)
                if proc.poll() is None:
                    try: os.killpg(os.getpgid(proc.pid), signal.SIGKILL)
                    except Exception: pass
            time.sleep(1.0)
        rc = proc.returncode
        status["exit_code"] = rc if rc is not None else 1
        status["finished_at_utc"] = utc_now()
        status["last_update_utc"] = status["finished_at_utc"]
        status["child_alive"] = False
        if signals_seen:
            status["signal_received"] = _signal_name(signals_seen[-1])
            status["state"] = "failed"
            status["reason"] = "terminated_by_signal"
            if not status["exit_code"]:
                status["exit_code"] = 128 + int(signals_seen[-1])
        elif rc == 0:
            status["state"] = "completed"
            status["reason"] = "exit_zero"
        else:
            status["state"] = "failed"
            status["reason"] = "child_exit_nonzero"
    except Exception as exc:
        status.update({"state": "failed", "reason": "spawn_or_supervision_error: " + str(exc)[:300],
                       "finished_at_utc": utc_now(), "last_update_utc": utc_now()})
        if status.get("exit_code") is None:
            status["exit_code"] = 127
    finally:
        if log_fd is not None:
            try: os.close(log_fd)
            except Exception: pass
        for sig, h in old_handlers.items():
            try: signal.signal(sig, h)
            except Exception: pass
    atomic_write_json(status_path, status)
    if args.result_file:
        atomic_write_json(Path(args.result_file).resolve(), status)
    # Best-effort unload of this one-shot job; plist was never in LaunchAgents and
    # KeepAlive=false means launchd never restarts it.
    if args.launchctl and Path(args.launchctl).exists():
        try:
            subprocess.run([args.launchctl, "bootout", f"gui/{args.uid}/{args.label}"],
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=3)
        except Exception:
            pass
    return 0 if status.get("exit_code") == 0 else 1

def cmd_canary_worker(args):
    start = time.monotonic()
    hb_path = Path(args.heartbeat_file).resolve()
    hb_path.parent.mkdir(parents=True, exist_ok=True)
    res_path = Path(args.result_file).resolve() if args.result_file else None
    stop = []
    def handler(signum, frame):
        stop.append(signum)
    for sig in (signal.SIGTERM, signal.SIGINT, signal.SIGHUP):
        signal.signal(sig, handler)
    index = 0
    payload = {"schema_version": 1, "state": "running", "pid": os.getpid(),
               "started_at_utc": utc_now(), "seconds": args.seconds}
    while True:
        elapsed = time.monotonic() - start
        payload.update({"state": "running" if not stop else "interrupted",
                        "last_update_utc": utc_now(), "elapsed_seconds": round(elapsed, 3),
                        "heartbeat_index": index, "seconds": args.seconds})
        if stop:
            payload.update({"exit_code": 128 + int(stop[-1]), "signal_received": _signal_name(stop[-1]),
                            "finished_at_utc": utc_now()})
            atomic_write_json(hb_path, payload)
            if res_path: atomic_write_json(res_path, payload)
            return 128 + int(stop[-1])
        if elapsed >= args.seconds:
            payload.update({"state": "completed", "elapsed_seconds": round(elapsed, 3),
                            "heartbeat_index": index, "exit_code": 0, "finished_at_utc": utc_now()})
            atomic_write_json(hb_path, payload)
            if res_path: atomic_write_json(res_path, payload)
            print(json.dumps({"canary": "completed", "pid": os.getpid(), "elapsed_seconds": round(elapsed, 3)}), flush=True)
            return 0
        atomic_write_json(hb_path, payload)
        index += 1
        remaining = args.seconds - elapsed
        time.sleep(max(0.05, min(args.interval, remaining)))

def _iso_remaining(deadline):
    if not deadline:
        return None
    try:
        dt = datetime.datetime.fromisoformat(str(deadline).replace("Z", "+00:00"))
        if dt.tzinfo is None:
            dt = dt.replace(tzinfo=datetime.timezone.utc)
        return round((dt - datetime.datetime.now(datetime.timezone.utc)).total_seconds(), 3)
    except Exception:
        return None

def _pid_alive(pid):
    if not pid or not isinstance(pid, int) or pid <= 0:
        return False
    try:
        os.kill(pid, 0)
        return True
    except ProcessLookupError:
        return False
    except PermissionError:
        return True
    except Exception:
        return False

def read_vm_state(prefix):
    if not prefix:
        return {"available": None, "machines": [], "error": ""}
    podman = shutil.which("podman", path=DEFAULT_PATH) or shutil.which("podman")
    if not podman:
        return {"available": False, "machines": [], "error": "podman_not_found"}
    try:
        p = subprocess.run([podman, "machine", "list", "--format", "json"], capture_output=True, text=True, timeout=10)
        if p.returncode != 0:
            return {"available": False, "machines": [], "error": f"podman_exit_{p.returncode}"}
        data = json.loads(p.stdout or "[]")
        machines = []
        for m in data:
            name = m.get("Name", "")
            if name.startswith(prefix):
                machines.append({"name": name, "running": bool(m.get("Running")), "starting": bool(m.get("Starting"))})
        return {"available": True, "machines": machines, "error": ""}
    except Exception as exc:
        return {"available": False, "machines": [], "error": str(exc)[:200]}

def cmd_status(args):
    state_dir = Path(args.state_dir).resolve()
    errors = []
    launcher = read_json(state_dir / "launcher-status.json")
    if launcher is None:
        errors.append(f"launcher status unreadable or missing: {state_dir / 'launcher-status.json'}")
        launcher = {}
    lock_path = args.lock or launcher.get("lock_path")
    lock_doc = read_json(lock_path) if lock_path else None
    if lock_path and lock_doc is None:
        errors.append(f"lock unreadable or missing: {lock_path}")
    out = {
        "schema_version": 1, "observed_at_utc": utc_now(), "state_dir": str(state_dir),
        "launcher": launcher, "process_identity": {
            "label": launcher.get("label", ""), "wrapper_pid": launcher.get("wrapper_pid"),
            "child_pid": launcher.get("child_pid"), "wrapper_alive": _pid_alive(launcher.get("wrapper_pid")),
            "child_alive": _pid_alive(launcher.get("child_pid")),
        },
        "lock": lock_doc, "last_update_utc": launcher.get("last_update_utc", ""),
        "exit_status": launcher.get("exit_code"), "launcher_state": launcher.get("state", "unavailable"),
        "stop_reason": launcher.get("reason", "") or None,
        "campaign": {}, "slots": [], "accounting": {}, "observed_calls": 0, "expected_calls": 0,
        "unknown_calls": 0, "observed_cost_usd": 0.0, "reserved_usd": 0.0,
        "deadline_remaining_seconds": None, "quota": None, "incidents": 0, "pending_intents": 0,
        "vm": read_vm_state(args.vm_prefix), "state_read_error": "", "errors": [],
    }
    db_path = Path(args.db) if args.db else None
    campaign = args.campaign or launcher.get("campaign_id", "")
    if db_path and db_path.exists():
        try:
            con = sqlite3.connect(f"file:{db_path}?mode=ro", uri=True, timeout=5)
            con.row_factory = sqlite3.Row
            try:
                c = con.execute("select status,deadline_at,global_cap_usd,per_run_cap_usd from campaigns where id=?", (campaign,)).fetchone()
                if c:
                    out["campaign"] = dict(c)
                    out["campaign_status"] = c["status"]
                    out["deadline_at"] = c["deadline_at"]
                    out["deadline_remaining_seconds"] = _iso_remaining(c["deadline_at"])
                    out["global_cap_usd"] = c["global_cap_usd"]
                    out["per_run_cap_usd"] = c["per_run_cap_usd"]
                else:
                    out["campaign_status"] = "campaign_absent"
                for r in con.execute("select slot,project,status,run_id,started_at,stopped_at from campaign_runs where campaign_id=? order by slot", (campaign,)):
                    slot = dict(r); rid = slot.get("run_id") or ""; slot["tasks"] = []; slot["latest_attempt"] = None
                    slot["review_count"] = 0; slot["verification_manifest_count"] = 0; slot["phase"] = "pending"
                    if rid:
                        try:
                            slot["tasks"] = [dict(t) for t in con.execute("select id,status,attempt_count from tasks where run_id=? order by seq", (rid,))]
                        except sqlite3.Error: pass
                        try:
                            ar = con.execute("select id,status,n from attempts where run_id=? order by rowid desc limit 1", (rid,)).fetchone()
                            slot["latest_attempt"] = dict(ar) if ar else None
                        except sqlite3.Error: pass
                        try: slot["review_count"] = con.execute("select count(*) from reviews where run_id=?", (rid,)).fetchone()[0]
                        except sqlite3.Error: pass
                        try: slot["verification_manifest_count"] = con.execute("select count(*) from verification_manifests where run_id=?", (rid,)).fetchone()[0]
                        except sqlite3.Error: pass
                        if slot["tasks"]:
                            sts = {t["status"] for t in slot["tasks"]}
                            if "verifying" in sts: slot["phase"] = "verifying"
                            elif "running" in sts: slot["phase"] = "developer"
                            elif slot["tasks"] and all(t["status"] == "completed" for t in slot["tasks"]): slot["phase"] = "completed"
                            else: slot["phase"] = "planned"
                        elif slot["status"] == "pending":
                            slot["phase"] = "pending"
                        else:
                            slot["phase"] = slot["status"]
                    out["slots"].append(slot)
                rows = con.execute("select state,count(*) n,coalesce(sum(case when state='observed' and cost_usd is not null then cost_usd else reserved_cost_usd end),0) exposure from campaign_calls where campaign_id=? group by state", (campaign,)).fetchall()
                acc = {r["state"]: {"calls": r["n"], "usd": r["exposure"]} for r in rows}
                out["accounting"] = acc
                out["observed_calls"] = acc.get("observed", {}).get("calls", 0)
                out["expected_calls"] = acc.get("expected", {}).get("calls", 0)
                out["unknown_calls"] = acc.get("unknown", {}).get("calls", 0)
                out["observed_cost_usd"] = acc.get("observed", {}).get("usd", 0)
                out["reserved_usd"] = sum(v["usd"] for k, v in acc.items() if k in ("expected", "unknown"))
                if out.get("global_cap_usd") is not None:
                    out["budget_remaining_usd"] = max(0.0, out["global_cap_usd"] - out["observed_cost_usd"] - out["reserved_usd"])
                try:
                    q = con.execute("select observed_at,status,reason,min_free_percent,ttl_seconds from campaign_provider_quota_checks where campaign_id=? order by rowid desc limit 1", (campaign,)).fetchone()
                    out["quota"] = dict(q) if q else {"status": "quota_unknown", "reason": "no observation"}
                except sqlite3.Error:
                    out["quota"] = {"status": "unavailable"}
                try: out["incidents"] = con.execute("select count(*) from execution_incidents where status='open'").fetchone()[0]
                except sqlite3.Error: pass
                try: out["pending_intents"] = con.execute("select count(*) from execution_intents where phase<>'settled' and run_id in (select run_id from campaign_runs where campaign_id=?)", (campaign,)).fetchone()[0]
                except sqlite3.Error: pass
            finally:
                con.close()
        except Exception as exc:
            out["state_read_error"] = f"state db unreadable: {exc}"
    elif db_path and not db_path.exists():
        if launcher.get("state") in ("launch_requested", "starting", "running"):
            out["campaign_status"] = "db_not_created_yet"
        else:
            out["state_read_error"] = f"state db missing: {db_path}"
    if errors and not out["state_read_error"]:
        out["state_read_error"] = "; ".join(errors)
    elif errors:
        out["state_read_error"] += "; " + "; ".join(errors)
    out["errors"] = errors
    # Completion is verified only from final runner evidence, never from exit 0 alone.
    root = Path(launcher.get("root")) if launcher.get("root") else None
    result_path = root / "runner-result.json" if root else None
    ev_path = root / "evidence-manifest.json" if root else None
    runner_result = read_json(result_path) if result_path and result_path.is_file() else None
    evidence_present = bool(ev_path and ev_path.is_file())
    mode = launcher.get("mode", "production")
    if mode == "canary":
        res_file = Path(launcher.get("result_file")) if launcher.get("result_file") else None
        res_doc = read_json(res_file) if res_file and res_file.is_file() else None
        verified = bool(launcher.get("state") == "completed" and launcher.get("exit_code") == 0 and res_doc and res_doc.get("state") == "completed")
        out["completion_evidence"] = {"mode": "canary", "result_present": bool(res_doc)}
    else:
        verified = bool(launcher.get("state") == "completed" and launcher.get("exit_code") == 0 and runner_result is not None and evidence_present)
        out["completion_evidence"] = {"mode": "production", "runner_result_present": runner_result is not None, "evidence_manifest_present": evidence_present}
    out["completion_verified"] = verified
    st = launcher.get("state", "unavailable")
    if st == "completed" and launcher.get("exit_code") == 0:
        out["effective_state"] = "completed" if verified else "completed_unverified"
    elif st == "failed":
        out["effective_state"] = "failed"
    elif st in ("running", "starting", "launch_requested"):
        out["effective_state"] = "running"
    else:
        out["effective_state"] = "unavailable"
    print(json.dumps(out, indent=2, sort_keys=True))
    return 1 if out["state_read_error"] else 0

def main():
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    st = sub.add_parser("start")
    st.add_argument("--state-dir", required=True)
    st.add_argument("--lock", required=True)
    st.add_argument("--campaign-id", default="")
    st.add_argument("--attempt-id", default="")
    st.add_argument("--label", default="")
    st.add_argument("--runner", default=str(DEFAULT_RUNNER))
    st.add_argument("--python", default="")
    st.add_argument("--package", default="")
    st.add_argument("--owner-go-record", default="")
    st.add_argument("--root", default="")
    st.add_argument("--workdir", default=str(REPO))
    st.add_argument("--launchctl", default="")
    st.add_argument("--caffeinate", default=CAFFEINATE)
    st.add_argument("--ready-timeout", type=float, default=5.0)
    st.add_argument("--log-file-name", default="runner.log")
    st.add_argument("--canary-seconds", type=float, default=None)
    st.add_argument("--heartbeat-file", default="")
    st.add_argument("--heartbeat-interval", type=float, default=5.0)
    rs = sub.add_parser("run-supervised")
    rs.add_argument("--state-dir", required=True)
    rs.add_argument("--lock", required=True)
    rs.add_argument("--label", required=True)
    rs.add_argument("--uid", type=int, default=os.getuid())
    rs.add_argument("--log-file", required=True)
    rs.add_argument("--result-file", default="")
    rs.add_argument("--workdir", required=True)
    rs.add_argument("--launchctl", default="")
    rs.add_argument("--no-caffeinate", action="store_true")
    cw = sub.add_parser("canary-worker")
    cw.add_argument("--seconds", type=float, required=True)
    cw.add_argument("--heartbeat-file", required=True)
    cw.add_argument("--interval", type=float, default=5.0)
    cw.add_argument("--result-file", default="")
    ss = sub.add_parser("status")
    ss.add_argument("--state-dir", required=True)
    ss.add_argument("--db", default="")
    ss.add_argument("--campaign", default="")
    ss.add_argument("--lock", default="")
    ss.add_argument("--vm-prefix", default="")
    args, rest = ap.parse_known_args()
    try:
        if args.cmd == "start":
            return cmd_start(args)
        if args.cmd == "run-supervised":
            child = rest[1:] if rest and rest[0] == "--" else rest
            return cmd_run_supervised(args, child)
        if args.cmd == "canary-worker":
            return cmd_canary_worker(args)
        if args.cmd == "status":
            return cmd_status(args)
        return 2
    except Exception as exc:
        print(json.dumps({"error": str(exc)}, indent=2, sort_keys=True), file=sys.stdout)
        return 1

if __name__ == "__main__":
    sys.exit(main())
