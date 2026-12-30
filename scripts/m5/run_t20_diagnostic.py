#!/usr/bin/env python3
"""T20 diagnostic C-only runner (R36 full development P1-P5 diagnostic).

The live CLI path always uses LiveDependencies and requires a structured,
digest-bound owner GO. Hermetic tests import execute_campaign and inject fake
external dependencies; no synthetic/test switch exists on the live CLI path.
No provider call occurs in validate/preflight mode or during preparation.
"""
import argparse, csv, datetime, hashlib, json, os, re, shutil, sqlite3, subprocess, sys, time, traceback
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parent))
import arm_c_preflight, baseline_preflight, t20_policy, t20_capacity, t20_isolation, t20_evaluator, t20_vm_lifecycle, t20_subprocess

REPO = Path(__file__).resolve().parents[2]
ORDER = REPO / "tests/benchmark/m5/run-order-t20-diagnostic-r46.csv"
PROTOCOL = REPO / "docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R46.md"
PACKAGE_DEFAULT = Path.home() / "AIorchestrator/m5-t20-package-r46"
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
    "P1": t20_policy.P1_PUBLIC_CHECK,
    "P2": t20_policy.P2_PUBLIC_CHECK,
    "P3": t20_policy.P3_PUBLIC_CHECK,
    "P5": t20_policy.P5_PUBLIC_CHECK,
}

def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for c in iter(lambda: f.read(1 << 20), b""):
            h.update(c)
    return h.hexdigest()

def resolve_git_commit(repo, ref):
    """Resolve a Git reference to exactly one full commit hash."""
    if not isinstance(ref, str) or not ref.strip() or ref.startswith("-"):
        raise RuntimeError(f"invalid Git commit reference: {ref!r}")
    p = subprocess.run(["git", "-C", str(repo), "rev-parse", "--verify", "--end-of-options", ref + "^{commit}"],
                       capture_output=True, text=True)
    combined = (p.stdout or "") + (p.stderr or "")
    if p.returncode != 0 or "ambiguous" in combined.lower():
        raise RuntimeError(f"commit {ref!r} does not resolve to a single commit: {combined.strip()[:200]}")
    full = p.stdout.strip()
    if not _hex(full, (40, 64)):
        raise RuntimeError(f"commit {ref!r} resolved to non-canonical hash {full!r}")
    t = subprocess.run(["git", "-C", str(repo), "cat-file", "-t", full], capture_output=True, text=True)
    if t.returncode != 0 or t.stdout.strip() != "commit":
        raise RuntimeError(f"reference {ref!r} is not a commit object")
    return full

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
    cand = manifest.get("candidate_commit")
    if not _hex(cand, (40, 64)):
        errors.append("package candidate_commit must be a full 40/64 lowercase commit hash")
    else:
        try:
            resolved = resolve_git_commit(repo, cand)
            if resolved != cand:
                errors.append("package candidate_commit is not the canonical full commit hash")
        except Exception as exc:
            errors.append(f"package candidate_commit invalid: {exc}")
    def exp(name, actual, want, errs):
        if actual != want:
            errs.append(f"{name} digest mismatch: {actual} != {want}")
    exp("run_order", sha(repo / "tests/benchmark/m5/run-order-t20-diagnostic-r46.csv"), manifest.get("run_order_sha256"), errors)
    exp("policy", sha(repo / "scripts/m5/t20_policy.py"), manifest.get("policy_sha256"), errors)
    exp("functional_manifest", sha(repo / "tests/benchmark/m5/functional-v2/manifest.json"), manifest.get("functional_manifest_sha256"), errors)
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
        "functional_preflight": repo / "scripts/m5/functional_preflight.py",
        "policy": repo / "scripts/m5/t20_policy.py",
        "capacity": repo / "scripts/m5/t20_capacity.py",
        "isolation": repo / "scripts/m5/t20_isolation.py",
        "vm_lifecycle": repo / "scripts/m5/t20_vm_lifecycle.py",
        "subprocess": repo / "scripts/m5/t20_subprocess.py",
        "evaluator": repo / "scripts/m5/t20_evaluator.py",
        "renderer": repo / "scripts/m5/render_t20_diagnostic_configs.py",
        "launcher": repo / "scripts/m5/t20_launcher.py",
        "protocol": repo / "docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R46.md",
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
    if not isinstance(slots, list) or len(slots) != len(t20_policy.EXPECTED_ORDER):
        errors.append(f"owner GO slots must be exactly {len(t20_policy.EXPECTED_ORDER)}")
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
        "protocol_sha256": sha(Path(repo) / "docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R46.md"),
        "runner_sha256": sha(Path(repo) / "scripts/m5/run_t20_diagnostic.py"),
        "policy_sha256": sha(Path(repo) / "scripts/m5/t20_policy.py"),
        "run_order_sha256": sha(Path(repo) / "tests/benchmark/m5/run-order-t20-diagnostic-r46.csv"),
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


def _run_external(cmd, **kw):
    """Single external-command boundary (tests replace per-instance)."""
    return t20_subprocess.run_external(cmd, default_timeout=120, **kw)


def _parse_utc_deadline(value):
    if isinstance(value, (int, float)) and not isinstance(value, bool):
        return float(value)
    if isinstance(value, datetime.datetime):
        dt = value
    elif isinstance(value, str) and value:
        try:
            dt = datetime.datetime.fromisoformat(value.replace("Z", "+00:00"))
        except Exception as exc:
            raise RuntimeError(f"invalid campaign deadline: {exc}")
    else:
        raise RuntimeError("campaign deadline missing")
    if dt.tzinfo is None:
        dt = dt.replace(tzinfo=datetime.timezone.utc)
    return dt.timestamp()


def arm_c_timeout_seconds(deadline_at, now=None, parent_deadline_at=None, grace_seconds=30.0):
    """Timeout for arm C follows absolute campaign/parent deadline, never 300s."""
    now_ts = time.time() if now is None else now
    deadline_ts = _parse_utc_deadline(deadline_at)
    if parent_deadline_at is not None:
        deadline_ts = min(deadline_ts, _parse_utc_deadline(parent_deadline_at))
    remaining = deadline_ts - now_ts
    if remaining <= 0:
        raise RuntimeError("campaign deadline expired before arm C execution")
    return remaining + grace_seconds


def campaign_deadline_from_db(db_path, campaign_id):
    con = sqlite3.connect(f"file:{db_path}?mode=ro", uri=True, timeout=10)
    try:
        row = con.execute("select deadline_at from campaigns where id=?", (campaign_id,)).fetchone()
    finally:
        con.close()
    if row is None or not row[0]:
        raise RuntimeError("campaign deadline row missing")
    return row[0]

podman_machine_inventory = t20_vm_lifecycle.podman_machine_inventory
verify_machine_teardown = t20_vm_lifecycle.verify_machine_teardown

def process_inventory(runner=None):
    runner = runner or _run_external
    try:
        p = runner(["ps", "-ef"])
    except Exception as exc:
        return None, f"process inventory error: {exc}"
    if p.returncode != 0 or not isinstance(p.stdout, str) or not p.stdout.strip():
        return None, "process inventory unavailable"
    return p.stdout, ""

def _go_digest(value):
    # Stored JSON already has Go struct field order. Match encoding/json escaping.
    raw = json.dumps(value, ensure_ascii=False, separators=(",", ":"), allow_nan=False)
    for ch in "<>&\u2028\u2029":
        raw = raw.replace(ch, "\\u%04x" % ord(ch))
    return hashlib.sha256(raw.encode()).hexdigest()


def _indexed(items, key):
    if not isinstance(items, list) or not items:
        raise ValueError(f"missing list for {key}")
    out = {}
    for item in items:
        if not isinstance(item, dict) or not isinstance(item.get(key), str) or not item[key] or item[key] in out:
            raise ValueError(f"missing or duplicate {key}")
        out[item[key]] = item
    return out


def _integrated_verification(con, run_id, project, candidate):
    row = con.execute("""select id, candidate_commit, status, admission_id, manifest_json
        from verification_manifests where run_id=? and scope='run'
        order by created_at desc, rowid desc limit 1""", (run_id,)).fetchone()
    admission = con.execute("""select id, candidate_commit, state from verification_admissions
        where run_id=? and scope='run' order by created_at desc, rowid desc limit 1""", (run_id,)).fetchone()
    policy = con.execute("""select version, policy_hash, policy_json from verification_policies
        where run_id=? order by version desc limit 1""", (run_id,)).fetchone()
    if not row or not admission or not policy:
        raise ValueError("missing run verification, admission or policy")
    mid, commit, status, aid, raw = row
    if (commit != candidate or status != "passed" or not aid or
            tuple(admission) != (aid, candidate, "completed")):
        raise ValueError("latest run verification failed or superseded")
    version, policy_hash, policy_json = policy
    doc = json.loads(raw, object_pairs_hook=_no_duplicates)
    expected = dict(schema_version=1, id=mid, run_id=run_id, candidate_commit=candidate,
                    status="passed", scope="run", admission_id=aid, policy_version=version, policy_hash=policy_hash)
    if not isinstance(doc, dict) or any(doc.get(k) != v for k, v in expected.items()):
        raise ValueError("integrated verification identity mismatch")
    if (doc.get("manifest_hash") != _go_digest(dict(doc, manifest_hash="")) or
            doc.get("evidence_hash") != _go_digest(doc.get("results"))):
        raise ValueError("integrated verification digest mismatch")
    results = _indexed(doc["results"], "id")
    actual = json.loads(policy_json, object_pairs_hook=_no_duplicates)
    checks = _indexed(actual["checks"], "id")
    package = REPO / "tests/benchmark/m5/functional-v2"
    entry = json.loads((package / "manifest.json").read_text())["projects"][project]
    path = package / entry["policy_file"]
    if sha(path) != entry["policy_sha256"]:
        raise ValueError("functional policy digest mismatch")
    template = json.loads(path.read_text())
    bindings = _indexed(template["functional_bindings"], "requirement_id")
    target = entry["target_test_file"]
    if (actual.get("functional_binding_version") != template["functional_binding_version"] or
            target not in actual.get("protected_paths", []) or target not in actual.get("run_only_protected_paths", []) or
            set(bindings) != set(entry["requirements"]) or
            bindings != _indexed(actual["functional_bindings"], "requirement_id")):
        raise ValueError("functional policy binding mismatch")
    expected_checks = _indexed(template["checks"], "id")
    public = project.lower()+"-go-test"
    for cid in [public] + [b["check_id"] for b in bindings.values()]:
        check, result = checks[cid], results[cid]
        if (check.get("mandatory") is not True or check.get("scope") != "run" or
                result.get("passed") is not True or result.get("exit_code") != 0 or
                result.get("timed_out") is not False or result.get("command_hash") != _go_digest(check["command"]) or
                (cid != public and check["command"] != expected_checks[cid]["command"])):
            raise ValueError(f"invalid integrated check {cid}")
    for rid, b in bindings.items():
        observed = _indexed(results[b["check_id"]].get("functional_evidence"), "requirement_id")
        if set(observed) != {key for key, item in bindings.items() if item["check_id"] == b["check_id"]}:
            raise ValueError(f"unexpected functional evidence for {rid}")
        evidence = observed[rid]
        if (evidence.get("observed") is not True or evidence.get("passed") is not True or
                evidence.get("test_name") != b["test_name"] or evidence.get("test_file") != b["test_file"]):
            raise ValueError(f"unverified integrated evidence for {rid}")
    return doc, bindings


def _verify_functional_delivery(con, delivery, project):
    run = delivery["run_id"]
    doc, bindings = _integrated_verification(con, run, project, delivery["candidate"])
    mid, digest = doc["id"], doc["manifest_hash"]
    summary = _indexed(delivery["verification"], "id")[mid]
    if summary.get("manifest_hash") != digest or summary.get("status") != "passed":
        raise ValueError("integrated verification missing from delivery")
    coverage = _indexed(delivery.get("functional_coverage"), "requirement_id")
    if set(coverage) != set(bindings):
        raise ValueError("functional coverage differs from policy requirements")
    mapped = {rid: {} for rid in bindings}
    for task, reqs, attempt in con.execute("""select t.id, t.requirement_ids, a.id from tasks t
            join runs r on r.id=t.run_id and r.plan_version_id=t.plan_version_id
            left join attempts a on a.task_id=t.id and a.run_id=t.run_id and a.n=t.attempt_count and a.status='succeeded'
            where t.run_id=? and t.status='approved'""", (run,)):
        if not attempt:
            raise ValueError("approved task missing final attempt")
        for rid in json.loads(reqs):
            mapped[rid][task] = attempt
    for rid, b in bindings.items():
        row = coverage[rid]
        proofs = _indexed(row.get("proofs"), "task_id")
        if (row.get("status") != "VERIFIED" or row.get("satisfied") is not True or
                set(proofs) != set(mapped[rid])):
            raise ValueError(f"incomplete delivery coverage for {rid}")
        for task, proof in proofs.items():
            expected = dict(test_name=b["test_name"], test_file=b["test_file"], evidence_ref="manifest:"+mid,
                            evidence_digest=digest, manifest_id=mid, admission_id=doc["admission_id"],
                            run_id=run, attempt_id=mapped[rid][task], proof_origin="verification_manifest",
                            candidate_commit=delivery["candidate"], status="VERIFIED")
            if any(proof.get(k) != v for k, v in expected.items()):
                raise ValueError(f"invalid delivery proof for {rid} on {task}")


def verify_delivery_manifest_file(manifest_path, con, run_id, slot, project, fixture_root, candidate_repo=None, expected_candidate=None):
    """Production-schema delivery manifest verification bound to DB rows/artifacts."""
    errors = []
    mp = Path(manifest_path)
    if not mp.is_file():
        return False, ["delivery manifest missing"]
    try:
        m = t20_evaluator.parse_strict(mp)
    except Exception as exc:
        return False, [f"delivery manifest invalid: {exc}"]
    if not isinstance(m, dict):
        return False, ["delivery manifest not object"]
    req = {"version", "run_id", "built_at", "completion", "integration", "attempts", "config_fingerprint", "criteria_digest", "intents", "verification", "decisions"}
    for k in sorted(req):
        if k not in m:
            errors.append(f"delivery manifest missing {k}")
    if errors:
        return False, errors
    if type(m["version"]) is not int or m["version"] != 1:
        errors.append("delivery manifest version invalid")
    if m["run_id"] != run_id:
        errors.append("delivery manifest run mismatch")
    if not isinstance(m["built_at"], str) or not m["built_at"]:
        errors.append("delivery manifest built_at missing")
    else:
        try:
            datetime.datetime.fromisoformat(m["built_at"].replace("Z", "+00:00"))
        except Exception:
            errors.append("delivery manifest built_at invalid timestamp")
    if m["completion"] != "completed" or m["integration"] != "integrated":
        errors.append("delivery manifest not completed/integrated")
    if "delivery" in m:
        errors.append("legacy delivery key is not accepted as proof")
    if m.get("incomplete") not in (None, []):
        errors.append("delivery manifest declares incomplete entries")
    cand = m.get("candidate")
    if not isinstance(cand, str) or not t20_evaluator.is_hex(cand, (40, 64)):
        errors.append("delivery manifest candidate missing/invalid")
    if not isinstance(m["config_fingerprint"], str) or not t20_evaluator.is_hex(m["config_fingerprint"], (64,)):
        errors.append("delivery manifest config_fingerprint invalid")
    if not isinstance(m["criteria_digest"], str) or not t20_evaluator.is_hex(m["criteria_digest"], (64,)):
        errors.append("delivery manifest criteria_digest invalid")
    try:
        row = con.execute("select status,plan_version_id from runs where id=?", (run_id,)).fetchone()
        if row is None or row["status"] != "completed":
            errors.append("DB run not completed")
        head = con.execute("select head_commit from run_integrated_heads where run_id=?", (run_id,)).fetchone()
        if head is None or head["head_commit"] != cand:
            errors.append("delivery candidate does not match integrated head")
        if expected_candidate and expected_candidate != cand:
            errors.append("delivery candidate altered vs expected run candidate")
        rowc = con.execute("select status from campaign_runs where campaign_id=? and run_id=?", (t20_policy.CAMPAIGN, run_id)).fetchone()
        if rowc is None or rowc["status"] != "completed":
            errors.append("campaign run not completed")
        attempts = con.execute("select count(*) from attempts where run_id=?", (run_id,)).fetchone()[0]
        if type(m["attempts"]) is not int or m["attempts"] != attempts or attempts < 1:
            errors.append("delivery attempts count mismatch")
        try:
            rc = con.execute("select fingerprint from run_configs where run_id=?", (run_id,)).fetchone()
        except sqlite3.Error as exc:
            rc = None
            errors.append(f"delivery run_configs unavailable: {exc}")
        if rc is None or not t20_evaluator.is_hex(rc["fingerprint"], (64,)) or rc["fingerprint"] != m["config_fingerprint"]:
            errors.append("delivery config_fingerprint not bound to recorded run config")
        try:
            trows = list(con.execute("select id,plan_version_id,acceptance_criteria from tasks where run_id=?", (run_id,)))
            lines = []
            for t in trows:
                raw_acc = t["acceptance_criteria"]
                try:
                    acc = json.loads(raw_acc) if raw_acc else []
                except Exception:
                    acc = None
                if not isinstance(acc, list) or any(not isinstance(x, str) for x in acc):
                    errors.append(f"delivery task criteria invalid: {t['id']}")
                    break
                acc = sorted(acc)
                lines.append((t["plan_version_id"] or "") + "|" + t["id"] + "|" + ";".join(acc))
            if trows and lines:
                lines.sort()
                calc = hashlib.sha256("\n".join(lines).encode()).hexdigest()
                if calc != m["criteria_digest"]:
                    errors.append("delivery criteria_digest not bound to run tasks")
            elif not trows:
                errors.append("delivery run has no tasks for criteria digest")
        except sqlite3.Error as exc:
            errors.append(f"delivery criteria query failed: {exc}")
        intents = m["intents"]
        result_candidates = []
        manifested_intents = []
        if not isinstance(intents, list) or not intents:
            errors.append("delivery manifest intents missing")
        else:
            db_intents = {r["id"]: r for r in con.execute("select id,outcome,evidence from execution_intents where run_id=?", (run_id,))}
            for it in intents:
                if not isinstance(it, dict) or not isinstance(it.get("id"), str):
                    errors.append("delivery intent entry invalid"); continue
                manifested_intents.append(it["id"])
                di = db_intents.get(it["id"])
                if di is None or di["outcome"] != it.get("outcome") or di["evidence"] != it.get("evidence"):
                    errors.append(f"delivery intent {it['id']} not bound to DB")
                if it.get("outcome") != "aborted":
                    r = con.execute("select r.candidate_commit,r.output_hash,r.evidence,r.attempt_id,i.run_id from execution_results r join execution_intents i on i.id=r.intent_id where r.intent_id=?", (it["id"],)).fetchone()
                    if r is None:
                        errors.append(f"delivery intent {it['id']} result missing")
                    else:
                        if r["run_id"] != run_id or not _hex(r["candidate_commit"], (40, 64)) or r["output_hash"] != it.get("output_hash") or r["evidence"] != it.get("evidence"):
                            errors.append(f"delivery intent {it['id']} result binding mismatch")
                        else:
                            effects = con.execute("select kind,resource,identity,state from execution_effects where intent_id=? and kind in ('candidate','output')", (it["id"],)).fetchall()
                            if not any(e["kind"] == "candidate" and e["resource"] == con.execute("select candidate_ref from execution_results where intent_id=?", (it["id"],)).fetchone()[0] and e["identity"] == r["candidate_commit"] and e["state"] == "observed" for e in effects) or not any(e["kind"] == "output" and e["identity"] == r["output_hash"] and e["state"] == "observed" for e in effects):
                                errors.append(f"delivery intent {it['id']} result effects mismatch")
                            result_candidates.append((r["candidate_commit"], r["attempt_id"]))
        if len(manifested_intents) != len(set(manifested_intents)) or set(manifested_intents) != set(db_intents):
            errors.append("delivery intents missing or duplicated")
        # Every historical result stays bound to its intent. Only the final
        # approved attempt of each task must be part of the integrated chain.
        main_results = {}
        for rc, attempt_id in result_candidates:
            if not attempt_id:
                continue
            attempt = con.execute("select a.task_id,a.n,t.status,t.attempt_count from attempts a join tasks t on t.id=a.task_id and t.run_id=a.run_id where a.id=? and a.run_id=?", (attempt_id, run_id)).fetchone()
            if attempt is None or attempt["status"] != "approved" or attempt["n"] > attempt["attempt_count"]:
                errors.append("delivery result attempt not bound to approved task")
                continue
            if attempt_id in main_results and main_results[attempt_id] != rc:
                errors.append("delivery attempt has conflicting candidate")
            main_results[attempt_id] = rc
        for rc, attempt_id in result_candidates:
            if not attempt_id and rc not in main_results.values():
                errors.append("delivery auxiliary result has no task candidate")
        try:
            _verify_functional_delivery(con, m, project)
        except (ValueError, KeyError, TypeError, OSError) as exc:
            errors.append(f"delivery functional verification failed: {exc}")
        verifs = m["verification"]
        if not isinstance(verifs, list) or not verifs:
            errors.append("delivery verification evidence missing")
        else:
            db_man = {}
            for r in con.execute("select id,status,manifest_json from verification_manifests where run_id=?", (run_id,)):
                try:
                    mj = json.loads(r["manifest_json"])
                    db_man[r["id"]] = (r["status"], mj.get("manifest_hash"))
                except Exception:
                    db_man[r["id"]] = (r["status"], None)
            for v in verifs:
                if not isinstance(v, dict) or not isinstance(v.get("id"), str) or not isinstance(v.get("status"), str) or not t20_evaluator.is_hex(v.get("manifest_hash"), (64,)):
                    errors.append("delivery verification entry invalid (manifest_hash required)")
                else:
                    dbv = db_man.get(v["id"])
                    if dbv is None or dbv[0] != v["status"] or dbv[1] != v["manifest_hash"]:
                        errors.append(f"delivery verification {v.get('id')} not bound to DB manifest_hash/status")
        if "decisions" in m and m["decisions"] not in (None, []) and not isinstance(m["decisions"], list):
            errors.append("delivery decisions field invalid")
    except sqlite3.Error as exc:
        errors.append(f"delivery DB query error: {exc}")
    # Actual candidate artifact integrity against git repository path (not baseline fallback).
    repo_path = Path(candidate_repo) if candidate_repo else None
    if repo_path is None or not repo_path.is_dir():
        errors.append("candidate artifact repository missing")
    else:
        try:
            p = subprocess.run(["git", "-C", str(repo_path), "cat-file", "-e", cand + "^{commit}"], capture_output=True, timeout=30)
            if p.returncode != 0:
                errors.append("candidate commit missing from artifact repository")
            for rc, attempt_id in result_candidates:
                if subprocess.run(["git", "-C", str(repo_path), "cat-file", "-e", rc + "^{commit}"], capture_output=True, timeout=30).returncode != 0:
                    errors.append("delivery result candidate missing from artifact repository")
                elif subprocess.run(["git", "-C", str(repo_path), "merge-base", "--is-ancestor", rc, cand], capture_output=True, timeout=30).returncode != 0:
                    old = con.execute("select a.task_id,a.n,t.attempt_count,t.status from attempts a join tasks t on t.id=a.task_id and t.run_id=a.run_id where a.id=? and a.run_id=?", (attempt_id, run_id)).fetchone() if attempt_id else None
                    if old is None:
                        old = con.execute("select a.task_id,a.n,t.attempt_count,t.status from attempts a join execution_results r on r.attempt_id=a.id join tasks t on t.id=a.task_id and t.run_id=a.run_id where r.candidate_commit=? and a.run_id=? limit 1", (rc, run_id)).fetchone()
                    if old is None or old["status"] != "approved" or old["n"] >= old["attempt_count"]:
                        errors.append("delivery result candidate is not in the integrated candidate ancestry")
            if baseline_preflight.BASELINE_SPECS.get(project, {}).get("commit") == cand:
                errors.append("delivery candidate is baseline fallback")
        except Exception as exc:
            errors.append(f"candidate artifact check failed: {exc}")
    return (not errors), errors

def collect_reviews_and_verification(con, run_id, project, expected_candidate, expected_reviewers):
    """Strict SQLite evidence extraction for the active plan and integrated task chain."""
    errors = []
    review_rows = []
    if not isinstance(expected_reviewers, (set, list, tuple)) or not expected_reviewers:
        return review_rows, ["expected reviewer configuration missing"]
    if not _hex(expected_candidate, (40, 64)):
        return review_rows, ["expected final candidate must be full 40/64 commit hash"]
    row = con.execute("select plan_version_id,status from runs where id=?", (run_id,)).fetchone()
    if row is None:
        return review_rows, ["run row missing"]
    plan_version = row["plan_version_id"]
    if row["status"] != "completed" or not plan_version:
        errors.append("run not completed or active plan missing")
    head = con.execute("select head_commit,base_commit,workspace,task_id,attempt_id,manifest_id from run_integrated_heads where run_id=?", (run_id,)).fetchone()
    if head is None:
        errors.append("integrated head missing")
    else:
        if not _hex(head["head_commit"], (40, 64)):
            errors.append("integrated head commit invalid")
        if head["head_commit"] != expected_candidate:
            errors.append("integrated head differs from expected final candidate")
        if not isinstance(head["workspace"], str) or not head["workspace"]:
            errors.append("integrated head workspace missing")
    tasks = list(con.execute("select id,status from tasks where run_id=? and plan_version_id=? order by seq", (run_id, plan_version)))
    if not tasks:
        errors.append("active plan has no tasks")
    chain = []
    for t in tasks:
        task_id = t["id"]
        if t["status"] == "skipped":
            sk = con.execute("select count(*) from approvals where run_id=? and task_id=? and kind='skip' and status='approved'", (run_id, task_id)).fetchone()[0]
            if sk < 1:
                errors.append(f"skipped task {task_id} without approved skip")
            continue
        if t["status"] != "approved":
            errors.append(f"task {task_id} not approved: {t['status']}")
            continue
        attempts = list(con.execute("select id,n,status from attempts where run_id=? and task_id=? order by n desc", (run_id, task_id)))
        if not attempts:
            errors.append(f"task {task_id} has no attempt")
            continue
        final = attempts[0]
        if final["status"] != "succeeded":
            errors.append(f"task {task_id} final attempt not succeeded: {final['status']}")
        reviews = list(con.execute("select id,run_id,task_id,attempt_id,reviewer,verdict,findings_json,requirement_evidence_json,rationale from reviews where attempt_id=? order by rowid", (final["id"],)))
        local = {}
        for r in reviews:
            if r["run_id"] != run_id or r["task_id"] != task_id or r["attempt_id"] != final["id"]:
                errors.append(f"review {r['id']} not bound to task/run/final attempt")
                continue
            local.setdefault(r["reviewer"], []).append(dict(r))
        for rev in expected_reviewers:
            entries = local.get(rev, [])
            if not entries:
                errors.append(f"task {task_id} missing required reviewer {rev} on final attempt")
                continue
            if any(e["verdict"] != "APPROVE" for e in entries):
                errors.append(f"task {task_id} reviewer {rev} final verdict not APPROVE")
            if not any(e["verdict"] == "APPROVE" and e.get("rationale") for e in entries):
                errors.append(f"task {task_id} reviewer {rev} approval rationale missing")
        if any(r["verdict"] != "APPROVE" for r in reviews):
            errors.append(f"task {task_id} final attempt has negative review")
        vm_rows = list(con.execute("select id,candidate_commit,status,scope,manifest_json from verification_manifests where run_id=? and task_id=? and attempt_id=? and scope='task' order by created_at desc", (run_id, task_id, final["id"])))
        task_candidate = ""
        task_baseline = ""
        task_manifest_id = ""
        if not vm_rows:
            errors.append(f"task {task_id} final attempt verification manifest missing")
        elif len(vm_rows) != 1:
            errors.append(f"task {task_id} final attempt has duplicate task verification manifests")
        else:
            vm = vm_rows[0]
            task_manifest_id = vm["id"]
            task_candidate = vm["candidate_commit"]
            if vm["status"] != "passed":
                errors.append(f"task {task_id} final verification not passed")
            if not _hex(task_candidate, (40, 64)):
                errors.append(f"task {task_id} verification candidate is not a full commit hash")
            try:
                mdoc = json.loads(vm["manifest_json"])
            except Exception as exc:
                mdoc = None
                errors.append(f"task {task_id} verification manifest JSON invalid: {exc}")
            if not isinstance(mdoc, dict):
                errors.append(f"task {task_id} verification manifest not an object")
            else:
                if mdoc.get("id") != vm["id"] or mdoc.get("run_id") != run_id or mdoc.get("task_id") != task_id or mdoc.get("attempt_id") != final["id"]:
                    errors.append(f"task {task_id} verification manifest identity mismatch")
                if mdoc.get("scope") != "task" or mdoc.get("status") != "passed":
                    errors.append(f"task {task_id} verification manifest scope/status invalid")
                if mdoc.get("candidate_commit") != task_candidate:
                    errors.append(f"task {task_id} verification manifest candidate column/JSON mismatch")
                task_baseline = mdoc.get("baseline_commit")
                if not _hex(task_baseline, (40, 64)):
                    errors.append(f"task {task_id} verification manifest baseline commit invalid")
                if not _hex(mdoc.get("manifest_hash"), (64,)):
                    errors.append(f"task {task_id} verification manifest hash invalid")
        res_rows = list(con.execute("select r.intent_id,r.candidate_commit,r.output_hash,r.evidence,i.run_id,i.outcome from execution_results r join execution_intents i on i.id=r.intent_id where r.attempt_id=?", (final["id"],)))
        if not res_rows:
            errors.append(f"task {task_id} final attempt durable result missing")
        else:
            for r in res_rows:
                if r["run_id"] != run_id:
                    errors.append(f"task {task_id} final result belongs to another run")
                if r["outcome"] not in ("completed", "reconciled"):
                    errors.append(f"task {task_id} final result outcome invalid: {r['outcome']}")
                if not _hex(r["candidate_commit"], (40, 64)):
                    errors.append(f"task {task_id} final result candidate invalid")
                elif task_candidate and r["candidate_commit"] != task_candidate:
                    errors.append(f"task {task_id} final result does not match task verification candidate")
        if task_candidate:
            chain.append({"task_id": task_id, "attempt_id": final["id"], "manifest_id": task_manifest_id,
                          "candidate_commit": task_candidate, "baseline_commit": task_baseline})
        review_rows.append({"task_id": task_id, "attempt_id": final["id"], "candidate_commit": task_candidate,
                            "baseline_commit": task_baseline, "manifest_id": task_manifest_id,
                            "reviewers": {rev: [e["verdict"] for e in local.get(rev, [])] for rev in expected_reviewers},
                            "ok": not errors})
    if not chain:
        errors.append("no approved task with a verified candidate")
    previous = None
    for item in chain:
        if previous is not None and item["baseline_commit"] != previous["candidate_commit"]:
            errors.append(f"task {item['task_id']} baseline is not the previous integrated candidate")
        previous = item
    if head is not None and chain:
        last = chain[-1]
        if head["head_commit"] != last["candidate_commit"] or head["base_commit"] != last["baseline_commit"]:
            errors.append("integrated head does not match final approved task candidate/base")
        if head["task_id"] != last["task_id"] or head["attempt_id"] != last["attempt_id"] or head["manifest_id"] != last["manifest_id"]:
            errors.append("integrated head does not reference final approved task attempt/manifest")
        if last["candidate_commit"] != expected_candidate:
            errors.append("final approved task candidate differs from expected final candidate")
    workspace = head["workspace"] if head is not None else ""
    repo_path = Path(workspace) if isinstance(workspace, str) and workspace else None
    if repo_path is None or not repo_path.is_dir():
        errors.append("integrated workspace repository missing")
    elif chain:
        final_candidate = chain[-1]["candidate_commit"]
        if subprocess.run(["git", "-C", str(repo_path), "cat-file", "-e", final_candidate + "^{commit}"], capture_output=True, timeout=30).returncode != 0:
            errors.append("final integrated candidate commit missing from workspace repository")
        for item in chain:
            c = item["candidate_commit"]
            if subprocess.run(["git", "-C", str(repo_path), "cat-file", "-e", c + "^{commit}"], capture_output=True, timeout=30).returncode != 0:
                errors.append(f"task {item['task_id']} candidate commit missing from workspace repository")
            elif subprocess.run(["git", "-C", str(repo_path), "merge-base", "--is-ancestor", c, final_candidate], capture_output=True, timeout=30).returncode != 0:
                errors.append(f"task {item['task_id']} candidate is not in the integrated candidate ancestry")
    return review_rows, errors

class Dependencies:
    """External dependency interface. LiveDependencies is used by CLI; tests inject fake."""
    def probe_quota(self, phase, package, root, campaign=None): raise NotImplementedError
    def historical_isolation(self, phase, root, package, slot=None): raise NotImplementedError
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
        self.root = None
        self.db_identity = None
        self.run_external = _run_external
        self.protected_root = BASE / "m5-protected"
        self.allowed_signers = self.protected_root / "seal/allowed_signers"
        self.evaluator_identity = "francesco"
        self.evaluator_signing_key = Path(os.environ.get("M5_EVALUATOR_SIGNING_KEY", str(Path.home() / ".ssh/id_ed25519")))
        self.evaluator_command = None
        self.results_dir = None
    def _ext(self, cmd, **kw):
        built = t20_subprocess.build_subprocess_kwargs(default_timeout=300, **kw)
        return self.run_external(cmd, **built)
    def _key_file(self, package):
        cfg = json.loads((Path(package) / "configs/P1.json").read_text())
        return cfg["provider_key_file"]
    def probe_quota(self, phase, package, root, campaign=None):
        helper = Path(package) / "build/m5-quota-probe"
        cmd = [str(helper), "--provider-key-file", self._key_file(package), "--min-free-percent", str(t20_policy.QUOTA_MIN_FREE_PERCENT), "--ttl-seconds", str(t20_policy.QUOTA_TTL_SECONDS)]
        def invalid(reason, exit_code=None):
            result = {"status": "quota_unknown", "probe_error_class": "invalid_probe_output", "reason": reason}
            if exit_code is not None:
                result["exit"] = exit_code
            return result
        try:
            p = self._ext(cmd, timeout=60)
        except subprocess.TimeoutExpired:
            return {"status": "quota_unknown", "probe_error_class": "transport_failure", "reason": "quota probe process timeout"}
        except FileNotFoundError:
            return {"status": "quota_unknown", "probe_error_class": "client_initialization_failed", "reason": "quota probe executable missing"}
        except Exception:
            return {"status": "quota_unknown", "probe_error_class": "internal_error", "reason": "quota probe process error"}
        try:
            out = json.loads(p.stdout)
        except Exception:
            return invalid("quota probe output invalid", p.returncode)
        if not isinstance(out, dict) or out.get("schema_version") != 1:
            return invalid("quota probe output schema invalid", p.returncode)
        decision = out.get("decision")
        if not isinstance(decision, dict):
            return invalid("quota probe decision missing", p.returncode)
        allowed_status = {"quota_available", "quota_insufficient", "quota_unknown", "quota_stale",
                          "rate_limited", "auth_failed", "timeout", "connection_reset",
                          "refused_before_send", "potentially_received"}
        status = decision.get("status")
        if status not in allowed_status or not isinstance(decision.get("reason"), str):
            return invalid("quota probe decision schema invalid", p.returncode)
        if decision.get("min_free_percent") != t20_policy.QUOTA_MIN_FREE_PERCENT or decision.get("ttl_seconds") != t20_policy.QUOTA_TTL_SECONDS:
            return invalid("quota probe policy binding mismatch", p.returncode)
        if type(decision.get("potentially_received")) is not bool or type(decision.get("authoritative_available")) is not bool:
            return invalid("quota probe decision flags invalid", p.returncode)
        if not isinstance(decision.get("provider_status"), dict) or not isinstance(out.get("meters"), dict):
            return invalid("quota probe meters invalid", p.returncode)
        observed_at = out.get("observed_at")
        if not isinstance(observed_at, str) or not observed_at:
            return invalid("quota probe observed_at missing", p.returncode)
        error_class = out.get("error_class", "")
        if not isinstance(error_class, str):
            return invalid("quota probe error class invalid", p.returncode)
        provider_classes = {"quota_insufficient", "provider_refusal", "transport_failure", "quota_unknown", "invalid_provider_response"}
        fatal_classes = {"client_initialization_failed", "credential_unavailable", "credential_invalid", "internal_error"}
        if p.returncode == 0:
            if status != "quota_available" or error_class:
                return invalid("quota probe exit/schema/decision mismatch", p.returncode)
        elif p.returncode == 3:
            if status == "quota_available" or error_class not in provider_classes:
                return invalid("quota probe provider decision inconsistent", p.returncode)
        elif p.returncode == 1:
            if status != "quota_unknown" or error_class not in fatal_classes:
                return invalid("quota probe fatal decision inconsistent", p.returncode)
        else:
            return invalid("quota probe exit code invalid", p.returncode)
        decision = dict(decision)
        decision["observed_at"] = observed_at
        decision["meters"] = out.get("meters")
        decision["exit"] = p.returncode
        if error_class:
            decision["probe_error_class"] = error_class
            decision["reason"] = f"{error_class}: {decision.get('reason', '')}"
        return decision
    def historical_isolation(self, phase, root, package, slot=None):
        errors = []
        ps, perr = process_inventory(self.run_external)
        if perr:
            errors.append(perr)
        machines, merr = podman_machine_inventory(self.run_external)
        if merr:
            errors.append(merr)
        if errors:
            return {"ok": False, "errors": errors}
        expected_protocol = sha(PROTOCOL) if PROTOCOL.is_file() else ""
        order_path = self.repo / "tests/benchmark/m5/run-order-t20-diagnostic-r46.csv"
        expected_order = sha(order_path) if order_path.is_file() else ""
        if phase == "pre_init":
            errors += t20_isolation.check_pre_init(root, package, R69_ROOT, ps_text=ps, machines=machines)
        elif phase == "pre_slot":
            errors += t20_isolation.check_pre_slot(root, package, R69_ROOT, t20_policy.CAMPAIGN, expected_protocol, expected_order, self.db_identity, ps_text=ps, machines=machines, slot=slot)
        else:
            errors.append(f"unknown isolation phase {phase!r}")
        errors += t20_isolation.check_r69_preserved(R69_DB)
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
        try:
            p = self._ext([
                str(Path(package) / "build/vibe"), "m5", "init", "--db", str(root / "state.db"),
                "--campaign", t20_policy.CAMPAIGN, "--protocol", sha(PROTOCOL), "--run-order", str(root / "order.csv"),
                "--global-cap", f"{t20_policy.GLOBAL_CAP_USD:.2f}", "--run-cap", f"{t20_policy.PER_RUN_CAP_USD:.2f}",
                "--min-free-bytes", str(t20_capacity.SLOT_FLOOR_FREE_BYTES), "--timeout", f"{t20_policy.DEADLINE_HOURS}h",
                "--require-provider-quota", "--provider-quota-ttl", f"{t20_policy.QUOTA_TTL_SECONDS}s",
                "--provider-quota-min-free", str(t20_policy.QUOTA_MIN_FREE_PERCENT),
            ])
        except Exception as exc:
            return {"ok": False, "stdout": "", "stderr": str(exc)}
        (root / "logs/init.json").write_text(p.stdout or "")
        if p.returncode == 0:
            st = os.lstat(root / "state.db")
            self.db_identity = (st.st_dev, st.st_ino)
            self.root = root
        return {"ok": p.returncode == 0, "stdout": p.stdout, "stderr": p.stderr}
    def _slot_run_id(self, s):
        return f"t20-s{s['slot']:02d}-{s['project'].lower()}-r{s['repetition']}-{s['arm'].lower()}"
    def _vm_name(self, slot):
        return f"vibe-m5t20-r46-s{slot:02d}"
    def run_slot(self, root, package, s, run_id):
        root, package = Path(root), Path(package)
        slot_dir = root / "slots" / run_id
        slot_dir.mkdir(parents=True, mode=0o700)
        fixture = slot_dir / "fixture"
        fixture.mkdir(mode=0o700)
        for d in ("control", "records", "proofs", "stages", "stages/.outputs", "protected", "run", "bin", "source"):
            (fixture / d).mkdir(parents=True, exist_ok=True); os.chmod(fixture / d, 0o700)
        baseline = BASELINES_ROOT / baseline_preflight.BASELINE_SPECS[s["project"]]["dir"]
        source_repo = self.repo
        try:
            r = self._ext(["git", "clone", "-q", "--no-hardlinks", str(baseline), str(fixture / "source")])
            if r.returncode != 0: raise RuntimeError("baseline clone failed")
            r = self._ext(["git", "-C", str(fixture / "source"), "checkout", "-q", BASELINE_COMMITS[s["project"]]])
            if r.returncode != 0: raise RuntimeError("baseline checkout failed")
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
                env = dict(os.environ, GOMODCACHE=str(cache), GOTOOLCHAIN="local")
                version = self.run_external(["go", "env", "GOVERSION"], cwd=str(fixture / "source"), env=env, capture_output=True, text=True, timeout=30)
                if version.returncode or version.stdout.strip() != "go1.27.5":
                    raise RuntimeError("T20 requires local go1.27.5 on PATH")
                r = self.run_external(["go", "mod", "download"], cwd=str(fixture / "source"), env=env, capture_output=True, text=True, timeout=600)
                if r.returncode != 0: raise RuntimeError("go mod download failed")
                self._ext(["chmod", "-R", "a+rX", str(cache)])
                (cache / ".download-ok").write_text("ok\n"); os.chmod(cache / ".download-ok", 0o600)
            self._ext(["cp", "-al", str(cache), str(fixture / "verifier-modcache")])
            if s["project"] in PUBLIC_CHECKS:
                target, want = PUBLIC_CHECKS[s["project"]]
                src = source_repo / "tests/benchmark/m5/public" / s["project"].lower() / "m5_public_test.go.txt"
                dst = fixture / "protected" / target; dst.parent.mkdir(parents=True, exist_ok=True)
                shutil.copy2(src, dst); os.chmod(dst, 0o600)
                if sha(dst) != want:
                    raise RuntimeError(f"{s['project']} public test digest mismatch")
            functional_manifest = json.loads((source_repo / "tests/benchmark/m5/functional-v2/manifest.json").read_text())
            fentry = functional_manifest["projects"][s["project"]]
            fsrc = source_repo / fentry["public_test"]
            fdst = fixture / "protected" / fentry["target_test_file"]
            fdst.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(fsrc, fdst); os.chmod(fdst, 0o600)
            if sha(fdst) != fentry["public_test_sha256"]:
                raise RuntimeError(f"{s['project']} functional v2 public test digest mismatch")
        except Exception as exc:
            return {"ok": False, "exit": 1, "run_status": None, "teardown_ok": False, "log_path": "", "fixture": str(fixture), "error": str(exc)}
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
        lease = t20_vm_lifecycle.VMLease(self._ext, vm)
        lifecycle = {}
        try:
            def must_cmd(cmd, **kw):
                r = self._ext(cmd, **kw)
                if getattr(r, "returncode", 1) != 0:
                    raise RuntimeError(f"command failed ({getattr(r,'returncode','?')}): {cmd[:3]}")
                return r
            lease.precheck_absent()
            lease.init(["--provider", "libkrun", "--cpus", "2", "--memory", "4096", "--disk-size", "20", "-v", f"{fixture}:/fence"])
            lease.start()
            lease.provision_guest(
                storage=storage, runroot=runroot, images_dir=IMAGES,
                image_ids=("sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8", "sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258"),
                controller_host=fixture / "bin/vibe-phaseb-linux-arm64",
                controller_source="/fence/bin/vibe-phaseb-linux-arm64",
                controller_guest=remote,
            )
            must_cmd([str(HELPER), str(cfg_path), str(root / "state.db")])
            cmd = [str(package / "build/vibe"), "m5", "run", "--db", str(root / "state.db"), "--campaign", t20_policy.CAMPAIGN,
                   "--slot", str(s["slot"]), "--run-id", run_id, "--arm", "C", "--phaseb-config", str(cfg_path)]
            deadline_at = campaign_deadline_from_db(root / "state.db", t20_policy.CAMPAIGN)
            arm_timeout = arm_c_timeout_seconds(deadline_at)
            try:
                p = self._ext(cmd, timeout=arm_timeout)
            except subprocess.TimeoutExpired:
                raise RuntimeError("arm C deadline timeout")
            log_path.write_text((getattr(p, "stdout", "") or "") + (getattr(p, "stderr", "") or ""))
            rc = p.returncode
        except Exception as exc:
            log_path.write_text((log_path.read_text(errors="replace") if log_path.exists() else "") + f"\nPREP/RUN ERROR: {exc}\n")
            rc = 1
        finally:
            try:
                lifecycle = lease.teardown()
                teardown_ok = bool(lifecycle.get("teardown_verified"))
            except Exception as exc:
                lifecycle = dict(lease.states)
                lifecycle["teardown_error"] = str(exc)
                teardown_ok = False
        run_status = None
        candidate_commit = ""
        candidate_artifact_path = ""
        output_sha = ""
        result_sha = ""
        try:
            con = sqlite3.connect(f"file:{root / 'state.db'}?mode=ro", uri=True, timeout=10)
            con.row_factory = sqlite3.Row
            try:
                row = con.execute("select status from campaign_runs where campaign_id=? and run_id=?", (t20_policy.CAMPAIGN, run_id)).fetchone()
                run_status = row["status"] if row else None
                head = con.execute("select head_commit,workspace from run_integrated_heads where run_id=?", (run_id,)).fetchone()
                if head:
                    candidate_commit = head["head_commit"]
                    ws = Path(head["workspace"]) if head["workspace"] else None
                    if ws is not None and ws.exists():
                        candidate_artifact_path = str(ws)
                else:
                    c = con.execute("select candidate_commit from execution_results r join execution_intents i on i.id=r.intent_id where i.run_id=? order by r.created_at desc limit 1", (run_id,)).fetchone()
                    if c: candidate_commit = c["candidate_commit"]
                res = con.execute("select r.output_hash,r.evidence from execution_results r join execution_intents i on i.id=r.intent_id where i.run_id=? order by r.created_at desc limit 1", (run_id,)).fetchone()
                if res:
                    output_sha, result_sha = res["output_hash"], res["evidence"]
            finally:
                con.close()
        except Exception:
            run_status = None
        return {"ok": rc == 0 and run_status == "completed", "exit": rc, "run_status": run_status, "teardown_ok": teardown_ok, "vm_lifecycle": lifecycle, "log_path": str(log_path), "fixture": str(fixture), "candidate_commit": candidate_commit, "candidate_artifact_path": candidate_artifact_path, "candidate_source": "integrated_candidate" if candidate_commit else "", "output_sha256": output_sha, "result_sha256": result_sha}
    def collect_evidence(self, root, package, slot_results):
        root, package = Path(root), Path(package)
        db = root / "state.db"
        evidence = {"slots": [], "public_gates": [], "verification_reviews": [], "delivery_manifests": [],
                    "unknown_calls": 0, "open_incidents": 0, "pending_intents": 0,
                    "accounting_verified": False, "budget_respected": False, "teardown_ok": False,
                    "evaluator_completed": False, "evaluator_critical_regressions": 0,
                    "replica_count": 0, "score_transferred_to_t21": False, "evidence_errors": [], "details": []}
        if not db.is_file():
            evidence["evidence_errors"].append("state.db missing")
            return evidence
        try:
            con = sqlite3.connect(f"file:{db}?mode=ro", uri=True, timeout=10)
            con.row_factory = sqlite3.Row
        except sqlite3.Error as exc:
            evidence["evidence_errors"].append(f"state.db unreadable: {exc}")
            return evidence
        try:
            try:
                rnodes = list(con.execute("select slot,project,status,run_id from campaign_runs where campaign_id=? order by slot", (t20_policy.CAMPAIGN,)))
            except sqlite3.Error as exc:
                evidence["evidence_errors"].append(f"campaign_runs query failed: {exc}")
                rnodes = []
            for r in rnodes:
                evidence["slots"].append({"slot": int(r["slot"]), "project": r["project"], "status": r["status"]})
            try:
                unknown = con.execute("select count(*) n, coalesce(sum(reserved_cost_usd),0) r from campaign_calls where campaign_id=? and (state='unknown' or cost_provenance='unknown' or (state='observed' and cost_usd is null))", (t20_policy.CAMPAIGN,)).fetchone()
                evidence["unknown_calls"] = int(unknown["n"])
                evidence["open_incidents"] = int(con.execute("select count(*) from execution_incidents where status='open'").fetchone()[0] + con.execute("select count(*) from execution_domain_incidents where status='open'").fetchone()[0])
                rids = [r["run_id"] for r in rnodes if r["run_id"]]
                if rids:
                    ph = ",".join("?" for _ in rids)
                    evidence["pending_intents"] = int(con.execute(f"select count(*) from execution_intents where run_id in ({ph}) and phase!='settled'", tuple(rids)).fetchone()[0])
            except sqlite3.Error as exc:
                evidence["evidence_errors"].append(f"accounting/incident query failed: {exc}")
            # Budget/accounting checks
            try:
                used = 0.0
                budget_ok = True
                calls = list(con.execute("select run_id,state,reserved_cost_usd,cost_usd,cost_provenance from campaign_calls where campaign_id=?", (t20_policy.CAMPAIGN,)))
                states = set()
                observed_by_run = {}
                for call in calls:
                    states.add(call["state"])
                    if call["state"] == "observed" and call["cost_usd"] is not None and call["cost_provenance"] != "unknown":
                        used += float(call["cost_usd"])
                        observed_by_run[call["run_id"]] = observed_by_run.get(call["run_id"], 0) + 1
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
                all_runs_observed = all(observed_by_run.get(r["run_id"], 0) > 0 for r in rnodes if r["run_id"])
                evidence["accounting_verified"] = states <= {"observed"} and len(calls) >= len(t20_policy.EXPECTED_ORDER) and all_runs_observed
                evidence["budget_respected"] = budget_ok
            except sqlite3.Error as exc:
                evidence["evidence_errors"].append(f"accounting query failed: {exc}")
            # Active plan tasks/reviews/candidate + delivery manifests
            reviewer_cfg_cache = {}
            for r in rnodes:
                rid = r["run_id"]
                if not rid:
                    evidence["evidence_errors"].append(f"slot {r['slot']} missing run_id")
                    continue
                proj = r["project"]
                slot_dir = root / "slots" / f"t20-s{r['slot']:02d}-{proj.lower()}-r1-c"
                fixture = slot_dir / "fixture"
                candidate_path = ""
                candidate_commit = ""
                try:
                    head = con.execute("select head_commit,workspace from run_integrated_heads where run_id=?", (rid,)).fetchone()
                    if head:
                        candidate_commit = head["head_commit"]
                        if head["workspace"] and Path(head["workspace"]).exists():
                            candidate_path = head["workspace"]
                    res = con.execute("select r.output_hash,r.evidence from execution_results r join execution_intents i on i.id=r.intent_id where i.run_id=? order by r.created_at desc limit 1", (rid,)).fetchone()
                    output_sha = res["output_hash"] if res else ""
                    result_sha = res["evidence"] if res else ""
                except sqlite3.Error as exc:
                    evidence["evidence_errors"].append(f"slot {r['slot']} candidate/result query failed: {exc}")
                    output_sha = result_sha = ""
                if not t20_evaluator.is_hex(candidate_commit, (40, 64)):
                    evidence["evidence_errors"].append(f"slot {r['slot']} final candidate missing")
                if not t20_evaluator.is_hex(output_sha, (64,)) or not t20_evaluator.is_hex(result_sha, (64,)):
                    evidence["evidence_errors"].append(f"slot {r['slot']} output/result digests missing")
                # Public gate check from run-scope verification manifest
                gate_ok = False
                try:
                    _integrated_verification(con, rid, proj, candidate_commit)
                    gate_ok = True
                except (sqlite3.Error, ValueError, KeyError, TypeError, OSError) as exc:
                    evidence["evidence_errors"].append(f"slot {r['slot']} integrated verification failed: {exc}")
                evidence["public_gates"].append(bool(gate_ok))
                if not gate_ok:
                    evidence["evidence_errors"].append(f"slot {r['slot']} public gate not verified")
                # Expected reviewers from frozen config
                try:
                    cfg = json.loads((package / "configs" / f"{proj}.json").read_text())
                    reviewers = set()
                    for field in ("planner_agent", "agent", "reviewer_agent"):
                        if cfg.get(field): reviewers.add(cfg[field])
                except Exception as exc:
                    reviewers = set()
                    evidence["evidence_errors"].append(f"slot {r['slot']} config unreadable: {exc}")
                review_rows, review_errors = [], ["query skipped"]
                try:
                    review_rows, review_errors = collect_reviews_and_verification(con, rid, proj, candidate_commit, reviewers)
                except sqlite3.Error as exc:
                    review_errors = [f"review query failed: {exc}"]
                for err in review_errors:
                    evidence["evidence_errors"].append(f"slot {r['slot']} {err}")
                v_ok = not any("verification" in e or "candidate" in e or "result" in e for e in review_errors)
                r_ok = not any("review" in e or "reviewer" in e or "negative" in e for e in review_errors)
                evidence["verification_reviews"].append({"run_id": rid, "verification_passed": bool(v_ok and gate_ok), "review_approved": bool(r_ok), "details": review_rows})
                if not candidate_path:
                    evidence["evidence_errors"].append(f"slot {r['slot']} candidate integrated workspace missing")
                    candidate_path = str(fixture / "run" / "execution-repo")
                # Delivery manifest verification
                dm_path = fixture / "run" / "delivery-manifest.json"
                dm_sha = sha(dm_path) if dm_path.is_file() else ""
                try:
                    dm_ok, dm_errors = verify_delivery_manifest_file(dm_path, con, rid, r["slot"], proj, fixture, candidate_repo=candidate_path, expected_candidate=candidate_commit)
                except Exception as exc:
                    dm_ok, dm_errors = False, [f"delivery verification error: {exc}"]
                for e in dm_errors:
                    evidence["evidence_errors"].append(f"slot {r['slot']} {e}")
                evidence["delivery_manifests"].append({"sha256": dm_sha, "binding_valid": bool(dm_ok), "errors": dm_errors})
                evidence["details"].append({"slot": r["slot"], "run_id": rid, "project": proj, "candidate_commit": candidate_commit,
                                            "candidate_artifact_path": candidate_path, "candidate_source": "integrated_candidate" if candidate_commit else "",
                                            "output_sha256": output_sha, "result_sha256": result_sha, "status": r["status"],
                                            "baseline_commits": [baseline_preflight.BASELINE_SPECS[proj]["commit"]]})
            try:
                evidence["replica_count"] = int(con.execute("select count(*) from campaign_executions where campaign_id=? and kind='replica'", (t20_policy.CAMPAIGN,)).fetchone()[0])
            except sqlite3.Error:
                evidence["replica_count"] = 0
            evidence["teardown_ok"] = bool(slot_results) and len(slot_results) == len(t20_policy.EXPECTED_ORDER) and all(x.get("teardown_ok") and x.get("ok") for x in slot_results)
        finally:
            con.close()
        return evidence
    def evaluate_diagnostic(self, root, package, evidence):
        root, package = Path(root), Path(package)
        summary = {"completed": False, "result": "incomplete", "critical_regressions": 0, "errors": [],
                   "diagnostic_only": True, "qualification_score": False, "slots": []}
        if not root.is_dir() or not package.is_dir():
            summary["errors"].append("root or package missing")
            return summary
        if evidence.get("evidence_errors"):
            summary["errors"].extend(evidence["evidence_errors"])
            return summary
        if len(evidence.get("slots", [])) != len(t20_policy.EXPECTED_ORDER) or any(not isinstance(s, dict) or not s.get("run_id") for s in evidence.get("details", [])) or len(evidence.get("details", [])) != len(t20_policy.EXPECTED_ORDER):
            summary["errors"].append("incomplete slot evidence for evaluation")
            return summary
        results_dir = Path(self.results_dir) if self.results_dir else root / "evaluation"
        if results_dir.exists() and any(results_dir.iterdir()):
            summary["errors"].append("evaluation results directory not empty")
            return summary
        results_dir.mkdir(parents=True, exist_ok=True)
        meta_dir = results_dir / "meta"; meta_dir.mkdir(exist_ok=True)
        base_cmd = self.evaluator_command or [sys.executable, str(REPO / "scripts/m5/t20_evaluator.py")]
        for det in evidence["details"]:
            meta = {"run_id": det["run_id"], "slot": det["slot"], "block": f"{det['project']}-R1", "repetition": 1,
                    "arm": "C", "run_status": det.get("status", ""), "output_sha256": det.get("output_sha256", ""),
                    "result_sha256": det.get("result_sha256", ""), "evaluator_id": "T20 Independent Evaluator"}
            meta_path = meta_dir / f"{det['run_id']}.json"
            meta_path.write_text(json.dumps(meta, sort_keys=True) + "\n")
            cmd = list(base_cmd) + ["--protected-root", str(self.protected_root), "--project", det["project"],
                                    "--candidate-dir", str(det.get("candidate_artifact_path", "")),
                                    "--meta", str(meta_path), "--out-dir", str(results_dir),
                                    "--signing-key", str(self.evaluator_signing_key)]
            try:
                p = self._ext(cmd, timeout=1800)
                if p.returncode != 0:
                    summary["errors"].append(f"evaluator process failed for slot {det['slot']}: exit {p.returncode}")
            except Exception as exc:
                summary["errors"].append(f"evaluator process error for slot {det['slot']}: {exc}")
        if summary["errors"]:
            return summary
        verified = t20_evaluator.verify_evaluation(root, package, evidence, results_dir, self.protected_root,
                                                   self.allowed_signers, identity=self.evaluator_identity)
        verified["errors"] = list(summary["errors"]) + list(verified.get("errors", []))
        if verified["errors"]:
            verified["completed"] = False
            verified["result"] = "incomplete"
        return verified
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
    iso = deps.historical_isolation("pre_init", root, package)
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
        iso = deps.historical_isolation("pre_slot", root, package, slot=s["slot"])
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
        if not ev.get("budget_respected", False):
            stops.append(f"slot {s['slot']} stop: budget exceeded")
        if stops:
            ev = deps.collect_evidence(root, package, slot_results)
            break
    evidence = deps.collect_evidence(root, package, slot_results)
    evaluator = deps.evaluate_diagnostic(root, package, evidence)
    # Build criteria from actual collected evidence; evaluator must be explicitly diagnostic_only.
    if not isinstance(evaluator, dict) or evaluator.get("diagnostic_only") is not True or evaluator.get("qualification_score") is not False:
        evaluator = {"completed": False, "result": "incomplete", "critical_regressions": 0, "errors": ["evaluator result not diagnostic_only"], "diagnostic_only": True, "qualification_score": False}
    evidence["evaluator_completed"] = type(evaluator.get("completed")) is bool and evaluator["completed"]
    evidence["evaluator_critical_regressions"] = evaluator.get("critical_regressions") if type(evaluator.get("critical_regressions")) is int else -1
    criteria, crit_errors = t20_policy.derive_diagnostic_criteria(evidence)
    crit_errors = list(crit_errors) + list(evidence.get("evidence_errors", [])) + list(evaluator.get("errors", []))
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
