#!/usr/bin/env python3
"""Hermetic end-to-end tests for T20 runner execute path using fake dependencies."""
import copy, hashlib, importlib.util, json, os, shutil, subprocess, sys, tempfile
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]
def sha(path):
    h=hashlib.sha256(); h.update(Path(path).read_bytes()); return h.hexdigest()

def load_runner(repo):
    sys.path.insert(0, str(ROOT/"scripts/m5"))
    spec=importlib.util.spec_from_file_location("t20r", repo/"scripts/m5/run_t20_diagnostic.py")
    m=importlib.util.module_from_spec(spec); spec.loader.exec_module(m)
    return m

class FakeDeps:
    def __init__(self):
        self.probes=[]; self.init_calls=0; self.slots_run=[]; self.eval_calls=0; self.manifest_written=False
        self.quota=[]; self.isolation_errors=[]; self.capacity_bad=False; self.init_ok=True
        self.fail_slots={}; self.teardown_fail={}; self.evidence_override={}; self.eval_completed=True
        self.root=None
    def probe_quota(self, phase, package, root, campaign=None):
        self.probes.append(phase)
        if self.quota:
            return self.quota.pop(0)
        return {"status":"quota_available","reason":"ok"}
    def historical_isolation(self, phase, root, package, slot=None):
        return {"ok": not self.isolation_errors, "errors": list(self.isolation_errors)}
    def capacity(self, phase, root=None):
        if self.capacity_bad:
            return {"ok": False, "free": 1, "errors": ["insufficient free disk"]}
        return {"ok": True, "free": 100*1024**3, "errors": []}
    def init_campaign(self, root, package, order_path):
        self.init_calls += 1; self.root=Path(root); Path(root).mkdir(parents=True, exist_ok=True)
        return {"ok": self.init_ok, "stdout": "{}", "stderr": "" if self.init_ok else "init refused"}
    def run_slot(self, root, package, s, run_id):
        self.slots_run.append((s["slot"], s["project"]))
        if s["slot"] in self.fail_slots:
            return {"ok": False, "exit": 1, "run_status": "failed", "teardown_ok": True, "log_path": "", "fixture": ""}
        return {"ok": True, "exit": 0, "run_status": "completed", "teardown_ok": not self.teardown_fail.get(s["slot"], False), "log_path": "", "fixture": ""}
    def collect_evidence(self, root, package, slot_results):
        slots = [{"slot": s["slot"], "project": s["project"], "status": "completed"} for s in slot_results]
        if not slots:
            slots = [{"slot": 1, "project": "P5", "status": "pending"}]
        ev = {
            "slots": slots,
            "public_gates": [True]*len(slots),
            "verification_reviews": [{"verification_passed": True, "review_approved": True} for _ in slots],
            "delivery_manifests": [{"sha256": "a"*64, "binding_valid": True} for _ in slots],
            "unknown_calls": 0, "open_incidents": 0, "pending_intents": 0,
            "accounting_verified": True, "budget_respected": True, "teardown_ok": all(x.get("teardown_ok") and x.get("ok") for x in slot_results) and len(slot_results)==5,
            "replica_count": 0, "score_transferred_to_t21": False,
        }
        ev.update(self.evidence_override)
        return ev
    def evaluate_diagnostic(self, root, package, evidence):
        self.eval_calls += 1
        return {"completed": self.eval_completed, "result": "pass" if self.eval_completed else "incomplete", "critical_regressions": 0, "errors": [] if self.eval_completed else ["evaluator incomplete"], "diagnostic_only": True, "qualification_score": False}
    def write_evidence_manifest(self, root, data):
        self.manifest_written = True
        p=Path(root)/"evidence-manifest.json"; p.parent.mkdir(parents=True, exist_ok=True); p.write_text(json.dumps(data,sort_keys=True)+"\n")
        return sha(p)

def make_fixture(tmp):
    tmp=Path(tmp); repo=tmp/"repo"; pkg=tmp/"pkg"; inputs=tmp/"inputs"
    for d in [repo/"scripts/m5", repo/"docs/en", repo/"tests/benchmark/m5", repo/"verification-recipes", pkg/"configs", pkg/"build", inputs]:
        d.mkdir(parents=True, exist_ok=True)
    for name in ["run_t20_diagnostic.py","t20_policy.py","t20_offline_preflight.py","t20_capacity.py","t20_isolation.py","t20_vm_lifecycle.py","t20_subprocess.py","t20_evaluator.py","render_t20_diagnostic_configs.py","t20_launcher.py","functional_preflight.py"]:
        shutil.copy2(ROOT/"scripts/m5"/name, repo/"scripts/m5"/name)
    shutil.copy2(ROOT/"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R44.md", repo/"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R44.md")
    shutil.copy2(ROOT/"tests/benchmark/m5/run-order-t20-diagnostic-r44.csv", repo/"tests/benchmark/m5/run-order-t20-diagnostic-r44.csv")
    (repo/"tests/benchmark/m5/functional-v2").mkdir(parents=True, exist_ok=True)
    for f in ["manifest.json","P1.json","P2.json","P3.json","P4.json","P5.json"]:
        shutil.copy2(ROOT/"tests/benchmark/m5/functional-v2"/f, repo/"tests/benchmark/m5/functional-v2"/f)
    shutil.copytree(ROOT/"tests/benchmark/m5/public-v2", repo/"tests/benchmark/m5/public-v2")
    for proj in ("p1","p2","p3","p5"):
        shutil.copytree(ROOT/"tests/benchmark/m5/public"/proj,repo/"tests/benchmark/m5/public"/proj)
    (repo/"verification-recipes/manifest.json").write_text(json.dumps({"recipes":[]}))
    subprocess.run(["git","init","-q"],cwd=repo,check=True)
    subprocess.run(["git","config","user.name","fixture"],cwd=repo,check=True)
    subprocess.run(["git","config","user.email","fixture@example.invalid"],cwd=repo,check=True)
    subprocess.run(["git","add","."],cwd=repo,check=True)
    subprocess.run(["git","commit","-qm","fixture baseline"],cwd=repo,check=True)
    fixture_candidate=subprocess.run(["git","-C",str(repo),"rev-parse","HEAD"],capture_output=True,text=True,check=True).stdout.strip()
    # persistent input files
    files={}
    for name in ["opencode","helper","golang.tar","opencode.tar"]:
        f=inputs/name; f.write_bytes(b"input-"+name.encode()); files[name]=sha(f)
    seal=inputs/"m5-protected/seal/manifest.sha256"; seal.parent.mkdir(parents=True,exist_ok=True); seal.write_bytes(b"input-seal"); files["seal"]=sha(seal)
    # binaries: host executable, guest/relay ELF magic
    for name in ["vibe","m5-quota-probe"]:
        f=pkg/"build"/name; f.write_bytes(b"host-"+name.encode()); f.chmod(0o755)
    for name in ["vibe-phaseb-linux-arm64","vibe-m2-relay"]:
        f=pkg/"build"/name; f.write_bytes(b"\x7fELF"+name.encode()); f.chmod(0o755)
    # configs
    cm={"campaign_id":"m5-t20-diagnostic-r44","projects":{}}
    for i in range(1,6):
        proj=f"P{i}"; cfg={"campaign_id":"m5-t20-diagnostic-r44","project":proj,"max_cost_usd":1.0,"max_wall_seconds":18000,"provider_key_file":str(inputs/"provider.key"),"planner_agent":"plan","agent":"build","reviewer_agent":"plan"}
        (inputs/"provider.key").write_text("key\n")
        cp=pkg/"configs"/f"{proj}.json"; cp.write_text(json.dumps(cfg,sort_keys=True)+"\n")
        cm["projects"][proj]={"config_sha256":sha(cp)}
    cmp=pkg/"configs/manifest.json"; cmp.write_text(json.dumps(cm,sort_keys=True)+"\n")
    lines=[f"{sha(pkg/'configs'/f'P{i}.json')}  P{i}.json" for i in range(1,6)]+[f"{sha(cmp)}  manifest.json"]
    (pkg/"configs/manifest.sha256").write_text("\n".join(sorted(lines))+"\n")
    # runner module loaded from temp repo with patched globals/validators
    r=load_runner(repo)
    r.BASE=inputs; r.OPENCODE=inputs/"opencode"; r.HELPER=inputs/"helper"; r.IMAGES=inputs
    r.PACKAGE_DEFAULT=pkg
    r.arm_c_preflight.validate_configs=lambda *a, **k: []
    r.baseline_preflight.validate_project_configs=lambda *a, **k: []
    # capacity policy in temp policy module is same
    module_digests={}
    paths={"runner":repo/"scripts/m5/run_t20_diagnostic.py","preflight":repo/"scripts/m5/t20_offline_preflight.py","functional_preflight":repo/"scripts/m5/functional_preflight.py","policy":repo/"scripts/m5/t20_policy.py","capacity":repo/"scripts/m5/t20_capacity.py","isolation":repo/"scripts/m5/t20_isolation.py","vm_lifecycle":repo/"scripts/m5/t20_vm_lifecycle.py","subprocess":repo/"scripts/m5/t20_subprocess.py","evaluator":repo/"scripts/m5/t20_evaluator.py","renderer":repo/"scripts/m5/render_t20_diagnostic_configs.py","launcher":repo/"scripts/m5/t20_launcher.py","protocol":repo/"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R44.md"}
    for k,v in paths.items(): module_digests[k]=sha(v)
    manifest={
        "schema_version":1,"campaign_id":"m5-t20-diagnostic-r44","protocol_version":"M5-T20-DIAGNOSTIC",
        "candidate_commit":fixture_candidate,"caps":{"global_usd":5.0,"per_run_usd":1.0,"deadline_hours":5.0},
        "quota_policy":{"require_provider_quota":True,"ttl_seconds":900,"min_free_percent":10},
        "replica_policy":{"max_per_slot":1,"max_per_campaign":2,"automatic":False},
        "binaries":{n:sha(pkg/"build"/n) for n in ["vibe","m5-quota-probe","vibe-phaseb-linux-arm64","vibe-m2-relay"]},
        "relay_sha256":sha(pkg/"build/vibe-m2-relay"),
        "configs_manifest_sha256":sha(cmp),"configs_manifest_sha_file":sha(pkg/"configs/manifest.sha256"),
        "run_order_sha256":sha(repo/"tests/benchmark/m5/run-order-t20-diagnostic-r44.csv"),
        "functional_manifest_sha256":sha(repo/"tests/benchmark/m5/functional-v2/manifest.json"),
        "functional_package_identity":"m5-functional-v2",
        "recipe_manifest_sha256":sha(repo/"verification-recipes/manifest.json"),
        "policy_sha256":sha(repo/"scripts/m5/t20_policy.py"),"module_digests":module_digests,
        "capacity_policy":r.t20_capacity.policy_snapshot(),
        "inputs":{"opencode":files["opencode"],"helper":files["helper"],"image_golang":files["golang.tar"],"image_opencode":files["opencode.tar"],"protected_seal":files["seal"]},
    }
    (pkg/"package-manifest.json").write_text(json.dumps(manifest,sort_keys=True)+"\n")
    go={k:manifest[k] for k in ["campaign_id","protocol_version","candidate_commit","configs_manifest_sha256","run_order_sha256","policy_sha256"]}
    go.update({"schema_version":1,"status":"APPROVED","package_manifest_sha256":sha(pkg/"package-manifest.json"),
               "protocol_sha256":sha(repo/"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R44.md"),
               "runner_sha256":sha(repo/"scripts/m5/run_t20_diagnostic.py"),
               "slots":[{"slot":1,"project":"P1","repetition":1,"arm":"C"},{"slot":2,"project":"P2","repetition":1,"arm":"C"},{"slot":3,"project":"P3","repetition":1,"arm":"C"},{"slot":4,"project":"P4","repetition":1,"arm":"C"},{"slot":5,"project":"P5","repetition":1,"arm":"C"}],
               "global_cap_usd":5.0,"per_run_cap_usd":1.0,"deadline_hours":5,
               "quota_policy":{"require_provider_quota":True,"ttl_seconds":900,"min_free_percent":10},
               "owner":"Hermetic Test Owner","decision_date":"2026-12-26"})
    go_path=tmp/"go.json"; go_path.write_text(json.dumps(go,sort_keys=True)+"\n")
    return r, repo, pkg, go_path, go, tmp

def run_case(r, repo, pkg, go_path, root, deps):
    return r.execute_campaign(pkg, go_path, deps, root, repo=repo)

def test_all():
    failures=[]
    def check(name, cond, detail=""):
        if not cond: failures.append(f"{name}: {detail}")
    with tempfile.TemporaryDirectory() as td:
        r, repo, pkg, go_path, go, tmp = make_fixture(td)
        # positive via CLI main path with fake deps and synthetic GO
        deps=FakeDeps(); r.LiveDependencies=lambda repo_arg, d=deps: d
        root=tmp/"root-pos"
        argv=sys.argv; sys.argv=["run","--package",str(pkg),"--execute","--owner-go-record",str(go_path),"--root",str(root)]
        try: rc=r.main()
        finally: sys.argv=argv
        check("positive_main", rc==0, f"rc={rc} root_exists={root.exists()}")
        check("positive_slots", deps.slots_run==[(i,f"P{i}") for i in range(1,6)], str(deps.slots_run))
        check("positive_probes", deps.probes==["pre_init"]+[f"slot-{i}" for i in range(1,6)], str(deps.probes))
        check("positive_manifest", deps.manifest_written and (root/"runner-result.json").is_file(), "")
        # helper to reset GO variants
        base_go=copy.deepcopy(go)
        def blocked_case(name, mut=None, deps_kw=None, remove_go=False):
            d=copy.deepcopy(go)
            if mut: mut(d)
            gp=tmp/f"{name}.json"
            if not remove_go: gp.write_text(json.dumps(d,sort_keys=True)+"\n")
            else:
                if gp.exists(): gp.unlink()
            fd=FakeDeps()
            r.LiveDependencies=lambda repo_arg, dd=fd: dd
            rr=tmp/f"root-{name}"
            res=r.execute_campaign(pkg, gp, fd, rr, repo=repo)
            check(name+"_blocked", res.get("verdict")=="BLOCKED" or res.get("status")=="BLOCKED_PREFLIGHT" or res.get("status")=="STOPPED", str(res.get("status")))
            if name.startswith("go_") or name in ("isolation_root_reuse","isolation_writer","capacity_insufficient"):
                check(name+"_no_side_effects", len(fd.probes)==0 and fd.init_calls==0 and not fd.slots_run, f"probes={fd.probes} init={fd.init_calls} slots={fd.slots_run}")
            return res, fd
        # GO negatives
        blocked_case("go_missing", remove_go=True)
        blocked_case("go_draft", lambda d: d.update(status="DRAFT"))
        # only status approved document
        gp_only=tmp/"go_only.json"; gp_only.write_text(json.dumps({"status":"APPROVED"}))
        fd=FakeDeps(); r.LiveDependencies=lambda repo_arg: fd
        res=r.execute_campaign(pkg, gp_only, fd, tmp/"root-go-only", repo=repo)
        check("go_only_status", res.get("status")=="BLOCKED_PREFLIGHT" and len(fd.probes)==0, str(res))
        blocked_case("go_wrong_campaign", lambda d: d.update(campaign_id="other"))
        blocked_case("go_wrong_commit", lambda d: d.update(candidate_commit="b"*40))
        blocked_case("go_wrong_digest", lambda d: d.update(package_manifest_sha256="c"*64))
        blocked_case("go_wrong_budget", lambda d: d.update(global_cap_usd=6.0))
        blocked_case("go_wrong_deadline", lambda d: d.update(deadline_hours=6))
        # config altered after GO
        cp=pkg/"configs/P5.json"; orig=cp.read_text(); cp.write_text(orig.replace('"max_wall_seconds": 18000','"max_wall_seconds": 18001'))
        fd=FakeDeps(); res=r.execute_campaign(pkg, go_path, fd, tmp/"root-cfg", repo=repo)
        check("config_altered", res.get("status")=="BLOCKED_PREFLIGHT" and len(fd.probes)==0, str(res)); cp.write_text(orig)
        # runner altered digest
        blocked_case("go_runner_altered", lambda d: d.update(runner_sha256="d"*64))
        # repeated main with existing root refuses
        root_existing=tmp/"root-existing"; root_existing.mkdir(); (root_existing/"state.db").write_text("x")
        fd=FakeDeps(); r.LiveDependencies=lambda repo_arg: fd
        argv=sys.argv; sys.argv=["run","--package",str(pkg),"--execute","--owner-go-record",str(go_path),"--root",str(root_existing)]
        try: rc=r.main()
        finally: sys.argv=argv
        check("restart_existing", rc!=0 and len(fd.probes)==0 and fd.init_calls==0, f"rc={rc} probes={fd.probes}")
        # operational negatives
        def op_case(name, deps_mut, expect_slots=None, expect_probes_min=1):
            fd=FakeDeps(); deps_mut(fd); rr=tmp/f"op-{name}"
            res=r.execute_campaign(pkg, go_path, fd, rr, repo=repo)
            check(name+"_no_go", res.get("verdict")!="GO_DIAGNOSTIC", str(res.get("verdict")))
            if expect_slots is not None:
                check(name+"_slots", len(fd.slots_run)==expect_slots, str(fd.slots_run))
            if expect_probes_min==0:
                check(name+"_no_probe", len(fd.probes)==0, str(fd.probes))
            return res, fd
        op_case("quota_insufficient", lambda d: d.quota.append({"status":"quota_insufficient","reason":"margin"}), expect_slots=0)
        op_case("quota_second_probe_insufficient", lambda d: d.quota.extend([{"status":"quota_available","reason":"ok"},{"status":"quota_insufficient","reason":"margin after init"}]), expect_slots=0)
        op_case("quota_stale", lambda d: d.quota.append({"status":"quota_stale","reason":"ttl"}), expect_slots=0)
        op_case("quota_429", lambda d: d.quota.append({"status":"quota_insufficient","reason":"HTTP 429 GoUsageLimitError"}), expect_slots=0)
        # unknown after slot1 stops before slot2
        op_case("timeout_unknown", lambda d: d.evidence_override.update({"unknown_calls":1}), expect_slots=1)
        op_case("reset_reservation", lambda d: (setattr(d,'fail_slots',{1:True})), expect_slots=1)
        op_case("open_incident", lambda d: d.evidence_override.update({"open_incidents":1}), expect_slots=1)
        op_case("pending_intent", lambda d: d.evidence_override.update({"pending_intents":1}), expect_slots=1)
        op_case("capacity_insufficient", lambda d: setattr(d,"capacity_bad",True), expect_slots=0, expect_probes_min=0)
        op_case("teardown_failed", lambda d: setattr(d,"teardown_fail",{1:True}), expect_slots=1)
        op_case("isolation_root_reuse", lambda d: setattr(d,"isolation_errors",["new root overlaps historical root"]), expect_slots=0, expect_probes_min=0)
        op_case("isolation_writer", lambda d: setattr(d,"isolation_errors",["active historical process/writer detected"]), expect_slots=0, expect_probes_min=0)
        op_case("delivery_missing", lambda d: d.evidence_override.update({"delivery_manifests":[]}), expect_slots=5)
        op_case("eval_incomplete", lambda d: setattr(d,"eval_completed",False), expect_slots=5)
        op_case("slot_failed", lambda d: setattr(d,"fail_slots",{1:True}), expect_slots=1)
    if failures:
        print("FAILURES:")
        for f in failures: print(" -", f)
        return 1
    print("T20_HERMETIC_RUNNER_TESTS_OK")
    return 0

if __name__=="__main__":
    sys.exit(test_all())
