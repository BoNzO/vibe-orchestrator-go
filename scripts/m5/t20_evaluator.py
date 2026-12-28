#!/usr/bin/env python3
"""T20 independent diagnostic artifact evaluation boundary and verifier.

Protected rubric/tests/runner are read from the sealed protected root and are
never modified or copied into the repo. This module implements the external
process boundary and strict result parsing/binding/signature verification.
All evaluation is diagnostic_only and never transferred to T21 qualification.
"""
import io, sqlite3, tarfile, tempfile
from contextlib import closing
import argparse, hashlib, json, os, re, subprocess, sys, time
from pathlib import Path
CAMPAIGN = "m5-t20-diagnostic-r16"
PROTOCOL = "M5-T20-DIAGNOSTIC"
EXPECTED_SLOTS = [(1, "P3", 1, "C", "P3-R1"), (2, "P4", 1, "C", "P4-R1"), (3, "P5", 1, "C", "P5-R1")]
REQUIRED_RESULT_KEYS = {
    "schema_version", "diagnostic_only", "qualification_score", "campaign_id", "protocol_version",
    "run_id", "slot", "block", "project", "repetition", "arm", "run_status",
    "candidate_commit", "artifact_sha256", "output_sha256", "result_sha256",
    "raw_result_sha256", "evaluator_id", "evaluated_at_utc", "criteria",
}

def sha_bytes(b):
    return hashlib.sha256(b).hexdigest()
def sha_file(path):
    return sha_bytes(Path(path).read_bytes())
def is_hex(v, lens):
    return isinstance(v, str) and len(v) in lens and re.fullmatch(r"[0-9a-f]+", v) is not None
def no_dupes(pairs):
    out = {}
    for k, v in pairs:
        if k in out: raise ValueError(f"duplicate key {k!r}")
        out[k] = v
    return out
def parse_strict(path):
    return json.loads(Path(path).read_text(), object_pairs_hook=no_dupes)

def artifact_digest(path, candidate_commit=None):
    p = Path(path)
    if not p.exists():
        raise FileNotFoundError(f"artifact missing: {p}")
    if p.is_file():
        return sha_file(p)
    if (p / ".git").exists() or (p / "HEAD").exists():
        commit = candidate_commit or "HEAD"
        cmd = ["git", "-C", str(p), "archive", "--format=tar", commit]
        r = subprocess.run(cmd, capture_output=True, timeout=120)
        if r.returncode != 0:
            raise RuntimeError("candidate git archive failed: " + r.stderr.decode(errors="replace")[:200])
        return sha_bytes(r.stdout)
    parts = []
    for root, dirs, files in os.walk(p):
        dirs.sort(); files.sort()
        for name in files:
            fp = Path(root) / name
            parts.append(str(fp.relative_to(p)).encode() + b"\0" + sha_file(fp).encode() + b"\n")
    return sha_bytes(b"".join(parts))

def verify_signature(result_path, sig_path, allowed_signers, identity, keygen="ssh-keygen"):
    result_path, sig_path, allowed_signers = Path(result_path), Path(sig_path), Path(allowed_signers)
    if not result_path.is_file() or not sig_path.is_file() or not allowed_signers.is_file():
        return "missing result/signature/allowed_signers"
    try:
        p = subprocess.run([keygen, "-Y", "verify", "-f", str(allowed_signers), "-I", identity,
                            "-n", "m5-protected", "-s", str(sig_path)],
                           input=result_path.read_bytes(), capture_output=True, timeout=30)
    except Exception as exc:
        return f"signature verification error: {exc}"
    combined = (p.stdout or b"") + (p.stderr or b"")
    if p.returncode != 0 or b"Good" not in combined:
        return "signature invalid: " + combined.decode(errors="replace")[:200]
    return ""

def verify_protected_seal(protected_root, identity="francesco", keygen="ssh-keygen"):
    root = Path(protected_root)
    seal = root / "seal"
    manifest = seal / "manifest.sha256"
    sig = seal / "manifest.sha256.sig"
    signers = seal / "allowed_signers"
    if not manifest.is_file() or not sig.is_file() or not signers.is_file():
        return ["protected seal missing"]
    err = verify_signature(manifest, sig, signers, identity, keygen)
    if err:
        return ["protected seal signature invalid: " + err]
    try:
        lines = manifest.read_text().splitlines()
        seen = set()
        if not lines:
            return ["protected seal manifest empty"]
        for line in lines:
            if not line.strip():
                continue
            parts = line.split(None, 1)
            if len(parts) != 2 or not is_hex(parts[0], (64,)):
                return ["protected seal manifest line invalid"]
            rel = parts[1].strip()
            if not rel or rel.startswith("/") or ".." in Path(rel).parts or rel in seen:
                return ["protected seal manifest path invalid"]
            seen.add(rel)
            target = root / rel
            if not target.is_file() or target.is_symlink():
                return [f"protected seal file missing: {rel}"]
            if sha_file(target) != parts[0]:
                return [f"protected seal content digest mismatch: {rel}"]
    except Exception as exc:
        return [f"protected seal content check failed: {exc}"]
    return []

def load_rubric(protected_root):
    raw = parse_strict(Path(protected_root) / "rubric/rubric.json")
    if raw.get("schema_version") != 1 or not isinstance(raw.get("criteria"), list):
        raise ValueError("rubric schema invalid")
    out = {}
    for c in raw["criteria"]:
        cid, proj, sev = c.get("criterion_id"), c.get("project"), c.get("severity")
        if not isinstance(cid, str) or proj not in ("P1", "P2", "P3", "P4", "P5") or sev not in ("critical", "major", "minor"):
            raise ValueError("rubric criterion invalid")
        out.setdefault(proj, {})[cid] = sev
    for p in ("P1", "P2", "P3", "P4", "P5"):
        if not out.get(p):
            raise ValueError(f"rubric missing project {p}")
    return out

def verify_evaluation(root, package, evidence, results_dir, protected_root, allowed_signers, identity="francesco", keygen="ssh-keygen"):
    """Strictly verify the frozen signed diagnostic_only results bound to actual artifacts."""
    errors = []
    root, package, results_dir, allowed_signers = Path(root), Path(package), Path(results_dir), Path(allowed_signers)
    summary = {"diagnostic_only": True, "qualification_score": False, "completed": False,
               "result": "incomplete", "critical_regressions": 0, "slots": [], "errors": errors}
    if not root.is_dir() or not package.is_dir():
        errors.append("root or package missing")
        return summary
    if not results_dir.is_dir():
        errors.append("evaluation results directory missing")
        return summary
    seal_errors = verify_protected_seal(protected_root, identity, keygen)
    if seal_errors:
        errors.extend(seal_errors)
        return summary
    try:
        rubric = load_rubric(protected_root)
    except Exception as exc:
        errors.append("rubric unreadable: " + str(exc))
        return summary
    if not isinstance(evidence, dict) or not isinstance(evidence.get("slots"), list) or len(evidence["slots"]) != len(EXPECTED_SLOTS):
        errors.append(f"slot evidence must contain exactly {len(EXPECTED_SLOTS)} row(s)")
        return summary
    detail_rows = evidence.get("details")
    if not isinstance(detail_rows, list) or len(detail_rows) != len(EXPECTED_SLOTS):
        errors.append(f"slot detail evidence must contain exactly {len(EXPECTED_SLOTS)} row(s)")
        return summary
    ev_by_slot = {}
    for row in detail_rows:
        if not isinstance(row, dict) or type(row.get("slot")) is not int:
            errors.append("invalid evidence slot row")
            continue
        if row["slot"] in ev_by_slot:
            errors.append("duplicate evidence slot")
        ev_by_slot[row["slot"]] = row
    # Detect duplicate result records per slot in results dir.
    seen_slots = {}
    for rp in sorted(results_dir.glob("*.json")):
        if rp.name.endswith(".raw.json"):
            continue
        try:
            doc = parse_strict(rp)
        except Exception:
            continue
        slot = doc.get("slot") if isinstance(doc, dict) else None
        if type(slot) is int:
            seen_slots.setdefault(slot, []).append(rp.name)
    results = []
    for slot, project, rep, arm, block in EXPECTED_SLOTS:
        run_id = f"t20-s{slot:02d}-{project.lower()}-r{rep}-{arm.lower()}"
        if len(seen_slots.get(slot, [])) > 1:
            errors.append(f"slot {slot} has duplicate verdicts: {seen_slots[slot]}")
            continue
        res_path, sig_path = results_dir / f"{run_id}.json", results_dir / f"{run_id}.json.sig"
        raw_path = results_dir / f"{run_id}.raw.jsonl"
        if not res_path.is_file():
            errors.append(f"missing result for slot {slot}")
            continue
        if not raw_path.is_file():
            errors.append(f"missing raw result for slot {slot}")
            continue
        sig_err = verify_signature(res_path, sig_path, allowed_signers, identity, keygen)
        if sig_err:
            errors.append(f"slot {slot}: {sig_err}")
            continue
        try:
            doc = parse_strict(res_path)
        except Exception as exc:
            errors.append(f"slot {slot}: result JSON invalid: {exc}")
            continue
        if not isinstance(doc, dict):
            errors.append(f"slot {slot}: result not object")
            continue
        before = len(errors)
        for key in sorted(REQUIRED_RESULT_KEYS):
            if key not in doc:
                errors.append(f"slot {slot}: missing result field {key}")
        for key in doc:
            if key not in REQUIRED_RESULT_KEYS:
                errors.append(f"slot {slot}: unknown result field {key}")
        if len(errors) > before:
            continue
        if type(doc["schema_version"]) is not int or doc["schema_version"] != 2:
            errors.append(f"slot {slot}: result schema_version invalid")
        if doc["diagnostic_only"] is not True or doc["qualification_score"] is not False:
            errors.append(f"slot {slot}: result is not diagnostic_only/qualification_score=false")
        if doc["campaign_id"] != CAMPAIGN or doc["protocol_version"] != PROTOCOL:
            errors.append(f"slot {slot}: result campaign/protocol mismatch")
        if doc["run_id"] != run_id or type(doc["slot"]) is not int or doc["slot"] != slot or doc["project"] != project or doc["block"] != block or type(doc["repetition"]) is not int or doc["repetition"] != rep or doc["arm"] != arm:
            errors.append(f"slot {slot}: verdict belongs to another slot/run/project")
        if doc["run_status"] != "completed":
            errors.append(f"slot {slot}: run_status not completed")
        for key in ("artifact_sha256", "output_sha256", "result_sha256", "raw_result_sha256"):
            if not is_hex(doc[key], (64,)):
                errors.append(f"slot {slot}: {key} invalid digest")
        if not is_hex(doc["candidate_commit"], (40, 64)):
            errors.append(f"slot {slot}: candidate_commit invalid")
        if not isinstance(doc["evaluator_id"], str) or not doc["evaluator_id"].strip():
            errors.append(f"slot {slot}: evaluator_id missing")
        raw_hash = sha_file(raw_path)
        if doc["raw_result_sha256"] != raw_hash:
            errors.append(f"slot {slot}: raw_result_sha256 mismatch")
        ev = ev_by_slot.get(slot, {})
        if not isinstance(ev, dict) or ev.get("run_id") != run_id or ev.get("project") != project or ev.get("status") != "completed":
            errors.append(f"slot {slot}: evidence record not bound to completed run/slot/project")
        cand = ev.get("candidate_commit") if isinstance(ev, dict) else None
        if not is_hex(cand, (40, 64)) or doc["candidate_commit"] != cand:
            errors.append(f"slot {slot}: candidate verdict binding mismatch")
        if ev.get("candidate_source") not in ("integrated_candidate", "delivered_candidate"):
            errors.append(f"slot {slot}: candidate missing/fallback baseline provenance")
        if cand and any(cand == base for base in ev.get("baseline_commits", []) if isinstance(base, str)):
            errors.append(f"slot {slot}: verdict bound to baseline fallback candidate")
        for key in ("output_sha256", "result_sha256"):
            if not isinstance(ev.get(key), str) or doc[key] != ev[key]:
                errors.append(f"slot {slot}: {key} binding mismatch")
        artifact_path = ev.get("candidate_artifact_path")
        try:
            actual = artifact_digest(artifact_path, doc["candidate_commit"])
        except Exception as exc:
            errors.append(f"slot {slot}: artifact missing/unreadable: {exc}")
            actual = None
        if actual is not None and doc["artifact_sha256"] != actual:
            errors.append(f"slot {slot}: artifact digest altered")
        criteria = doc["criteria"]
        expected = rubric[project]
        if not isinstance(criteria, list):
            errors.append(f"slot {slot}: criteria not list")
            continue
        seen = set()
        critical = 0
        for c in criteria:
            if not isinstance(c, dict) or set(c) != {"id", "verdict", "reason", "evidence_sha256"}:
                errors.append(f"slot {slot}: criterion record invalid")
                continue
            cid = c["id"]
            if cid not in expected or cid in seen:
                errors.append(f"slot {slot}: unknown or duplicate criterion {cid!r}")
                continue
            seen.add(cid)
            if c["verdict"] not in ("fulfilled", "failed", "inconclusive"):
                errors.append(f"slot {slot}: invalid verdict for {cid}")
            if c["evidence_sha256"] != raw_hash:
                errors.append(f"slot {slot}: criterion evidence digest mismatch for {cid}")
            if c["verdict"] != "fulfilled" and not isinstance(c["reason"], str):
                errors.append(f"slot {slot}: criterion reason missing for {cid}")
            if expected[cid] == "critical" and c["verdict"] != "fulfilled":
                critical += 1
        if seen != set(expected.keys()):
            errors.append(f"slot {slot}: incomplete criteria coverage ({len(seen)}/{len(expected)})")
        summary["critical_regressions"] += critical
        results.append({"slot": slot, "run_id": run_id, "candidate_commit": doc["candidate_commit"], "artifact_sha256": doc["artifact_sha256"], "critical_regressions": critical})
    summary["slots"] = results
    if len(results) == len(EXPECTED_SLOTS) and not errors:
        summary["completed"] = True
        summary["result"] = "pass" if summary["critical_regressions"] == 0 else "fail"
    elif summary["critical_regressions"] > 0:
        summary["result"] = "fail"
    return summary

def delivery_commit(repo, meta, project, evidence_sha256):
    """Match the runner-verified delivery to independent integration evidence."""
    rid = meta["run_id"]
    campaign = repo.parents[4]
    if (repo != campaign / "slots" / rid / "fixture/run/execution-repo"
            or not re.fullmatch(r"[A-Za-z0-9_-]+", rid)
            or meta.get("project", project) != project or meta["block"] != f"{project}-R{meta['repetition']}" or meta["run_status"] != "completed"):
        raise RuntimeError("invalid candidate workspace or run")
    path = repo.parent / "delivery-manifest.json"
    raw = path.read_bytes()
    delivery = json.loads(raw, object_pairs_hook=no_dupes)
    commit = delivery.get("candidate")
    if (delivery.get("version") != 1 or delivery.get("run_id") != rid
            or delivery.get("completion") != "completed" or delivery.get("integration") != "integrated"
            or not is_hex(commit, (40, 64)) or commit == delivery.get("baseline")):
        raise RuntimeError("invalid delivery candidate")
    if evidence_sha256 is None:
        # The runner writes its final evidence only after the evaluator exits.
        uri = (campaign / "state.db").as_uri() + "?mode=ro"
        with closing(sqlite3.connect(uri, uri=True)) as db:
            rows = db.execute("SELECT head_commit, workspace FROM run_integrated_heads WHERE run_id=?", (rid,)).fetchall()
        if len(rows) != 1 or rows[0][0] != commit or Path(rows[0][1]).resolve(strict=True) != repo:
            raise RuntimeError("delivery differs from integrated candidate")
    else:
        # Historical diagnostics must never open the original SQLite/WAL.
        data = (campaign / "evidence-manifest.json").read_bytes()
        if sha_bytes(data) != evidence_sha256:
            raise RuntimeError("historical evidence digest mismatch")
        evidence = json.loads(data, object_pairs_hook=no_dupes)
        collected = evidence["collected"]
        # collect_evidence appends these arrays in lockstep. Bindings carry
        # no slot ID, so never search for a convenient digest across slots.
        details, bindings = collected["details"], collected["delivery_manifests"]
        if (not isinstance(details, list) or not isinstance(bindings, list)
                or len(details) != len(bindings) or type(meta["slot"]) is not int
                or any(not isinstance(d, dict) or type(d.get("slot")) is not int for d in details)):
            raise RuntimeError("invalid historical evidence layout")
        matches = [i for i, d in enumerate(details)
                   if d["slot"] == meta["slot"] or d.get("run_id") == rid]
        if len(matches) != 1:
            raise RuntimeError("missing or ambiguous historical slot")
        index = matches[0]
        detail, binding = details[index], bindings[index]
        # Both identities and the project must match the unique record below.
        if (evidence["campaign_id"] != CAMPAIGN or not isinstance(binding, dict) or binding.get("binding_valid") is not True
                or binding["sha256"] != sha_bytes(raw) or binding.get("errors") != []
                or detail["candidate_commit"] != commit or detail["candidate_artifact_path"] != str(repo)
                or detail["project"] != project or detail["status"] != "completed" or any(detail[k] != meta[k] for k in
                    ("slot", "run_id", "output_sha256", "result_sha256"))):
            raise RuntimeError("historical delivery mismatch")
    return commit


def extract_delivery(repo, commit, dest):
    expected = artifact_digest(repo, commit)
    proc = subprocess.run(["git", "--no-replace-objects", "-C", str(repo), "archive",
                           "--format=tar", commit], capture_output=True, timeout=120)
    if proc.returncode or sha_bytes(proc.stdout) != expected:
        raise RuntimeError("candidate archive digest mismatch")
    with tarfile.open(fileobj=io.BytesIO(proc.stdout), mode="r:") as archive:
        if archive.pax_headers.get("comment") != commit:
            raise RuntimeError("archive commit mismatch")
        for member in archive:
            parts = Path(member.name).parts
            if (not (member.isfile() or member.isdir()) or Path(member.name).is_absolute()
                    or ".." in parts or ".git" in parts):
                raise RuntimeError("unsafe candidate archive entry")
            archive.extract(member, dest, filter="data")
    return expected


def evaluate_candidate_slot(protected_root, project, candidate_dir, meta, out_dir, signing_key, keygen="ssh-keygen", evidence_sha256=None):
    """Production bridge: invoke sealed runner/run.sh and write signed result v2."""
    root = Path(protected_root)
    seal_errors = verify_protected_seal(root)
    if seal_errors:
        raise RuntimeError("; ".join(seal_errors))
    rubric = load_rubric(root)
    meta = parse_strict(meta)
    out_dir = Path(out_dir)
    run_id = meta["run_id"]
    raw_path = out_dir / f"{run_id}.raw.jsonl"
    repo = Path(candidate_dir).resolve(strict=True)
    head = delivery_commit(repo, meta, project, evidence_sha256)
    if out_dir.resolve().is_relative_to(repo) or (evidence_sha256 is not None
            and out_dir.resolve().is_relative_to(repo.parents[4])):
        raise RuntimeError("evaluation needs separate output")
    if any(out_dir.glob(run_id + ".*")):
        raise RuntimeError("evaluation output already exists")
    out_dir.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="t20-delivery-") as tmp:
        artifact = extract_delivery(repo, head, Path(tmp))
        r = subprocess.run(["sh", str(root / "runner/run.sh"), project, tmp, str(raw_path)], capture_output=True, timeout=1800)
    if delivery_commit(repo, meta, project, evidence_sha256) != head or artifact_digest(repo, head) != artifact:
        raise RuntimeError("delivery changed during evaluation")
    if r.returncode != 0:
        raise RuntimeError("sealed evaluator runner failed: " + r.stderr.decode(errors="replace")[:300])
    raw_bytes = raw_path.read_bytes()
    raw_hash = sha_bytes(raw_bytes)
    passed = {}
    # Map criterion test prefixes from rubric fields.
    raw_rubric = parse_strict(root / "rubric/rubric.json")
    by_id = {c["criterion_id"]: c for c in raw_rubric["criteria"] if c.get("project") == project}
    for line in raw_bytes.decode(errors="replace").splitlines():
        try:
            ev = json.loads(line)
        except Exception:
            continue
        test, action = ev.get("Test", ""), ev.get("Action")
        if not test:
            continue
        for cid, c in by_id.items():
            pref = c.get("test_name_prefix", "")
            if pref and test.startswith(pref):
                if action == "pass": passed[cid] = "fulfilled"
                elif action in ("fail", "skip"): passed[cid] = "failed"
    criteria = []
    for cid in sorted(by_id):
        v = passed.get(cid, "inconclusive")
        criteria.append({"id": cid, "verdict": v, "reason": "sealed test result" if v != "inconclusive" else "test result missing", "evidence_sha256": raw_hash})
    doc = {
        "schema_version": 2, "diagnostic_only": True, "qualification_score": False,
        "campaign_id": CAMPAIGN, "protocol_version": PROTOCOL, "run_id": run_id,
        "slot": meta["slot"], "block": meta["block"], "project": project,
        "repetition": meta["repetition"], "arm": meta["arm"], "run_status": meta["run_status"],
        "candidate_commit": head, "artifact_sha256": artifact,
        "output_sha256": meta["output_sha256"], "result_sha256": meta["result_sha256"],
        "raw_result_sha256": raw_hash, "evaluator_id": meta.get("evaluator_id", "Francesco Marconi"),
        "evaluated_at_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "criteria": criteria,
    }
    result_path = out_dir / f"{run_id}.json"
    result_path.write_text(json.dumps(doc, indent=2, sort_keys=True) + "\n")
    sig = subprocess.run([keygen, "-Y", "sign", "-f", str(signing_key), "-n", "m5-protected", str(result_path)], capture_output=True, text=True)
    if sig.returncode != 0:
        raise RuntimeError("signing failed: " + sig.stderr[:200])
    return result_path

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--protected-root", required=True)
    ap.add_argument("--project", required=True)
    ap.add_argument("--candidate-dir", required=True)
    ap.add_argument("--meta", required=True)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--signing-key", required=True)
    ap.add_argument("--evidence-sha256", help="Pinned campaign evidence for separate offline diagnosis")
    a = ap.parse_args()
    p = evaluate_candidate_slot(a.protected_root, a.project, a.candidate_dir, a.meta, a.out_dir, a.signing_key, evidence_sha256=a.evidence_sha256)
    print(p)
if __name__ == "__main__":
    main()
