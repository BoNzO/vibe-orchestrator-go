#!/usr/bin/env python3
"""Pinned persistent baseline verification for M5 campaigns.

Rejects missing/incomplete/dirty baseline checkouts and ephemeral /tmp paths
before any slot admission or provider call. The frozen persistent root and
exact commit/tree/file digests are the source of truth.
"""
import hashlib
import json
import os
import subprocess
from pathlib import Path

PERSISTENT_BASELINE_ROOT = str(Path.home() / "AIorchestrator" / "m5-baselines-20261220")

BASELINE_SPECS = {
    "P1": {
        "dir": "p1",
        "commit": "361889026b2c39504cce1982bcc084b49ceba161",
        "tree": "ce6382f73d20f8515afa75871bfe3ec4f5d0c064",
        "files": {
            "go.mod": "48d29e39bef9cb118cc61f847a646f581cda42b3699786f006b48b2ca667cb19",
            "go.sum": "232c38f9f34a4c731e54d1c821090eda0794375ef8bbb2d86037597fbf94ec61",
            "LICENSE": "5fc5744b805fbbd0affcf72a45200a24d0c9b8588d7d0a5e96ed7ff2b4b90594",
        },
    },
    "P2": {
        "dir": "p2",
        "commit": "836b87a4b7edecebc8eee56438a11db778cc325b",
        "tree": "4b7651d4785e04d3eafa2a3ed6c471a3e19f0d34",
        "files": {
            "go.mod": "85baa02f285dd7ffe866bf3c3c0b7d089ff1fa27432fc8a14c914b73907434ff",
            "go.sum": "66db7cfa01866eb864e367e804b69ebad9b716cb1c73b1d5558c081987c658bf",
            "LICENSE": "97f04bdeca3d8a447e0d4015964443febb0b960bb827c84d96afef3434837f2b",
        },
    },
    "P3": {
        "dir": "p3b",
        "commit": "1a14891bd27d46d4bacbe1164493d2d6ce4a4a41",
        "tree": "543f55f836e58d97ab834508ec1e59dc331ba931",
        "files": {
            "go.mod": "8c14d8befa4f923a2b49f1048f21a445d08ad0787afbd74bb40f670be3a04a32",
            "go.sum": "40f89808dbcd1b3b86365fd2b765df266e0cdb9e6d3608b6f3aca16c532f0a46",
            "LICENSE": "0c8f4b6b0492cfe0994877965db0f16e2b55e1733d46d8a7f9960c78dac5020b",
        },
    },
    "P4": {
        "dir": "p4",
        "commit": "90cdcde2a969a5a9f176f9116bfe7e91b153c1c8",
        "tree": "8f78cbba8e7bf75780efb18666ee1d7887145d7f",
        "files": {
            "go.mod": "58a75a24526af4c66be3ae8f2dd5ac0eaa12cc412c76382e0ffa1b0365e3a8c7",
            "go.sum": "b153f04512fcaf2f9ef4d2fae015712d7e29c33607dc4e7b57fa443cec484897",
            "LICENSE": "c1270d6e851b115b64fa4733bb80407eed7242f4005eefe6f22fe7711689e608",
        },
    },
    "P5": {
        "dir": "p5",
        "commit": "bf11267da93ebdf53a9722c940d497be97d94454",
        "tree": "5494f89624369085a4ef4aa444f4ca9d183f78de",
        "files": {
            "go.mod": "dcccd97689bb6c7912e3c6f17b1bb27c96d2964f2c9c286847744dc8888556f2",
            "go.sum": "1b6ec0806c5d8da8f08a049c564a67c979f4328c3accc713816a351d52362780",
            "LICENSE": "8cfb4812559cdf847077e805f8c94f4a044f0bd07cc1e027ccbb5a40f46a8cb6",
        },
    },
}


def _sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def _git(directory, *args):
    return subprocess.run(["git", "-C", str(directory), *args], capture_output=True, text=True)


def _ephemeral(path):
    clean = os.path.normpath(str(path))
    return clean == "/tmp" or clean.startswith("/tmp/") or clean == "/private/tmp" or clean.startswith("/private/tmp/")


def validate_baselines(root, expected_root=None, specs=None):
    """Return errors for missing/incomplete/unsafe baseline inputs."""
    expected_root = PERSISTENT_BASELINE_ROOT if expected_root is None else expected_root
    specs = BASELINE_SPECS if specs is None else specs
    root = str(root)
    errors = []
    if _ephemeral(root):
        errors.append(f"baseline root {root!r} is on an ephemeral /tmp path")
    if root != expected_root:
        errors.append(f"baseline root {root!r} is not the frozen persistent path {expected_root!r}")
    p = Path(root)
    if not p.is_absolute() or p.is_symlink() or (p.exists() and p.resolve() != p):
        errors.append(f"baseline root {root!r} is not an absolute canonical private directory")
    if not p.is_dir():
        errors.append(f"missing persistent baseline root: {root}")
        return errors
    for project, spec in sorted(specs.items()):
        directory = p / spec["dir"]
        if directory.is_symlink() or not directory.is_dir():
            errors.append(f"{project}: missing baseline directory {directory}")
            continue
        head = _git(directory, "rev-parse", "HEAD")
        if head.returncode != 0 or head.stdout.strip() != spec["commit"]:
            detail = head.stderr.strip().splitlines()[-1] if head.stderr.strip() else head.stdout.strip()
            errors.append(f"{project}: baseline commit mismatch/unavailable at {directory}: {detail or 'not a git checkout'}")
            continue
        tree = _git(directory, "rev-parse", "HEAD^{tree}")
        if tree.returncode != 0 or tree.stdout.strip() != spec["tree"]:
            errors.append(f"{project}: baseline tree mismatch at {directory}: want {spec['tree']}, got {tree.stdout.strip()!r}")
        status = _git(directory, "status", "--porcelain")
        if status.returncode != 0 or status.stdout.strip():
            errors.append(f"{project}: baseline worktree is not clean at {directory}: {status.stdout.strip() or status.stderr.strip()}")
        for rel, want in sorted(spec.get("files", {}).items()):
            path = directory / rel
            if not path.is_file() or path.is_symlink():
                errors.append(f"{project}: locked baseline file missing: {path}")
                continue
            got = _sha(path)
            if got != want:
                errors.append(f"{project}: locked baseline file digest mismatch {rel}: got {got}, want {want}")
    return errors


def validate_config_manifest(manifest_path, expected_root=None, specs=None):
    """Verify rendered manifest records the persistent baseline root and pins."""
    expected_root = PERSISTENT_BASELINE_ROOT if expected_root is None else expected_root
    specs = BASELINE_SPECS if specs is None else specs
    errors = []
    try:
        manifest = json.loads(Path(manifest_path).read_text())
    except Exception as exc:
        return [f"baseline manifest unreadable {manifest_path}: {exc}"]
    if manifest.get("baseline_root") != expected_root:
        errors.append(f"manifest baseline_root={manifest.get('baseline_root')!r}, want persistent {expected_root!r}")
    projects = manifest.get("projects")
    if not isinstance(projects, dict):
        return errors + ["manifest projects missing"]
    for project, spec in sorted(specs.items()):
        entry = projects.get(project)
        if not isinstance(entry, dict):
            errors.append(f"manifest missing project {project}")
            continue
        if entry.get("baseline_commit") != spec["commit"]:
            errors.append(f"manifest {project} baseline_commit mismatch")
        if entry.get("baseline_tree") != spec["tree"]:
            errors.append(f"manifest {project} baseline_tree mismatch")
    return errors


def validate_project_configs(config_dir, manifest_path, expected_root=None, specs=None):
    """Verify arm C project configs and manifest match persistent baselines."""
    expected_root = PERSISTENT_BASELINE_ROOT if expected_root is None else expected_root
    specs = BASELINE_SPECS if specs is None else specs
    errors = validate_config_manifest(manifest_path, expected_root, specs)
    directory = Path(config_dir)
    for project, spec in sorted(specs.items()):
        path = directory / f"{project}.json"
        try:
            cfg = json.loads(path.read_text())
        except Exception as exc:
            errors.append(f"project config unreadable {path}: {exc}")
            continue
        if cfg.get("baseline") != spec["commit"]:
            errors.append(f"{project}.json baseline={cfg.get('baseline')!r}, want {spec['commit']!r}")
        if cfg.get("baseline_tree") != spec["tree"]:
            errors.append(f"{project}.json baseline_tree={cfg.get('baseline_tree')!r}, want {spec['tree']!r}")
    return errors
