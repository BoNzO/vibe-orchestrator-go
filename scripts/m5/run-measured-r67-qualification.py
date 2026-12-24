#!/usr/bin/env python3
"""R67 final C-only 15-slot qualification runner.

Runs the 15 arm C qualification slots (P1-P5 x3) on fresh per-slot
fixtures and VMs under a new campaign with explicit 10.70 USD global cap,
1.00 USD per-run cap and 12-hour deadline. Each arm C config binds task-scope repository
build/vet/test checks and its run-scope project go-test check; known
cross-domain settlement, unknown-cost, incident, pending-intent, budget and
infrastructure stops remain fail-closed. The runner never resumes an existing
campaign and makes no provider call by itself.
"""
import csv, hashlib, json, os, shutil, sqlite3, subprocess, sys, time, traceback
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import disk_guard_d65 as disk_guard
import r14_preflight
import arm_c_preflight
import baseline_preflight
import c_only_policy_v3 as c_only_policy

BASE = Path.home() / "AIorchestrator"
STAMP = "20261224T124000Z"
ROOT = BASE / "m5-measured-r67-qualification" / STAMP
CAMPAIGN = "m5-measured-r67-qualification"
PROTOCOL_BODY = "5c701e76f2f579a2f883b2db8bf56f4169fe8592072cd52c4b4eb6782fadcf8a"
RUN_ORDER_SHA = "3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027"
CODE_COMMIT = "532e6473dfe7e7d9f427b2dba66701ef735ed8ff"
POLICY_SHA = "98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93"
CLONE = BASE / "m5-runtime/clean-532e647"
BUILD = BASE / "m5-runtime/build-532e647"
CONFIGS = BASE / "m5-runtime/measured-configs-r67-qualification"
PROTECTED = BASE / "m5-protected"
OPENCODE = BASE / "m5-runtime/opencode-1.18.34/node_modules/.bin/opencode"
IMAGES = BASE / "m5-runtime/images"
HELPER = BASE / "m5-freeze-inputs/m5-init-authority"
VIBE = BUILD / "vibe"
POLICY_SCRIPT = Path(__file__).resolve().parent / "c_only_policy_v3.py"
ORDER_SOURCE = Path(__file__).resolve().parent.parent.parent / "tests/benchmark/m5/run-order-r67-qualification-c.csv"
PROBE_SCRIPT = Path(__file__).resolve().parent / "usd_probe_v3.py"
BASELINES_ROOT = Path(baseline_preflight.PERSISTENT_BASELINE_ROOT)
BASELINES = {
    project: BASELINES_ROOT / spec["dir"]
    for project, spec in baseline_preflight.BASELINE_SPECS.items()
}
BASELINE_COMMITS = {
    "P1": "361889026b2c39504cce1982bcc084b49ceba161",
    "P2": "836b87a4b7edecebc8eee56438a11db778cc325b",
    "P3": "1a14891bd27d46d4bacbe1164493d2d6ce4a4a41",
    "P4": "90cdcde2a969a5a9f176f9116bfe7e91b153c1c8",
    "P5": "bf11267da93ebdf53a9722c940d497be97d94454",
}
PUBLIC_CHECKS = {
    "P1": ("internal/cli/m5_public_test.go", "e6059cdd7b1dfb400f4735eeaf322f6fe784441b5877bc78c317f6e7af187295"),
    "P2": ("internal/api/m5_public_test.go", "d9a6b213521b85ba0b97f9dea632bb5bd81b590f465f9dc13f8ddf20dea0a02a"),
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

def load_slots_from(path):
    rows = []
    with open(path, newline="") as f:
        for r in csv.DictReader(f):
            rows.append({"slot": int(r["slot"]), "block": r["block"], "project": r["project"],
                         "repetition": int(r["repetition"]), "position": int(r["position"]),
                         "arm": r["arm"], "block_order": r["block_order"]})
    return rows

EXPECTED_ORDER = (
    {'slot': 1, 'block': 'P1-R1', 'project': 'P1', 'repetition': 1, 'position': 3, 'arm': 'C', 'block_order': 'ABC'},
    {'slot': 2, 'block': 'P2-R1', 'project': 'P2', 'repetition': 1, 'position': 2, 'arm': 'C', 'block_order': 'BCA'},
    {'slot': 3, 'block': 'P3-R1', 'project': 'P3', 'repetition': 1, 'position': 1, 'arm': 'C', 'block_order': 'CAB'},
    {'slot': 4, 'block': 'P4-R1', 'project': 'P4', 'repetition': 1, 'position': 3, 'arm': 'C', 'block_order': 'ABC'},
    {'slot': 5, 'block': 'P5-R1', 'project': 'P5', 'repetition': 1, 'position': 2, 'arm': 'C', 'block_order': 'BCA'},
    {'slot': 6, 'block': 'P3-R2', 'project': 'P3', 'repetition': 2, 'position': 3, 'arm': 'C', 'block_order': 'ABC'},
    {'slot': 7, 'block': 'P4-R2', 'project': 'P4', 'repetition': 2, 'position': 2, 'arm': 'C', 'block_order': 'BCA'},
    {'slot': 8, 'block': 'P5-R2', 'project': 'P5', 'repetition': 2, 'position': 1, 'arm': 'C', 'block_order': 'CAB'},
    {'slot': 9, 'block': 'P1-R2', 'project': 'P1', 'repetition': 2, 'position': 2, 'arm': 'C', 'block_order': 'BCA'},
    {'slot': 10, 'block': 'P2-R2', 'project': 'P2', 'repetition': 2, 'position': 1, 'arm': 'C', 'block_order': 'CAB'},
    {'slot': 11, 'block': 'P5-R3', 'project': 'P5', 'repetition': 3, 'position': 3, 'arm': 'C', 'block_order': 'ABC'},
    {'slot': 12, 'block': 'P1-R3', 'project': 'P1', 'repetition': 3, 'position': 1, 'arm': 'C', 'block_order': 'CAB'},
    {'slot': 13, 'block': 'P2-R3', 'project': 'P2', 'repetition': 3, 'position': 3, 'arm': 'C', 'block_order': 'ABC'},
    {'slot': 14, 'block': 'P3-R3', 'project': 'P3', 'repetition': 3, 'position': 2, 'arm': 'C', 'block_order': 'BCA'},
    {'slot': 15, 'block': 'P4-R3', 'project': 'P4', 'repetition': 3, 'position': 1, 'arm': 'C', 'block_order': 'CAB'},
)
TOTAL_SLOTS = len(EXPECTED_ORDER)

def validate_qualification_order(slots):
    if not isinstance(slots, list) or len(slots) != TOTAL_SLOTS:
        return [f"expected exactly {TOTAL_SLOTS} qualification C slot"]
    errors = []
    for index, want_row in enumerate(EXPECTED_ORDER):
        if index >= len(slots) or not isinstance(slots[index], dict):
            errors.append(f"slot row {index + 1} is not an object")
            continue
        row = slots[index]
        for field, want in want_row.items():
            got = row.get(field)
            if field in ("slot", "repetition", "position"):
                try:
                    got = int(got)
                except (TypeError, ValueError):
                    errors.append(f"slot row {index + 1} invalid {field}: {got!r}")
                    continue
            if got != want:
                errors.append(f"slot row {index + 1} {field}={got!r}, want {want!r}")
    return errors

def db_status(run_id=None):
    con = sqlite3.connect(ROOT / "state.db", timeout=30)
    try:
        if run_id is None:
            row = con.execute("select status from campaigns where id=?", (CAMPAIGN,)).fetchone()
        else:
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
    if sha(POLICY_SCRIPT) != POLICY_SHA:
        raise RuntimeError("c_only_policy_v3.py digest drift")
    order_src = ORDER_SOURCE
    if sha(order_src) != RUN_ORDER_SHA:
        raise RuntimeError("frozen R67 run-order digest drift")
    slots = load_slots_from(order_src)
    order_errors = validate_qualification_order(slots)
    if order_errors:
        raise RuntimeError("R67 qualification run order invalid: " + "; ".join(order_errors))
    cap_errors = c_only_policy.validate_caps(
        c_only_policy.C_GLOBAL_CAP_USD, c_only_policy.C_PER_RUN_CAP_USD,
        c_only_policy.MODEL_REQUEST_BOUNDS_USD,
    )
    if cap_errors:
        raise RuntimeError("R67 C-only caps invalid: " + "; ".join(cap_errors))
    expected = {
        BUILD / "vibe": "da15cb7d0e12ae8d07e4eb2b5ce0da5c25abaffcfdf059ad681096bc536cb6d4",
        BUILD / "vibe-phaseb-linux-arm64": "1acd6fdf29cce53b14603f1741ea778f37a18b4ba09a3f99188760313ff2d007",
        BUILD / "vibe-m2-relay": "987734fb36916ab1fd0a9205607b712f4b6d476f17bb6cc1f2415d7dafe786fa",
        OPENCODE: "7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea",
        CONFIGS / "manifest.json": "8cf4024ec995282ea660c2c07468fbe1b576556851a209fa66771c220237c084",
        CONFIGS / "manifest.sha256": "c85635b46c9c98e5d2c1f2a1853927f259a74986d382d0e9225e8049e802390f",
        PROBE_SCRIPT: "ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28",
        HELPER: "8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049",
        IMAGES / "golang.tar": "f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56",
        IMAGES / "opencode.tar": "67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1",
    }
    for path, want in expected.items():
        got = sha(path)
        if got != want:
            raise RuntimeError(f"digest drift {path}: {got} != {want}")
    relay_sha = expected[BUILD / "vibe-m2-relay"]
    cfg_errors = arm_c_preflight.validate_configs(CONFIGS, relay_sha, CAMPAIGN)
    if cfg_errors:
        raise RuntimeError("arm C config preflight failed: " + "; ".join(cfg_errors))
    baseline_errors = baseline_preflight.validate_baselines(str(BASELINES_ROOT))
    if baseline_errors:
        raise RuntimeError("persistent baseline preflight failed: " + "; ".join(baseline_errors))
    config_baseline_errors = baseline_preflight.validate_project_configs(CONFIGS, CONFIGS / "manifest.json", str(BASELINES_ROOT))
    if config_baseline_errors:
        raise RuntimeError("config baseline preflight failed: " + "; ".join(config_baseline_errors))
    for project, (target, want_sha) in PUBLIC_CHECKS.items():
        test_src = CLONE / "tests/benchmark/m5/public" / project.lower() / "m5_public_test.go.txt"
        if sha(test_src) != want_sha:
            raise RuntimeError(f"{project} public test digest drift")
        cfg = json.loads((CONFIGS / f"{project}.json").read_text())
        if cfg.get("policy", {}).get("protected_paths") != [target]:
            raise RuntimeError(f"{project} config does not bind public test target {target}")
        public_scope = None
        task_commands = []
        for check in cfg.get("policy", {}).get("checks", []):
            if check.get("id") == project.lower() + "-go-test":
                public_scope = check.get("scope")
            elif check.get("scope") == "task":
                task_commands.append(" ".join(check.get("command", [])))
            elif check.get("scope") not in (None, "run"):
                raise RuntimeError(f"{project} config check {check.get('id')} has invalid scope")
        if public_scope != "run":
            raise RuntimeError(f"{project} config public check is not run-scope only")
        if sorted(task_commands) != ["go build ./...", "go test ./...", "go vet ./..."]:
            raise RuntimeError(f"{project} config task checks invalid: {task_commands}")
        if cfg.get("policy", {}).get("run_only_protected_paths") != [target]:
            raise RuntimeError(f"{project} config public test is not run-only")
        if test_src.read_text().strip() not in cfg.get("message", ""):
            raise RuntimeError(f"{project} config message does not expose public test")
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
        raise RuntimeError("R67 campaign already exists; no automatic resume/replay is allowed")
    order_src = ORDER_SOURCE
    if sha(order_src) != RUN_ORDER_SHA:
        raise RuntimeError("frozen run-order digest drift")
    if validate_qualification_order(load_slots_from(order_src)):
        raise RuntimeError("frozen qualification run order invalid")
    order_dst = ROOT / "order.csv"
    shutil.copy2(order_src, order_dst)
    os.chmod(order_dst, 0o600)
    log("initializing campaign " + CAMPAIGN)
    p = must([str(VIBE), "m5", "init", "--db", str(ROOT / "state.db"), "--campaign", CAMPAIGN,
              "--protocol", PROTOCOL_BODY, "--run-order", str(order_dst),
              "--global-cap", "10.70", "--run-cap", "1.00",
              "--min-free-bytes", str(int(disk_guard.SLOT_FLOOR_FREE_BYTES)), "--timeout", "12h"])
    with open(ROOT / "logs/init.json", "w") as f:
        f.write(p.stdout)
    log("campaign initialized: " + p.stdout.strip().replace("\n", " "))

def slot_run_id(s):
    return f"r67-s{s['slot']:02d}-{s['project'].lower()}-r{s['repetition']}-{s['arm'].lower()}"

def vm_name(slot):
    assert len(f"vibe-m5r67-s{slot:02d}") <= 30
    return f"vibe-m5r67-s{slot:02d}"

def podman_machine_exists(name):
    p = run(["podman", "machine", "inspect", name], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    return p.returncode == 0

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
    if s["project"] in PUBLIC_CHECKS:
        target, want_sha = PUBLIC_CHECKS[s["project"]]
        public_src = CLONE / "tests/benchmark/m5/public" / s["project"].lower() / "m5_public_test.go.txt"
        public_dst = fixture / "protected" / target
        public_dst.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(public_src, public_dst)
        os.chmod(public_dst, 0o600)
        if sha(public_dst) != want_sha:
            raise RuntimeError(f"{s['project']} public test copy digest mismatch")
    cfg = json.load(open(CONFIGS / f"{s['project']}.json"))
    vm = vm_name(s["slot"])
    storage = f"/var/tmp/m5r67-{STAMP}-s{s['slot']:02d}-storage"
    runroot = f"/var/tmp/m5r67-{STAMP}-s{s['slot']:02d}-runroot"
    remote = f"/var/tmp/m5r67-{STAMP}-s{s['slot']:02d}-controller"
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
    must(["podman", "machine", "init", vm, "--provider", "libkrun", "--cpus", "2", "--memory", "4096", "--disk-size", "20", "-v", f"{fixture}:/fence"], stdout=subprocess.DEVNULL)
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
        log(f"VM cleanup error {vm}: {e}")
    if podman_machine_exists(vm):
        log(f"VM cleanup FAILED: {vm} still present; refusing further slots")
        return False
    return True

def policy_snapshot(run_id, log_path, teardown_ok):
    con = sqlite3.connect(ROOT / "state.db", timeout=30)
    con.row_factory = sqlite3.Row
    try:
        row = con.execute("select status from campaign_runs where campaign_id=? and run_id=?", (CAMPAIGN, run_id)).fetchone()
        run_status = row["status"] if row else None
        run_ids = [r["run_id"] for r in con.execute("select run_id from campaign_runs where campaign_id=? and run_id is not null", (CAMPAIGN,))]
        total_unknown = con.execute(
            "select count(*) from campaign_calls where campaign_id=? and (state='unknown' or cost_provenance='unknown' or (state='observed' and cost_usd is null))",
            (CAMPAIGN,),
        ).fetchone()[0]
        open_incidents = con.execute("select count(*) from execution_incidents where status='open'").fetchone()[0] + con.execute("select count(*) from execution_domain_incidents where status='open'").fetchone()[0]
        pending_intents = 0
        if run_ids:
            placeholders = ",".join("?" for _ in run_ids)
            pending_intents = con.execute(f"select count(*) from execution_intents where run_id in ({placeholders}) and phase!='settled'", tuple(run_ids)).fetchone()[0]
        observed_containers = con.execute(
            "select count(*) from execution_effects e join execution_intents i on e.intent_id=i.id where i.run_id=? and e.kind='container' and e.state='observed'",
            (run_id,),
        ).fetchone()[0]
        lifecycle_rows = list(con.execute("select workspace, phase from execution_intents where run_id=?", (run_id,)))
        lifecycle_intents = sum(1 for w, _ in lifecycle_rows if w.endswith("/run/execution-repo"))
        admission_passed = any(w.endswith("/run/execution-repo") and phase in ("authorized", "settled") for w, phase in lifecycle_rows)
        settled_lifecycle_intents = sum(1 for w, phase in lifecycle_rows if w.endswith("/run/execution-repo") and phase == "settled")
        bound_lifecycle_results = con.execute(
            "select count(*) from execution_results r join execution_intents i on i.id=r.intent_id "
            "where i.run_id=? and i.workspace like ? and i.phase='settled'",
            (run_id, "%/run/execution-repo"),
        ).fetchone()[0]
        project_row = con.execute("select project from campaign_runs where campaign_id=? and run_id=?", (CAMPAIGN, run_id)).fetchone()
        public_checks_passed = False
        if project_row is not None:
            check_id = project_row["project"].lower() + "-go-test"
            for (manifest_raw,) in con.execute("select manifest_json from verification_manifests where run_id=? and status='passed' and scope='run'", (run_id,)):
                try:
                    manifest_obj = json.loads(manifest_raw)
                except Exception:
                    continue
                for result in manifest_obj.get("results", []):
                    if result.get("id") == check_id and result.get("passed") is True:
                        public_checks_passed = True
                        break
    finally:
        con.close()
    log_text = Path(log_path).read_text(errors="replace") if Path(log_path).exists() else ""
    return {
        "teardown_ok": bool(teardown_ok),
        "run_status": run_status,
        "unknown_calls": int(total_unknown),
        "open_incidents": int(open_incidents),
        "pending_intents": int(pending_intents),
        "observed_containers": int(observed_containers),
        "lifecycle_intents": int(lifecycle_intents),
        "admission_passed": bool(admission_passed),
        "settled_lifecycle_intents": int(settled_lifecycle_intents),
        "bound_lifecycle_results": int(bound_lifecycle_results),
        "public_checks_passed": bool(public_checks_passed),
        "log": log_text,
    }

def run_slot(s):
    run_id = slot_run_id(s)
    status, existing = slot_status(s["slot"])
    if status != "pending" or existing not in (None, ""):
        raise RuntimeError(f"slot {s['slot']} is not pending (status={status!r} run_id={existing!r}); R67 does not resume/replay")
    slot_dir = ROOT / "slots" / run_id
    if slot_dir.exists():
        raise RuntimeError(f"slot directory already exists for {run_id}; R67 requires fresh slots")
    slot_dir.mkdir(parents=True, mode=0o700)
    os.chmod(slot_dir, 0o700)
    free = disk_guard.require_slot_start(str(BASE), str(ROOT))
    retained = disk_guard.retained_bytes(str(ROOT))
    log(f"slot {s['slot']} start {run_id} project={s['project']} arm={s['arm']} free={free} retained={retained}")
    t0 = time.time()
    vm = None
    fixture = None
    cleanup_ok = False
    log_path = ROOT / "logs" / f"slot-{s['slot']:02d}.log"
    try:
        cmd, env, log_path, vm, fixture = prepare_c(s, run_id, slot_dir)
        with open(log_path, "w") as lf:
            p = subprocess.run(cmd, env=env, stdout=lf, stderr=subprocess.STDOUT)
        log(f"slot {s['slot']} command exit={p.returncode} elapsed={time.time()-t0:.1f}s log={log_path}")
    except Exception as e:
        log(f"slot {s['slot']} PREP/RUN EXCEPTION: {e}")
        traceback.print_exc()
    finally:
        if vm is not None:
            cleanup_ok = cleanup_c(vm, fixture)
    status, rid = slot_status(s["slot"])
    log(f"slot {s['slot']} db_status={status} run_id={rid} teardown_ok={cleanup_ok}")
    capacity_ok = True
    try:
        free = disk_guard.require_slot_start(str(BASE), str(ROOT))
        retained = disk_guard.retained_bytes(str(ROOT))
        log(f"slot {s['slot']} capacity post-slot free={free} retained={retained}")
    except Exception as e:
        capacity_ok = False
        log(f"slot {s['slot']} capacity STOP after slot: {e}")
    snapshot = policy_snapshot(run_id, log_path, cleanup_ok)
    phase = f"slot{s['slot']}"
    stop_reasons = []
    if not capacity_ok:
        stop_reasons.append("capacity stop after slot")
    if not snapshot.get("teardown_ok", False):
        stop_reasons.append("VM teardown failed")
    status = snapshot.get("run_status")
    if status not in ("completed", "failed"):
        stop_reasons.append(f"slot did not reach terminal status: {status!r}")
    if int(snapshot.get("unknown_calls", 0) or 0) != 0:
        stop_reasons.append("unknown cost present")
    if int(snapshot.get("open_incidents", 0) or 0) != 0:
        stop_reasons.append("open incident present")
    if int(snapshot.get("pending_intents", 0) or 0) != 0:
        stop_reasons.append("unsettled intent present")
    log_text = (snapshot.get("log") or "").lower()
    hits = [m for m in c_only_policy.AUDIT_FAILURE_MARKERS + c_only_policy.INFRA_STOP_MARKERS if m in log_text]
    if hits:
        stop_reasons.append("infrastructure/audit failure: " + hits[0])
    last = s["slot"] >= TOTAL_SLOTS
    if stop_reasons:
        decision = {"action": "stop", "reason": "; ".join(stop_reasons)}
    elif last:
        decision = {"action": "end", "reason": "final qualification slot reached"}
    else:
        decision = {"action": "continue", "reason": "fresh-domain next slot"}
    with open(ROOT / f"policy-{phase}.json", "w") as f:
        json.dump({"phase": phase, "run_id": run_id, "snapshot": {k: v for k, v in snapshot.items() if k != "log"}, "decision": decision}, f, indent=2, sort_keys=True)
        f.write("\n")
    log(f"{phase} policy decision: {json.dumps(decision, sort_keys=True)}")
    if decision["action"] == "continue":
        return True
    if last:
        log("slot 15 qualification complete; final C-only 15-slot campaign ends")
    else:
        log("qualification campaign stopped; remaining slots preserved pending")
    return False

def main():
    ROOT.mkdir(parents=True, exist_ok=True)
    os.chmod(ROOT, 0o700)
    (ROOT / "logs").mkdir(exist_ok=True)
    os.chmod(ROOT / "logs", 0o700)
    log("starting R67 final C-only 15-slot qualification runner")
    verify_preflight()
    disk_guard.require_preflight(str(BASE))
    machines = json.loads(must(["podman", "machine", "list", "--format", "json"]).stdout)
    errs = r14_preflight.validate_machines(machines)
    psout = must(["ps", "-ef"]).stdout
    errs += [f"active R12 process present: {line}" for line in r14_preflight.active_r12_processes(psout)]
    if errs:
        raise RuntimeError("Podman preflight failed: " + "; ".join(errs))
    log("preflight re-check PASS (capacity, configs, order, caps, policy, Podman inventory; historical R12 VM preserved)")
    init_campaign()
    slots = load_slots_from(ROOT / "order.csv")
    errors = validate_qualification_order(slots)
    if errors:
        raise RuntimeError("run order invalid after copy: " + "; ".join(errors))
    for s in slots:
        if run_allowed := run_slot(s):
            continue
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
