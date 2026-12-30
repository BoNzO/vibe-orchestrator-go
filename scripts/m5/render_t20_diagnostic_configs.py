#!/usr/bin/env python3
"""Render frozen R42 T20 diagnostic arm C configs (offline; no provider call).

R42 adds the versioned functional v2 verification policies and protected public
behavioral tests for P1-P5 on top of the frozen R69/R41 public run checks.
"""
import argparse, copy, hashlib, json, re, sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parent))
import arm_c_preflight, baseline_preflight, t20_policy, functional_preflight
import render_r69_qualification_configs as frozen_render

REPO = Path(__file__).resolve().parents[2]
FUNCTIONAL_DIR = REPO / "tests/benchmark/m5/functional-v2"
FUNCTIONAL_MANIFEST = FUNCTIONAL_DIR / "manifest.json"

def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


_LEGACY_PUBLIC_SOURCE = re.compile(
    r"(?ims)^\s*Visible public PRD check[^\n]*\n\s*```go\s*\n.*?^\s*```\s*(?:\n|$)"
)


def compact_project_message(message):
    """Remove inherited legacy Go test blocks from a newly rendered config."""
    return _LEGACY_PUBLIC_SOURCE.sub("\n", message).strip()


def embedded_public_source(message):
    """Recognize legacy/v2 markers and Go test source in rendered prompts."""
    if re.search(r"(?im)^\s*Visible public (?:PRD check|functional PRD behavioral check)", message):
        return True
    if "TestM5V2" in message and re.search(r"(?m)^\s*```go\s*$", message):
        return True
    return False

def bind_p1_check(cfg, entry):
    rule = ("Public CLI check: reconcile --fail-on-duplicates must expose the exact "
            "DUPLICATE_INPUT diagnostic without writing output, preserve duplicate-free parity "
            "and keep existing diagnostics; test through the real router.")
    bind_run_check(cfg, entry, "p1", t20_policy.P1_PUBLIC_CHECK, rule)

def bind_p2_check(cfg, entry):
    rule = ("Public booking check: missing room_id must be rejected, cancellation must free "
            "both room and stylist and be refused twice, and a later booking in the freed slot "
            "must succeed through the real API routes.")
    bind_run_check(cfg, entry, "p2", t20_policy.P2_PUBLIC_CHECK, rule)

def bind_p3_check(cfg, entry):
    rule = ("Public CLI check: reindex --json and idx must report incremental counts "
            "like text output. Same-size same-mtime edits count as updated, unchanged "
            "notes as neither added nor updated. Check CLI and binary tests.")
    bind_run_check(cfg, entry, "p3", t20_policy.P3_PUBLIC_CHECK, rule)

def bind_p5_check(cfg, entry):
    rule = ("Public stock detail check: GET /api/v1/stocks/{id} must return numeric "
            "capacity, occupied, reserved and remaining inside data, including zeros. "
            "Keep used_capacity equal to product occupancy. Test via the router. "
            "Return reservation id on create. DELETE /api/v1/stocks/{id}/reservations/{reservation_id} "
            "restores capacity once (2xx). Wrong stock or repeated release must return 4xx without mutation.")
    bind_run_check(cfg, entry, "p5", t20_policy.P5_PUBLIC_CHECK, rule)

def bind_run_check(cfg, entry, project, binding, rule):
    target, digest = binding
    source = REPO / "tests/benchmark/m5/public" / project / "m5_public_test.go.txt"
    policy = cfg["policy"]
    checks = [c for c in policy["checks"] if c["id"] == f"{project}-go-test"]
    if (len(checks) != 1 or checks[0]["scope"] != "run"
            or checks[0]["mandatory"] is not True or sha(source) != digest):
        raise RuntimeError(f"invalid {project} public run check")
    for key in ("protected_paths", "run_only_protected_paths"):
        policy[key] = list(dict.fromkeys([*policy.get(key, []), target]))
    if rule not in cfg["message"]:
        cfg["message"] = cfg["message"].rstrip() + "\n" + rule
    entry.update(public_test_path=target, public_test_sha256=digest, public_check_scope="run",
                 run_only_protected_paths=policy["run_only_protected_paths"],
                 message_sha256=hashlib.sha256(cfg["message"].encode()).hexdigest())

def load_functional_package(repo=REPO):
    manifest_path = Path(repo) / "tests/benchmark/m5/functional-v2/manifest.json"
    errors = functional_preflight.validate_manifest(manifest_path, repo)
    if errors:
        raise RuntimeError("functional v2 manifest invalid: " + "; ".join(errors))
    manifest = json.loads(manifest_path.read_text())
    out = {}
    for project in arm_c_preflight.PROJECTS:
        entry = manifest["projects"][project]
        policy_path = manifest_path.parent / entry["policy_file"]
        policy = json.loads(policy_path.read_text())
        source = Path(repo) / entry["public_test"]
        out[project] = {
            "entry": entry,
            "policy": policy,
            "policy_sha256": sha(policy_path),
            "test_text": source.read_text(),
            "test_sha256": sha(source),
        }
    return manifest_path, manifest, out

def apply_functional_v2(cfg, entry, project, pkg):
    v2 = pkg["policy"]
    old_policy = cfg["policy"]
    old_checks = {c["id"]: c for c in old_policy.get("checks", [])}
    checks = []
    for check in v2["checks"]:
        check = copy.deepcopy(check)
        if check["id"] in old_checks:
            check["command"] = list(old_checks[check["id"]]["command"])
        checks.append(check)
    old_protected = list(old_policy.get("protected_paths") or [])
    old_run_only = list(old_policy.get("run_only_protected_paths") or [])
    new_target = pkg["entry"]["target_test_file"]
    protected = list(dict.fromkeys([*old_protected, *(v2.get("protected_paths") or [])]))
    run_only = list(dict.fromkeys([p for p in old_run_only if p in protected] + v2["run_only_protected_paths"]))
    cfg["policy"] = {
        "version": v2.get("version", 2),
        "criteria_version": old_policy.get("criteria_version", 1),
        "checks": checks,
        "protected_paths": protected,
        "run_only_protected_paths": run_only,
        "protected_tests_hash": "",
        "runtime_identity": "",
        "dependency_identity": "",
        "functional_binding_version": v2["functional_binding_version"],
        "functional_bindings": copy.deepcopy(v2["functional_bindings"]),
    }
    cfg["message"] = compact_project_message(cfg.get("message", ""))
    bindings = v2["functional_bindings"]
    names = ", ".join(f"{b['requirement_id']}->{b['check_id']}:{b['test_name']}" for b in bindings)
    # Keep the task prompt proportional to the requirement contract. The exact
    # public test source is delivered and verified through protected paths and
    # the versioned policy, so embedding its full source here duplicates bytes
    # without strengthening the authoritative check.
    rule = (f"Functional requirements are verified by the protected run-scope checks on the integrated candidate {names}. "
            f"For each requirement, inspect the PRD and implement its behavior. "
            f"The exact behavioral tests are in protected file {new_target}, "
            f"bound by the versioned policy and digest; do not alter or reproduce them. "
            f"requirement_evidence must cite its authorized check ID (or trusted gate ID) "
            f"and test_file {new_target}.")
    if rule not in cfg["message"]:
        cfg["message"] = cfg["message"].rstrip() + "\n" + rule
    entry.update({
        "functional_policy_file": pkg["entry"]["policy_file"],
        "functional_policy_sha256": pkg["policy_sha256"],
        "functional_test_path": new_target,
        "functional_test_sha256": pkg["test_sha256"],
        "functional_bindings": copy.deepcopy(bindings),
        "protected_paths": protected,
        "run_only_protected_paths": run_only,
        "task_check_commands": ["go build ./...", "go test ./...", "go vet ./..."],
        "message_sha256": hashlib.sha256(cfg["message"].encode()).hexdigest(),
    })

def validate_rendered_functional_configs(config_dir, repo=REPO):
    errors = []
    config_dir = Path(config_dir)
    manifest_path, manifest, pkg = load_functional_package(repo)
    for project in arm_c_preflight.PROJECTS:
        path = config_dir / f"{project}.json"
        try:
            cfg = json.loads(path.read_text())
        except Exception as exc:
            errors.append(f"{project}: rendered config unreadable: {exc}")
            continue
        policy = cfg.get("policy") or {}
        entry = pkg[project]["entry"]
        required = list(entry.get("requirements") or ["FR-01", "FR-02"])
        target = entry["target_test_file"]
        errors.extend(f"{project}: {e}" for e in functional_preflight.validate_bindings(
            policy, required, {target: pkg[project]["test_text"]}, target))
        if target not in (policy.get("protected_paths") or []):
            errors.append(f"{project}: rendered target test not protected: {target}")
        if target not in (policy.get("run_only_protected_paths") or []):
            errors.append(f"{project}: rendered target test must be run-only: {target}")
        message = cfg.get("message", "")
        if pkg[project]["test_text"].strip() in message or embedded_public_source(message):
            errors.append(f"{project}: rendered message embeds public test source")
        for binding in policy.get("functional_bindings", []):
            summary = f"{binding['requirement_id']}->{binding['check_id']}:{binding['test_name']}"
            if summary not in message:
                errors.append(f"{project}: rendered message omits binding summary {summary}")
        budget = 10000 if project == "P1" else 10000
        if len(message.encode("utf-8")) > budget:
            errors.append(f"{project}: rendered message exceeds prompt budget {budget}")
        if cfg.get("campaign_id") != t20_policy.CAMPAIGN:
            errors.append(f"{project}: rendered campaign mismatch")
    return errors

def render(base_dir, out_dir, relay_binary, baseline_root=None):
    baseline_root = baseline_preflight.PERSISTENT_BASELINE_ROOT if baseline_root is None else str(baseline_root)
    out = Path(out_dir)
    manifest_path_in, functional_manifest, functional_pkg = load_functional_package(REPO)
    # Reuse frozen renderer for public-check/task-run split and manifest format.
    frozen_render.render(base_dir, out, t20_policy.CAMPAIGN, relay_binary, t20_policy.PROTOCOL_VERSION, baseline_root=baseline_root)
    manifest_path = out / "manifest.json"
    manifest = json.loads(manifest_path.read_text())
    lines = []
    for project in arm_c_preflight.PROJECTS:
        path = out / f"{project}.json"
        cfg = json.loads(path.read_text())
        cfg["campaign_id"] = t20_policy.CAMPAIGN
        cfg["project"] = project
        cfg["protocol_version"] = t20_policy.PROTOCOL_VERSION
        cfg["max_cost_usd"] = t20_policy.PER_RUN_CAP_USD
        cfg["provider_max_cost_usd"] = t20_policy.PER_RUN_CAP_USD
        cfg["max_wall_seconds"] = t20_policy.DEADLINE_HOURS * 3600
        cfg["max_attempts"] = t20_policy.MAX_ATTEMPTS
        cfg["max_replans"] = t20_policy.MAX_REPLANS
        if project == "P1":
            bind_p1_check(cfg, manifest["projects"][project])
        if project == "P2":
            bind_p2_check(cfg, manifest["projects"][project])
        if project == "P3":
            bind_p3_check(cfg, manifest["projects"][project])
        if project == "P5":
            bind_p5_check(cfg, manifest["projects"][project])
        apply_functional_v2(cfg, manifest["projects"][project], project, functional_pkg[project])
        data = json.dumps(cfg, indent=2, sort_keys=True) + "\n"
        path.write_text(data)
        manifest["projects"][project]["config_sha256"] = hashlib.sha256(data.encode()).hexdigest()
        lines.append((path.name, sha(path)))
    manifest["campaign_id"] = t20_policy.CAMPAIGN
    manifest["protocol_version"] = t20_policy.PROTOCOL_VERSION
    manifest["t20_quota_policy"] = {
        "require_provider_quota": t20_policy.QUOTA_REQUIRE,
        "ttl_seconds": t20_policy.QUOTA_TTL_SECONDS,
        "min_free_percent": t20_policy.QUOTA_MIN_FREE_PERCENT,
    }
    manifest["functional_binding_package"] = {
        "identity": "m5-functional-v2",
        "contract_version": 1,
        "manifest_sha256": sha(manifest_path_in),
        "policies": {p: functional_pkg[p]["policy_sha256"] for p in arm_c_preflight.PROJECTS},
        "public_tests": {p: functional_pkg[p]["test_sha256"] for p in arm_c_preflight.PROJECTS},
    }
    manifest_data = json.dumps(manifest, indent=2, sort_keys=True) + "\n"
    manifest_path.write_text(manifest_data)
    lines.append(("manifest.json", sha(manifest_path)))
    lines.sort()
    (out / "manifest.sha256").write_text("".join(f"{h}  {n}\n" for n, h in lines))
    errors = arm_c_preflight.validate_configs(out, sha(relay_binary), t20_policy.CAMPAIGN)
    errors += baseline_preflight.validate_project_configs(out, manifest_path, baseline_root)
    errors += validate_rendered_functional_configs(out, REPO)
    if errors:
        raise RuntimeError("T20 config invalid: " + "; ".join(errors))
    return {
        "relay_sha256": sha(relay_binary),
        "manifest_sha256": sha(manifest_path),
        "manifest_sha_file": sha(out / "manifest.sha256"),
        "functional_manifest_sha256": sha(manifest_path_in),
    }

if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--relay", required=True)
    ap.add_argument("--baseline-root", default=baseline_preflight.PERSISTENT_BASELINE_ROOT)
    a = ap.parse_args()
    print(json.dumps(render(a.base, a.out, a.relay, a.baseline_root), sort_keys=True))
