#!/usr/bin/env python3
"""Verify public PRD test controls on disposable baseline copies.

Applies the tracked control patches to throwaway copies of the pinned P1/P2
baselines, copies the public tests into their target paths, and runs them with
the pinned Go toolchain/offline module settings. No repository or baseline is
modified and no network/provider call is made.
"""
import argparse
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(Path(__file__).resolve().parent))
import baseline_preflight

CASES = {
    "p1": {
        "patch": REPO / "tests/benchmark/m5/public/controls/p1.patch",
        "test": REPO / "tests/benchmark/m5/public/p1/m5_public_test.go.txt",
        "target": "internal/cli/m5_public_test.go",
        "pattern": "^TestM5PublicDuplicateInputCode$",
        "pkg": "./internal/cli",
    },
    "p2": {
        "patch": REPO / "tests/benchmark/m5/public/controls/p2.patch",
        "test": REPO / "tests/benchmark/m5/public/p2/m5_public_test.go.txt",
        "target": "internal/api/m5_public_test.go",
        "pattern": "^TestM5Public",
        "pkg": "./internal/api",
    },
}


def run(cmd, cwd=None, env=None):
    p = subprocess.run(cmd, cwd=cwd, env=env, text=True, capture_output=True)
    if p.returncode != 0:
        raise RuntimeError(f"command failed ({p.returncode}): {cmd}\n{p.stdout}\n{p.stderr}")
    return p


def verify_case(name, spec, baseline_root, work):
    src = Path(baseline_root) / baseline_preflight.BASELINE_SPECS[name.upper()]["dir"]
    if not src.is_dir():
        raise RuntimeError(f"missing pinned baseline {src}")
    dest = work / name
    shutil.copytree(src, dest, symlinks=True, ignore=shutil.ignore_patterns(".git"))
    for root, dirs, files in os.walk(dest):
        os.chmod(root, 0o755)
        for f in files:
            p = Path(root) / f
            if not p.is_symlink():
                os.chmod(p, os.stat(p).st_mode | 0o600)
    run(["git", "init", "-q"], cwd=dest)
    run(["git", "config", "user.name", "public-control"], cwd=dest)
    run(["git", "config", "user.email", "public-control@example.invalid"], cwd=dest)
    run(["git", "apply", str(spec["patch"])], cwd=dest)
    target = dest / spec["target"]
    target.parent.mkdir(parents=True, exist_ok=True)
    shutil.copy2(spec["test"], target)
    env = os.environ.copy()
    env.update({"GOTOOLCHAIN": "go1.27.5", "GOPROXY": "off"})
    p = run(["go", "test", spec["pkg"], "-run", spec["pattern"], "-count=1"], cwd=dest, env=env)
    return p.stdout.strip()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--baseline-root", default=baseline_preflight.PERSISTENT_BASELINE_ROOT)
    args = ap.parse_args()
    errors = baseline_preflight.validate_baselines(str(args.baseline_root))
    if errors:
        raise RuntimeError("baseline preflight failed: " + "; ".join(errors))
    with tempfile.TemporaryDirectory(prefix="m5-public-controls-") as tmp:
        work = Path(tmp)
        for name, spec in CASES.items():
            out = verify_case(name, spec, args.baseline_root, work)
            print(f"{name} control public test PASS: {out}")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:
        print(f"FAIL: {exc}", file=sys.stderr)
        raise SystemExit(1)
