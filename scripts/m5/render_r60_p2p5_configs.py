#!/usr/bin/env python3
"""Render frozen R60 arm C configs with task-local checks and run-scope public PRD checks.

Starts from the frozen R22 config base, pins the new campaign/protocol and
actual relay binary digest, and for P1/P2:
- binds the public PRD test target in protected_paths (trusted copy restored in
  the disposable verification snapshot),
- keeps the public go-test check at run scope only and marks the public test
  file run-only, while task scope runs repository tests plus build/vet without
  the public acceptance file (gives reviewers test evidence without a
  run-only public-test deadlock),
- appends the public test source to the developer message as visible
  requirements (never the sealed protected rubric).

Outputs P1..P5.json, manifest.json, manifest.sha256 and validates all pins.
"""
import argparse
import hashlib
import json
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(Path(__file__).resolve().parent))
import arm_c_preflight
import baseline_preflight

PUBLIC = {
    "P1": {"source": REPO / "tests/benchmark/m5/public/p1/m5_public_test.go.txt", "target": "internal/cli/m5_public_test.go", "check": "p1-go-test"},
    "P2": {"source": REPO / "tests/benchmark/m5/public/p2/m5_public_test.go.txt", "target": "internal/api/m5_public_test.go", "check": "p2-go-test"},
}


def render(base_dir, out_dir, campaign_id, relay_binary, protocol_version, baseline_root=None):
    baseline_root = baseline_preflight.PERSISTENT_BASELINE_ROOT if baseline_root is None else str(baseline_root)
    errors = baseline_preflight.validate_baselines(baseline_root)
    if errors:
        raise RuntimeError("baseline preflight failed: " + "; ".join(errors))
    base, out = Path(base_dir), Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    relay_sha = arm_c_preflight.file_sha256(relay_binary)
    manifest = json.loads((base / "manifest.json").read_text())
    manifest.update({"campaign_id": campaign_id, "protocol_version": protocol_version, "baseline_root": baseline_root})
    lines = []
    for project in arm_c_preflight.PROJECTS:
        cfg = json.loads((base / f"{project}.json").read_text())
        spec = baseline_preflight.BASELINE_SPECS[project]
        if cfg.get("baseline") != spec["commit"] or cfg.get("baseline_tree") != spec["tree"]:
            raise RuntimeError(f"{project}.json baseline pins do not match pinned persistent baseline")
        cfg["campaign_id"] = campaign_id
        cfg["relay_hash"] = relay_sha
        cfg["max_input_tokens"] = 16000000
        cfg["max_output_tokens"] = 393216
        checks = cfg["policy"]["checks"]
        for suffix, command in (("task-build", ["go", "build", "./..."]), ("task-vet", ["go", "vet", "./..."]), ("task-test", ["go", "test", "./..."])):
            cid = project.lower() + "-" + suffix
            if not any(c.get("id") == cid for c in checks):
                checks.append({
                    "id": cid,
                    "command": command,
                    "mandatory": True,
                    "covers": ["C1"],
                    "scope": "task",
                    "timeout_seconds": 600,
                })
        cfg["policy"]["checks"] = checks
        if project in PUBLIC:
            pub = PUBLIC[project]
            test_text = pub["source"].read_text()
            checks = cfg["policy"]["checks"]
            if not any(c.get("id") == pub["check"] for c in checks):
                raise RuntimeError(f"{project}.json missing public check {pub['check']}")
            for check in checks:
                if check.get("id") == pub["check"]:
                    check["scope"] = "run"
            cfg["policy"]["protected_paths"] = [pub["target"]]
            cfg["policy"]["run_only_protected_paths"] = [pub["target"]]
            marker = "\n\nVisible public PRD check (enforced by trusted verification):\n```go\n"
            if marker not in cfg["message"]:
                cfg["message"] = cfg["message"].rstrip() + marker + test_text.rstrip() + "\n```\n"
            entry = manifest["projects"][project]
            entry["public_test_path"] = pub["target"]
            entry["public_test_sha256"] = hashlib.sha256(test_text.encode()).hexdigest()
            entry["public_check_scope"] = "run"
            entry["task_check_commands"] = ["go build ./...", "go test ./...", "go vet ./..."]
            entry["run_only_protected_paths"] = [pub["target"]]
            entry["message_sha256"] = hashlib.sha256(cfg["message"].encode()).hexdigest()
        data = json.dumps(cfg, indent=2, sort_keys=True) + "\n"
        (out / f"{project}.json").write_text(data)
        digest = hashlib.sha256(data.encode()).hexdigest()
        manifest["projects"][project]["config_sha256"] = digest
        lines.append((f"{project}.json", digest))
    manifest_data = json.dumps(manifest, indent=2, sort_keys=True) + "\n"
    (out / "manifest.json").write_text(manifest_data)
    lines.append(("manifest.json", hashlib.sha256(manifest_data.encode()).hexdigest()))
    lines.sort()
    (out / "manifest.sha256").write_text("".join(f"{h}  {n}\n" for n, h in lines))
    errors = arm_c_preflight.validate_configs(out, relay_sha, campaign_id)
    errors += baseline_preflight.validate_project_configs(out, out / "manifest.json", baseline_root)
    for project in arm_c_preflight.PROJECTS:
        cfg = json.loads((out / f"{project}.json").read_text())
        check_id = project.lower() + "-go-test"
        public_seen = False
        task_commands = []
        for check in cfg["policy"]["checks"]:
            if check.get("id") == check_id:
                public_seen = True
                if check.get("scope") != "run":
                    errors.append(f"{project}.json run test check is not run scope")
            elif check.get("scope") == "task":
                task_commands.append(" ".join(check.get("command", [])))
            else:
                errors.append(f"{project}.json check {check.get('id')} has unexpected scope")
        if not public_seen or sorted(task_commands) != ["go build ./...", "go test ./...", "go vet ./..."]:
            errors.append(f"{project}.json task/run check split invalid: public={public_seen} task={task_commands}")
        if project in PUBLIC:
            pub = PUBLIC[project]
            if cfg["policy"].get("protected_paths") != [pub["target"]]:
                errors.append(f"{project}.json protected_paths not bound to {pub['target']}")
            if cfg.get("policy", {}).get("run_only_protected_paths") != [pub["target"]]:
                errors.append(f"{project}.json run_only_protected_paths not bound to {pub['target']}")
            text = pub["source"].read_text().strip()
            if text not in cfg.get("message", ""):
                errors.append(f"{project}.json message does not expose public test")
    if errors:
        raise RuntimeError("rendered R60 configs invalid: " + "; ".join(errors))
    print(relay_sha)


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--campaign", required=True)
    ap.add_argument("--relay", required=True)
    ap.add_argument("--protocol-version", required=True)
    ap.add_argument("--baseline-root", default=baseline_preflight.PERSISTENT_BASELINE_ROOT)
    a = ap.parse_args()
    render(a.base, a.out, a.campaign, a.relay, a.protocol_version, baseline_root=a.baseline_root)
