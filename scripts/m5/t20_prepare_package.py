#!/usr/bin/env python3
"""Offline T20 package builder: build binaries from the frozen product tree,
render configs, write a sanitized package manifest. Never calls a provider."""
import argparse, hashlib, json, os, re, shutil, subprocess, sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parent))
import baseline_preflight, t20_policy
import render_t20_diagnostic_configs as renderer

REPO = Path(__file__).resolve().parents[2]
HOME = Path.home()
BASE = HOME / "AIorchestrator"
RUNTIME = BASE / "m5-runtime"
PACKAGE = BASE / "m5-t20-package-r46"
BUILD = PACKAGE / "build"
CONFIGS = PACKAGE / "configs"
BASE_CONFIGS = RUNTIME / "measured-configs-r69-qualification"
PROTECTED = BASE / "m5-protected"
IMAGES = RUNTIME / "images"
OPENCODE = RUNTIME / "opencode-1.18.34/node_modules/.bin/opencode"
HELPER = BASE / "m5-freeze-inputs/m5-init-authority"

def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for c in iter(lambda: f.read(1 << 20), b""):
            h.update(c)
    return h.hexdigest()

def resolve_candidate_commit(repo, ref):
    """Resolve a Git reference to one full verified commit hash."""
    if not isinstance(ref, str) or not ref.strip() or ref.startswith("-"):
        raise RuntimeError(f"invalid candidate commit reference: {ref!r}")
    p = subprocess.run(["git", "-C", str(repo), "rev-parse", "--verify", "--end-of-options", ref + "^{commit}"],
                       capture_output=True, text=True)
    combined = (p.stdout or "") + (p.stderr or "")
    if p.returncode != 0 or "ambiguous" in combined.lower():
        raise RuntimeError(f"candidate commit {ref!r} does not resolve to a single commit: {combined.strip()[:240]}")
    full = p.stdout.strip()
    if re.fullmatch(r"[0-9a-f]{40}|[0-9a-f]{64}", full) is None:
        raise RuntimeError(f"candidate commit {ref!r} resolved to non-canonical hash {full!r}")
    t = subprocess.run(["git", "-C", str(repo), "cat-file", "-t", full], capture_output=True, text=True)
    if t.returncode != 0 or t.stdout.strip() != "commit":
        raise RuntimeError(f"candidate reference {ref!r} is not a commit object")
    return full

def build_binaries(build_dir):
    host = dict(os.environ, CGO_ENABLED="0", GOTOOLCHAIN="local", GOPROXY="off")
    version = subprocess.run(["go", "env", "GOVERSION"], cwd=REPO, env=host, capture_output=True, text=True)
    if version.returncode or version.stdout.strip() != "go1.27.5":
        raise RuntimeError("T20 requires local go1.27.5 on PATH")
    guest = dict(host, GOOS="linux", GOARCH="arm64")
    build_dir.mkdir(parents=True, exist_ok=True)
    outputs = {
        build_dir / "vibe": (["./cmd/vibe"], host),
        build_dir / "m5-quota-probe": (["./cmd/m5-quota-probe"], host),
        build_dir / "vibe-phaseb-linux-arm64": (["./cmd/vibe-phaseb"], guest),
        build_dir / "vibe-m2-relay": (["./cmd/vibe-m2-relay"], guest),
    }
    for out, (pkg, env) in outputs.items():
        subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-o", str(out), *pkg], cwd=REPO, env=env, check=True)
    return {p.name: sha(p) for p in outputs}

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--candidate-commit", default="7832bc229e5f1c52e668ba42ec97b66422ccc41d")
    ap.add_argument("--package-dir", default=str(PACKAGE))
    a = ap.parse_args()
    package = Path(a.package_dir)
    build_dir = package / "build"
    configs_dir = package / "configs"
    # Candidate/package-only check. Normalize to a full verified commit hash first.
    candidate = resolve_candidate_commit(REPO, a.candidate_commit)
    head = subprocess.run(["git", "-C", str(REPO), "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    anc = subprocess.run(["git", "-C", str(REPO), "merge-base", "--is-ancestor", candidate, head])
    if anc.returncode != 0:
        raise RuntimeError(f"candidate {candidate} is not an ancestor of HEAD {head}")
    diff = subprocess.run(["git", "-C", str(REPO), "diff", "--name-only", candidate, head], capture_output=True, text=True, check=True).stdout.splitlines()
    allowed_prefixes = ("docs/", "scripts/m5/", "tests/benchmark/m5/", "tests/m5_t20")
    bad = [p for p in diff if not p.startswith(allowed_prefixes)]
    if bad:
        raise RuntimeError(f"product files changed after candidate {candidate}: {bad}")
    product_dirty = subprocess.run(["git", "-C", str(REPO), "diff", "--name-only", candidate, "--", "internal", "cmd", "verification-recipes", "go.mod", "go.sum", "Makefile", "scripts/check"], capture_output=True, text=True, check=True).stdout.strip()
    if product_dirty:
        raise RuntimeError("product tree differs from candidate: " + product_dirty)
    if not BASE_CONFIGS.is_dir():
        raise RuntimeError(f"missing frozen R69 config base {BASE_CONFIGS}")
    if not PROTECTED.is_dir():
        raise RuntimeError("missing protected evaluator root")
    binaries = build_binaries(build_dir)
    relay = build_dir / "vibe-m2-relay"
    rendered = renderer.render(BASE_CONFIGS, configs_dir, relay)
    baseline_errors = baseline_preflight.validate_baselines(baseline_preflight.PERSISTENT_BASELINE_ROOT)
    if baseline_errors:
        raise RuntimeError("baseline preflight: " + "; ".join(baseline_errors))
    expected_paths = {
        "opencode": OPENCODE, "helper": HELPER, "image_golang": IMAGES / "golang.tar", "image_opencode": IMAGES / "opencode.tar",
        "protected_seal": PROTECTED / "seal/manifest.sha256",
    }
    for name, path in expected_paths.items():
        if not Path(path).exists():
            raise RuntimeError(f"missing persistent input {name}: {path}")
    manifest = {
        "schema_version": 1, "campaign_id": t20_policy.CAMPAIGN, "protocol_version": t20_policy.PROTOCOL_VERSION,
        "candidate_commit": candidate, "packaging_head": head,
        "caps": {"global_usd": t20_policy.GLOBAL_CAP_USD, "per_run_usd": t20_policy.PER_RUN_CAP_USD, "deadline_hours": t20_policy.DEADLINE_HOURS},
        "quota_policy": {"require_provider_quota": True, "ttl_seconds": t20_policy.QUOTA_TTL_SECONDS, "min_free_percent": t20_policy.QUOTA_MIN_FREE_PERCENT},
        "replica_policy": {"max_per_slot": t20_policy.REPLICA_MAX_PER_SLOT, "max_per_campaign": t20_policy.REPLICA_MAX_PER_CAMPAIGN, "automatic": False},
        "binaries": binaries, "relay_sha256": rendered["relay_sha256"],
        "configs_manifest_sha256": rendered["manifest_sha256"], "configs_manifest_sha_file": rendered["manifest_sha_file"],
        "run_order_sha256": sha(REPO / "tests/benchmark/m5/run-order-t20-diagnostic-r46.csv"),
        "functional_manifest_sha256": sha(REPO / "tests/benchmark/m5/functional-v2/manifest.json"),
        "functional_package_identity": "m5-functional-v2",
        "recipe_manifest_sha256": sha(REPO / "verification-recipes/manifest.json"),
        "policy_sha256": sha(Path(__file__).resolve().parent / "t20_policy.py"),
        "module_digests": {
            "runner": sha(Path(__file__).resolve().parent / "run_t20_diagnostic.py"),
            "preflight": sha(Path(__file__).resolve().parent / "t20_offline_preflight.py"),
            "functional_preflight": sha(Path(__file__).resolve().parent / "functional_preflight.py"),
            "policy": sha(Path(__file__).resolve().parent / "t20_policy.py"),
            "capacity": sha(Path(__file__).resolve().parent / "t20_capacity.py"),
            "isolation": sha(Path(__file__).resolve().parent / "t20_isolation.py"),
            "vm_lifecycle": sha(Path(__file__).resolve().parent / "t20_vm_lifecycle.py"),
            "subprocess": sha(Path(__file__).resolve().parent / "t20_subprocess.py"),
            "evaluator": sha(Path(__file__).resolve().parent / "t20_evaluator.py"),
            "renderer": sha(Path(__file__).resolve().parent / "render_t20_diagnostic_configs.py"),
            "launcher": sha(Path(__file__).resolve().parent / "t20_launcher.py"),
            "protocol": sha(REPO / "docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R46.md"),
        },
        "capacity_policy": __import__("t20_capacity").policy_snapshot(),
        "inputs": {name: sha(path) for name, path in expected_paths.items()},
    }
    raw = json.dumps(manifest, indent=2, sort_keys=True) + "\n"
    (package / "package-manifest.json").write_text(raw)
    (package / "package-manifest.sha256").write_text(f"{hashlib.sha256(raw.encode()).hexdigest()}  package-manifest.json\n")
    (package / "sanitized-t20-package.json").write_text(json.dumps(manifest, indent=2, sort_keys=True) + "\n")
    print(json.dumps(manifest, indent=2, sort_keys=True))

if __name__ == "__main__":
    main()
