#!/usr/bin/env python3
"""Preflight for the versioned functional requirement -> behavioral check binding.

Rejects incomplete or ambiguous P1-P5 functional bindings before any campaign
package can be rendered or started. Never calls a provider or mutates state.
"""
import argparse
import hashlib
import json
import re
import sys
from pathlib import PurePosixPath
from pathlib import Path

PROJECTS = ("P1", "P2", "P3", "P4", "P5")
PACKAGE_IDENTITY = "m5-functional-v2"
CONTRACT_VERSION = 1
REQUIRED_REQUIREMENTS = ("FR-01", "FR-02")
REPO = Path(__file__).resolve().parents[2]
DEFAULT_MANIFEST = REPO / "tests/benchmark/m5/functional-v2/manifest.json"
TEST_NAME = re.compile(r"^Test[A-Z0-9][A-Za-z0-9_]*$")


def _sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def _safe_relative(path):
    if not isinstance(path, str) or not path or path.startswith("/") or "\\" in path or "//" in path:
        return False
    parts = PurePosixPath(path).parts
    return bool(parts) and all(p not in (".", "..") for p in parts) and "/".join(parts) == path


def _command_targets(command, test_name, test_file):
    if not isinstance(command, list) or not command or not all(isinstance(a, str) and a for a in command):
        return False
    if "-run" not in command:
        return False
    try:
        idx = command.index("-run")
    except ValueError:
        return False
    if idx + 1 >= len(command) or command[idx + 1] != "^" + test_name + "$":
        return False
    package = "./" + str(PurePosixPath(test_file).parent)
    return command[-1] == package


def validate_bindings(policy, required_requirements, test_sources, target_test_file):
    """Pure validation of one policy template. Returns a list of errors."""
    errors = []
    if not isinstance(policy, dict):
        return ["policy is not an object"]
    if policy.get("functional_binding_version") != 1:
        errors.append("functional_binding_version must be 1")
    bindings = policy.get("functional_bindings")
    if not isinstance(bindings, list) or not bindings:
        errors.append("functional_bindings must be a non-empty list")
        bindings = []
    checks = policy.get("checks")
    if not isinstance(checks, list) or not checks:
        errors.append("checks must be a non-empty list")
        checks = []
    checks_by_id = {}
    for check in checks:
        if not isinstance(check, dict) or not isinstance(check.get("id"), str) or not check["id"]:
            errors.append("check entry missing id")
            continue
        if check["id"] in checks_by_id:
            errors.append(f"duplicate check id {check['id']!r}")
        checks_by_id[check["id"]] = check
    protected = policy.get("protected_paths")
    if not isinstance(protected, list) or not all(_safe_relative(p) for p in protected):
        errors.append("protected_paths must be a list of safe relative paths")
        protected = []
    run_only = policy.get("run_only_protected_paths") or []
    if not isinstance(run_only, list) or not all(_safe_relative(p) for p in run_only):
        errors.append("run_only_protected_paths must be a list of safe relative paths")
        run_only = []
    if target_test_file not in protected:
        errors.append(f"target test file {target_test_file!r} is not protected")
    if target_test_file not in run_only:
        errors.append(f"target test file {target_test_file!r} must be run-only")
    seen_requirements = {}
    for binding in bindings:
        if not isinstance(binding, dict):
            errors.append("binding is not an object")
            continue
        if set(binding) != {"requirement_id", "check_id", "test_file", "test_name"}:
            errors.append("binding must declare exactly requirement_id, check_id, test_file, test_name")
            continue
        rid = binding["requirement_id"]
        cid = binding["check_id"]
        test_file = binding["test_file"]
        test_name = binding["test_name"]
        if not isinstance(rid, str) or not rid.strip():
            errors.append("binding requirement_id missing")
            continue
        if rid in seen_requirements:
            errors.append(f"duplicate binding for requirement {rid}")
        seen_requirements[rid] = binding
        check = checks_by_id.get(cid)
        if check is None:
            errors.append(f"binding {rid} cites unknown check {cid!r}")
        else:
            if check.get("scope") not in ("task", "run"):
                errors.append(f"binding {rid} check {cid!r} must declare task or run scope")
            if check.get("mandatory") is not True:
                errors.append(f"binding {rid} check {cid!r} must be mandatory")
            if not _command_targets(check.get("command"), test_name, test_file):
                errors.append(f"binding {rid} check {cid!r} command does not run the exact named test in its package")
        if not _safe_relative(test_file) or not test_file.endswith("_test.go"):
            errors.append(f"binding {rid} test_file {test_file!r} must be a safe Go test path")
        elif test_file != target_test_file:
            errors.append(f"binding {rid} test_file {test_file!r} differs from target {target_test_file!r}")
        if test_file not in protected:
            errors.append(f"binding {rid} test_file {test_file!r} is not protected")
        if test_file in run_only and check and check.get("scope") == "task":
            errors.append(f"binding {rid} test_file {test_file!r} is run-only")
        if not isinstance(test_name, str) or not TEST_NAME.match(test_name):
            errors.append(f"binding {rid} has invalid test_name {test_name!r}")
        else:
            source = test_sources.get(test_file)
            if source is None:
                errors.append(f"binding {rid} has no public test source for {test_file!r}")
            elif not re.search(r"\bfunc\s+" + re.escape(test_name) + r"\s*\(", source):
                errors.append(f"binding {rid} test {test_name} is missing from {test_file}")
    for rid in required_requirements:
        if rid not in seen_requirements:
            errors.append(f"missing functional binding for required requirement {rid}")
    for rid in seen_requirements:
        if rid not in required_requirements:
            errors.append(f"unexpected functional binding for requirement {rid}")
    return errors


def validate_manifest(manifest_path, repo_root=REPO):
    errors = []
    manifest_path = Path(manifest_path)
    repo_root = Path(repo_root)
    try:
        manifest = json.loads(manifest_path.read_text())
    except Exception as exc:
        return [f"manifest unreadable: {exc}"]
    if manifest.get("schema_version") != 1:
        errors.append("manifest schema_version must be 1")
    if manifest.get("package_identity") != PACKAGE_IDENTITY:
        errors.append(f"manifest package_identity must be {PACKAGE_IDENTITY!r}")
    if manifest.get("contract_version") != CONTRACT_VERSION:
        errors.append(f"manifest contract_version must be {CONTRACT_VERSION}")
    projects = manifest.get("projects")
    if not isinstance(projects, dict):
        return errors + ["manifest projects missing"]
    for project in PROJECTS:
        entry = projects.get(project)
        if not isinstance(entry, dict):
            errors.append(f"missing project {project}")
            continue
        required = entry.get("requirements")
        if not isinstance(required, list) or not all(isinstance(r, str) and r for r in required):
            errors.append(f"{project}: requirements must be a non-empty list")
            required = list(REQUIRED_REQUIREMENTS)
        if not set(REQUIRED_REQUIREMENTS).issubset(set(required)):
            errors.append(f"{project}: requirements must include {REQUIRED_REQUIREMENTS}")
        policy_file = entry.get("policy_file")
        if not isinstance(policy_file, str) or not _safe_relative(policy_file):
            errors.append(f"{project}: invalid policy_file")
            continue
        policy_path = manifest_path.parent / policy_file
        if not policy_path.is_file():
            errors.append(f"{project}: missing policy file {policy_path}")
            continue
        if _sha(policy_path) != entry.get("policy_sha256"):
            errors.append(f"{project}: policy digest mismatch")
        try:
            policy = json.loads(policy_path.read_text())
        except Exception as exc:
            errors.append(f"{project}: policy unreadable: {exc}")
            continue
        if policy.get("version") != 2:
            errors.append(f"{project}: policy version must be 2")
        target = entry.get("target_test_file")
        if not _safe_relative(target) or not str(target).endswith("_test.go"):
            errors.append(f"{project}: invalid target_test_file {target!r}")
            target = ""
        test_rel = entry.get("public_test")
        if not isinstance(test_rel, str) or not _safe_relative(test_rel):
            errors.append(f"{project}: invalid public_test")
            continue
        test_path = repo_root / test_rel
        if not test_path.is_file():
            errors.append(f"{project}: missing public test {test_path}")
            continue
        if _sha(test_path) != entry.get("public_test_sha256"):
            errors.append(f"{project}: public test digest mismatch")
        errors.extend(f"{project}: {e}" for e in validate_bindings(policy, required, {target: test_path.read_text()}, target))
    for project in projects:
        if project not in PROJECTS:
            errors.append(f"unexpected project {project}")
    return errors


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--manifest", default=str(DEFAULT_MANIFEST))
    ap.add_argument("--repo-root", default=str(REPO))
    args = ap.parse_args()
    errors = validate_manifest(args.manifest, args.repo_root)
    print(json.dumps({"functional_preflight": "PASS" if not errors else "FAIL", "errors": errors}, indent=2, sort_keys=True))
    return 0 if not errors else 1


if __name__ == "__main__":
    sys.exit(main())
