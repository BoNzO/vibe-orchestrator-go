#!/usr/bin/env python3
import csv, hashlib, json, os, shutil, sqlite3, subprocess, sys, time, traceback
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import disk_guard

BASE = Path.home() / "AIorchestrator"
STAMP = "20261218T154000Z"
ROOT = BASE / "m5-measured-r10" / STAMP
CAMPAIGN = "m5-measured-r10"
PROTOCOL_BODY = "38481e38af3b953ef33737a154ba2e52dafad6c1d5b331608b941178c956f17b"
RUN_ORDER_SHA = "3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027"
CODE_COMMIT = "18e4bbaac3c1978d14435d23825743d6e124895b"
CLONE = BASE / "m5-runtime" / "clean-18e4bba"
BUILD = BASE / "m5-runtime" / "build-18e4bba"
CONFIGS = BASE / "m5-runtime" / "measured-configs-r10"
KEYS = BASE / "m5-runtime" / "provider.key"
PROTECTED = BASE / "m5-protected"
OPENCODE = BASE / "m5-runtime" / "opencode-1.18.34" / "node_modules" / ".bin" / "opencode"
IMAGES = BASE / "m5-runtime" / "images"
HELPER = ROOT / "bin" / "m5-init-authority"
VIBE = BUILD / "vibe"
VM = f"vibe-m5r10-{STAMP}"
STORAGE = f"/var/tmp/m5r10-{STAMP}-storage"
RUNROOT = f"/var/tmp/m5r10-{STAMP}-runroot"
REMOTE = f"/var/tmp/m5r10-{STAMP}-controller"
SHARED = ROOT / "slots"
STAGES = SHARED / "stages"
SHARED_MODCACHE = SHARED / "verifier-modcache"
BASELINES = {
    "P1": Path("/private/tmp/vibe-m5-baselines-20261215/p1"),
    "P2": Path("/private/tmp/vibe-m5-baselines-20261215/p2"),
    "P3": Path("/private/tmp/vibe-m5-baselines-20261215/p3b"),
    "P4": Path("/private/tmp/vibe-m5-baselines-20261215/p4"),
    "P5": Path("/private/tmp/vibe-m5-baselines-20261215/p5"),
}
BASELINE_COMMITS = {
    "P1": "361889026b2c39504cce1982bcc084b49ceba161",
    "P2": "836b87a4b7edecebc8eee56438a11db778cc325b",
    "P3": "1a14891bd27d46d4bacbe1164493d2d6ce4a4a41",
    "P4": "90cdcde2a969a5a9f176f9116bfe7e91b153c1c8",
    "P5": "bf11267da93ebdf53a9722c940d497be97d94454",
}

def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()

def run(args, **kw):
    return subprocess.run(args, text=True, **kw)

def must(args, **kw):
    if "stdout" not in kw and "stderr" not in kw:
        kw["capture_output"] = True
    elif "stdout" not in kw:
        kw["stdout"] = subprocess.PIPE
    elif "stderr" not in kw:
        kw["stderr"] = subprocess.PIPE
    p = run(args, **kw)
    if p.returncode != 0:
        raise RuntimeError(f"command failed ({p.returncode}): {args}\n{p.stdout}\n{p.stderr}")
    return p

def log(msg):
    line = f"{time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())} {msg}"
    print(line, flush=True)
    with open(ROOT / "campaign-progress.log", "a") as f:
        f.write(line + "\n")

def db_status(run_id=None):
    con = sqlite3.connect(ROOT / "state.db", timeout=30)
    try:
        if run_id is None:
            return con.execute("select status from campaigns where id=?", (CAMPAIGN,)).fetchone()[0]
        row = con.execute("select status from campaign_runs where campaign_id=? and run_id=?", (CAMPAIGN, run_id)).fetchone()
        return row[0] if row else None
    finally:
        con.close()

def slot_status(slot):
    con = sqlite3.connect(ROOT / "state.db", timeout=30)
    try:
        row = con.execute("select status,run_id from campaign_runs where campaign_id=? and slot=?", (CAMPAIGN, slot)).fetchone()
        return row if row else (None, None)
    finally:
        con.close()

def verify_preflight():
    head = must(["git", "-C", str(CLONE), "rev-parse", "HEAD"]).stdout.strip()
    if head != CODE_COMMIT:
        raise RuntimeError(f"clone HEAD drift: {head}")
    st = must(["git", "-C", str(CLONE), "status", "--porcelain"]).stdout.strip()
    if st:
        raise RuntimeError(f"clone dirty: {st}")
    expected = {
        BUILD / "vibe": "22d228435839405722cc1c6982c69696880314a287d062ebee9074c0a72e0400",
        BUILD / "vibe-phaseb-linux-arm64": "43248a5b666e73fd5497b841a43484f3e6ce2f6b28d0623b45cba3d4e83d3eb8",
        BUILD / "vibe-m2-relay": "5834d7ea86a27c913df93a726eed09a013a305013f881dfb591463c553e87e6f",
        OPENCODE: "7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea",
        CONFIGS / "manifest.json": "e70838c53d7cfc09d2c8eadf44dd7eec22757a48ebd13d57404701d62ac84a52",
        CONFIGS / "manifest.sha256": "d2c4a964c85dc307afde2e6befc4e161f8d7712eecd7257d6d1e0461d9719277",
        HELPER: "b1e72cf14fedbd454e6d56b751d5af9b77b9978a733faa2208e10e09346347cd",
        IMAGES / "golang.tar": "f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56",
        IMAGES / "opencode.tar": "67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1",
    }
    for path, want in expected.items():
        got = sha(path)
        if got != want:
            raise RuntimeError(f"digest drift {path}: {got} != {want}")
    for path in (BUILD / "vibe-phaseb-linux-arm64", BUILD / "vibe-m2-relay"):
        head = path.read_bytes()[:20]
        if len(head) < 20 or head[:4] != b"\x7fELF" or head[4] != 2 or head[5] != 1 or int.from_bytes(head[18:20], "little") != 183:
            raise RuntimeError(f"not a Linux ARM64 ELF binary: {path}")
    for p in "P1 P2 P3 P4 P5".split():
        d = BASELINES[p]
        got = must(["git", "-C", str(d), "rev-parse", "HEAD"]).stdout.strip()
        if got != BASELINE_COMMITS[p]:
            raise RuntimeError(f"baseline {p} HEAD drift: {got}")
        st = must(["git", "-C", str(d), "status", "--porcelain"]).stdout.strip()
        if st:
            raise RuntimeError(f"baseline {p} dirty: {st}")
    mv = run(["ssh-keygen", "-Y", "verify", "-f", str(PROTECTED / "seal/allowed_signers"), "-I", "francesco", "-n", "m5-protected", "-s", str(PROTECTED / "seal/manifest.sha256.sig")], input=(PROTECTED / "seal/manifest.sha256").read_text(), capture_output=True)
    if mv.returncode != 0:
        raise RuntimeError(f"protected signature verify failed: {mv.stderr}")
    mc = run(["sha256sum", "-c", "seal/manifest.sha256"], cwd=str(PROTECTED), capture_output=True)
    if mc.returncode != 0:
        raise RuntimeError(f"protected manifest verify failed: {mc.stdout}\n{mc.stderr}")
    cm = run(["shasum", "-a", "256", "-c", "manifest.sha256"], cwd=str(CONFIGS), capture_output=True)
    if cm.returncode != 0:
        raise RuntimeError(f"arm C configs verify failed: {cm.stdout}\n{cm.stderr}")

def init_campaign():
    if (ROOT / "state.db").exists():
        log("campaign state.db already exists; resuming")
        return
    order_src = CLONE / "tests/benchmark/m5/run-order-c-r7.csv"
    if sha(order_src) != RUN_ORDER_SHA:
        raise RuntimeError("frozen C-only run-order digest drift")
    order_dst = ROOT / "order.csv"
    shutil.copy2(order_src, order_dst)
    os.chmod(order_dst, 0o600)
    log("initializing campaign " + CAMPAIGN)
    p = must([str(VIBE), "m5", "init", "--db", str(ROOT / "state.db"), "--campaign", CAMPAIGN,
              "--protocol", PROTOCOL_BODY, "--run-order", str(order_dst),
              "--global-cap", "10.70", "--run-cap", "3.21",
              "--min-free-bytes", str(int(disk_guard.SLOT_FLOOR_FREE_BYTES)), "--timeout", "12h"])
    with open(ROOT / "logs/init.json", "w") as f:
        f.write(p.stdout)
    log("campaign initialized: " + p.stdout.strip().replace("\n", " "))

def load_slots():
    rows = []
    with open(ROOT / "order.csv", newline="") as f:
        for r in csv.DictReader(f):
            rows.append({"slot": int(r["slot"]), "block": r["block"], "project": r["project"],
                         "repetition": int(r["repetition"]), "position": int(r["position"]),
                         "arm": r["arm"], "block_order": r["block_order"]})
    return rows

def slot_run_id(s):
    return f"r10-s{s['slot']:02d}-{s['project'].lower()}-r{s['repetition']}-c"

def podman_machine_exists(name):
    return run(["podman", "machine", "inspect", name], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0

def podman_machine_running(name):
    p = run(["podman", "machine", "list", "--format", "json"], capture_output=True)
    if p.returncode != 0:
        return False
    for m in json.loads(p.stdout):
        if m.get("Name") == name:
            return bool(m.get("Running"))
    return False

def wait_guest(vm):
    for _ in range(120):
        if run(["podman", "machine", "ssh", vm, "--", "podman", "info"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0:
            return
        time.sleep(1)
    raise RuntimeError("podman guest not ready")

def ensure_vm():
    """Start the single persistent campaign VM mounted at /fence for every C slot."""
    log(f"ensuring persistent domain VM {VM}")
    if not podman_machine_exists(VM):
        must(["podman", "machine", "init", VM, "--provider", "libkrun", "--cpus", "2", "--memory", "2048",
              "--disk-size", "20", "-v", f"{SHARED}:/fence"], stdout=subprocess.DEVNULL)
    if not podman_machine_running(VM):
        must(["podman", "machine", "start", VM], stdout=subprocess.DEVNULL)
    wait_guest(VM)
    must(["podman", "machine", "ssh", VM, "--", "mkdir", "-p", STORAGE, RUNROOT])
    must(["podman", "machine", "ssh", VM, "--", "chmod", "700", STORAGE, RUNROOT])
    for tar in ["opencode.tar", "golang.tar"]:
        with open(IMAGES / tar, "rb") as inp:
            p = subprocess.run(["podman", "machine", "ssh", VM, "--", "podman", "--root", STORAGE, "--runroot", RUNROOT, "load"], stdin=inp, stdout=subprocess.DEVNULL)
        if p.returncode != 0:
            raise RuntimeError(f"image load failed {tar}")
    for image in ["sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8", "sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258"]:
        must(["podman", "machine", "ssh", VM, "--", "podman", "--root", STORAGE, "--runroot", RUNROOT, "image", "exists", image])
    must(["podman", "machine", "ssh", VM, "--", "cp", "/fence/bin/vibe-phaseb-linux-arm64", REMOTE])
    must(["podman", "machine", "ssh", VM, "--", "chmod", "700", REMOTE])
    must(["podman", "machine", "ssh", VM, "--", "sync", REMOTE])
    local_hash = sha(BUILD / "vibe-phaseb-linux-arm64")
    guest_hash = must(["podman", "machine", "ssh", VM, "--", "sha256sum", REMOTE]).stdout.split()[0]
    if local_hash != guest_hash:
        raise RuntimeError("guest controller digest mismatch")
    log("persistent domain VM ready")

def prepare_shared_modcache():
    """Populate one additive module cache used by every slot's verifier."""
    marker = SHARED_MODCACHE / ".download-ok"
    if marker.exists():
        return
    if SHARED_MODCACHE.exists():
        shutil.rmtree(SHARED_MODCACHE)
    SHARED_MODCACHE.mkdir(mode=0o700)
    tmp_root = ROOT / "modcache-src"
    if tmp_root.exists():
        shutil.rmtree(tmp_root)
    tmp_root.mkdir(mode=0o700)
    env = os.environ.copy()
    env.update({"GOMODCACHE": str(SHARED_MODCACHE), "GOTOOLCHAIN": "go1.27.5"})
    for project in "P1 P2 P3 P4 P5".split():
        src = tmp_root / project
        must(["git", "clone", "-q", "--no-hardlinks", str(BASELINES[project]), str(src)])
        must(["git", "-C", str(src), "checkout", "-q", BASELINE_COMMITS[project]])
        log(f"populating shared verifier module cache with {project}")
        p = run(["go", "mod", "download"], cwd=str(src), env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        if p.returncode != 0:
            raise RuntimeError(f"go mod download failed for {project}:\n{p.stdout}")
    must(["chmod", "-R", "a+rX", str(SHARED_MODCACHE)])
    must(["chmod", "755", str(SHARED_MODCACHE)])
    marker.write_text("ok\n")
    os.chmod(marker, 0o600)
    shutil.rmtree(tmp_root)

def prepare_c(s, run_id, slot_dir):
    fixture = slot_dir / "fixture"
    if fixture.exists():
        shutil.rmtree(fixture)
    fixture.mkdir(parents=True, mode=0o700)
    for d in ["control", "records", "proofs", "protected", "run", "bin", "source"]:
        (fixture / d).mkdir(parents=True, exist_ok=True)
        os.chmod(fixture / d, 0o700)
    baseline = BASELINES[s["project"]]
    must(["git", "clone", "-q", "--no-hardlinks", str(baseline), str(fixture / "source")])
    must(["git", "-C", str(fixture / "source"), "checkout", "-q", BASELINE_COMMITS[s["project"]]])
    must(["chmod", "700", str(fixture / "source")])
    head = must(["git", "-C", str(fixture / "source"), "rev-parse", "HEAD"]).stdout.strip()
    if head != BASELINE_COMMITS[s["project"]]:
        raise RuntimeError(f"C source head mismatch: {head}")
    shutil.copy2(CLONE / "internal/contracts/schema/plan.schema.json", fixture / "plan.schema.json")
    shutil.copy2(CLONE / "internal/contracts/schema/review.schema.json", fixture / "review.schema.json")
    os.chmod(fixture / "plan.schema.json", 0o600)
    os.chmod(fixture / "review.schema.json", 0o600)
    shutil.copy2(BUILD / "vibe-phaseb-linux-arm64", fixture / "bin/vibe-phaseb-linux-arm64")
    shutil.copy2(BUILD / "vibe-m2-relay", fixture / "bin/vibe-m2-relay")
    os.chmod(fixture / "bin/vibe-phaseb-linux-arm64", 0o700)
    os.chmod(fixture / "bin/vibe-m2-relay", 0o700)
    cfg = json.load(open(CONFIGS / f"{s['project']}.json"))
    cfg.update({
        "root": str(SHARED), "state_root": str(ROOT), "run_dir": str(fixture / "run"),
        "source": str(fixture / "source"), "control": str(fixture / "control"),
        "stages": str(STAGES), "records": str(fixture / "records"),
        "proofs": str(fixture / "proofs"), "protected": str(fixture / "protected"),
        "plan_schema": str(fixture / "plan.schema.json"),
        "review_schema": str(fixture / "review.schema.json"),
        "relay_binary": str(fixture / "bin/vibe-m2-relay"),
        "machine": VM, "vm_name": VM, "connection": VM,
        "remote_controller": REMOTE,
        "podman_storage_root": STORAGE, "podman_run_root": RUNROOT,
        "authority": str(ROOT / f"authority-{run_id}.json"),
        "continuity": str(ROOT / f"continuity-{run_id}.json"),
        "run_id": run_id, "campaign_id": CAMPAIGN,
        "baseline": BASELINE_COMMITS[s["project"]],
        "machine_id": "", "instance_id": "", "epoch": 0,
        "domain_ref": "", "journal_ref": "", "guest_token": "",
        "synthetic_upstream": "",
    })
    cfg_path = fixture / "phaseb.json"
    with open(cfg_path, "w") as f:
        json.dump(cfg, f, indent=2, sort_keys=True)
        f.write("\n")
    os.chmod(cfg_path, 0o600)
    log(f"slot {s['slot']} initializing authority")
    must([str(HELPER), str(cfg_path), str(ROOT / "state.db")])
    cmd = [str(VIBE), "m5", "run", "--db", str(ROOT / "state.db"), "--campaign", CAMPAIGN,
           "--slot", str(s["slot"]), "--run-id", run_id, "--arm", "C", "--phaseb-config", str(cfg_path)]
    return cmd, os.environ.copy(), ROOT / "logs" / f"slot-{s['slot']:02d}.log"

def main():
    ROOT.mkdir(parents=True, exist_ok=True)
    os.chmod(ROOT, 0o700)
    (ROOT / "logs").mkdir(exist_ok=True)
    os.chmod(ROOT / "logs", 0o700)
    SHARED.mkdir(parents=True, exist_ok=True)
    os.chmod(SHARED, 0o700)
    (STAGES / ".outputs").mkdir(parents=True, exist_ok=True)
    os.chmod(STAGES, 0o700)
    os.chmod(STAGES / ".outputs", 0o700)
    if not HELPER.exists():
        raise RuntimeError(f"fixture authority helper missing: {HELPER}")
    # The single persistent VM mounts the shared campaign root at /fence; the
    # guest controller binary lives once in the shared root for every slot.
    shared_bin = SHARED / "bin"
    shared_bin.mkdir(parents=True, exist_ok=True)
    os.chmod(shared_bin, 0o700)
    shutil.copy2(BUILD / "vibe-phaseb-linux-arm64", shared_bin / "vibe-phaseb-linux-arm64")
    os.chmod(shared_bin / "vibe-phaseb-linux-arm64", 0o700)
    log("starting C-only measured campaign runner with persistent domain")
    verify_preflight()
    disk_guard.require_preflight(str(BASE))
    machines = json.loads(must(["podman", "machine", "list", "--format", "json"]).stdout)
    allowed = {"podman-machine-default"}
    if (ROOT / "state.db").exists():
        # Resume of the prepared campaign: only its own persistent domain VM
        # may remain alongside the stopped owner-default machine.
        allowed.add(VM)
    if any(m.get("Name") not in allowed or (m.get("Name") == "podman-machine-default" and m.get("Running")) for m in machines):
        raise RuntimeError(f"stale/running Podman machines present: {machines}")
    prepare_shared_modcache()
    init_campaign()
    ensure_vm()
    log(f"post-VM capacity free={disk_guard.free_bytes(str(BASE))} retained={disk_guard.retained_bytes(str(ROOT))}")
    slots = load_slots()
    if len(slots) != 15:
        raise RuntimeError(f"expected 15 C-only slots, got {len(slots)}")
    for s in slots:
        status, existing_id = slot_status(s["slot"])
        if status != "pending":
            log(f"slot {s['slot']} {s['project']}-R{s['repetition']} C already {status}; skip")
            continue
        run_id = slot_run_id(s)
        slot_dir = ROOT / "slots" / run_id
        if slot_dir.exists():
            shutil.rmtree(slot_dir)
        slot_dir.mkdir(parents=True, mode=0o700)
        os.chmod(slot_dir, 0o700)
        try:
            free = disk_guard.require_slot_start(str(BASE), str(ROOT))
            retained = disk_guard.retained_bytes(str(ROOT))
            log(f"slot {s['slot']} capacity pre-slot free={free} retained={retained}")
        except Exception as e:
            log(f"slot {s['slot']} capacity STOP before prepare: {e}")
            break
        log(f"slot {s['slot']} start {run_id} project={s['project']} arm=C")
        t0 = time.time()
        try:
            cmd, env, log_path = prepare_c(s, run_id, slot_dir)
            with open(log_path, "w") as lf:
                p = subprocess.run(cmd, env=env, stdout=lf, stderr=subprocess.STDOUT)
            log(f"slot {s['slot']} command exit={p.returncode} elapsed={time.time()-t0:.1f}s log={log_path}")
        except Exception as e:
            log(f"slot {s['slot']} PREP/RUN EXCEPTION: {e}")
            traceback.print_exc()
        status, rid = slot_status(s["slot"])
        log(f"slot {s['slot']} db_status={status} run_id={rid}")
        if status == "pending":
            log(f"slot {s['slot']} admission did not start; stopping campaign loop to respect coordinator block")
            break
        if status == "running":
            log(f"slot {s['slot']} left running after error; stopping campaign loop")
            break
        try:
            free = disk_guard.require_slot_start(str(BASE), str(ROOT))
            retained = disk_guard.retained_bytes(str(ROOT))
            log(f"slot {s['slot']} capacity post-slot free={free} retained={retained}")
        except Exception as e:
            log(f"slot {s['slot']} capacity STOP after slot: {e}")
            break
    log("loop finished; writing report")
    p = run([str(VIBE), "m5", "report", "--db", str(ROOT / "state.db"), "--campaign", CAMPAIGN, "--out", str(ROOT / "report.md")], capture_output=True)
    log(f"report exit={p.returncode} stderr={p.stderr.strip()}")
    try:
        log("campaign status=" + str(db_status()))
    except Exception as e:
        log(f"could not read campaign status: {e}")
    log(f"persistent domain VM {VM} preserved (not removed)")

if __name__ == "__main__":
    main()
