#!/usr/bin/env python3
import csv, hashlib, json, os, shutil, sqlite3, subprocess, sys, time, traceback
from pathlib import Path

BASE = Path.home() / "AIorchestrator"
ROOT = BASE / "m5-measured-r3/20261217T193849Z"
STAMP = "20261217T193849Z"
CAMPAIGN = "m5-measured-r3"
PROTOCOL_BODY = "e49d0577978f2459ca7e768bf463ac9273d81b62eb52d0e79c8ecfc28dc62a6f"
RUN_ORDER_SHA = "c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800"
CODE_COMMIT = "fc43c3cc529c8ccd1363cdad02c75ae5065cad19"
CLONE = BASE / "m5-runtime/clean-fc43c3c"
BUILD = BASE / "m5-runtime/build-fc43c3c"
CONFIGS = BASE / "m5-runtime/measured-configs-r3"
KEYS = BASE / "m5-runtime/provider.key"
PROTECTED = BASE / "m5-protected"
OPENCODE = BASE / "m5-runtime/opencode-1.18.34/node_modules/.bin/opencode"
SANDBOX = "/usr/bin/sandbox-exec"
IMAGES = BASE / "m5-runtime/images"
HELPER = ROOT / "bin/m5-init-authority"
VIBE = BUILD / "vibe"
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
        BUILD / "vibe": "e2c03e51d4ae01daf056df697d384ee79736b2b2301096a1f743c618fab43a9b",
        BUILD / "vibe-phaseb-linux-arm64": "cbf3d39d0d2fdd6c72e7d6e5193de258dc5678004b0f7d1219c17a77f8e7f77c",
        BUILD / "vibe-m2-relay": "4fd60fa434315db64da1725f34f1be7f3fd0f44ec5fab62bae0b72e7b8c7ac02",
        OPENCODE: "7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea",
        CONFIGS / "manifest.json": "da66235f014ae2c7aa11fb3f949c1403acb19c92e3cc6b0f225be8a1d55a255a",
        CONFIGS / "manifest.sha256": "1920528500cd16b7722cba904c81d8ab3ef1b40ec440b4d90cc8119caa7256bc",
        HELPER: "b1e72cf14fedbd454e6d56b751d5af9b77b9978a733faa2208e10e09346347cd",
        IMAGES / "golang.tar": "f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56",
        IMAGES / "opencode.tar": "67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1",
    }
    for path, want in expected.items():
        got = sha(path)
        if got != want:
            raise RuntimeError(f"digest drift {path}: {got} != {want}")
    for p in "P1 P2 P3 P4 P5".split():
        d = BASELINES[p]
        got = must(["git", "-C", str(d), "rev-parse", "HEAD"]).stdout.strip()
        if got != BASELINE_COMMITS[p]:
            raise RuntimeError(f"baseline {p} HEAD drift: {got}")
        st = must(["git", "-C", str(d), "status", "--porcelain"]).stdout.strip()
        if st:
            raise RuntimeError(f"baseline {p} dirty: {st}")
    # protected manifest and signature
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
    order_src = CLONE / "tests/benchmark/m5/run-order.csv"
    if sha(order_src) != RUN_ORDER_SHA:
        raise RuntimeError("frozen run-order digest drift")
    order_dst = ROOT / "order.csv"
    shutil.copy2(order_src, order_dst)
    os.chmod(order_dst, 0o600)
    log("initializing campaign " + CAMPAIGN)
    p = must([str(VIBE), "m5", "init", "--db", str(ROOT / "state.db"), "--campaign", CAMPAIGN,
              "--protocol", PROTOCOL_BODY, "--run-order", str(order_dst),
              "--global-cap", "10.70", "--run-cap", "3.21", "--timeout", "12h"])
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
    return f"r3-s{s['slot']:02d}-{s['project'].lower()}-r{s['repetition']}-{s['arm'].lower()}"

def prepare_ab(s, run_id, slot_dir):
    baseline = BASELINES[s["project"]]
    ws = slot_dir / "workspace"
    if ws.exists():
        shutil.rmtree(ws)
    must(["git", "clone", "-q", "--no-hardlinks", str(baseline), str(ws)])
    must(["git", "-C", str(ws), "checkout", "-q", BASELINE_COMMITS[s["project"]]])
    head = must(["git", "-C", str(ws), "rev-parse", "HEAD"]).stdout.strip()
    if head != BASELINE_COMMITS[s["project"]]:
        raise RuntimeError(f"workspace head mismatch {ws}: {head}")
    if s["arm"] == "B":
        dest = ws / "scripts/m5/arm-b-visible-check.sh"
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(CLONE / "scripts/m5/arm-b-visible-check.sh", dest)
        os.chmod(dest, 0o755)
    home = slot_dir / "arm-home"
    for d in [home, home / "config", home / "cache", home / "data", home / "state"]:
        d.mkdir(parents=True, exist_ok=True)
        os.chmod(d, 0o700)
    template = (CLONE / "scripts/m5/host-sandbox.sb").read_text()
    profile_text = (template.replace("__PROTECTED__", str(PROTECTED))
                    .replace("__KEYFILE__", str(KEYS))
                    .replace("__WORKSPACE__", str(ws))
                    .replace("__TMP__", str(home)))
    profile = slot_dir / "sandbox.sb"
    profile.write_text(profile_text)
    os.chmod(profile, 0o600)
    cfg = json.load(open(CONFIGS / f"{s['project']}.json"))
    prompt = cfg["message"]
    log_path = ROOT / "logs" / f"slot-{s['slot']:02d}.log"
    env = os.environ.copy()
    env.update({
        "HOME": str(home), "XDG_CONFIG_HOME": str(home / "config"),
        "XDG_CACHE_HOME": str(home / "cache"), "XDG_DATA_HOME": str(home / "data"),
        "XDG_STATE_HOME": str(home / "state"), "TMPDIR": str(home),
    })
    cmd = [str(VIBE), "m5", "run", "--db", str(ROOT / "state.db"), "--campaign", CAMPAIGN,
           "--slot", str(s["slot"]), "--run-id", run_id, "--arm", s["arm"],
           "--provider-key-file", str(KEYS), "--workspace", str(ws),
           "--", SANDBOX, "-f", str(profile), str(OPENCODE), "run", "--pure", "--format", "json",
           "--dir", str(ws), "--title", f"M5 R3 measured {s['arm']} {run_id}",
           "--model", "vibe-gateway/deepseek-v4.1-flash", "--agent", "build", prompt]
    return cmd, env, log_path

def podman_machine_exists(name):
    p = run(["podman", "machine", "inspect", name], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    if p.returncode == 0:
        return True
    return False

def init_modcache(project, source):
    cache = ROOT / "modcache" / project
    marker = cache / ".download-ok"
    if not marker.exists():
        if cache.exists():
            shutil.rmtree(cache)
        cache.parent.mkdir(parents=True, exist_ok=True)
        cache.mkdir(mode=0o700)
        env = os.environ.copy()
        env.update({"GOMODCACHE": str(cache), "GOTOOLCHAIN": "go1.27.5"})
        log(f"downloading verifier module cache for {project}")
        p = run(["go", "mod", "download"], cwd=str(source), env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        if p.returncode != 0:
            raise RuntimeError(f"go mod download failed for {project}:\n{p.stdout}")
        must(["chmod", "-R", "a+rX", str(cache)])
        must(["chmod", "755", str(cache)])
        marker.write_text("ok\n")
        os.chmod(marker, 0o600)
    return cache

def prepare_c(s, run_id, slot_dir):
    fixture = slot_dir / "fixture"
    if fixture.exists():
        shutil.rmtree(fixture)
    fixture.mkdir(mode=0o700)
    for d in ["control", "records", "proofs", "stages", "stages/.outputs", "protected", "run", "bin", "source"]:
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
    cache = init_modcache(s["project"], fixture / "source")
    st = must(["git", "-C", str(fixture / "source"), "status", "--porcelain"]).stdout.strip()
    if st:
        raise RuntimeError(f"C source dirty after mod download: {st}")
    dest_cache = fixture / "verifier-modcache"
    must(["cp", "-al", str(cache), str(dest_cache)])
    cfg = json.load(open(CONFIGS / f"{s['project']}.json"))
    vm = f"vibe-m5r3-{STAMP}-s{s['slot']:02d}"
    storage = f"/var/tmp/m5r3-{STAMP}-s{s['slot']:02d}-storage"
    runroot = f"/var/tmp/m5r3-{STAMP}-s{s['slot']:02d}-runroot"
    remote = f"/var/tmp/m5r3-{STAMP}-s{s['slot']:02d}-controller"
    cfg.update({
        "root": str(fixture), "state_root": str(ROOT), "run_dir": str(fixture / "run"),
        "source": str(fixture / "source"), "control": str(fixture / "control"),
        "stages": str(fixture / "stages"), "records": str(fixture / "records"),
        "proofs": str(fixture / "proofs"), "protected": str(fixture / "protected"),
        "plan_schema": str(fixture / "plan.schema.json"),
        "review_schema": str(fixture / "review.schema.json"),
        "relay_binary": str(fixture / "bin/vibe-m2-relay"),
        "machine": vm, "vm_name": vm, "connection": vm,
        "remote_controller": remote,
        "podman_storage_root": storage, "podman_run_root": runroot,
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
    log(f"slot {s['slot']} creating VM {vm}")
    if podman_machine_exists(vm):
        run(["podman", "machine", "rm", "-f", vm])
    must(["podman", "machine", "init", vm, "--provider", "libkrun", "--cpus", "2", "--memory", "2048", "--disk-size", "20", "-v", f"{fixture}:/fence"], stdout=subprocess.DEVNULL)
    must(["podman", "machine", "start", vm], stdout=subprocess.DEVNULL)
    for _ in range(60):
        if run(["podman", "machine", "ssh", vm, "--", "podman", "info"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0:
            break
        time.sleep(1)
    else:
        raise RuntimeError("podman guest not ready")
    must(["podman", "machine", "ssh", vm, "--", "mkdir", "-p", storage, runroot])
    must(["podman", "machine", "ssh", vm, "--", "chmod", "700", storage, runroot])
    for tar in ["opencode.tar", "golang.tar"]:
        with open(IMAGES / tar, "rb") as inp:
            p = subprocess.run(["podman", "machine", "ssh", vm, "--", "podman", "--root", storage, "--runroot", runroot, "load"], stdin=inp, stdout=subprocess.DEVNULL)
        if p.returncode != 0:
            raise RuntimeError(f"image load failed {tar}")
    for image in ["sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8", "sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258"]:
        must(["podman", "machine", "ssh", vm, "--", "podman", "--root", storage, "--runroot", runroot, "image", "exists", image])
    must(["podman", "machine", "ssh", vm, "--", "cp", "/fence/bin/vibe-phaseb-linux-arm64", remote])
    must(["podman", "machine", "ssh", vm, "--", "chmod", "700", remote])
    must(["podman", "machine", "ssh", vm, "--", "sync", remote])
    local_hash = sha(fixture / "bin/vibe-phaseb-linux-arm64")
    guest_hash = must(["podman", "machine", "ssh", vm, "--", "sha256sum", remote]).stdout.split()[0]
    if local_hash != guest_hash:
        raise RuntimeError("guest controller digest mismatch")
    log(f"slot {s['slot']} initializing authority")
    must([str(HELPER), str(cfg_path), str(ROOT / "state.db")])
    cmd = [str(VIBE), "m5", "run", "--db", str(ROOT / "state.db"), "--campaign", CAMPAIGN,
           "--slot", str(s["slot"]), "--run-id", run_id, "--arm", "C", "--phaseb-config", str(cfg_path)]
    return cmd, os.environ.copy(), ROOT / "logs" / f"slot-{s['slot']:02d}.log", vm, fixture

def cleanup_c(vm, fixture):
    try:
        run(["podman", "machine", "stop", vm], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        run(["podman", "machine", "rm", "-f", vm], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    except Exception as e:
        log(f"VM cleanup warning {vm}: {e}")
    mod = fixture / "verifier-modcache"
    if mod.exists():
        shutil.rmtree(mod, ignore_errors=True)

def main():
    ROOT.mkdir(parents=True, exist_ok=True)
    os.chmod(ROOT, 0o700)
    (ROOT / "logs").mkdir(exist_ok=True)
    os.chmod(ROOT / "logs", 0o700)
    log("starting measured campaign runner")
    verify_preflight()
    log("preflight re-check PASS")
    init_campaign()
    slots = load_slots()
    if len(slots) != 45:
        raise RuntimeError(f"expected 45 slots, got {len(slots)}")
    for s in slots:
        status, existing_id = slot_status(s["slot"])
        if status != "pending":
            log(f"slot {s['slot']} {s['project']}-R{s['repetition']} {s['arm']} already {status}; skip")
            continue
        run_id = slot_run_id(s)
        slot_dir = ROOT / "slots" / run_id
        if slot_dir.exists():
            shutil.rmtree(slot_dir)
        slot_dir.mkdir(parents=True, mode=0o700)
        os.chmod(slot_dir, 0o700)
        log(f"slot {s['slot']} start {run_id} project={s['project']} arm={s['arm']}")
        t0 = time.time()
        vm = None
        fixture = None
        try:
            if s["arm"] in ("A", "B"):
                cmd, env, log_path = prepare_ab(s, run_id, slot_dir)
            else:
                cmd, env, log_path, vm, fixture = prepare_c(s, run_id, slot_dir)
            with open(log_path, "w") as lf:
                p = subprocess.run(cmd, env=env, stdout=lf, stderr=subprocess.STDOUT)
            log(f"slot {s['slot']} command exit={p.returncode} elapsed={time.time()-t0:.1f}s log={log_path}")
        except Exception as e:
            log(f"slot {s['slot']} PREP/RUN EXCEPTION: {e}")
            traceback.print_exc()
        finally:
            if vm is not None:
                cleanup_c(vm, fixture)
        status, rid = slot_status(s["slot"])
        log(f"slot {s['slot']} db_status={status} run_id={rid}")
        if status == "pending":
            log(f"slot {s['slot']} admission did not start; stopping campaign loop to respect coordinator block")
            break
        if status == "running":
            log(f"slot {s['slot']} left running after error; stopping campaign loop")
            break
    log("loop finished; writing report")
    p = run([str(VIBE), "m5", "report", "--db", str(ROOT / "state.db"), "--campaign", CAMPAIGN, "--out", str(ROOT / "report.md")], capture_output=True)
    log(f"report exit={p.returncode} stderr={p.stderr.strip()}")
    try:
        log("campaign status=" + str(db_status()))
    except Exception as e:
        log(f"could not read campaign status: {e}")

if __name__ == "__main__":
    main()
