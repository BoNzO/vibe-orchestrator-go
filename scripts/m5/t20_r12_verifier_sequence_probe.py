#!/usr/bin/env python3
"""R12 verifier sequence probe: task build/vet/test then run-scope go-test in
one disposable VM using the productive host->guest podman transport. Offline
only; no provider/campaign DB; preserved R12 evidence is read-only."""
import argparse, hashlib, io, json, os, shutil, subprocess, sys, tarfile, time
from pathlib import Path
SCRIPT_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPT_DIR))
import t20_vm_lifecycle as vm
import t20_subprocess
import baseline_preflight

BASE = Path.home() / "AIorchestrator"
REPO = Path(__file__).resolve().parents[2]
R12_ROOT = BASE / "m5-t20-diagnostic-r12-20261228T075109Z"
R12_REPO = R12_ROOT / "slots/t20-s01-p1-r1-c/fixture/run/execution-repo"
CANDIDATE = "3d45304cd29fedc237d3e60b7fb5b9e312571369"
PACKAGE = BASE / "m5-t20-package-r12"
CONTROLLER = PACKAGE / "build/vibe-phaseb-linux-arm64"
RELAY = PACKAGE / "build/vibe-m2-relay"
IMAGES = BASE / "m5-runtime/images"
IMAGE_IDS = (
    "sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8",
    "sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258",
)
VERIFIER = IMAGE_IDS[1]
MODCACHE = BASE / "m5-t20-bench-modcache"
PUBLIC_P1 = REPO / "tests/benchmark/m5/public/p1/m5_public_test.go.txt"

def sha_file(p):
    h = hashlib.sha256()
    with open(p, "rb") as f:
        for c in iter(lambda: f.read(1 << 20), b""):
            h.update(c)
    return h.hexdigest()

def tree_hash(root):
    root = Path(root); h = hashlib.sha256()
    for p in sorted(root.rglob("*")):
        if p.is_symlink(): continue
        if p.is_file():
            h.update(p.relative_to(root).as_posix().encode() + b"\0" + sha_file(p).encode() + b"\n")
    return h.hexdigest()

def extract(repo, commit, out, public):
    out = Path(out)
    if out.exists(): shutil.rmtree(out)
    out.mkdir(parents=True, mode=0o700)
    p = subprocess.run(["git", "-C", str(repo), "archive", "--format=tar", commit], capture_output=True, check=True)
    with tarfile.open(fileobj=io.BytesIO(p.stdout), mode="r:") as tf:
        tf.extractall(out)
    for d, _, fs in os.walk(out):
        os.chmod(d, 0o755)
        for n in fs: os.chmod(os.path.join(d, n), 0o644)
    if public:
        target = out / "internal/cli/m5_public_test.go"
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(PUBLIC_P1, target); os.chmod(target, 0o600)
    return out

def snapshot_prepare(src, scratch, run_id, private_root=False):
    t0 = time.monotonic(); timings = {}
    before = tree_hash(src); timings["hash_before_s"] = round(time.monotonic() - t0, 3)
    t = time.monotonic(); tmp = Path(scratch) / f"vibe-verify-input-{run_id}"
    if tmp.exists(): shutil.rmtree(tmp)
    tmp.mkdir(parents=True, mode=0o700); snap = tmp / "input"
    shutil.copytree(src, snap, symlinks=True)
    timings["copy_s"] = round(time.monotonic() - t, 3)
    t = time.monotonic()
    for d, _, fs in os.walk(src):
        rel = os.path.relpath(d, src); td = snap if rel == "." else snap / rel
        os.chmod(td, 0o700 if private_root else 0o755)
        for n in fs:
            sp = Path(d) / n
            if sp.is_symlink(): continue
            dp = Path(td) / n
            os.chmod(dp, os.stat(sp).st_mode & 0o777)
    copied = tree_hash(snap)
    if copied != before: raise RuntimeError("snapshot identity mismatch")
    timings["modes_hash_check_s"] = round(time.monotonic() - t, 3)
    t = time.monotonic()
    for d, _, fs in os.walk(snap):
        os.chmod(d, 0o755)
        for n in fs:
            p = Path(d) / n
            if p.is_symlink(): continue
            os.chmod(p, 0o755 if os.access(p, os.X_OK) else 0o644)
    ch = tree_hash(snap)
    timings["normalize_hash_s"] = round(time.monotonic() - t, 3)
    timings["total_s"] = round(sum(timings.values()), 3)
    return str(snap), ch, timings

def parse_mem(s):
    s = str(s).split("/")[0].strip(); num = ""
    for ch in s:
        if ch.isdigit() or ch == ".": num += ch
        else: break
    try: val = float(num or 0)
    except Exception: return 0
    if "GiB" in s or "GB" in s: val *= 1024**3
    elif "MiB" in s or "MB" in s: val *= 1024**2
    elif "KiB" in s or "kB" in s: val *= 1024
    return int(val)

def make_runner(log, results):
    def run(cmd, **kw):
        return t20_subprocess.run_external(cmd, default_timeout=180, log=log, results=results, **kw)
    return run

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--mode", choices=["host-transport", "guest-direct"], default="host-transport")
    ap.add_argument("--max-seconds", type=float, default=900)
    a = ap.parse_args()
    out = Path(a.out_dir); out.mkdir(parents=True, exist_ok=True)
    ts = time.strftime("%Y%m%dT%H%M%S", time.gmtime())
    fixture = BASE / f"m5-t20-r12-seq-fixture-{ts}"; fixture.mkdir(mode=0o700)
    (fixture / "bin").mkdir(mode=0o700)
    shutil.copy2(CONTROLLER, fixture / "bin/vibe-phaseb-linux-arm64")
    shutil.copy2(RELAY, fixture / "bin/vibe-m2-relay")
    os.chmod(fixture / "bin/vibe-phaseb-linux-arm64", 0o700)
    src_task = extract(R12_REPO, CANDIDATE, fixture / "source-task", public=False)
    src_run = extract(R12_REPO, CANDIDATE, fixture / "source-run", public=True)
    subprocess.run(["cp", "-al", str(MODCACHE), str(fixture / "modcache")], check=True)
    scratch = fixture / "verification-scratch"; scratch.mkdir(mode=0o700)
    log = []; cmds = []; runner = make_runner(log, cmds)
    vm_name = "vibe-r12s-" + time.strftime("%H%M%S")
    report = {"schema_version": 1, "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
              "mode": a.mode, "candidate": CANDIDATE, "fixture": str(fixture), "vm_name": vm_name, "runs": []}
    outp = out / "results.json"
    def save(): outp.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    lease = None
    try:
        lease = vm.VMLease(runner, vm_name)
        lease.precheck_absent()
        lease.init(["--provider", "libkrun", "--cpus", "2", "--memory", "4096", "--disk-size", "20", "-v", f"{fixture}:/fence"])
        lease.start()
        storage = f"/var/tmp/m5r12s-{os.getpid()}-storage"; runroot = f"/var/tmp/m5r12s-{os.getpid()}-runroot"
        guest = lease.provision_guest(storage=storage, runroot=runroot, images_dir=IMAGES, image_ids=IMAGE_IDS,
            controller_host=fixture / "bin/vibe-phaseb-linux-arm64", controller_source="/fence/bin/vibe-phaseb-linux-arm64",
            controller_guest=f"/var/tmp/m5r12s-{os.getpid()}-controller")
        report["provisioning"] = guest; save()
        checks = [
            ("p1-task-build", src_task, ["go", "build", "./..."]),
            ("p1-task-vet", src_task, ["go", "vet", "./..."]),
            ("p1-task-test", src_task, ["go", "test", "./..."]),
            ("p1-go-test", src_run, ["go", "test", "./..."]),
        ]
        for idx, (check_id, source, command) in enumerate(checks, 1):
            snap, snap_hash, prep = snapshot_prepare(source, scratch, f"seq{idx}")
            guest_snap = f"/fence/verification-scratch/vibe-verify-input-seq{idx}/input"
            cid_dir = f"/fence/verification-scratch/vibe-verify-cid-seq{idx}"
            lease.must_ssh(["mkdir", "-p", cid_dir], timeout=30)
            guest_cid = f"{cid_dir}/cid"; cid_host = fixture / "verification-scratch" / f"vibe-verify-cid-seq{idx}" / "cid"
            name = f"vibe-verify-r12seq-{idx}-{os.getpid()}"
            log_guest = f"/var/tmp/r12seq-{idx}.log"
            podman_args = ["--remote=false", "--root", storage, "--runroot", runroot, "run", "--pull=never", "--entrypoint=", "--http-proxy=false", "--name", name, "--cidfile", guest_cid,
                "--network=none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=256", "--memory=3072m", "--cpus=2",
                "--tmpfs=/tmp:rw,size=256m,exec,nosuid,nodev", "--tmpfs=/go-cache:rw,size=1536m,exec,nosuid,nodev",
                "--env=HOME=/go-cache", "--env=TMPDIR=/go-cache", "--env=GOCACHE=/go-cache/go-build", "--env=GOPATH=/go-cache/go",
                "--env=GOMODCACHE=/go/pkg/mod", "--env=GOTOOLCHAIN=local", "--env=GOPROXY=off", "--env=GOSUMDB=off",
                "--env=GOMAXPROCS=2", "--env=GOFLAGS=-p=2", "-v", guest_snap + ":/work:ro", "-w", "/work", "-v", "/fence/modcache:/go/pkg/mod:ro",
                VERIFIER] + command
            rec = {"run": idx, "check_id": check_id, "command": command, "snapshot_sha256": snap_hash, "snapshot_prepare": prep, "samples": [], "max_memory_bytes": None, "max_cpu_percent": None}
            report["runs"].append(rec); save()
            # Launch exactly through host podman machine ssh (production host transport) or guest-direct script.
            launch_epoch = time.time()
            proc = None
            if a.mode == "host-transport":
                # podmanmachine ssh remote command; quote args safely as Runtime.execCommand does.
                remote = " ".join("'" + str(x).replace("'", "'\"'\"'") + "'" for x in ["/usr/bin/podman"] + podman_args)
                host_cmd = ["/opt/homebrew/bin/podman", "machine", "ssh", vm_name, "--", remote]
                proc = subprocess.Popen(host_cmd, cwd=str(REPO), stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
            else:
                # Background guest script via separate launch file (no host ssh pipe held).
                script_host = fixture / f"run-seq-{idx}.sh"
                quoted = " ".join("'" + str(x).replace("'", "'\\''") + "'" for x in podman_args)
                script_host.write_text(f"#!/bin/sh\nenv -i PATH=/usr/local/bin:/usr/bin:/bin /usr/bin/podman {quoted} > '{log_guest}' 2>&1\necho $? > '{cid_dir}/rc'\n")
                os.chmod(script_host, 0o755)
                launch_host = fixture / f"launch-seq-{idx}.sh"
                launch_host.write_text(f"#!/bin/sh\nsetsid sh '/fence/run-seq-{idx}.sh' </dev/null >/var/tmp/r12seq-wrapper-{idx}.log 2>&1 &\necho $!\n")
                os.chmod(launch_host, 0o755)
                lease.ssh(["sh", f"/fence/launch-seq-{idx}.sh"], timeout=30)
            cid = None; started_seen = False; last_stats = 0.0
            while True:
                now = time.monotonic(); elapsed = time.time() - launch_epoch
                if proc is not None and proc.poll() is not None:
                    break
                if proc is None:
                    done_r = lease.ssh(["test", "-f", f"{cid_dir}/rc"], timeout=15)
                    if done_r.returncode == 0: break
                if elapsed > a.max_seconds:
                    rec["outer_timeout"] = True
                    if proc is not None: proc.kill()
                    lease.ssh(["pkill", "-f", name], timeout=15)
                    break
                if cid is None:
                    cr = lease.ssh(["cat", guest_cid], timeout=15)
                    cand = (cr.stdout or "").strip()
                    if cr.returncode == 0 and len(cand) == 64 and all(c in "0123456789abcdef" for c in cand):
                        cid = cand; rec["cid_seen_elapsed_s"] = round(elapsed, 3)
                if cid is not None and (not started_seen or now - last_stats >= 4.0):
                    last_stats = now
                    ir = lease.ssh(["podman", "--root", storage, "--runroot", runroot, "container", "inspect", cid], timeout=20)
                    if ir.returncode == 0:
                        try:
                            data = json.loads(ir.stdout or "[]"); st = (data[0].get("State", {}) if data else {})
                            if st.get("Running") and not started_seen:
                                started_seen = True; rec["container_started_at"] = st.get("StartedAt"); rec["start_latency_s"] = round(time.time() - launch_epoch, 3)
                            rec["samples"].append({"elapsed_s": round(elapsed, 2), "state": st.get("Status"), "running": st.get("Running"), "exit_code": st.get("ExitCode"), "oom_killed": st.get("OOMKilled")})
                        except Exception as exc: rec["samples"].append({"elapsed_s": round(elapsed, 2), "inspect_error": str(exc)[:120]})
                    sr = lease.ssh(["podman", "--root", storage, "--runroot", runroot, "stats", "--no-stream", "--format", "{{.CPUPerc}}|{{.MemUsage}}|{{.MemPerc}}", name], timeout=20)
                    if sr.returncode == 0 and "|" in (sr.stdout or ""):
                        parts = (sr.stdout or "").strip().split("|")
                        if len(parts) >= 3:
                            try: cpu = float(parts[0].strip().rstrip("%"))
                            except Exception: cpu = 0.0
                            mem = parse_mem(parts[1])
                            rec["samples"].append({"elapsed_s": round(elapsed, 2), "cpu_perc": cpu, "mem_bytes": mem, "mem_usage": parts[1], "mem_perc": parts[2]})
                            if mem > (rec["max_memory_bytes"] or 0): rec["max_memory_bytes"] = mem
                            if cpu > (rec["max_cpu_percent"] or 0): rec["max_cpu_percent"] = cpu
                time.sleep(0.8)
            rec["host_total_elapsed_s"] = round(time.time() - launch_epoch, 3)
            rec["host_launch_epoch"] = launch_epoch
            if proc is not None:
                try:
                    out_s, err_s = proc.communicate(timeout=20)
                except Exception:
                    out_s = err_s = ""
                rec["exit_code"] = proc.returncode
                rec["stdout_tail"] = (out_s or "")[-12000:]
                rec["stderr_tail"] = (err_s or "")[-4000:]
            else:
                rc_r = lease.ssh(["cat", f"{cid_dir}/rc"], timeout=15)
                try: rec["exit_code"] = int((rc_r.stdout or "").strip())
                except Exception: rec["exit_code"] = None
                lg = lease.ssh(["tail", "-c", "12000", log_guest], timeout=20)
                rec["output_tail"] = (lg.stdout or "")[-12000:]
            if cid:
                ins = lease.ssh(["podman", "--root", storage, "--runroot", runroot, "container", "inspect", cid], timeout=30)
                if ins.returncode == 0:
                    try:
                        data = json.loads(ins.stdout or "[]")
                        if data:
                            st = data[0].get("State", {}); rec["container_state"] = {"status": st.get("Status"), "exit_code": st.get("ExitCode"), "oom_killed": st.get("OOMKilled"), "started_at": st.get("StartedAt"), "finished_at": st.get("FinishedAt")}
                            from datetime import datetime
                            def parse_ts(x):
                                if not x or x.startswith("0001"): return None
                                try: return datetime.fromisoformat(x.replace("Z", "+00:00")).timestamp()
                                except Exception: return None
                            s = parse_ts(st.get("StartedAt")); f = parse_ts(st.get("FinishedAt"))
                            if s and f: rec["container_span_s"] = round(f - s, 3)
                    except Exception as exc: rec["inspect_final_error"] = str(exc)[:200]
                lease.ssh(["podman", "--root", storage, "--runroot", runroot, "rm", "-f", name], timeout=30)
            save()
            print(f"CHECK {check_id} exit={rec.get('exit_code')} span={rec.get('container_span_s')} start_latency={rec.get('start_latency_s')} maxmem={rec.get('max_memory_bytes')} maxcpu={rec.get('max_cpu_percent')}", flush=True)
    except Exception as exc:
        report["error"] = str(exc)[:1000]; save(); raise
    finally:
        if lease is not None:
            try: report["vm_lifecycle"] = lease.teardown(); save()
            except Exception as exc: report["teardown_error"] = str(exc)[:500]; save()
    print(json.dumps({"out": str(outp), "runs": [(r.get("check_id"), r.get("exit_code"), r.get("container_span_s"), r.get("max_memory_bytes"), r.get("max_cpu_percent")) for r in report["runs"]], "vm": report.get("vm_lifecycle")}, indent=2))

if __name__ == "__main__":
    main()
