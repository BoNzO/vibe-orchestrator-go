#!/usr/bin/env python3
"""Hermetic T20 quota chain: package/GO fixture validation plus real Go Phase B chain."""
import importlib.util, json, os, subprocess, sys, tempfile
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]

def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod

def main():
    failures = []
    with tempfile.TemporaryDirectory() as td:
        herm = load("t20_quota_herm", ROOT / "tests/m5_t20_runner_hermetic.py")
        r, repo, pkg, go_path, go, tmp = herm.make_fixture(Path(td) / "fixture")
        # 1. package validation
        errs = r.validate_offline(pkg, repo=repo)
        if errs:
            failures.append("package validation failed: " + "; ".join(errs))
        # 2. synthetic GO confined to fixture
        doc, go_errs = r.load_owner_go(go_path, pkg, repo=repo)
        if go_errs or doc.get("candidate_commit") != go.get("candidate_commit"):
            failures.append("synthetic GO validation failed: " + "; ".join(go_errs))
    # 3-11 plus negative paths: real Go read-only usage client, loopback HTTP,
    # SQLite ledger migrations/init, quota policy, Phase B probe, persistence,
    # AdmitRunWithRoot and admission verification.
    env = dict(os.environ, GOTOOLCHAIN="local", GOPROXY="off", PYTHONDONTWRITEBYTECODE="1")
    p = subprocess.run(["go", "test", "./internal/phaseb", "-run", "TestT20QuotaChain", "-count=1"],
                       cwd=ROOT, env=env, capture_output=True, text=True)
    if p.returncode != 0:
        failures.append("Go Phase B quota chain failed:\n" + p.stdout + p.stderr)
    if failures:
        print("FAILURES:")
        for f in failures:
            print(" -", f)
        return 1
    print("T20_QUOTA_CHAIN_TESTS_OK")
    return 0

if __name__ == "__main__":
    sys.exit(main())
