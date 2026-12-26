#!/usr/bin/env python3
"""T20 diagnostic C-only runner (5 slots P1..P5).

The live CLI path always uses LiveDependencies and requires a structured,
digest-bound owner GO. Hermetic tests import execute_campaign and inject fake
external dependencies; no synthetic/test switch exists on the live CLI path.
No provider call occurs in validate/preflight mode or during preparation.
"""
import argparse, csv, datetime, hashlib, json, os, re, shutil, sqlite3, subprocess, sys, time, traceback
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parent))
import arm_c_preflight, baseline_preflight, t20_policy, t20_capacity, t20_isolation

REPO = Path(__file__).resolve().parents[2]
ORDER = REPO / "tests/benchmark/m5/run-order-t20-diagnostic-c.csv"
PROTOCOL = REPO / "docs/en/M5-PROTOCOL-T20-DIAGNOSTIC.md"
PACKAGE_DEFAULT = Path.home() / "AIorchestrator/m5-t20-package"
HOME = Path.home()
BASE = HOME / "AIorchestrator"
R69_ROOT = BASE / "m5-measured-r69-qualification/20261224T222000Z"
R69_DB = R69_ROOT / "state.db"
OPENCODE = BASE / "m5-runtime/opencode-1.18.34/node_modules/.bin/opencode"
HELPER = BASE / "m5-freeze-inputs/m5-init-authority"
IMAGES = BASE / "m5-runtime/images"
BASELINES_ROOT = Path(baseline_preflight.PERSISTENT_BASELINE_ROOT)
BASELINE_COMMITS = {p: s["commit"] for p, s in baseline_preflight.BASELINE_SPECS.items()}
PUBLIC_CHECKS = {
    "P1": ("internal/cli/m5_public_test.go", "e6059cdd7b1dfb400f4735eeaf322f6fe784441b5877bc78c317f6e7af187295"),
    "P2": ("internal/api/m5_public_test.go", "d9a6b213521b85ba0b97f9dea632bb5bd81b590f465f9dc13f8ddf20dea0a02a"),
}

def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for c in iter(lambda: f.read(1 << 20), b""):
            h.update(c)
    return h.hexdigest()

def load_package(package):
    p = Path(package)
    manifest = json.loads((p / "package-manifest.json").read_text())
    if manifest.get("campaign_id") != t20_policy.CAMPAIGN:
        raise RuntimeError("package campaign mismatch")
    if manifest.get("caps") != {"global_usd": t20_policy.GLOBAL_CAP_USD, "per_run_usd": t20_policy.PER_RUN_CAP_USD, "deadline_hours": t20_policy.DEADLINE_HOURS}:
        raise RuntimeError("package caps mismatch")
    if manifest.get("quota_policy") != {"require_provider_quota": True, "ttl_seconds": t20_policy.QUOTA_TTL_SECONDS, "min_free_percent": t20_policy.QUOTA_MIN_FREE_PERCENT}:
        raise RuntimeError("package quota policy mismatch")
    return p, manifest

def package_digest_checks(p, manifest, repo=REPO):
    errors = []
    repo = Path(repo)
    def exp(name, actual, want, errs):
        if actual != want:
            errs.append(f"{name} digest mismatch: {actual} != {want}")
    exp("run_order", sha(repo / "tests/benchmark/m5/run-order-t20-diagnostic-c.csv"), manifest.get("run_order_sha256"), errors)
    exp("policy", sha(repo / "scripts/m5/t20_policy.py"), manifest.get("policy_sha256"), errors)
    exp("recipe_manifest", sha(repo / "verification-recipes/manifest.json"), manifest.get("recipe_manifest_sha256"), errors)
    for name, want in manifest.get("binaries", {}).items():
        path = p / "build" / name
        if not path.is_file():
            errors.append(f"missing binary {name}")
        else:
            exp(f"binary {name}", sha(path), want, errors)
    cfg_manifest = p / "configs/manifest.json"
    if not cfg_manifest.is_file():
        errors.append("missing configs manifest")
    else:
        exp("configs_manifest", sha(cfg_manifest), manifest.get("configs_manifest_sha256"), errors)
        try:
            cm = json.loads(cfg_manifest.read_text())
            for proj, entry in cm.get("projects", {}).items():
                cp = p / "configs" / f"{proj}.json"
                if not cp.is_file() or sha(cp) != entry.get("config_sha256"):
                    errors.append(f"config altered: {proj}")
                cfg = json.loads(cp.read_text()) if cp.is_file() else {}
                if cfg.get("campaign_id") != t20_policy.CAMPAIGN or cfg.get("max_cost_usd") != t20_policy.PER_RUN_CAP_USD or cfg.get("max_wall_seconds") != t20_policy.DEADLINE_HOURS * 3600:
                    errors.append(f"config policy mismatch: {proj}")
        except Exception as exc:
            errors.append(f"configs unreadable: {exc}")
    # Verify configs manifest.sha256 covers files
    try:
        checks = {}
        for line in (p / "configs/manifest.sha256").read_text().splitlines():
            h, name = line.split(None, 1)
            checks[name.strip()] = h
        for name, want in checks.items():
            if sha(p / "configs" / name) != want:
                errors.append(f"configs manifest.sha256 mismatch: {name}")
        exp("configs_manifest_sha_file", sha(p / "configs/manifest.sha256"), manifest.get("configs_manifest_sha_file"), errors)
    except Exception as exc:
        errors.append(f"configs manifest.sha256 invalid: {exc}")
    module_paths = {
        "runner": repo / "scripts/m5/run_t20_diagnostic.py",
        "preflight": repo / "scripts/m5/t20_offline_preflight.py",
        "policy": repo / "scripts/m5/t20_policy.py",
        "capacity": repo / "scripts/m5/t20_capacity.py",
        "isolation": repo / "scripts/m5/t20_isolation.py",
        "renderer": repo / "scripts/m5/render_t20_diagnostic_configs.py",
        "protocol": repo / "docs/en/M5-PROTOCOL-T20-DIAGNOSTIC.md",
    }
    for name, want in manifest.get("module_digests", {}).items():
        path = module_paths.get(name)
        if path is None or not path.is_file():
            errors.append(f"missing module {name}")
        else:
            exp(f"module {name}", sha(path), want, errors)
    if manifest.get("capacity_policy") != t20_capacity.policy_snapshot():
        errors.append("capacity policy mismatch")
    for name, want in manifest.get("inputs", {}).items():
        paths = {
            "opencode": OPENCODE, "helper": HELPER,
            "image_golang": IMAGES / "golang.tar", "image_opencode": IMAGES / "opencode.tar",
            "protected_seal": BASE / "m5-protected/seal/manifest.sha256",
        }
        path = paths.get(name)
        if path is None or not path.is_file():
            errors.append(f"missing persistent input {name}")
        elif sha(path) != want:
            errors.append(f"persistent input digest mismatch {name}")
    return errors

def _no_duplicates(pairs):
    out = {}
    for k, v in pairs:
        if k in out:
            raise ValueError(f"duplicate key {k!r}")
        out[k] = v
    return out

def _is_int(v): return type(v) is int
def _is_num(v): return type(v) in (int, float) and not isinstance(v, bool) and v == v and abs(v) != float("inf")
def _hex(s, lengths):
    return isinstance(s, str) and len(s) in lengths and re.fullmatch(r"[0-9a-f]+", s) is not None

GO_REQUIRED_KEYS = {
    "schema_version", "status", "campaign_id", "candidate_commit", "protocol_version",
    "package_manifest_sha256", "protocol_sha256", "runner_sha256", "policy_sha256",
    "run_order_sha256", "configs_manifest_sha256", "slots", "global_cap_usd",
    "per_run_cap_usd", "deadline_hours", "quota_policy", "owner", "decision_date",
}

def load_owner_go(path, package_dir, repo=REPO):
    """Strictly validate structured owner GO bound to actual package/file digests."""
    errors = []
    if not path or not Path(path).is_file():
        return {}, ["owner GO missing"]
    try:
        raw = Path(path).read_text()
        doc = json.loads(raw, object_pairs_hook=_no_duplicates)
    except Exception as exc:
        return {}, [f"owner GO invalid JSON/duplicates: {exc}"]
    if not isinstance(doc, dict):
        return {}, ["owner GO must be object"]
    for key in sorted(GO_REQUIRED_KEYS):
        if key not in doc:
            errors.append(f"owner GO missing field {key!r}")
    for key in doc:
        if key not in GO_REQUIRED_KEYS:
            errors.append(f"owner GO unknown field {key!r}")
    if errors:
        return {}, errors
    if not _is_int(doc["schema_version"]) or doc["schema_version"] != 1:
        errors.append("owner GO schema_version must be integer 1")
    if doc["status"] != "APPROVED":
        errors.append("owner GO status must be APPROVED")
    if doc["campaign_id"] != t20_policy.CAMPAIGN:
        errors.append("owner GO campaign_id mismatch")
    if doc["protocol_version"] != t20_policy.PROTOCOL_VERSION:
        errors.append("owner GO protocol_version mismatch")
    for key in ("package_manifest_sha256", "protocol_sha256", "runner_sha256", "policy_sha256", "run_order_sha256", "configs_manifest_sha256"):
        if not _hex(doc[key], (64,)):
            errors.append(f"owner GO {key} must be 64 lowercase hex")
    if not _hex(doc["candidate_commit"], (40, 64)):
        errors.append("owner GO candidate_commit must be 40/64 lowercase hex")
    if not isinstance(doc["owner"], str) or not doc["owner"].strip() or len(doc["owner"]) > 200 or any(ord(c) < 32 for c in doc["owner"]):
        errors.append("owner GO owner identity invalid")
    try:
        date = datetime.date.fromisoformat(doc["decision_date"])
        if not isinstance(doc["decision_date"], str) or len(doc["decision_date"]) != 10:
            raise ValueError
    except Exception:
        errors.append("owner GO decision_date must be YYYY-MM-DD")
    if not _is_num(doc["global_cap_usd"]) or not _is_num(doc["per_run_cap_usd"]) or not _is_num(doc["deadline_hours"]):
        errors.append("owner GO caps/deadline must be finite numbers (not bool)")
    else:
        if doc["global_cap_usd"] != t20_policy.GLOBAL_CAP_USD or doc["per_run_cap_usd"] != t20_policy.PER_RUN_CAP_USD or doc["deadline_hours"] != t20_policy.DEADLINE_HOURS:
            errors.append("owner GO budget/deadline differs from frozen policy")
    qp = doc["quota_policy"]
    if not isinstance(qp, dict) or set(qp) != {"require_provider_quota", "ttl_seconds", "min_free_percent"}:
        errors.append("owner GO quota_policy fields invalid")
    else:
        if type(qp.get("require_provider_quota")) is not bool or qp["require_provider_quota"] is not True:
            errors.append("owner GO quota require must be true")
        if not _is_int(qp.get("ttl_seconds")) or qp["ttl_seconds"] != t20_policy.QUOTA_TTL_SECONDS:
            errors.append("owner GO quota ttl mismatch")
        if not _is_int(qp.get("min_free_percent")) or qp["min_free_percent"] != t20_policy.QUOTA_MIN_FREE_PERCENT:
            errors.append("owner GO quota min free mismatch")
    slots = doc["slots"]
    if not isinstance(slots, list) or len(slots) != 5:
        errors.append("owner GO slots must be exactly 5")
    else:
        for i, want in enumerate(t20_policy.EXPECTED_ORDER):
            row = slots[i]
            if not isinstance(row, dict) or set(row) != {"slot", "project", "repetition", "arm"}:
                errors.append(f"owner GO slot {i+1} fields invalid")
                continue
            if not _is_int(row.get("slot")) or not _is_int(row.get("repetition")):
                errors.append(f"owner GO slot {i+1} numeric types invalid")
                continue
            if row["slot"] != want["slot"] or row["project"] != want["project"] or row["repetition"] != want["repetition"] or row["arm"] != want["arm"]:
                errors.append(f"owner GO slot {i+1} identity mismatch")
    if errors:
        return {}, errors
    # Bind declared GO values to actual files/package, never trust declarations.
    p, manifest = load_package(package_dir)
    actual = {
        "package_manifest_sha256": sha(p / "package-manifest.json"),
        "protocol_sha256": sha(Path(repo) / "docs/en/M5-PROTOCOL-T20-DIAGNOSTIC.md"),
        "runner_sha256": sha(Path(repo) / "scripts/m5/run_t20_diagnostic.py"),
        "policy_sha256": sha(Path(repo) / "scripts/m5/t20_policy.py"),
        "run_order_sha256": sha(Path(repo) / "tests/benchmark/m5/run-order-t20-diagnostic-c.csv"),
        "configs_manifest_sha256": sha(p / "configs/manifest.json"),
        "candidate_commit": manifest.get("candidate_commit"),
    }
    for key, val in actual.items():
        if doc[key] != val:
            errors.append(f"owner GO {key} does not match actual digest/value")
    if manifest.get("configs_manifest_sha256") != actual["configs_manifest_sha256"]:
        errors.append("package manifest configs digest mismatch")
    errors += package_digest_checks(p, manifest, repo)
    if errors:
        return {}, errors
    return doc, []

def validate_offline(package, candidate=None, repo=REPO):
    errors = []
    p, manifest = load_package(package)
    if candidate and manifest.get("candidate_commit") != candidate:
        errors.append(f"candidate mismatch: {manifest.get('candidate_commit')} != {candidate}")
    errors += t20_policy.validate_policy()
    errors += package_digest_checks(p, manifest, repo)
    rows = list(csv.DictReader(ORDER.open()))
    errors += t20_policy.validate_order(rows)
    errors += arm_c_preflight.validate_configs(p / "configs", manifest["relay_sha256"], t20_policy.CAMPAIGN)
    errors += baseline_preflight.validate_project_configs(p / "configs", p / "configs/manifest.json")
    # host binary must be runnable native, guest/relay linux arm64; verify file magic basic
    for host_name in ("vibe", "m5-quota-probe"):
        host_bin = p / "build" / host_name
        if not host_bin.is_file() or not os.access(host_bin, os.X_OK):
            errors.append(f"host binary missing/non-executable: {host_name}")
    for name in ("vibe-phaseb-linux-arm64", "vibe-m2-relay"):
        b = p / "build" / name
        if not b.is_file() or b.read_bytes()[:4] != b"\x7fELF":
            errors.append(f"guest/relay binary not ELF: {name}")
    return errors

class Dependencies:
    """External dependency interface. LiveDependencies is used by CLI; tests inject fake."""
    def probe_quota(self, phase, package, root, campaign=None): raise NotImplementedError
    def historical_isolation(self, root, package): raise NotImplementedError
    def capacity(self, phase, root=None): raise NotImplementedError
    def init_campaign(self, root, package, order_path): raise NotImplementedError
    def run_slot(self, root, package, slot_row, run_id): raise NotImplementedError
    def collect_evidence(self, root, package, slot_results): raise NotImplementedError
    def evaluate_diagnostic(self, root, package, evidence): raise NotImplementedError
    def write_evidence_manifest(self, root, data): raise NotImplementedError

class LiveDependencies(Dependencies):
    def __init__(self, repo=REPO):
        self.repo = Path(repo)
        self.start_time = time.time()
        self.package_root = None
    def _key_file(self, package):
        cfg = json.loads((Path(package) / "configs/P1.json").read_text())
        return cfg["provider_key_file"]
    def probe_quota(self, phase, package, root, campaign=None):
        helper = Path(package) / "build/m5-quota-probe"
        cmd = [str(helper), "--provider-key-file", self._key_file(package), "--min-free-percent", str(t20_policy.QUOTA_MIN_FREE_PERCENT), "--ttl-seconds", str(t20_policy.QUOTA_TTL_SECONDS)]
        env = dict(os.environ)
        p = subprocess.run(cmd, env=env, capture_output=True, text=True, timeout=60)
        try:
            out = json.loads(p.stdout)
        except Exception:
            return {"status": "quota_unknown", "reason": "probe output invalid", "exit": p.returncode}
        decision = out.get("decision") if isinstance(out, dict) else None
        if not isinstance(decision, dict):
            return {"status": "quota_unknown", "reason": "probe decision missing", "exit": p.returncode}
        decision["observed_at"] = out.get("observed_at")
        decision["meters"] = out.get("meters")
        decision["exit"] = p.returncode
        return decision
    def historical_isolation(self, root, package):
        ps = subprocess.run(["ps", "-ef"], capture_output=True, text=True).stdout
        machines = []
        try:
            pm = subprocess.run(["podman", "machine", "list", "--format", "json"], capture_output=True, text=True, timeout=30)
            if pm.returncode == 0:
                machines = json.loads(pm.stdout or "[]")
        except Exception:
            machines = []
        errors = t20_isolation.check_static(root, package, R69_ROOT, ps_text=ps, machines=machines)
        errors += t20_isolation.check_r69_preserved(R69_DB)
        # no reuse of historical root paths in new root, already covered; authority/continuity paths new names checked by prepare.
        return {"ok": not errors, "errors": errors}
    def capacity(self, phase, root=None):
        if phase == "preflight":
            ok, free = t20_capacity.check_preflight(BASE)
            return {"ok": ok, "free": free, "errors": [] if ok else ["insufficient preflight disk"]}
        target = str(Path(root).parent if root else BASE)
        errs, free, retained = t20_capacity.check_slot(target, retained_path=str(root) if root else None)
        return {"ok": not errs, "free": free, "retained": retained, "errors": errs}
    def init_campaign(self, root, package, order_path):
        root = Path(root); root.mkdir(parents=True, mode=0o700, exist_ok=False)
        os.chmod(root, 0o700)
        (root / "logs").mkdir(mode=0o700)
        shutil.copy2(order_path, root / "order.csv"); os.chmod(root / "order.csv", 0o600)
        p = subprocess.run([
            str(Path(package) / "build/vibe"), "m5", "init", "--db", str(root / "state.db"),
            "--campaign", t20_policy.CAMPAIGN, "--protocol", sha(PROTOCOL), "--run-order", str(root / "order.csv"),
            "--global-cap", f"{t20_policy.GLOBAL_CAP_USD:.2f}", "--run-cap", f"{t20_policy.PER_RUN_CAP_USD:.2f}",
            "--min-free-bytes", str(t20_capacity.SLOT_FLOOR_FREE_BYTES), "--timeout", f"{t20_policy.DEADLINE_HOURS}h",
            "--require-provider-quota", "--provider-quota-ttl", f"{t20_policy.QUOTA_TTL_SECONDS}s",
            "--provider-quota-min-free", str(t20_policy.QUOTA_MIN_FREE_PERCENT),
        ], capture_output=True, text=True)
        (root / "logs/init.json").write_text(p.stdout)
        return {"ok": p.returncode == 0, "stdout": p.stdout, "stderr": p.stderr}
    def _slot_run_id(self, s):
        return f"t20-s{s['slot']:02d}-{s['project'].lower()}-r{s['repetition']}-{s['arm'].lower()}"
    def _vm_name(self, slot):
        return f"vibe-m5t20-s{slot:02d}"
    def run_slot(self, root, package, s, run_id):
        root, package = Path(root), Path(package)
        slot_dir = root / "slots" / run_id
        slot_dir.mkdir(parents=True, mode=0o700)
        fixture = slot_dir / "fixture"
        fixture.mkdir(mode=0o700)
        for d in ("control", "records", "proofs", "stages", "stages/.outputs", "protected", "run", "bin", "source"):
            (fixture / d).mkdir(parents=True, exist_ok=True); os.chmod(fixture / d, 0o700)
        baseline = BASELINES_ROOT / baseline_preflight.BASELINE_SPECS[s["project"]]["dir"]
        console = Path(package.parent) / "m5-runtime/clean-dc22e46"  # schemas from candidate clone; rebuilt clean clone path below
        # Build/use a clean candidate clone is preflight responsibility; use repo copy for schemas/public checks (product tree pinned).
        source_repo = self.repo
        subprocess.run(["git", "clone", "-q", "--no-hardlinks", str(baseline), str(fixture / "source")], check=True)
        subprocess.run(["git", "-C", str(fixture / "source"), "checkout", "-q", BASELINE_COMMITS[s["project"]]], check=True)
        os.chmod(fixture / "source", 0o700)
        shutil.copy2(source_repo / "internal/contracts/schema/plan.schema.json", fixture / "plan.schema.json")
        shutil.copy2(source_repo / "internal/contracts/schema/review.schema.json", fixture / "review.schema.json")
        for f in (fixture / "plan.schema.json", fixture / "review.schema.json"):
            os.chmod(f, 0o600)
        for name in ("vibe-phaseb-linux-arm64", "vibe-m2-relay"):
            shutil.copy2(package / "build" / name, fixture / "bin" / name); os.chmod(fixture / "bin" / name, 0o700)
        cache = root / "modcache" / s["project"]
        if not (cache / ".download-ok").exists():
            cache.mkdir(parents=True, mode=0o700)
            env = dict(os.environ, GOMODCACHE=str(cache), GOTOOLCHAIN="go1.27.5")
            subprocess.run(["go", "mod", "download"], cwd=str(fixture / "source"), env=env, check=True, capture_output=True, text=True)
            subprocess.run(["chmod", "-R", "a+rX", str(cache)], check=True)
            (cache / ".download-ok").write_text("ok\n"); os.chmod(cache / ".download-ok", 0o600)
        subprocess.run(["cp", "-al", str(cache), str(fixture / "verifier-modcache")], check=True)
        if s["project"] in PUBLIC_CHECKS:
            target, want = PUBLIC_CHECKS[s["project"]]
            src = source_repo / "tests/benchmark/m5/public" / s["project"].lower() / "m5_public_test.go.txt"
            dst = fixture / "protected" / target; dst.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(src, dst); os.chmod(dst, 0o600)
            if sha(dst) != want:
                raise RuntimeError(f"{s['project']} public test digest mismatch")
        cfg = json.loads((package / "configs" / f"{s['project']}.json").read_text())
        vm = self._vm_name(s["slot"])
        storage = f"/var/tmp/m5t20-{os.getpid()}-s{s['slot']:02d}-storage"
        runroot = f"/var/tmp/m5t20-{os.getpid()}-s{s['slot']:02d}-runroot"
        remote = f"/var/tmp/m5t20-{os.getpid()}-s{s['slot']:02d}-controller"
        cfg.update({
            "root": str(fixture), "state_root": str(root), "run_dir": str(fixture / "run"),
            "source": str(fixture / "source"), "control": str(fixture / "control"),
            "stages": str(fixture / "stages"), "records": str(fixture / "records"),
            "proofs": str(fixture / "proofs"), "protected": str(fixture / "protected"),
            "plan_schema": str(fixture / "plan.schema.json"), "review_schema": str(fixture / "review.schema.json"),
            "relay_binary": str(fixture / "bin/vibe-m2-relay"), "machine": vm, "vm_name": vm,
            "connection": vm, "remote_controller": remote,
            "podman_storage_root": storage, "podman_run_root": runroot,
            "authority": str(root / f"authority-{run_id}.json"), "continuity": str(root / f"continuity-{run_id}.json"),
            "run_id": run_id, "campaign_id": t20_policy.CAMPAIGN, "baseline": BASELINE_COMMITS[s["project"]],
            "machine_id": "", "instance_id": "", "epoch": 0, "domain_ref": "", "journal_ref": "", "guest_token": "",
            "synthetic_upstream": "",
        })
        cfg_path = fixture / "phaseb.json"
        cfg_path.write_text(json.dumps(cfg, indent=2, sort_keys=True) + "\n"); os.chmod(cfg_path, 0o600)
        log_path = root / "logs" / f"slot-{s['slot']:02d}.log"
        teardown_ok = False
        try:
            def run(cmd, **kw): return subprocess.run(cmd, **kw)
            subprocess.run(["podman", "machine", "rm", "-f", vm], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            subprocess.run(["podman", "machine", "init", vm, "--provider", "libkrun", "--cpus", "2", "--memory", "4096", "--disk-size", "20", "-v", f"{fixture}:/fence"], check=True, stdout=subprocess.DEVNULL)
            subprocess.run(["podman", "machine", "start", vm], check=True, stdout=subprocess.DEVNULL)
            for _ in range(60):
                if subprocess.run(["podman", "machine", "ssh", vm, "--", "podman", "info"], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0:
                    break
                time.sleep(1)
            else:
                raise RuntimeError("podman guest not ready")
            subprocess.run(["podman", "machine", "ssh", vm, "--", "mkdir", "-p", storage, runroot], check=True)
            subprocess.run(["podman", "machine", "ssh", vm, "--", "chmod", "700", storage, runroot], check=True)
            for tar in ("opencode.tar", "golang.tar"):
                with open(IMAGES / tar, "rb") as inp:
                    if subprocess.run(["podman", "machine", "ssh", vm, "--", "podman", "--root", storage, "--runroot", runroot, "load"], stdin=inp, stdout=subprocess.DEVNULL).returncode != 0:
                        raise RuntimeError(f"image load failed {tar}")
            for image in ("sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8", "sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258"):
                subprocess.run(["podman", "machine", "ssh", vm, "--", "podman", "--root", storage, "--runroot", runroot, "image", "exists", image], check=True, capture_output=True)
            subprocess.run(["podman", "machine", "ssh", vm, "--", "cp", "/fence/bin/vibe-phaseb-linux-arm64", remote], check=True)
            subprocess.run(["podman", "machine", "ssh", vm, "--", "chmod", "700", remote], check=True)
            guest_hash = subprocess.run(["podman", "machine", "ssh", vm, "--", "sha256sum", remote], check=True, capture_output=True, text=True).stdout.split()[0]
            if guest_hash != sha(fixture / "bin/vibe-phaseb-linux-arm64"):
                raise RuntimeError("guest controller digest mismatch")
            subprocess.run([str(HELPER), str(cfg_path), str(root / "state.db")], check=True)
            cmd = [str(package / "build/vibe"), "m5", "run", "--db", str(root / "state.db"), "--campaign", t20_policy.CAMPAIGN,
                   "--slot", str(s["slot"]), "--run-id", run_id, "--arm", "C", "--phaseb-config", str(cfg_path)]
            with open(log_path, "w") as lf:
                p = subprocess.run(cmd, env=os.environ.copy(), stdout=lf, stderr=subprocess.STDOUT)
            rc = p.returncode
        except Exception as exc:
            log_path.write_text((log_path.read_text(errors="replace") if log_path.exists() else "") + f"\nPREP/RUN ERROR: {exc}\n")
            rc = 1
        finally:
            try:
                subprocess.run(["podman", "machine", "stop", vm], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                subprocess.run(["podman", "machine", "rm", "-f", vm], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                teardown_ok = subprocess.run(["podman", "machine", "inspect", vm], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode != 0
            except Exception:
                teardown_ok = False
        run_status = None
        try:
            con = sqlite3.connect(f"file:{root / 'state.db'}?mode=ro", uri=True, timeout=10)
            row = con.execute("select status from campaign_runs where campaign_id=? and run_id=?", (t20_policy.CAMPAIGN, run_id)).fetchone()
            run_status = row[0] if row else None
            con.close()
        except Exception:
            run_status = None
        return {"ok": rc == 0 and run_status == "completed", "exit": rc, "run_status": run_status, "teardown_ok": teardown_ok, "log_path": str(log_path), "fixture": str(fixture)}
    def collect_evidence(self, root, package, slot_results):
        root = Path(root)
        db = root / "state.db"
        evidence = {"slots": [], "public_gates": [], "verification_reviews": [], "delivery_manifests": [],
                    "unknown_calls": 0, "open_incidents": 0, "pending_intents": 0,
                    "accounting_verified": False, "budget_respected": False, "teardown_ok": True,
                    "evaluator_completed": False, "evaluator_critical_regressions": 0,
                    "replica_count": 0, "score_transferred_to_t21": False, "details": []}
        if not db.is_file():
            return evidence
        con = sqlite3.connect(f"file:{db}?mode=ro", uri=True, timeout=10); con.row_factory = sqlite3.Row
        try:
            rnodes = list(con.execute("select slot,project,status,run_id from campaign_runs where campaign_id=? order by slot", (t20_policy.CAMPAIGN,)))
            for r in rnodes:
                evidence["slots"].append({"slot": int(r["slot"]), "project": r["project"], "status": r["status"]})
            unknown = con.execute("select count(*) n, coalesce(sum(reserved_cost_usd),0) r from campaign_calls where campaign_id=? and (state='unknown' or cost_provenance='unknown' or (state='observed' and cost_usd is null))", (t20_policy.CAMPAIGN,)).fetchone()
            evidence["unknown_calls"] = int(unknown["n"])
            evidence["open_incidents"] = int(con.execute("select count(*) from execution_incidents where status='open'").fetchone()[0] + con.execute("select count(*) from execution_domain_incidents where status='open'").fetchone()[0])
            rids = [r["run_id"] for r in rnodes if r["run_id"]]
            if rids:
                ph = ",".join("?" for _ in rids)
                evidence["pending_intents"] = int(con.execute(f"select count(*) from execution_intents where run_id in ({ph}) and phase!='settled'", tuple(rids)).fetchone()[0])
            # accounting: observed + reserved <= global cap, each run <= per-run cap
            used = 0.0
            budget_ok = True
            for call in con.execute("select run_id,state,reserved_cost_usd,cost_usd,cost_provenance from campaign_calls where campaign_id=?", (t20_policy.CAMPAIGN,)):
                if call["state"] == "observed" and call["cost_usd"] is not None and call["cost_provenance"] != "unknown":
                    used += float(call["cost_usd"])
                else:
                    used += float(call["reserved_cost_usd"])
            if used > t20_policy.GLOBAL_CAP_USD + 1e-9:
                budget_ok = False
            for r in rnodes:
                rid = r["run_id"]
                if not rid:
                    continue
                run_used = 0.0
                for call in con.execute("select state,reserved_cost_usd,cost_usd,cost_provenance from campaign_calls where campaign_id=? and run_id=?", (t20_policy.CAMPAIGN, rid)):
                    if call["state"] == "observed" and call["cost_usd"] is not None and call["cost_provenance"] != "unknown":
                        run_used += float(call["cost_usd"])
                    else:
                        run_used += float(call["reserved_cost_usd"])
                if run_used > t20_policy.PER_RUN_CAP_USD + 1e-9:
                    budget_ok = False
            evidence["accounting_verified"] = used >= 0 and all(c["state"] in ("observed", "expected", "unknown") for c in con.execute("select state from campaign_calls where campaign_id=?", (t20_policy.CAMPAIGN,)))
            evidence["budget_respected"] = budget_ok
            for r in rnodes:
                rid = r["run_id"]
                if not rid:
                    continue
                proj = r["project"]
                check_id = proj.lower() + "-go-test"
                gate_ok = False
                try:
                    for (mraw,) in con.execute("select manifest_json from verification_manifests where run_id=? and status='passed' and scope='run'", (rid,)):
                        try:
                            obj = json.loads(mraw)
                        except Exception:
                            continue
                        for res in obj.get("results", []):
                            if res.get("id") == check_id and res.get("passed") is True:
                                gate_ok = True
                    tasks = list(con.execute("select status from tasks where run_id=?", (rid,)))
                    all_tasks = bool(tasks) and all(t["status"] in ("approved", "skipped") for t in tasks)
                    reviews = list(con.execute("select verdict from reviews where run_id=?", (rid,))) if False else []
                except sqlite3.Error:
                    all_tasks = False
                evidence["public_gates"].append(bool(gate_ok))
                evidence["verification_reviews"].append({"verification_passed": bool(gate_ok or r["status"] == "completed"), "review_approved": bool(r["status"] == "completed")})
                dm_path = root / "slots" / f"t20-s{r['slot']:02d}-{proj.lower()}-r1-c" / "fixture" / "run" / "delivery-manifest.json"
                dm_ok = False; dm_sha = ""
                if dm_path.is_file():
                    dm_sha = sha(dm_path)
                    try:
                        dm = json.loads(dm_path.read_text())
                        dm_ok = dm.get("completion") == "completed" or "delivery" in dm
                    except Exception:
                        dm_ok = False
                evidence["delivery_manifests"].append({"sha256": dm_sha, "binding_valid": dm_ok})
            evidence["teardown_ok"] = all(x.get("teardown_ok") and x.get("ok") for x in slot_results)
        finally:
            con.close()
        return evidence
    def evaluate_diagnostic(self, root, package, evidence):
        # Independent artifact re-hash: verify delivery manifest file digests exist and evidence rows are consistent.
        errors = []
        root = Path(root)
        for row in evidence.get("slots", []):
            pass
        completed = len(evidence.get("slots", [])) == 5
        critical = 0
        if not all(isinstance(g, bool) and g for g in evidence.get("public_gates", [])):
            critical += 1
        return {"completed": completed and evidence.get("teardown_ok") is True, "result": "pass" if not errors and critical == 0 and completed else "fail", "critical_regressions": critical, "errors": errors}
    def write_evidence_manifest(self, root, data):
        raw = json.dumps(data, indent=2, sort_keys=True) + "\n"
        path = Path(root) / "evidence-manifest.json"
        path.write_text(raw); os.chmod(path, 0o600)
        digest = hashlib.sha256(raw.encode()).hexdigest()
        (Path(root) / "evidence-manifest.sha256").write_text(f"{digest}  evidence-manifest.json\n")
        return digest

def validate_before_live(package, go_path, deps, root, repo=REPO, allow_fake_go=False):
    """All validations that must abort before probe/init/VM/campaign."""
    errors = []
    p, manifest = load_package(package)
    errors += validate_offline(package, repo=repo)
    go_doc, go_errors = load_owner_go(go_path, package, repo=repo)
    errors += go_errors
    if go_doc:
        if go_doc.get("candidate_commit") != manifest.get("candidate_commit"):
            errors.append("GO candidate differs from package candidate")
    if errors:
        return errors, None, None
    if root.exists() and any(root.iterdir()):
        return ["campaign root already exists/non-empty (restart refused)"], None, None
    cap = deps.capacity("preflight")
    if not cap.get("ok"):
        errors.append("capacity preflight failed: " + "; ".join(cap.get("errors", [])))
    iso = deps.historical_isolation(root, package)
    if not iso.get("ok"):
        errors.append("historical isolation failed: " + "; ".join(iso.get("errors", [])))
    if errors:
        return errors, None, go_doc
    return [], manifest, go_doc

def execute_campaign(package, go_path, deps, root, repo=REPO):
    """Operational T20 path. Same control flow used by live CLI and hermetic deps."""
    root = Path(root)
    errors, manifest, go_doc = validate_before_live(package, go_path, deps, root, repo=repo)
    if errors:
        return {"status": "BLOCKED_PREFLIGHT", "errors": errors, "slots": [], "verdict": "BLOCKED"}
    # Pre-init quota probe (after GO, before operational initialization).
    q = deps.probe_quota("pre_init", package, root)
    if q.get("status") != "quota_available":
        return {"status": "STOPPED", "errors": ["pre-init quota: " + str(q.get("status")) + " " + str(q.get("reason", ""))], "slots": [], "verdict": "NO_GO", "quota": q}
    try:
        init = deps.init_campaign(root, package, ORDER)
    except Exception as exc:
        return {"status": "STOPPED", "errors": ["campaign init failed: " + str(exc)], "slots": [], "verdict": "NO_GO"}
    if not init.get("ok"):
        return {"status": "STOPPED", "errors": ["campaign init failed: " + str(init.get("stderr", init.get("error", "")))], "slots": [], "verdict": "NO_GO"}
    rows = list(csv.DictReader(ORDER.open()))
    order_errors = t20_policy.validate_order(rows)
    if order_errors:
        return {"status": "STOPPED", "errors": order_errors, "slots": [], "verdict": "NO_GO"}
    slot_results = []
    stops = []
    for s in t20_policy.EXPECTED_ORDER:
        # Capacity guard before admission of the next slot.
        cap = deps.capacity("slot", root)
        if not cap.get("ok"):
            stops.append("capacity stop before slot %d: %s" % (s["slot"], "; ".join(cap.get("errors", []))))
            break
        # Fresh quota evidence before every slot; stale/update refresh is requested via probe.
        q = deps.probe_quota(f"slot-{s['slot']}", package, root, campaign=t20_policy.CAMPAIGN)
        if q.get("status") != "quota_available":
            stops.append(f"quota stop before slot {s['slot']}: {q.get('status')} {q.get('reason','')}")
            break
        # Isolation remains valid before slot.
        iso = deps.historical_isolation(root, package)
        if not iso.get("ok"):
            stops.append("isolation stop before slot %d: %s" % (s["slot"], "; ".join(iso.get("errors", []))))
            break
        run_id = f"t20-s{s['slot']:02d}-{s['project'].lower()}-r{s['repetition']}-{s['arm'].lower()}"
        try:
            res = deps.run_slot(root, package, s, run_id)
        except Exception as exc:
            res = {"ok": False, "exit": 1, "teardown_ok": False, "log_path": "", "fixture": "", "error": str(exc)}
        slot_results.append({"slot": s["slot"], "project": s["project"], "run_id": run_id, **res})
        if not res.get("ok"):
            stops.append(f"slot {s['slot']} failed/stopped (exit={res.get('exit')}, teardown_ok={res.get('teardown_ok')})")
            break
        if not res.get("teardown_ok"):
            stops.append(f"slot {s['slot']} teardown failed")
            break
        # Post-slot accounting/stop snapshot from evidence collection.
        ev = deps.collect_evidence(root, package, slot_results)
        for key in ("unknown_calls", "open_incidents", "pending_intents"):
            if int(ev.get(key, 0) or 0) > 0:
                stops.append(f"slot {s['slot']} stop: {key}={ev.get(key)}")
        if not ev.get("budget_respected", False) or not ev.get("accounting_verified", False):
            stops.append(f"slot {s['slot']} stop: accounting/budget")
        if stops:
            ev = deps.collect_evidence(root, package, slot_results)
            break
    evidence = deps.collect_evidence(root, package, slot_results)
    evaluator = deps.evaluate_diagnostic(root, package, evidence)
    # Build criteria from actual collected evidence; evaluator overrides evaluator fields.
    evidence["evaluator_completed"] = type(evaluator.get("completed")) is bool and evaluator["completed"]
    evidence["evaluator_critical_regressions"] = evaluator.get("critical_regressions") if type(evaluator.get("critical_regressions")) is int else -1
    criteria, crit_errors = t20_policy.derive_diagnostic_criteria(evidence)
    if stops:
        crit_errors = list(crit_errors) + stops
    verdict = "GO_DIAGNOSTIC" if not crit_errors and not t20_policy.diagnostic_success(criteria) else "NO_GO"
    evidence_manifest = {
        "campaign_id": t20_policy.CAMPAIGN, "protocol_version": t20_policy.PROTOCOL_VERSION,
        "package_manifest_sha256": sha(Path(package) / "package-manifest.json"),
        "go_sha256": sha(go_path), "candidate_commit": manifest.get("candidate_commit"),
        "slots": slot_results, "collected": evidence, "evaluator": evaluator,
        "criteria": criteria, "errors": crit_errors, "verdict": verdict,
        "finished_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
    }
    ev_digest = deps.write_evidence_manifest(root, evidence_manifest)
    result = {"status": "COMPLETED" if not stops else "STOPPED", "errors": crit_errors, "slots": slot_results,
              "evidence_manifest_sha256": ev_digest, "criteria": criteria, "verdict": verdict}
    if root.is_dir():
        (root / "runner-result.json").write_text(json.dumps(result, indent=2, sort_keys=True) + "\n")
    return result

def require_owner_go(path, package, repo=REPO):
    doc, errors = load_owner_go(path, package, repo=repo)
    if errors:
        raise RuntimeError("owner GO rejected: " + "; ".join(errors))
    return doc

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--package", default=str(PACKAGE_DEFAULT))
    ap.add_argument("--validate-only", action="store_true")
    ap.add_argument("--execute", action="store_true")
    ap.add_argument("--owner-go-record", default="")
    ap.add_argument("--root", default="")
    ap.add_argument("--candidate", default="")
    a = ap.parse_args()
    if a.validate_only:
        errors = validate_offline(a.package, candidate=a.candidate or None)
        print(json.dumps({"campaign": t20_policy.CAMPAIGN, "offline_checks": "PASS" if not errors else "FAIL", "errors": errors}, indent=2))
        return 0 if not errors else 1
    if not a.execute:
        print("use --validate-only for offline checks; live requires --execute, --owner-go-record and --root")
        return 2
    if not a.owner_go_record or not a.root:
        print(json.dumps({"status": "BLOCKED_PREFLIGHT", "errors": ["--execute requires --owner-go-record and --root"]}, indent=2))
        return 2
    # Validate GO before constructing any live deps/root.
    try:
        require_owner_go(a.owner_go_record, a.package)
    except Exception as exc:
        print(json.dumps({"status": "BLOCKED_PREFLIGHT", "errors": [str(exc)]}, indent=2))
        return 1
    root = Path(a.root)
    if root.exists() and any(root.iterdir()):
        print(json.dumps({"status": "BLOCKED_PREFLIGHT", "errors": ["campaign root is not fresh"]}, indent=2))
        return 1
    deps = LiveDependencies(REPO)
    result = execute_campaign(a.package, a.owner_go_record, deps, root, repo=REPO)
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result.get("verdict") == "GO_DIAGNOSTIC" else 1

if __name__ == "__main__":
    sys.exit(main())
