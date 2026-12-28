#!/usr/bin/env python3
"""Offline R12 verifier p1-go-test benchmark in a disposable Podman VM.

No provider, no campaign DB, no modification of preserved R12 evidence.
Measures host snapshot preparation, Podman container start, container go test
span, CPU/memory/container state across repeated cold-cache runs using the
exact verifier container profile and R12 candidate commit plus protected P1
public test.
"""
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
    root = Path(root)
    h = hashlib.sha256()
    for p in sorted(root.rglob("*")):
        if p.is_symlink():
            continue
        if p.is_file():
            rel = p.relative_to(root).as_posix()
            h.update(rel.encode() + b"\0" + sha_file(p).encode() + b"\n")
    return h.hexdigest()

def extract_candidate(repo, commit, out):
    out = Path(out)
    if out.exists():
        shutil.rmtree(out)
    out.mkdir(parents=True, mode=0o700)
    p = subprocess.run(["git", "-C", str(repo), "archive", "--format=tar", commit], capture_output=True, check=True)
    with tarfile.open(fileobj=io.BytesIO(p.stdout), mode="r:") as tf:
        tf.extractall(out)
    for d, _, fs in os.walk(out):
        os.chmod(d, 0o755)
        for n in fs:
            os.chmod(os.path.join(d, n), 0o644)
    # Run-scope protected public test restored by Runner before runtime snapshot.
    target = out / "internal/cli/m5_public_test.go"
    target.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(PUBLIC_P1, target)
    os.chmod(target, 0o600)
    return out

def _set_modes(src, dst, root_mode):
    for d, _, fs in os.walk(src):
        rel = os.path.relpath(d, src)
        target_dir = dst if rel == "." else os.path.join(dst, rel)
        os.chmod(target_dir, root_mode)
    for d, _, fs in os.walk(src):
        rel = os.path.relpath(d, src)
        for n in fs:
            sp = os.path.join(d, n)
            if os.path.islink(sp):
                continue
            relf = n if rel == "." else os.path.join(rel, n)
            dp = os.path.join(dst, relf)
            os.chmod(dp, os.stat(sp).st_mode & 0o777)

def snapshot_prepare(src, scratch, run_id):
    """Mimic verification.transport.runSnapshot copy/chmod/hash phases."""
    timings = {}
    t = time.monotonic()
    before = tree_hash(src)
    timings["source_tree_hash_s"] = round(time.monotonic() - t, 3)
    t = time.monotonic()
    tmp = Path(scratch) / f"vibe-verify-input-{run_id}"
    if tmp.exists():
        shutil.rmtree(tmp)
    tmp.mkdir(parents=True, mode=0o700)
    snap = tmp / "input"
    shutil.copytree(src, snap, symlinks=True)
    timings["copy_s"] = round(time.monotonic() - t, 3)
    t = time.monotonic()
    _set_modes(src, snap, 0o700)
    copied = tree_hash(snap)
    if copied != before:
        raise RuntimeError("snapshot identity mismatch")
    timings["restore_modes_and_hash_s"] = round(time.monotonic() - t, 3)
    t = time.monotonic()
    # Production normalizes read permissions for rootless container access.
    for d, dirs, fs in os.walk(snap):
        os.chmod(d, 0o755)
        for n in fs:
            p = os.path.join(d, n)
            if os.path.islink(p):
                continue
            os.chmod(p, 0o755 if os.access(p, os.X_OK) else 0o644)
    container_hash = tree_hash(snap)
    timings["normalize_modes_and_hash_s"] = round(time.monotonic() - t, 3)
    timings["total_s"] = round(sum(timings.values()), 3)
    return snap, container_hash, timings

def make_runner(log, results):
    def run(cmd, **kw):
        return t20_subprocess.run_external(cmd, default_timeout=180, log=log, results=results, **kw)
    return run

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--runs", type=int, default=3)
    ap.add_argument("--max-seconds", type=float, default=900)
    a = ap.parse_args()
    out = Path(a.out_dir); out.mkdir(parents=True, exist_ok=True)
    ts = time.strftime("%Y%m%dT%H%M%S", time.gmtime())
    fixture = BASE / f"m5-t20-r12-bench-fixture-{ts}"
    fixture.mkdir(mode=0o700)
    (fixture / "bin").mkdir(mode=0o700)
    shutil.copy2(CONTROLLER, fixture / "bin/vibe-phaseb-linux-arm64")
    shutil.copy2(RELAY, fixture / "bin/vibe-m2-relay")
    os.chmod(fixture / "bin/vibe-phaseb-linux-arm64", 0o700)
    src = extract_candidate(R12_REPO, CANDIDATE, fixture / "source-P1")
    subprocess.run(["cp", "-al", str(MODCACHE), str(fixture / "modcache")], check=True)
    scratch = fixture / "verification-scratch"
    scratch.mkdir(mode=0o700)
    log = []; cmds = []; runner = make_runner(log, cmds)
    vm_name = "vibe-r12b-" + time.strftime("%H%M%S")
    report = {
        "schema_version": 1,
        "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "campaign_provider_calls": 0, "provider_credentials": False,
        "candidate_commit": CANDIDATE, "public_test_sha256": sha_file(PUBLIC_P1),
        "fixture": str(fixture), "vm_name": vm_name,
        "profile": {"cpus": 2, "memory": "3072m", "go_cache": "tmpfs:1536m", "gomaxprocs": 2, "goflags": "-p=2", "network": "none", "workdir": "read_only", "check": "p1-go-test", "command": ["go", "test", "./..."], "policy_timeout_seconds": 600},
        "runs": [],
    }
    outp = out / "results.json"
    def save():
        outp.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    lease = None
    try:
        lease = vm.VMLease(runner, vm_name)
        lease.precheck_absent()
        lease.init(["--provider", "libkrun", "--cpus", "2", "--memory", "4096", "--disk-size", "20", "-v", f"{fixture}:/fence"])
        lease.start()
        storage = f"/var/tmp/m5r12b-{os.getpid()}-storage"
        runroot = f"/var/tmp/m5r12b-{os.getpid()}-runroot"
        guest = lease.provision_guest(
            storage=storage, runroot=runroot, images_dir=IMAGES, image_ids=IMAGE_IDS,
            controller_host=fixture / "bin/vibe-phaseb-linux-arm64",
            controller_source="/fence/bin/vibe-phaseb-linux-arm64",
            controller_guest=f"/var/tmp/m5r12b-{os.getpid()}-controller",
        )
        report["provisioning"] = guest
        save()
        for idx in range(1, a.runs + 1):
            run_id = f"diag{idx-1}"
            snap, snap_hash, prep = snapshot_prepare(src, scratch, run_id)
            guest_snap = f"/fence/verification-scratch/vibe-verify-input-{run_id}/input"
            cid_dir = f"/fence/verification-scratch/vibe-verify-cid-{run_id}"
            lease.must_ssh(["mkdir", "-p", cid_dir], timeout=30)
            cid_rel = f"{cid_dir}/cid"
            guest_cid = f"/fence/verification-scratch/vibe-verify-cid-{run_id}/cid"
            name = f"vibe-verify-r12b-{idx}-{os.getpid()}"
            script_host = fixture / f"run-{idx}.sh"
            rc_guest = f"/fence/verification-scratch/rc-{idx}"
            done_guest = f"/fence/verification-scratch/done-{idx}"
            log_guest = f"/var/tmp/r12b-{idx}.log"
            podman_args = [
                "run", "--pull=never", "--entrypoint=", "--http-proxy=false", "--name", name, "--cidfile", guest_cid,
                "--network=none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges",
                "--pids-limit=256", "--memory=3072m", "--cpus=2",
                "--tmpfs=/tmp:rw,size=256m,exec,nosuid,nodev",
                "--tmpfs=/go-cache:rw,size=1536m,exec,nosuid,nodev",
                "--env=HOME=/go-cache", "--env=TMPDIR=/go-cache",
                "--env=GOCACHE=/go-cache/go-build", "--env=GOPATH=/go-cache/go",
                "--env=GOMODCACHE=/go/pkg/mod", "--env=GOTOOLCHAIN=local",
                "--env=GOPROXY=off", "--env=GOSUMDB=off",
                "--env=GOMAXPROCS=2", "--env=GOFLAGS=-p=2",
                "-v", guest_snap + ":/work:ro", "-w", "/work",
                "-v", "/fence/modcache:/go/pkg/mod:ro",
                VERIFIER, "go", "test", "./...",
            ]
            quoted = " ".join("'" + x.replace("'", "'\\''") + "'" for x in podman_args)
            script = f"""#!/bin/sh
rm -f '{rc_guest}' '{done_guest}' '{cid_rel}'
date +%s.%N > /var/tmp/r12b-start-{idx}
env -i PATH=/usr/local/bin:/usr/bin:/bin /usr/bin/podman --root '{storage}' --runroot '{runroot}' {quoted} > '{log_guest}' 2>&1
rc=$?
echo "$rc" > '{rc_guest}'
date +%s.%N > '{done_guest}'
exit $rc
"""
            script_host.write_text(script)
            launch_host = fixture / f"launch-{idx}.sh"
            launch_host.write_text(f"""#!/bin/sh
setsid sh '/fence/run-{idx}.sh' </dev/null >/var/tmp/r12b-wrapper-{idx}.log 2>&1 &
echo $!
""")
            os.chmod(script_host, 0o755); os.chmod(launch_host, 0o755)
            # guest_start timestamp just before launch
            start_epoch_r = lease.ssh(["date", "+%s.%N"], timeout=20)
            try:
                host_launch = time.time()
                host_launch_mono = time.monotonic()
                launch_r = lease.ssh(["sh", f"/fence/launch-{idx}.sh"], timeout=30)
                rec = {
                    "run": idx, "run_id": run_id, "container": name, "snapshot_sha256": snap_hash,
                    "snapshot_prepare": prep,
                    "launch_returncode": getattr(launch_r, "returncode", None),
                    "host_launch_epoch": host_launch,
                    "guest_start_epoch": (start_epoch_r.stdout or "").strip(),
                    "samples": [], "max_memory_bytes": None, "max_cpu_percent": None,
                    "container_state": None, "timed_out_outer": False,
                }
                report["runs"].append(rec); save()
                cid = None
                started_at = None
                finished_at = None
                last_stats = 0.0
                while True:
                    now = time.monotonic()
                    elapsed = now - host_launch_mono
                    # check done
                    done_r = lease.ssh(["test", "-f", done_guest], timeout=15)
                    if done_r.returncode == 0:
                        break
                    if elapsed > a.max_seconds:
                        rec["timed_out_outer"] = True
                        lease.ssh(["pkill", "-f", name], timeout=15)
                        break
                    if cid is None:
                        cr = lease.ssh(["cat", guest_cid], timeout=15)
                        cand = (cr.stdout or "").strip()
                        if cr.returncode == 0 and len(cand) == 64 and all(c in "0123456789abcdef" for c in cand):
                            cid = cand
                            rec["cid_seen_elapsed_s"] = round(elapsed, 3)
                    if cid is not None and (now - last_stats >= 4.5 or started_at is None):
                        last_stats = now
                        ir = lease.ssh(["podman", "--root", storage, "--runroot", runroot, "container", "inspect", cid], timeout=20)
                        if ir.returncode == 0:
                            try:
                                data = json.loads(ir.stdout or "[]")
                                st = (data[0].get("State", {}) if data else {})
                                if st.get("Running") and started_at is None:
                                    started_at = st.get("StartedAt")
                                    rec["started_elapsed_s"] = round(elapsed, 3)
                                if st.get("FinishedAt") and st.get("FinishedAt") != "0001-01-01T00:00:00Z":
                                    finished_at = st.get("FinishedAt")
                                rec["samples"].append({"elapsed_s": round(elapsed, 2), "host_mono": now, "state": st.get("Status"), "running": st.get("Running"), "exit_code": st.get("ExitCode"), "oom_killed": st.get("OOMKilled"), "started_at": st.get("StartedAt"), "finished_at": st.get("FinishedAt")})
                            except Exception as exc:
                                rec["samples"].append({"elapsed_s": round(elapsed, 2), "inspect_error": str(exc)[:120]})
                        sr = lease.ssh(["podman", "--root", storage, "--runroot", runroot, "stats", "--no-stream", "--format", "json", name], timeout=20)
                        rec["samples"].append({"elapsed_s": round(elapsed, 2), "stats_kind": "raw", "stats_rc": sr.returncode, "stats_stdout": (sr.stdout or "")[:2000], "stats_stderr": (sr.stderr or "")[:500]})
                    save()
                    time.sleep(1.0)
                # final collect
                rec["host_done_epoch"] = time.time()
                rec["host_total_elapsed_s"] = round(rec["host_done_epoch"] - host_launch, 3)
                rc_r = lease.ssh(["cat", rc_guest], timeout=15)
                try: rec["exit_code"] = int((rc_r.stdout or "").strip())
                except Exception: rec["exit_code"] = None
                done_r = lease.ssh(["cat", done_guest], timeout=15)
                rec["guest_done_epoch"] = (done_r.stdout or "").strip()
                if cid:
                    ins = lease.ssh(["podman", "--root", storage, "--runroot", runroot, "container", "inspect", cid], timeout=30)
                    if ins.returncode == 0:
                        try:
                            data = json.loads(ins.stdout or "[]")
                            if data:
                                d0 = data[0]; st = d0.get("State", {})
                                rec["container_state"] = {"id": d0.get("Id"), "status": st.get("Status"), "running": st.get("Running"), "exit_code": st.get("ExitCode"), "oom_killed": st.get("OOMKilled"), "started_at": st.get("StartedAt"), "finished_at": st.get("FinishedAt")}
                                # parse timestamps
                                from datetime import datetime
                                def parse_ts(x):
                                    if not x or x.startswith("0001"): return None
                                    try: return datetime.fromisoformat(x.replace("Z", "+00:00")).timestamp()
                                    except Exception: return None
                                s_ep = parse_ts(st.get("StartedAt")); f_ep = parse_ts(st.get("FinishedAt"))
                                if s_ep:
                                    rec["container_started_epoch"] = s_ep
                                    if host_launch: rec["podman_start_latency_s"] = round(s_ep - host_launch, 3)
                                if s_ep and f_ep:
                                    rec["go_test_container_span_s"] = round(f_ep - s_ep, 3)
                        except Exception as exc:
                            rec["inspect_final_error"] = str(exc)[:200]
                lg = lease.ssh(["tail", "-c", "12000", log_guest], timeout=20)
                rec["output_tail"] = (lg.stdout or "")[-12000:]
                rec["output_bytes"] = len(lg.stdout or "")
                lease.ssh(["podman", "--root", storage, "--runroot", runroot, "rm", "-f", name], timeout=30)
                save()
                print(f"RUN {idx} done exit={rec.get('exit_code')} start_latency={rec.get('podman_start_latency_s')} span={rec.get('go_test_container_span_s')} host_total={rec.get('host_total_elapsed_s')} maxmem={rec.get('max_memory_bytes')} state={rec.get('container_state')}", flush=True)
            except Exception as exc:
                rec = {"run": idx, "error": str(exc)[:1000]}
                report["runs"].append(rec); save(); raise
    except Exception as exc:
        report["error"] = str(exc)[:1000]; save(); raise
    finally:
        if lease is not None:
            try:
                report["vm_lifecycle"] = lease.teardown(); save()
            except Exception as exc:
                report["teardown_error"] = str(exc)[:500]; save()
    print(json.dumps({"out": str(outp), "runs": [(r.get("run"), r.get("exit_code"), r.get("podman_start_latency_s"), r.get("go_test_container_span_s"), r.get("host_total_elapsed_s")) for r in report["runs"]], "vm": report.get("vm_lifecycle")}, indent=2))

if __name__ == "__main__":
    main()
