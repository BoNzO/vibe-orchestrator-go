#!/usr/bin/env python3
"""Local isolated Podman verifier benchmark (no provider, no campaign DB).

Uses the frozen verifier image, pinned P1 baseline or an isolated copy of the
R4 diagnostic candidate, VMLease lifecycle, and the real verifier command
sequence (go build, go vet, go test) in disposable containers.
"""
import argparse, hashlib, io, json, os, shutil, subprocess, sys, tarfile, tempfile, threading, time
from pathlib import Path
SCRIPT_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPT_DIR))
import t20_vm_lifecycle as vm
import t20_subprocess
import baseline_preflight

BASE = Path.home() / "AIorchestrator"
R4_ROOT = BASE / "m5-t20-diagnostic-r4-20261227T091856Z"
R4_REPO = R4_ROOT / "slots/t20-s01-p1-r1-c/fixture/run/execution-repo"
R4_CANDIDATE = "b8ad6c60db9ddcc973ad1625d62f4e574359533c"
R4_MODCACHE = R4_ROOT / "slots/t20-s01-p1-r1-c/fixture/verifier-modcache"
CONTROLLER = BASE / "m5-t20-package-r4/build/vibe-phaseb-linux-arm64"
RELAY = BASE / "m5-t20-package-r4/build/vibe-m2-relay"
IMAGES = BASE / "m5-runtime/images"
IMAGE_IDS = (
    "sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8",
    "sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258",
)
VERIFIER_IMAGE = IMAGE_IDS[1]

def sha_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for c in iter(lambda: f.read(1 << 20), b""):
            h.update(c)
    return h.hexdigest()

def tree_manifest(root):
    root = Path(root)
    lines = []
    for p in sorted(root.rglob("*")):
        if p.is_file() and not p.is_symlink():
            rel = p.relative_to(root).as_posix()
            lines.append(f"{sha_file(p)}  {rel}")
    return lines

def extract_git_archive(repo, commit, out):
    out = Path(out)
    if out.exists():
        shutil.rmtree(out)
    out.mkdir(parents=True, mode=0o700)
    p = subprocess.run(["git", "-C", str(repo), "archive", "--format=tar", commit], capture_output=True)
    if p.returncode != 0:
        raise RuntimeError(f"git archive failed: {p.stderr.decode(errors='replace')[:300]}")
    with tarfile.open(fileobj=io.BytesIO(p.stdout), mode="r:") as tf:
        tf.extractall(out)
    for dirpath, dirnames, filenames in os.walk(out):
        os.chmod(dirpath, 0o755)
        for name in filenames:
            fp = os.path.join(dirpath, name)
            os.chmod(fp, 0o755 if fp.endswith(".sh") else 0o644)
    return len(p.stdout)

def make_vm_runner(log, results):
    def run(cmd, **kw):
        return t20_subprocess.run_external(cmd, default_timeout=120, log=log, results=results, **kw)
    return run

def run_guest_check(lease, storage, runroot, container_name, check_name, variant, work_mount, modules_mount, timeout, log_path, sampler=None):
    args = ["podman", "--root", storage, "--runroot", runroot, "run", "--pull=never", "--entrypoint=", "--http-proxy=false", "--name", container_name, "--network=none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=256"]
    if variant == "A":
        args += ["--memory=3072m", "--cpus=1"]
        env = ["GOMAXPROCS=1", "GOFLAGS=-p=1"]
    elif variant in ("B", "C", "E"):
        args += ["--memory=3072m", "--cpus=2"]
        env = ["GOMAXPROCS=2", "GOFLAGS=-p=2"]
    elif variant == "D":
        args += ["--memory=3072m", "--cpus=2"]
        env = ["GOMAXPROCS=2", "GOFLAGS=-p=2"]
    else:
        raise ValueError(variant)
    args += ["--tmpfs=/tmp:rw,size=256m,exec,nosuid,nodev"]
    if variant == "D":
        args += [f"--volume={work_mount['cache_volume']}:/go-cache:rw"]
    elif variant == "E":
        args += ["--tmpfs=/go-cache:rw,size=1536m,exec,nosuid,nodev"]
    else:
        args += ["--tmpfs=/go-cache:rw,size=768m,exec,nosuid,nodev"]
    args += ["--env=HOME=/go-cache", "--env=TMPDIR=/go-cache", "--env=GOCACHE=/go-cache/go-build", "--env=GOPATH=/go-cache/go", "--env=GOMODCACHE=/go/pkg/mod", "--env=GOTOOLCHAIN=local", "--env=GOPROXY=off", "--env=GOSUMDB=off"]
    args += ["--env=" + e for e in env]
    if variant == "C":
        args += ["-v", f"{work_mount['guest_work']}:/work:ro"]
    else:
        args += ["-v", f"{work_mount['host_work']}:/work:ro"]
    args += ["-w", "/work", "-v", f"{modules_mount}:/go/pkg/mod:ro"]
    check_cmds = {"build": ["go", "build", "./..."], "vet": ["go", "vet", "./..."], "test": ["go", "test", "./..."]}
    out = {"variant": variant, "check": check_name, "command": check_cmds[check_name], "timeout_seconds": timeout, "started_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())}
    # cidfile path in guest
    cid = f"/var/tmp/bench-cid-{container_name}"
    args += ["--cidfile", cid, VERIFIER_IMAGE]
    args += check_cmds[check_name]
    stop_event = threading.Event()
    max_mem = {"bytes": 0}
    def sample():
        while not stop_event.is_set():
            try:
                r = lease.ssh(["podman", "--root", storage, "--runroot", runroot, "stats", "--no-stream", "--format", "json", container_name], timeout=15)
                if getattr(r, "returncode", 1) == 0 and (r.stdout or "").strip():
                    data = json.loads(r.stdout)
                    if isinstance(data, list) and data:
                        mem = str(data[0].get("MemUsage", "")).split("/")[0].strip()
                        num = ""
                        for ch in mem:
                            if ch.isdigit() or ch == ".": num += ch
                            else: break
                        try:
                            val = float(num)
                            if "GiB" in mem or "GB" in mem: val *= 1024**3
                            elif "MiB" in mem or "MB" in mem: val *= 1024**2
                            elif "KiB" in mem or "kB" in mem: val *= 1024
                            if val > max_mem["bytes"]: max_mem["bytes"] = int(val)
                        except Exception:
                            pass
            except Exception:
                pass
            stop_event.wait(15)
    if sampler:
        t = threading.Thread(target=sample, daemon=True); t.start()
    start = time.monotonic()
    timed_out = False
    try:
        r = lease.ssh(args, timeout=timeout)
        rc = getattr(r, "returncode", 1)
        stdout = getattr(r, "stdout", "") or ""
        stderr = getattr(r, "stderr", "") or ""
    except subprocess.TimeoutExpired as exc:
        timed_out = True
        rc = -1
        stdout = (exc.stdout or b"").decode(errors="replace") if isinstance(exc.stdout, bytes) else (exc.stdout or "")
        stderr = (exc.stderr or b"").decode(errors="replace") if isinstance(exc.stderr, bytes) else (exc.stderr or "")
    elapsed = round(time.monotonic() - start, 3)
    stop_event.set()
    if sampler and 't' in locals():
        t.join(timeout=2)
    out.update({"elapsed_seconds": elapsed, "returncode": rc, "exit_code": rc, "timed_out": timed_out, "max_memory_bytes": max_mem["bytes"] or None,
                "finished_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())})
    # inspect + cleanup container
    try:
        ins = lease.ssh(["podman", "--root", storage, "--runroot", runroot, "container", "inspect", container_name], timeout=30)
        if getattr(ins, "returncode", 1) == 0:
            data = json.loads(ins.stdout or "[]")
            if isinstance(data, list) and data:
                st = data[0].get("State", {})
                out["container_state"] = {"status": st.get("Status"), "exit_code": st.get("ExitCode"), "oom_killed": st.get("OOMKilled"), "running": st.get("Running")}
    except Exception as exc:
        out["inspect_error"] = str(exc)[:200]
    try:
        lease.ssh(["podman", "--root", storage, "--runroot", runroot, "rm", "-f", container_name], timeout=30)
    except Exception as exc:
        out["cleanup_error"] = str(exc)[:200]
    # output excerpt sanitized: hash and tail length only; preserve errors for diagnosis in benchmark log (no secrets)
    out["stdout_bytes"] = len(stdout or "")
    out["stderr_bytes"] = len(stderr or "")
    out["stdout_tail"] = (stdout or "")[-16000:]
    out["stderr_tail"] = (stderr or "")[-4000:]
    return out

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--variants", default="A,B,D")
    ap.add_argument("--source", choices=["candidate", "baseline", "p12345"], default="candidate")
    ap.add_argument("--projects", default="P1")
    ap.add_argument("--label", default="")
    ap.add_argument("--sampler", action="store_true")
    ap.add_argument("--vm-name", default="")
    ap.add_argument("--keep-vm", action="store_true")
    ap.add_argument("--modcache", default=str(R4_MODCACHE))
    a = ap.parse_args()
    out_dir = Path(a.out_dir); out_dir.mkdir(parents=True, exist_ok=True)
    fixture = out_dir / "fixture"; fixture.mkdir(mode=0o700, exist_ok=True)
    results = []
    commands = []
    log = []
    runner = make_vm_runner(log, commands)
    vm_name = a.vm_name or ("vibe-t20-bench-" + time.strftime("%d%H%M"))
    if len(vm_name) > 30: raise SystemExit("vm name too long")
    ts = time.strftime("%Y%m%dT%H%M%SZ", time.gmtime())
    fixture = BASE / f"m5-t20-bench-fixture-{ts}"
    fixture.mkdir(mode=0o700, exist_ok=True)
    # Prepare images controller + relay under fixture/bin for provision_guest
    (fixture / "bin").mkdir(mode=0o700, exist_ok=True)
    shutil.copy2(CONTROLLER, fixture / "bin/vibe-phaseb-linux-arm64")
    shutil.copy2(RELAY, fixture / "bin/vibe-m2-relay")
    os.chmod(fixture / "bin/vibe-phaseb-linux-arm64", 0o700)
    # Input source(s): P1 candidate R4 / pinned baseline or P1-P5 baselines
    inputs = {}
    if a.source == "candidate":
        p1 = fixture / "input-P1"; extract_git_archive(R4_REPO, R4_CANDIDATE, p1); inputs["P1"] = p1
    elif a.source == "baseline":
        p1 = fixture / "input-P1"; extract_git_archive(Path(baseline_preflight.PERSISTENT_BASELINE_ROOT) / baseline_preflight.BASELINE_SPECS["P1"]["dir"], baseline_preflight.BASELINE_SPECS["P1"]["commit"], p1); inputs["P1"] = p1
    else:
        for proj in a.projects.split(","):
            spec = baseline_preflight.BASELINE_SPECS[proj]
            d = fixture / f"input-{proj}"; extract_git_archive(Path(baseline_preflight.PERSISTENT_BASELINE_ROOT) / spec["dir"], spec["commit"], d); inputs[proj] = d
    # module cache via hardlink copy (read-only use; does not modify R4)
    modcache = fixture / "verifier-modcache"
    subprocess.run(["cp", "-al", a.modcache, str(modcache)], check=True)
    out_path = out_dir / "results.json"
    report = {"schema_version": 1, "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
              "campaign_provider_calls": 0, "provider_credentials": False, "fixture": str(fixture),
              "vm_name": vm_name, "variants": {}, "runner_events": []}
    def save():
        out_path.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    lease = None
    try:
        lease = vm.VMLease(runner, vm_name)
        lease.precheck_absent()
        lease.init(["--provider", "libkrun", "--cpus", "2", "--memory", "4096", "--disk-size", "20", "-v", f"{fixture}:/fence"])
        lease.start()
        storage = f"/var/tmp/m5bench-{os.getpid()}-storage"
        runroot = f"/var/tmp/m5bench-{os.getpid()}-runroot"
        remote = f"/var/tmp/m5bench-{os.getpid()}-controller"
        guest = lease.provision_guest(storage=storage, runroot=runroot, images_dir=IMAGES, image_ids=IMAGE_IDS,
            controller_host=fixture / "bin/vibe-phaseb-linux-arm64", controller_source="/fence/bin/vibe-phaseb-linux-arm64",
            controller_guest=remote)
        report["provisioning"] = guest
        report["vm_lifecycle"] = dict(lease.states)
        save()
        variants = [v.strip() for v in a.variants.split(",") if v.strip()]
        projects = a.projects.split(",")
        for variant in variants:
            for proj in projects:
                host_work = f"/fence/{inputs[proj].name}"
                if variant == "C":
                    guest_work = f"/var/tmp/m5bench-input-{proj}-{os.getpid()}"
                    # copy via tar over ssh stdin and verify identity with guest manifest
                    lease.ssh([f"rm -rf {guest_work} && cp -a /fence/{inputs[proj].name} {guest_work}"], timeout=120)
                    host_map = dict((l.split("  ", 1)[1], l.split("  ", 1)[0]) for l in tree_manifest(inputs[proj]))
                    guest_manifest = lease.ssh([f"cd {guest_work} && find . -type f -print0 | xargs -0 sha256sum"], timeout=120)
                    guest_map = {}
                    for line in (guest_manifest.stdout or "").splitlines():
                        if not line.strip(): continue
                        h, rel = line.split(None, 1)
                        rel = rel.strip()
                        if rel.startswith("./"): rel = rel[2:]
                        guest_map[rel] = h
                    if host_map != guest_map:
                        only_h = sorted(set(host_map) - set(guest_map))[:3]
                        only_g = sorted(set(guest_map) - set(host_map))[:3]
                        diff = [k for k in set(host_map) & set(guest_map) if host_map[k] != guest_map[k]][:3]
                        raise RuntimeError(f"guest native input identity mismatch for {proj}: host={len(host_map)} guest={len(guest_map)} only_host={only_h} only_guest={only_g} diff={diff}")
                    host_lines = [f"{v}  {k}" for k, v in sorted(host_map.items())]
                    work_mount = {"guest_work": guest_work, "host_work": host_work}
                    report.setdefault("native_fs", {})[proj] = {"guest_work": guest_work, "tree_manifest_sha256": hashlib.sha256(("\n".join(host_lines)).encode()).hexdigest(), "identity_verified": True}
                else:
                    work_mount = {"host_work": host_work, "guest_work": host_work}
                cache_volume = None
                if variant == "D":
                    cache_volume = f"m5bench-cache-{proj}-{os.getpid()}"
                    lease.ssh(["podman", "--root", storage, "--runroot", runroot, "volume", "create", cache_volume], timeout=30)
                    work_mount["cache_volume"] = cache_volume
                run_entry = {"project": proj, "variant": variant, "source": a.source, "checks": []}
                for check in ("build", "vet", "test"):
                    name = f"bench-{variant.lower()}-{proj.lower()}-{check}-{os.getpid()}"
                    res = run_guest_check(lease, storage, runroot, name, check, variant, work_mount, "/fence/verifier-modcache", 600, None, sampler=a.sampler)
                    res["project"] = proj
                    run_entry["checks"].append(res)
                    report["variants"].setdefault(f"{variant}-{proj}", []).append(res)
                    save()
                    # stop on timeout? keep going to measure but later checks cold; for A test timeout last. If build/vet timeout, still record.
                if cache_volume:
                    try: lease.ssh(["podman", "--root", storage, "--runroot", runroot, "volume", "rm", "-f", cache_volume], timeout=30)
                    except Exception: pass
                report["runner_events"].append(run_entry)
                save()
    except Exception as exc:
        report["error"] = str(exc)[:1000]
        save()
        raise
    finally:
        if lease is not None and not a.keep_vm:
            report["vm_lifecycle"] = lease.teardown()
            save()
        elif lease is not None:
            report["vm_lifecycle"] = dict(lease.states); save()
    report["finished_utc"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    save()
    print(json.dumps({"out": str(out_path), "variants": {k: [{"check": x["check"], "elapsed": x["elapsed_seconds"], "rc": x["returncode"], "timed_out": x["timed_out"]} for x in v] for k, v in report["variants"].items()}, "vm_lifecycle": report.get("vm_lifecycle")}, indent=2))

if __name__ == "__main__":
    main()
