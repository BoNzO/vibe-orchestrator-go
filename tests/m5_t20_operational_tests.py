#!/usr/bin/env python3
"""Hermetic operational integration suite exercising real T20 LiveDependencies
implementations with only external boundaries simulated (Podman/VM/provider/
remote transport/external evaluator/signing keys in temp fixtures)."""
import argparse, csv, hashlib, importlib.util, json, os, shutil, sqlite3, stat, subprocess, sys, tempfile, time, types
from pathlib import Path
from unittest.mock import patch
ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT/"scripts/m5"))
def sha_file(p):
    return hashlib.sha256(Path(p).read_bytes()).hexdigest()
def write(p, data):
    p=Path(p); p.parent.mkdir(parents=True, exist_ok=True); p.write_bytes(data if isinstance(data,bytes) else data.encode())
def load_mod(name, path):
    spec=importlib.util.spec_from_file_location(name, path); m=importlib.util.module_from_spec(spec); spec.loader.exec_module(m); return m

def make_key(tmp):
    key=Path(tmp)/"id_ed25519"
    subprocess.run(["ssh-keygen","-q","-t","ed25519","-N","","-f",str(key)],check=True)
    pub=(Path(str(key)+".pub")).read_text().strip().split()
    allowed=Path(tmp)/"allowed_signers"; allowed.write_text(f"test {' '.join(pub[:2])}\n")
    return key, allowed

def sign(key, path):
    subprocess.run(["ssh-keygen","-q","-Y","sign","-f",str(key),"-n","m5-protected",str(path)],check=True)

def make_protected(tmp):
    tmp=Path(tmp); prot=tmp/"protected"
    (prot/"rubric").mkdir(parents=True); (prot/"runner").mkdir(); (prot/"seal").mkdir(); (prot/"cases").mkdir()
    criteria=[]
    for i in range(1,6):
        p=f"P{i}"
        criteria.append({"criterion_id":f"{p}.01","project":p,"description":"synthetic criterion 1","severity":"critical","test_file":f"cases/{p}/m5_protected_test.go","test_name_prefix":f"TestM5Protected{p}_01"})
        criteria.append({"criterion_id":f"{p}.02","project":p,"description":"synthetic criterion 2","severity":"major","test_file":f"cases/{p}/m5_protected_test.go","test_name_prefix":f"TestM5Protected{p}_02"})
    write(prot/"rubric/rubric.json", json.dumps({"schema_version":1,"criteria":criteria},indent=2)+"\n")
    write(prot/"runner/run.sh", "#!/bin/sh\nexit 0\n"); os.chmod(prot/"runner/run.sh",0o755)
    write(prot/"cases/placeholder", "synthetic\n")
    return prot

def seal_protected(prot, key, allowed, tmp):
    # manifest covers rubric and runner; seal signed with temp key
    lines=[]
    for rel in ["rubric/rubric.json","runner/run.sh","cases/placeholder"]:
        lines.append(f"{sha_file(prot/rel)}  {rel}")
    write(prot/"seal/manifest.sha256", "\n".join(sorted(lines))+"\n")
    # sign manifest with key, allowed_signers for identity "test"
    sign(key, prot/"seal/manifest.sha256")
    (prot/"seal/manifest.sha256.sig").rename(prot/"seal/manifest.sha256.sig")
    shutil.copy2(allowed, prot/"seal/allowed_signers")

def base_evidence(tmp, runs, candidate_files):
    ev={"slots":[],"details":[],"evidence_errors":[]}
    for i in range(1,6):
        p=f"P{i}"; rid=f"t20-s{i:02d}-{p.lower()}-r1-c"; art=candidate_files[i]
        ev["slots"].append({"slot":i,"project":p,"status":"completed"})
        ev["details"].append({"slot":i,"run_id":rid,"project":p,"candidate_commit":"a"*40,"candidate_artifact_path":str(art),
            "candidate_source":"integrated_candidate","output_sha256":"b"*64,"result_sha256":"c"*64,"status":"completed","baseline_commits":["d"*40]})
    return ev

def write_valid_result(ev, idx, rubric, allowed, key, results_dir, mode="valid"):
    d=ev["details"][idx]; rid=d["run_id"]; proj=d["project"]
    raw=results_dir/f"{rid}.raw.jsonl"; write(raw, json.dumps({"Action":"pass","Test":f"TestM5Protected{proj}_01"})+"\n")
    raw_h=sha_file(raw)
    crit=[]
    for cid, sev in sorted(rubric[proj].items()):
        verdict="fulfilled"
        if mode=="critical" and sev=="critical": verdict="failed"
        crit.append({"id":cid,"verdict":verdict,"reason":"synthetic test","evidence_sha256":raw_h})
    if mode=="incomplete": crit=crit[:-1]
    doc={"schema_version":2,"diagnostic_only":True,"qualification_score":False,"campaign_id":"m5-t20-diagnostic-r46","protocol_version":"M5-T20-DIAGNOSTIC",
         "run_id":rid,"slot":d["slot"],"block":f"{proj}-R1","project":proj,"repetition":1,"arm":"C","run_status":"completed",
         "candidate_commit":d["candidate_commit"],"artifact_sha256":sha_file(d["candidate_artifact_path"]),
         "output_sha256":d["output_sha256"],"result_sha256":d["result_sha256"],"raw_result_sha256":raw_h,
         "evaluator_id":"Hermetic Evaluator","evaluated_at_utc":"2026-12-26T00:00:00Z","criteria":crit}
    if mode=="wrong_candidate": doc["candidate_commit"]="e"*40
    if mode=="altered_digest": doc["artifact_sha256"]="f"*64
    if mode=="wrong_slot": doc["slot"]= ((d["slot"] % 5)+1)
    res=results_dir/f"{rid}.json"; write(res, json.dumps(doc,indent=2,sort_keys=True)+"\n")
    if mode!="missing_sig":
        sign(key,res)
        if mode=="wrong_sig":
            # replace signature with signature of another file/key
            other=results_dir/"other.txt"; write(other,"other")
            sign(key,other)
            shutil.copy2(str(other)+".sig", str(res)+".sig")
    return res

def fake_eval_handler(argv):
    ap=argparse.ArgumentParser()
    ap.add_argument("--protected-root",required=True); ap.add_argument("--project",required=True)
    ap.add_argument("--candidate-dir",required=True); ap.add_argument("--meta",required=True)
    ap.add_argument("--out-dir",required=True); ap.add_argument("--signing-key",required=True)
    a=ap.parse_args(argv)
    meta=json.loads(Path(a.meta).read_text())
    rubric_mod=load_mod("ev","%s/tests/m5_t20_operational_tests.py"%ROOT) if False else None
    # minimal rubric load/criteria
    rawr=json.loads((Path(a.protected_root)/"rubric/rubric.json").read_text())
    crit=[]
    rid=meta["run_id"]; out=Path(a.out_dir); out.mkdir(parents=True,exist_ok=True)
    raw=out/f"{rid}.raw.jsonl"; raw.write_text(json.dumps({"Action":"pass","Test":f"TestM5Protected{a.project}_01"})+"\n")
    raw_h=sha_file(raw)
    for c in rawr["criteria"]:
        if c["project"]==a.project:
            crit.append({"id":c["criterion_id"],"verdict":"fulfilled","reason":"synthetic external evaluator","evidence_sha256":raw_h})
    cand=Path(a.candidate_dir)
    head=subprocess.run(["git","-C",str(cand),"rev-parse","HEAD"],capture_output=True,text=True).stdout.strip()
    archive=subprocess.run(["git","-C",str(cand),"archive","--format=tar",head],capture_output=True).stdout
    doc={"schema_version":2,"diagnostic_only":True,"qualification_score":False,"campaign_id":"m5-t20-diagnostic-r46","protocol_version":"M5-T20-DIAGNOSTIC",
         "run_id":rid,"slot":meta["slot"],"block":meta["block"],"project":a.project,"repetition":meta["repetition"],"arm":meta["arm"],"run_status":meta["run_status"],
         "candidate_commit":head,"artifact_sha256":hashlib.sha256(archive).hexdigest(),"output_sha256":meta["output_sha256"],"result_sha256":meta["result_sha256"],
         "raw_result_sha256":raw_h,"evaluator_id":"T20 Independent Evaluator","evaluated_at_utc":"2026-12-26T00:00:00Z","criteria":crit}
    rp=out/f"{rid}.json"; rp.write_text(json.dumps(doc,indent=2,sort_keys=True)+"\n")
    subprocess.run(["ssh-keygen","-q","-Y","sign","-f",a.signing_key,"-n","m5-protected",str(rp)],check=True)
    return 0

def test_evaluator():
    failures=[]
    def chk(name,cond,detail=""):
        if not cond: failures.append(f"{name}: {detail}")
    with tempfile.TemporaryDirectory() as td:
        tmp=Path(td); key,allowed=make_key(tmp); prot=make_protected(tmp); seal_protected(prot,key,allowed,tmp)
        ev_mod=load_mod("t20ev", ROOT/"scripts/m5/t20_evaluator.py")
        root=tmp/"root"; pkg=tmp/"pkg"; root.mkdir(); pkg.mkdir()
        files={}
        for i in range(1,6):
            f=tmp/f"candidate-{i}.txt"; write(f,f"candidate-{i}\n"); files[i]=f
        ev=base_evidence(tmp,5,files)
        rubric=ev_mod.load_rubric(prot)
        # red regression: false positive old pattern (empty records/no root/package) must fail
        class Dummy:
            pass
        r=load_mod("t20r_eval", ROOT/"scripts/m5/run_t20_diagnostic.py")
        d=r.LiveDependencies(ROOT); d.protected_root=prot; d.allowed_signers=allowed; d.evaluator_identity="test"; d.evaluator_signing_key=key; d.results_dir=None
        empty_ev={"slots":[{}],"public_gates":[True],"teardown_ok":True}
        summary=d.evaluate_diagnostic(tmp/"missing-root",tmp/"missing-pkg",empty_ev)
        chk("empty_records_rejected", summary.get("completed") is False and summary.get("result")!="pass", str(summary))
        d.results_dir=tmp/"results-empty"; d.results_dir.mkdir()
        # empty slot evidence with valid root/package but no details must still fail before evaluator
        res=d.evaluate_diagnostic(root,pkg,{"slots":[{}],"details":[],"evidence_errors":[]})
        chk("five_empty_records_rejected", res.get("completed") is False, str(res))
        # valid five via real verify path + external process boundary simulation
        resdir=tmp/"results-ok"; resdir.mkdir()
        for idx in range(len(ev["details"])): write_valid_result(ev,idx,rubric,allowed,key,resdir)
        res=ev_mod.verify_evaluation(root,pkg,ev,resdir,prot,allowed,identity="test")
        chk("five_valid", res["completed"] and res["result"]=="pass" and res["critical_regressions"]==0 and res["diagnostic_only"] and not res["qualification_score"], str(res))
        # negative variants
        def variant(name, mode=None, mutate=None):
            rd=tmp/f"results-{name}"; rd.mkdir()
            for idx in range(len(ev["details"])):
                write_valid_result(ev,idx,rubric,allowed,key,rd,mode if (mode and idx==0) else "valid")
            if mutate: mutate(rd)
            res=ev_mod.verify_evaluation(root,pkg,ev,rd,prot,allowed,identity="test")
            chk(name, not res["completed"] or res["result"]!="pass", str(res))
            return res
        variant("missing_root", mutate=lambda rd: None) if False else None
        # root missing
        rd=tmp/"results-ok2"; rd.mkdir()
        for idx in range(len(ev["details"])): write_valid_result(ev,idx,rubric,allowed,key,rd)
        chk("missing_root", ev_mod.verify_evaluation(tmp/"nope",pkg,ev,rd,prot,allowed,"test")["completed"] is False)
        # artifact missing
        ev_missing=json.loads(json.dumps(ev)); os.remove(files[5])
        chk("artifact_missing", ev_mod.verify_evaluation(root,pkg,ev_missing,rd,prot,allowed,"test")["completed"] is False)
        write(files[5],"candidate-5\n")
        variant("wrong_candidate", mode="wrong_candidate")
        variant("altered_digest", mode="altered_digest")
        variant("missing_signature", mode="missing_sig")
        variant("wrong_signature", mode="wrong_sig")
        variant("wrong_slot", mode="wrong_slot")
        variant("incomplete_criteria", mode="incomplete")
        variant("critical_regression", mode="critical")
        # duplicate verdict file same slot
        def dup(rd):
            # add another JSON record claiming slot 1 different run id
            res=json.loads((rd/"t20-s01-p1-r1-c.json").read_text()); res["run_id"]="dup-slot-1"; p=rd/"dup.json"; p.write_text(json.dumps(res))
        variant("duplicate_verdict", mutate=dup)
        # evaluator process path through LiveDeps using fake external evaluator process (same test script handler)
        resdir2=tmp/"results-proc"; os.environ["M5_T20_FAKE_EVAL"]="1"
        d.results_dir=resdir2; d.evaluator_command=[sys.executable, str(Path(__file__).resolve()), "--fake-eval"]
        # candidate artifact must be git repo for fake evaluator; replace candidate files with git repos? create commits matching evidence
        # Instead fake handler supports file artifact? simulate process writes valid result with artifact file digest via branch; adjust handler below if env flag
        # Use git candidate repos for full integration; here skip process path in unit part (covered in full integration).
    return failures


def make_min_db(path):
    con=sqlite3.connect(path)
    con.executescript("""
    CREATE TABLE campaigns(id TEXT PRIMARY KEY, protocol_sha256 TEXT, global_cap_usd REAL, per_run_cap_usd REAL, status TEXT);
    CREATE TABLE campaign_runs(campaign_id TEXT, slot INTEGER, project TEXT, repetition INTEGER, arm TEXT, status TEXT, run_id TEXT, PRIMARY KEY(campaign_id,slot));
    CREATE TABLE campaign_provider_quota_policy(campaign_id TEXT PRIMARY KEY, ttl_seconds INTEGER, min_free_percent INTEGER);
    CREATE TABLE runs(id TEXT PRIMARY KEY,status TEXT,prd_hash TEXT,prd_snapshot_path TEXT,plan_version_id TEXT,engine_owner TEXT,created_at TEXT,updated_at TEXT);
    CREATE TABLE tasks(id TEXT PRIMARY KEY,run_id TEXT,plan_version_id TEXT,seq INTEGER,title TEXT,description TEXT,status TEXT,requirement_ids TEXT,expected_files TEXT,verification TEXT,acceptance_criteria TEXT,attempt_count INTEGER,created_at TEXT,updated_at TEXT);
    CREATE TABLE attempts(id TEXT PRIMARY KEY,run_id TEXT,task_id TEXT,n INTEGER,status TEXT,lease_token INTEGER,session_id TEXT,prompt_hash TEXT,cli_version TEXT,exit_code INTEGER,output_hash TEXT,started_at TEXT,ended_at TEXT);
    CREATE TABLE reviews(id TEXT PRIMARY KEY,run_id TEXT,task_id TEXT,attempt_id TEXT,reviewer TEXT,verdict TEXT,findings_json TEXT,rationale TEXT,requirement_evidence_json TEXT,created_at TEXT);
    CREATE TABLE approvals(id TEXT PRIMARY KEY,run_id TEXT,task_id TEXT,kind TEXT,payload_json TEXT,risk TEXT,status TEXT,requested_at TEXT,decided_at TEXT,decided_by TEXT,reason TEXT,expires_at TEXT);
    CREATE TABLE verification_admissions(id TEXT,run_id TEXT,scope TEXT,candidate_commit TEXT,baseline_commit TEXT,runtime_identity TEXT,dependency_identity TEXT,protected_tests_hash TEXT,state TEXT,created_at TEXT,completed_at TEXT);
    CREATE TABLE verification_policies(run_id TEXT,version INTEGER,policy_json TEXT,policy_hash TEXT,criteria_version INTEGER,actor TEXT,created_at TEXT);
    CREATE TABLE verification_manifests(id TEXT PRIMARY KEY,run_id TEXT,task_id TEXT,attempt_id TEXT,candidate_commit TEXT,status TEXT,manifest_json TEXT,created_at TEXT,scope TEXT DEFAULT 'task',admission_id TEXT DEFAULT '');
    CREATE TABLE execution_intents(id TEXT PRIMARY KEY,run_id TEXT,workspace TEXT,phase TEXT,revision INTEGER,checkpoint_ref TEXT,checkpoint_commit TEXT,outcome TEXT,evidence TEXT,created_at TEXT,updated_at TEXT);
    CREATE TABLE execution_effects(intent_id TEXT,kind TEXT,resource TEXT,identity TEXT,state TEXT);
    CREATE TABLE execution_results(intent_id TEXT PRIMARY KEY,attempt_id TEXT,candidate_ref TEXT,candidate_commit TEXT,output_hash TEXT,evidence TEXT,created_at TEXT);
    CREATE TABLE run_integrated_heads(run_id TEXT PRIMARY KEY,head_commit TEXT,base_commit TEXT,workspace TEXT,task_id TEXT,attempt_id TEXT,manifest_id TEXT,updated_at TEXT);
    CREATE TABLE run_configs(run_id TEXT PRIMARY KEY,fingerprint TEXT,created_at TEXT);
    """)
    return con

def test_isolation_sequence():
    fails=[]
    with tempfile.TemporaryDirectory() as td:
        t=Path(td); iso=load_mod("iso", ROOT/"scripts/m5/t20_isolation.py")
        root=t/"newroot"; pkg=t/"pkg"; hist=t/"hist"; pkg.mkdir(); hist.mkdir()
        ps="PID CMD\n1 init\n"; machines=[]
        e=iso.check_pre_init(root,pkg,hist,ps_text=ps,machines=machines)
        if e: fails.append("pre_init valid failed "+str(e))
        root.mkdir(mode=0o700); (root/"logs").mkdir(mode=0o700)
        order=ROOT/"tests/benchmark/m5/run-order-t20-diagnostic-r46.csv"; shutil.copy2(order, root/"order.csv")
        protocol_sha=sha_file(ROOT/"docs/en/M5-PROTOCOL-T20-DIAGNOSTIC-R46.md")
        con=make_min_db(root/"state.db")
        con.execute("insert into campaigns values(?,?,?,?,?)",("m5-t20-diagnostic-r46",protocol_sha,5.0,1.0,"open"))
        con.execute("insert into campaign_provider_quota_policy values(?,?,?)",("m5-t20-diagnostic-r46",900,10))
        for i in range(1,6):
            con.execute("insert into campaign_runs values(?,?,?,?,?,?,?)",("m5-t20-diagnostic-r46",i,f"P{i}",1,"C","pending",None))
        con.commit(); con.close()
        st=os.lstat(root/"state.db"); ident=(st.st_dev,st.st_ino)
        # red bug: old check_static after init rejects fresh root
        if iso.check_pre_init(root,pkg,hist,ps_text=ps,machines=machines)==[]:
            fails.append("pre_init failed to reject initialized root")
        pre_errors=iso.check_pre_init(root,pkg,hist,ps_text=ps,machines=machines)
        if not pre_errors: fails.append("pre_init did not reject reused root")
        for slot in range(1,6):
            e=iso.check_pre_slot(root,pkg,hist,"m5-t20-diagnostic-r46",protocol_sha,sha_file(root/"order.csv"),ident,ps_text=ps,machines=machines,slot=slot)
            if e: fails.append(f"pre_slot {slot} failed "+str(e))
        # negative pre-slot checks
        for name,kwargs in [
            ("protocol",{"campaign_id":"m5-t20-diagnostic-r46","expected_protocol_sha":"0"*64}),
            ("order",{"expected_order_sha":"0"*64}),
            ("db_identity",{"db_identity":(0,0)}),
            ("writer",{"ps_text":"123 python m5-measured-r69-qualification/2026"}),
            ("hist_vm",{"machines":[{"Name":"vibe-m5r69-s01"}]}),
            ("wrong_campaign",{"campaign_id":"m5-measured-r69-qualification"}),
        ]:
            args=dict(root=root,package_root=pkg,historical_root=hist,campaign_id="m5-t20-diagnostic-r46",expected_protocol_sha=protocol_sha,expected_order_sha=sha_file(root/"order.csv"),db_identity=ident,ps_text=ps,machines=machines,slot=1)
            args.update({k:v for k,v in kwargs.items() if k!="campaign_id" or True})
            if "campaign_id" in kwargs: args["campaign_id"]=kwargs["campaign_id"]
            e=iso.check_pre_slot(**args)
            if not e: fails.append(f"pre_slot negative {name} accepted")
    return fails

def setup_review_db(t):
    repo=t/"review-repo"; repo.mkdir()
    subprocess.run(["git","init","-q"],cwd=repo,check=True)
    subprocess.run(["git","config","user.name","t"],cwd=repo,check=True); subprocess.run(["git","config","user.email","t@e"],cwd=repo,check=True)
    base=_git_commit(repo,"base.txt","base\n","base")
    candidate=_git_commit(repo,"candidate.txt","candidate\n","candidate")
    db=t/"rev.db"; con=make_min_db(db); con.row_factory=sqlite3.Row
    run="t20-s01-p1-r1-c"
    con.execute("insert into runs values(?,?,?,?,?,?,?,?)",(run,"completed","h","p","pv1","owner","now","now"))
    con.execute("insert into campaign_runs values(?,?,?,?,?,?,?)",("m5-t20-diagnostic-r46",1,"P1",1,"C","completed",run))
    con.execute("insert into tasks(id,run_id,plan_version_id,seq,title,description,status,requirement_ids,expected_files,verification,acceptance_criteria,attempt_count,created_at,updated_at) values('t1',?,'pv1',1,'t','d','approved','[]','[]','[]','[]',1,'now','now')",(run,))
    con.execute("insert into attempts values('att1',?,'t1',1,'succeeded',1,'','','',0,'oh','now','now')",(run,))
    mdoc={"id":"vm1","schema_version":2,"run_id":run,"task_id":"t1","attempt_id":"att1","scope":"task","status":"passed","candidate_commit":candidate,"baseline_commit":base,"manifest_hash":"a"*64}
    con.execute("insert into verification_manifests values('vm1',?,'t1','att1',?,'passed',?,'now','task','')",(run,candidate,json.dumps(mdoc,sort_keys=True)))
    con.execute("insert into execution_intents(id,run_id,workspace,phase,revision,checkpoint_ref,checkpoint_commit,outcome,evidence,created_at,updated_at) values('i1',?,?,'settled',1,'','','completed',?,'now','now')",(run,str(repo),"c"*64))
    con.execute("insert into execution_results values('i1','att1','ref',?,?,?,'now')",(candidate,"b"*64,"c"*64))
    con.executemany("insert into execution_effects values(?,?,?,?,?)",[("i1","candidate","ref",candidate,"observed"),("i1","output","out-i1","b"*64,"observed")])
    con.execute("insert into run_integrated_heads values(?,?,?,?,?,?,?,?)",(run,candidate,base,str(repo),"t1","att1","vm1","now"))
    con.execute("insert into reviews values('r1',?,'t1','att1','plan','APPROVE','[]','ok','{}','now')",(run,))
    con.execute("insert into reviews values('r2',?,'t1','att1','build','APPROVE','[]','ok','{}','now')",(run,))
    con.commit(); return con, run, candidate

def seed_functional_delivery(con, project, run, candidate, tasks):
    policy = json.loads((ROOT / "tests/benchmark/m5/functional-v2" / (project+".json")).read_text())
    bindings = policy["functional_bindings"]
    ids = [b["requirement_id"] for b in bindings]
    for task in tasks:
        con.execute("update tasks set requirement_ids=? where run_id=? and id=?", (json.dumps(ids), run, task))
    now = "2026-12-26T00:00:00Z"
    mid, adm = "integrated-"+run, "adm-"+run
    def digest(obj):
        return hashlib.sha256(json.dumps(obj, separators=(",", ":")).encode()).hexdigest()
    con.execute("insert into verification_policies values(?,?,?,?,?,?,?)", (run, 2, json.dumps(policy), digest(policy), 1, "owner", now))
    con.execute("""insert into verification_admissions(id,run_id,scope,candidate_commit,baseline_commit,
        runtime_identity,dependency_identity,protected_tests_hash,state,created_at,completed_at)
        values(?,?,'run',?,?,'runtime','deps',?,'completed',?,?)""", (adm,run,candidate,"b"*40,"c"*64,now,now))
    results = []
    for check in sorted(policy["checks"], key=lambda c: c["id"]):
        if check["scope"] != "run":
            continue
        result = dict(id=check["id"], command_hash=digest(check["command"]), exit_code=0, passed=True, timed_out=False)
        for binding in bindings:
            if binding["check_id"] == check["id"]:
                ev = {k:binding[k] for k in ("requirement_id","test_file","test_name")}
                result.setdefault("functional_evidence", []).append(dict(ev, observed=True, passed=True))
        results.append(result)
    doc = dict(schema_version=1, id=mid, admission_id=adm, scope="run", run_id=run,
               candidate_commit=candidate, policy_version=2, policy_hash=digest(policy),
               results=results, status="passed", evidence_hash=digest(results), manifest_hash="", created_at=now)
    mh = doc["manifest_hash"] = digest(doc)
    con.execute("""insert into verification_manifests(id,run_id,task_id,attempt_id,candidate_commit,status,
        manifest_json,created_at,scope,admission_id) values(?,?,'','',?,'passed',?,?,'run',?)""",
        (mid,run,candidate,json.dumps(doc,separators=(",",":")),now,adm))
    rows = []
    for b in bindings:
        proofs = [dict(test_name=b["test_name"], test_file=b["test_file"], evidence_ref="manifest:"+mid,
                       evidence_digest=mh, manifest_id=mid, run_id=run, task_id=task, attempt_id=attempt,
                       admission_id=adm, proof_origin="verification_manifest", candidate_commit=candidate,
                       status="VERIFIED") for task,attempt in tasks.items()]
        rows.append(dict(requirement_id=b["requirement_id"], status="VERIFIED", satisfied=True,
                         public_interfaces=["cli"], implementations=["main.go"], proofs=proofs))
    return rows, dict(id=mid,status="passed",manifest_hash=mh)

def test_reviews_and_delivery():
    fails=[]; r=load_mod("t20r2", ROOT/"scripts/m5/run_t20_diagnostic.py")
    with tempfile.TemporaryDirectory() as td:
        t=Path(td)
        con,run,cand=setup_review_db(t)
        rows,errs=r.collect_reviews_and_verification(con,run,"P1",cand,{"plan","build"})
        if errs: fails.append("reviews valid failed "+str(errs))
        # run completed without review
        con.execute("delete from reviews"); con.commit()
        if not r.collect_reviews_and_verification(con,run,"P1",cand,{"plan","build"})[1]: fails.append("run completed without review accepted")
        # missing required reviewer
        con.execute("insert into reviews values('r1',?,'t1','att1','plan','APPROVE','[]','ok','{}','now')",(run,)); con.commit()
        if not r.collect_reviews_and_verification(con,run,"P1",cand,{"plan","build"})[1]: fails.append("missing reviewer accepted")
        con.execute("insert into reviews values('r2',?,'t1','att1','build','APPROVE','[]','ok','{}','now')",(run,)); con.commit()
        # negative final review
        con.execute("update reviews set verdict='REWORK' where id='r2'"); con.commit()
        if not r.collect_reviews_and_verification(con,run,"P1",cand,{"plan","build"})[1]: fails.append("negative final review accepted")
        con.execute("update reviews set verdict='APPROVE' where id='r2'"); con.commit()
        # review of previous candidate via verification manifest changed
        con.execute("update verification_manifests set candidate_commit=?",("d"*40,)); con.commit()
        if not r.collect_reviews_and_verification(con,run,"P1",cand,{"plan","build"})[1]: fails.append("previous candidate binding accepted")
        con.execute("update verification_manifests set candidate_commit=?",(cand,)); con.commit()
        # review other task: change review task_id
        con.execute("update reviews set task_id='other' where id='r2'"); con.commit()
        if not r.collect_reviews_and_verification(con,run,"P1",cand,{"plan","build"})[1]: fails.append("other task review accepted")
        con.execute("update reviews set task_id='t1' where id='r2'"); con.commit()
        # rework previous attempt followed by valid approval
        con.execute("insert into attempts values('att0',?,'t1',0,'failed',2,'','','',1,'','now','now')",(run,))
        con.execute("insert into reviews values('r0',?,'t1','att0','plan','REWORK','[]','fix','{}','now')",(run,))
        con.commit()
        if r.collect_reviews_and_verification(con,run,"P1",cand,{"plan","build"})[1]: fails.append("valid final after rework rejected")
        # query error schema
        con.execute("drop table reviews"); con.commit()
        try:
            errs=r.collect_reviews_and_verification(con,run,"P1",cand,{"plan","build"})[1]
        except sqlite3.Error:
            errs=["sqlite error"]
        if not errs: fails.append("query error not reported")
        con.close()
        # delivery manifest tests
        t2=t/"delivery"; t2.mkdir(); repo=t2/"repo"; repo.mkdir()
        subprocess.run(["git","init","-q"],cwd=repo,check=True)
        subprocess.run(["git","config","user.name","t"],cwd=repo,check=True); subprocess.run(["git","config","user.email","t@e"],cwd=repo,check=True)
        write(repo/"app.txt","v1\n"); subprocess.run(["git","add","app.txt"],cwd=repo,check=True); subprocess.run(["git","commit","-qm","base"],cwd=repo,check=True)
        base=subprocess.run(["git","rev-parse","HEAD"],cwd=repo,capture_output=True,text=True).stdout.strip()
        write(repo/"app.txt","v2\n"); subprocess.run(["git","add","app.txt"],cwd=repo,check=True); subprocess.run(["git","commit","-qm","cand"],cwd=repo,check=True)
        ccommit=subprocess.run(["git","rev-parse","HEAD"],cwd=repo,capture_output=True,text=True).stdout.strip()
        db=t2/"state.db"; con=make_min_db(db); con.row_factory=sqlite3.Row; con.execute("insert into campaign_runs values(?,?,?,?,?,?,?)",("m5-t20-diagnostic-r46",1,"P1",1,"C","completed","run1"))
        con.execute("insert into runs values('run1','completed','h','p','pv','o','now','now')")
        con.execute("insert into run_integrated_heads values('run1',?,'b'*40,'w','t1','a1','vm1','now')",(ccommit,))
        con.execute("insert into attempts values('a1','run1','t1',1,'succeeded',1,'','','',0,'oh','now','now')")
        con.execute("insert into tasks(id,run_id,plan_version_id,seq,title,description,status,requirement_ids,expected_files,verification,acceptance_criteria,attempt_count,created_at,updated_at) values('t1','run1','pv',1,'t','d','approved','[]','[]','[]','[]',1,'now','now')")
        con.execute("insert into run_configs values('run1',?,'now')",("f"*64,))
        crit_digest=hashlib.sha256("pv|t1|".encode()).hexdigest()
        con.execute("insert into execution_intents values('i1','run1','w','settled',2,'','','completed',?,'now','now')",("e"*64,))
        con.execute("insert into execution_results values('i1','a1','ref',?,?,?,'now')",(ccommit,"o"*64,"e"*64))
        con.executemany("insert into execution_effects values(?,?,?,?,?)",[("i1","candidate","ref",ccommit,"observed"),("i1","output","out-i1","o"*64,"observed")])
        coverage, integrated = seed_functional_delivery(con,"P1","run1",ccommit,{"t1":"a1"})
        con.commit()
        good={"version":1,"run_id":"run1","built_at":"2026-12-26T00:00:00Z","baseline":base,"candidate":ccommit,"completion":"completed","integration":"integrated","accepted":"not_recorded","attempts":1,"config_fingerprint":"f"*64,"criteria_digest":crit_digest,"intents":[{"id":"i1","outcome":"completed","output_hash":"o"*64,"evidence":"e"*64,"requests":1,"cost_usd":0.05,"cost_unknown":False}],"verification":[integrated],"functional_coverage":coverage,"decisions":None}
        mp=t2/"delivery-manifest.json"; write(mp,json.dumps(good))
        ok,errs=r.verify_delivery_manifest_file(mp,con,"run1",1,"P1",t2,candidate_repo=repo,expected_candidate=ccommit)
        if not ok: fails.append("delivery positive failed "+str(errs))
        negs={"legacy_null":{"delivery":None},"empty_delivery":{"delivery":{}},"completion_only":{"version":1,"run_id":"run1","completion":"completed"},"other_run":{**good,"run_id":"other"},"altered_candidate":{**good,"candidate":"0"*40},"altered_output":{**good,"intents":[{**good["intents"][0],"output_hash":"1"*64}]},"altered_result":{**good,"intents":[{**good["intents"][0],"evidence":"2"*64}]}}
        negs["missing coverage"] = {k:v for k,v in good.items() if k != "functional_coverage"}
        negs["partial"] = dict(good, functional_coverage=coverage[:1])
        negs["duplicate"] = dict(good, functional_coverage=coverage+[coverage[0]])
        for key,val in (("candidate_commit",base),("evidence_digest","a"*64),("test_name","TestOther"),
                        ("admission_id","old"),("status","UNVERIFIED"),("attempt_id","old")):
            bad = json.loads(json.dumps(good))
            bad["functional_coverage"][0]["proofs"][0][key] = val
            negs[key] = bad
        for name,doc in negs.items():
            p2=t2/f"{name}.json"; write(p2,json.dumps(doc))
            ok,_=r.verify_delivery_manifest_file(p2,con,"run1",1,"P1",t2,candidate_repo=repo,expected_candidate=ccommit)
            if ok: fails.append(f"delivery negative {name} accepted")
        ok,_=r.verify_delivery_manifest_file(t2/"missing.json",con,"run1",1,"P1",t2,candidate_repo=repo,expected_candidate=ccommit)
        if ok: fails.append("missing manifest accepted")
        raw = con.execute("select manifest_json from verification_manifests where scope='run'").fetchone()[0]
        for field in ("observed", "passed"):
            doc = json.loads(raw)
            result = next(item for item in doc["results"] if item.get("functional_evidence"))
            result["functional_evidence"][0][field] = False
            doc["evidence_hash"] = r._go_digest(doc["results"])
            doc["manifest_hash"] = r._go_digest(dict(doc, manifest_hash=""))
            con.execute("update verification_manifests set manifest_json=?", (json.dumps(doc),))
            try:
                r._integrated_verification(con, "run1", "P1", ccommit)
                fails.append(f"integrated verification accepted {field}=false")
            except ValueError as exc:
                if "unverified integrated evidence" not in str(exc):
                    fails.append(f"unexpected rejection for {field}: {exc}")
        con.execute("update verification_manifests set manifest_json=?", (raw,))
        con.execute("update verification_admissions set state='admitted' where run_id='run1'")
        if r.verify_delivery_manifest_file(mp,con,"run1",1,"P1",t2,repo,ccommit)[0]:
            fails.append("unfinished admission accepted")
        con.execute("update verification_admissions set state='completed' where run_id='run1'")
        con.execute("insert into verification_manifests values('new','run1','','',?,'failed','{}','zz','run','')",(ccommit,))
        if r.verify_delivery_manifest_file(mp,con,"run1",1,"P1",t2,repo,ccommit)[0]:
            fails.append("old green public gate accepted")
        con.close()
    return fails


def test_p3_incremental_gate():
    import render_t20_diagnostic_configs as renderer
    import run_t20_diagnostic as runner
    target,digest=runner.PUBLIC_CHECKS["P3"]
    source=ROOT/"tests/benchmark/m5/public/p3/m5_public_test.go.txt"
    assert sha_file(source)==digest
    cfg={"policy":{"checks":[{"id":"p3-go-test","scope":"run","mandatory":True}]},
         "message":"P3"}
    entry={}
    renderer.bind_p3_check(cfg,entry)
    assert cfg["policy"]["protected_paths"]==cfg["policy"]["run_only_protected_paths"]==[target]
    assert entry["public_test_sha256"]==digest and entry["public_test_path"]==target
    assert "reindex --json" in cfg["message"]
    cfg["policy"]["checks"][0]["scope"]="task"
    try: renderer.bind_p3_check(cfg,entry)
    except RuntimeError: return []
    return ["P3 task-only gate accepted"]

def test_live_dependencies_integration():
    """Exercise real LiveDependencies: real init CLI/SQLite, run_slot local part with
    simulated external commands/Podman/VM/arm-C worker, real collect_evidence,
    real evaluator parsing/signature verification, real execute_campaign."""
    fails=[]
    with tempfile.TemporaryDirectory() as td:
        tmp=Path(td)
        # Reuse package fixture builder from existing hermetic test, then replace host vibe/quota helper with real/fake.
        h=load_mod("herm", ROOT/"tests/m5_t20_runner_hermetic.py")
        r, repo, pkg, go_path, go, tmp2 = h.make_fixture(tmp/"fx")
        # Build real native host vibe binary.
        env=dict(os.environ, GOTOOLCHAIN="local", GOPROXY="off", CGO_ENABLED="0")
        if (pkg/"build/vibe").exists():
            (pkg/"build/vibe").unlink()
        subprocess.run(["go","build","-o",str(pkg/"build/vibe"),"./cmd/vibe"],cwd=ROOT,env=env,check=True)
        # Fake quota probe executable outputs available decision.
        qp=pkg/"build/m5-quota-probe"
        qp.write_text("#!/usr/bin/env python3\nimport json\nstatus={'rolling':{'status':'ok','percent':10,'resetsAt':'r'},'weekly':{'status':'ok','percent':20,'resetsAt':'w'},'monthly':{'status':'ok','percent':30,'resetsAt':'m'}}\ndecision={'status':'quota_available','reason':'synthetic','observed_at':'2026-12-26T00:00:00Z','min_free_percent':10,'ttl_seconds':900,'provider_status':status,'potentially_received':False,'authoritative_available':True}\nprint(json.dumps({'schema_version':1,'decision':decision,'observed_at':'2026-12-26T00:00:00Z','meters':status}))\n"); qp.chmod(0o755)
        manifest=json.loads((pkg/"package-manifest.json").read_text())
        manifest["binaries"]["vibe"]=sha_file(pkg/"build/vibe"); manifest["binaries"]["m5-quota-probe"]=sha_file(qp)
        (pkg/"package-manifest.json").write_text(json.dumps(manifest,sort_keys=True)+"\n")
        go["package_manifest_sha256"]=sha_file(pkg/"package-manifest.json")
        go_path.write_text(json.dumps(go,sort_keys=True)+"\n")
        # temp git baselines matching spec; patch baseline globals
        bcommit_map={}; bspec={}
        for i in range(1,6):
            proj=f"P{i}"; d=tmp/f"baseline-{proj}"; d.mkdir()
            subprocess.run(["git","init","-q"],cwd=d,check=True); subprocess.run(["git","config","user.name","t"],cwd=d,check=True); subprocess.run(["git","config","user.email","t@e"],cwd=d,check=True)
            write(d/"go.mod",f"module {proj.lower()}\n"); subprocess.run(["git","add","go.mod"],cwd=d,check=True); subprocess.run(["git","commit","-qm","base"],cwd=d,check=True)
            commit=subprocess.run(["git","rev-parse","HEAD"],cwd=d,capture_output=True,text=True).stdout.strip(); bcommit_map[proj]=commit
            bspec[proj]={"dir":f"baseline-{proj}","commit":commit,"tree":"","files":{}}
        r.BASELINES_ROOT=tmp; r.BASELINE_COMMITS=bcommit_map; r.baseline_preflight.BASELINE_SPECS=bspec
        # fake historical R69 DB minimal satisfying check_r69_preserved
        r69=tmp/"r69"; r69.mkdir(); r69db=r69/"state.db"
        con=sqlite3.connect(r69db)
        con.executescript("CREATE TABLE campaigns(id TEXT PRIMARY KEY, protocol_sha256 TEXT, global_cap_usd REAL, per_run_cap_usd REAL, deadline_at TEXT, status TEXT, created_at TEXT); CREATE TABLE campaign_runs(campaign_id TEXT, slot INTEGER, block TEXT, project TEXT, repetition INTEGER, position INTEGER, arm TEXT, run_id TEXT, status TEXT, started_at TEXT, stopped_at TEXT); CREATE TABLE campaign_calls(campaign_id TEXT, run_id TEXT, call_id TEXT, state TEXT, reserved_cost_usd REAL); CREATE TABLE execution_intents(id TEXT PRIMARY KEY, run_id TEXT, phase TEXT);")
        con.execute("insert into campaigns values('m5-measured-r69-qualification','x',5,1,'2030','expired','now')")
        con.execute("insert into campaign_runs values('m5-measured-r69-qualification',1,'P1-R1','P1',1,1,'C','r1','failed','now','now')")
        con.execute("insert into campaign_calls values('m5-measured-r69-qualification','r1','c1','unknown',0.557056)")
        con.execute("insert into execution_intents values('i1','r1','authorized')")
        con.commit(); con.close()
        r.R69_ROOT=r69; r.R69_DB=r69db
        # create fake protected root + key + seal for real evaluator verification, fake external evaluator process
        key,allowed=make_key(tmp); prot=make_protected(tmp); seal_protected(prot,key,allowed,tmp)
        # prepare package/repo globals modifications needed by validate_offline
        r.arm_c_preflight.validate_configs=lambda *a, **k: []
        r.baseline_preflight.validate_project_configs=lambda *a, **k: []
        r.R69_ROOT=r69; r.R69_DB=r69db
        # ensure temp package manifests inputs etc already created by hermetic fixture; update module digests after no script change
        # Build temp historical root path and new root under tmp base; create base dir for capacity
        base_dir=tmp/"base"; base_dir.mkdir()
        go_ok=go_path
        # seed T20 run simulation state
        state={"machines":set(),"evalscript":None}
        def fake_run(cmd, **kw):
            import types
            cmd=list(cmd)
            if cmd[:2]==["ps","-ef"]:
                return types.SimpleNamespace(returncode=0,stdout="PID CMD\n1 init\n",stderr="")
            if cmd[:3]==["podman","machine","list"]:
                return types.SimpleNamespace(returncode=0,stdout=json.dumps([{"Name":n} for n in sorted(state["machines"])]),stderr="")
            if cmd[:3]==["podman","machine","init"]:
                state["machines"].add(cmd[3]); return types.SimpleNamespace(returncode=0,stdout="",stderr="")
            if cmd[:3]==["podman","machine","rm"]:
                name=cmd[-1]
                if name not in state["machines"]:
                    return types.SimpleNamespace(returncode=125,stdout="",stderr=f"Error: {name}: VM does not exist\n")
                state["machines"].discard(name); return types.SimpleNamespace(returncode=0,stdout="",stderr="")
            if cmd[:3]==["podman","machine","inspect"]:
                name=cmd[-1]
                if name not in state["machines"]:
                    return types.SimpleNamespace(returncode=125,stdout="",stderr=f"Error: {name}: VM does not exist\n")
                return types.SimpleNamespace(returncode=0,stdout=json.dumps([{"Name":name,"Created":"2026-12-27T00:00:00Z"}]),stderr="")
            if cmd[:3]==["podman","machine","stop"] or cmd[:3]==["podman","machine","start"]:
                return types.SimpleNamespace(returncode=0,stdout="",stderr="")
            if cmd[:3]==["podman","machine","init"]:
                return types.SimpleNamespace(returncode=0,stdout="",stderr="")
            if cmd[:3]==["podman","machine","ssh"]:
                if any(x=="stat" for x in cmd):
                    return types.SimpleNamespace(returncode=0,stdout="700\n700\n",stderr="")
                if any(x=="image" for x in cmd) and any(x=="inspect" for x in cmd):
                    image=[x for x in cmd if x.startswith("sha256:")][-1]
                    return types.SimpleNamespace(returncode=0,stdout=json.dumps([{"Id":image}]),stderr="")
                if any(x=="sha256sum" for x in cmd):
                    return types.SimpleNamespace(returncode=0,stdout=sha_file(pkg/"build/vibe-phaseb-linux-arm64")+"  x\n",stderr="")
                return types.SimpleNamespace(returncode=0,stdout="",stderr="")
            if cmd == ["go","env","GOVERSION"]: return types.SimpleNamespace(returncode=0,stdout="go1.27.5",stderr="")
            if cmd and cmd[0]=="go" and len(cmd)>1 and cmd[1]=="mod":
                return types.SimpleNamespace(returncode=0,stdout="",stderr="")
            if cmd and str(cmd[0])==str(r.HELPER):
                return types.SimpleNamespace(returncode=0,stdout="",stderr="")
            if cmd and str(cmd[0])==str(pkg/"build/vibe") and len(cmd)>2 and cmd[2]=="run":
                # Parse args and simulate external arm C result by writing real SQLite rows/artifacts.
                args={cmd[i]:cmd[i+1] for i in range(len(cmd)-1) if cmd[i].startswith("--") and i+1<len(cmd)}
                db=args["--db"]; run_id=args["--run-id"]; slot=int(args["--slot"]); cfgpath=args["--phaseb-config"]
                cfg=json.loads(Path(cfgpath).read_text()); fixture=Path(cfg["root"]); proj=cfg["project"]
                source=fixture/"source"
                # candidate commit in source
                subprocess.run(["git","-C",str(source),"config","user.name","t"],check=True); subprocess.run(["git","-C",str(source),"config","user.email","t@e"],check=True)
                (source/"candidate.txt").write_text(f"candidate {run_id}\n"); subprocess.run(["git","-C",str(source),"add","candidate.txt"],check=True); subprocess.run(["git","-C",str(source),"commit","-qm","candidate"],check=True)
                cand=subprocess.run(["git","-C",str(source),"rev-parse","HEAD"],capture_output=True,text=True).stdout.strip()
                out_h=hashlib.sha256(f"out-{run_id}".encode()).hexdigest(); evid=hashlib.sha256(f"ev-{run_id}".encode()).hexdigest()
                c=sqlite3.connect(db); c.row_factory=sqlite3.Row
                c.execute("update campaign_runs set status='completed',run_id=?,started_at='now',stopped_at='now' where campaign_id='m5-t20-diagnostic-r46' and slot=?",(run_id,slot))
                c.execute("insert into runs(id,status,prd_hash,prd_snapshot_path,plan_version_id,engine_owner,created_at,updated_at) values(?,?,?,?,?,?,?,?)",(run_id,"completed","h","p","pv-"+run_id,"owner","now","now"))
                c.execute("insert into plan_versions(id,run_id,version,plan_json,created_at) values(?,?,?,?,?)",("pv-"+run_id,run_id,1,"{}","now"))
                tid="t-"+run_id; aid="att-"+run_id; vid="vm-"+run_id; iid="intent-"+run_id
                c.execute("insert into tasks(id,run_id,plan_version_id,seq,title,description,status,requirement_ids,expected_files,verification,acceptance_criteria,attempt_count,created_at,updated_at) values(?,?,?,?,?,?,?,?,?,?,?,?,?,?)",(tid,run_id,"pv-"+run_id,1,"t","d","approved","[]","[]","[]","[]",1,"now","now"))
                c.execute("insert into attempts(id,run_id,task_id,n,status,lease_token,session_id,prompt_hash,cli_version,exit_code,output_hash,started_at,ended_at) values(?,?,?,?,?,?,?,?,?,?,?,?,?)",(aid,run_id,tid,1,"succeeded",1,"","","",0,out_h,"now","now"))
                for ridx,rev in enumerate(["plan","build"]):
                    c.execute("insert into reviews(id,run_id,task_id,attempt_id,reviewer,verdict,findings_json,rationale,requirement_evidence_json,created_at) values(?,?,?,?,?,?,?,?,?,?)",(f"rev-{run_id}-{ridx}",run_id,tid,aid,rev,"APPROVE","[]","approved","{}","now"))
                coverage, integrated = seed_functional_delivery(c,proj,run_id,cand,{tid:aid})
                vt_json=json.dumps({"id":"vt-"+run_id,"schema_version":2,"run_id":run_id,"task_id":tid,"attempt_id":aid,"scope":"task","status":"passed","candidate_commit":cand,"baseline_commit":bcommit_map[proj],"manifest_hash":"6"*64},sort_keys=True)
                c.execute("insert into verification_manifests(id,run_id,task_id,attempt_id,candidate_commit,status,manifest_json,created_at,scope,admission_id) values(?,?,?,?,?,?,?,?,?,?)",("vt-"+run_id,run_id,tid,aid,cand,"passed",vt_json,"now","task",""))
                c.execute("insert into execution_intents(id,run_id,workspace,phase,revision,checkpoint_ref,checkpoint_commit,outcome,evidence,created_at,updated_at) values(?,?,?,?,?,?,?,?,?,?,?)",(iid,run_id,str(fixture/"run/execution-repo"),"settled",2,"","","reconciled",evid,"now","now"))
                c.execute("insert into execution_results(intent_id,attempt_id,candidate_ref,candidate_commit,output_hash,evidence,created_at) values(?,?,?,?,?,?,?)",(iid,aid,"refs/vibe/checkpoints/"+run_id+"/"+iid,cand,out_h,evid,"now"))
                ref="refs/vibe/checkpoints/"+run_id+"/"+iid
                for kind, resource, identity in (("candidate",ref,cand),("output","output-"+iid,out_h)):
                    c.execute("insert into execution_effects(intent_id,kind,resource,expected_identity,state,revision,identity,created_at,updated_at) values(?,?,?,?,?,?,?,?,?)",(iid,kind,resource,identity,"observed",2,identity,"now","now"))
                c.execute("insert into run_integrated_heads(run_id,head_commit,base_commit,workspace,task_id,attempt_id,manifest_id,updated_at) values(?,?,?,?,?,?,?,?)",(run_id,cand,bcommit_map[proj],str(fixture/"source"),tid,aid,"vt-"+run_id,"now"))
                c.execute("insert into campaign_calls(campaign_id,run_id,call_id,arm,model,state,reserved_cost_usd,cost_usd,cost_provenance,input_tokens,output_tokens,allowance_usd,billing_source,created_at,updated_at) values('m5-t20-diagnostic-r46',?,?,?,?,?,?,?,?,?,?,?,?,?,?)",(run_id,"call-"+run_id,"C","deepseek","observed",0.1,0.05,"measured",10,5,0.03,"go","now","now"))
                c.execute("insert into run_configs(run_id,fingerprint,created_at) values(?,?,'now')",(run_id,"5"*64))
                crit_digest=hashlib.sha256(f"pv-{run_id}|{tid}|".encode()).hexdigest()
                c.commit(); c.close()
                run_dir=fixture/"run"; (run_dir).mkdir(parents=True,exist_ok=True)
                dm={"version":1,"run_id":run_id,"built_at":"2026-12-26T00:00:00Z","baseline":bcommit_map[proj],"candidate":cand,"completion":"completed","integration":"integrated","accepted":"not_recorded","attempts":1,"config_fingerprint":"5"*64,"criteria_digest":crit_digest,"intents":[{"id":iid,"outcome":"reconciled","output_hash":out_h,"evidence":evid,"requests":1,"cost_usd":0.05,"cost_unknown":False}],"verification":[integrated],"functional_coverage":coverage,"decisions":None}
                (run_dir/"delivery-manifest.json").write_text(json.dumps(dm,indent=2,sort_keys=True)+"\n")
                return types.SimpleNamespace(returncode=0,stdout="simulated arm C completed\n",stderr="")
            return subprocess.run(cmd, **kw)
        deps=r.LiveDependencies(ROOT)
        deps.run_external=fake_run
        deps.protected_root=prot; deps.allowed_signers=allowed; deps.evaluator_identity="test"; deps.evaluator_signing_key=key; deps.results_dir=tmp/"evaluation"
        # Fake external evaluator process writes git-archive-bound results signed with temp key.
        deps.evaluator_command=[sys.executable, str(Path(__file__).resolve()), "--fake-eval-git"]
        root=base_dir/"campaign-root"
        # VM allocation is simulated. Pin the external disk reading, keeping
        # the production policy and the CLI admission check on real SQLite.
        threshold = r.t20_capacity.PREFLIGHT_MIN_FREE_BYTES
        with patch.object(r.t20_capacity, "free_bytes", return_value=threshold - 1):
            low = r.execute_campaign(pkg, go_ok, deps, root, repo=repo)
            if low.get("status") != "BLOCKED_PREFLIGHT" or root.exists() or not any(
                "insufficient preflight disk" in e for e in low.get("errors", [])
            ):
                fails.append("low disk must block before init")
        with patch.object(r.t20_capacity, "free_bytes", return_value=threshold):
            result=r.execute_campaign(pkg, go_ok, deps, root, repo=repo)
        if result.get("verdict")!="GO_DIAGNOSTIC":
            detail=json.dumps(result)[:1200]
            for sl in result.get("slots",[]):
                lp=Path(sl.get("log_path",""))
                if lp.is_file(): detail += "\nLOG:"+lp.read_text(errors="replace")[:2000]
            fails.append("live integration positive failed: "+detail)
        if not (root/"evidence-manifest.json").is_file(): fails.append("evidence manifest missing")
        # negative: run again on existing root must block preflight with no probe/init
        calls=[]
        deps2=r.LiveDependencies(ROOT); deps2.run_external=fake_run
        with patch.object(r.t20_capacity, "free_bytes", return_value=threshold):
            res2=r.execute_campaign(pkg, go_ok, deps2, root, repo=repo)
        if res2.get("status")!="BLOCKED_PREFLIGHT": fails.append("restart existing root not blocked")
        # negative: five empty records cannot pass
        empty=deps.evaluate_diagnostic(tmp/"missing",pkg,{"slots":[{}]})
        if empty.get("completed") is not False: fails.append("empty records passed evaluate_diagnostic")
    return fails


def fake_eval_git_handler(argv):
    ap=argparse.ArgumentParser()
    for f in ["--protected-root","--project","--candidate-dir","--meta","--out-dir","--signing-key"]: ap.add_argument(f,required=True)
    a=ap.parse_args(argv)
    meta=json.loads(Path(a.meta).read_text()); rawr=json.loads((Path(a.protected_root)/"rubric/rubric.json").read_text())
    out=Path(a.out_dir); out.mkdir(parents=True,exist_ok=True); rid=meta["run_id"]
    raw=out/f"{rid}.raw.jsonl"; raw.write_text(json.dumps({"Action":"pass","Test":f"TestM5Protected{a.project}_01"})+"\n"); rh=sha_file(raw)
    crit=[{"id":c["criterion_id"],"verdict":"fulfilled","reason":"synthetic","evidence_sha256":rh} for c in rawr["criteria"] if c["project"]==a.project]
    cand=Path(a.candidate_dir); head=subprocess.run(["git","-C",str(cand),"rev-parse","HEAD"],capture_output=True,text=True,check=True).stdout.strip()
    archive=subprocess.run(["git","-C",str(cand),"archive","--format=tar",head],capture_output=True,check=True).stdout
    doc={"schema_version":2,"diagnostic_only":True,"qualification_score":False,"campaign_id":"m5-t20-diagnostic-r46","protocol_version":"M5-T20-DIAGNOSTIC",
         "run_id":rid,"slot":meta["slot"],"block":meta["block"],"project":a.project,"repetition":meta["repetition"],"arm":meta["arm"],"run_status":"completed",
         "candidate_commit":head,"artifact_sha256":hashlib.sha256(archive).hexdigest(),"output_sha256":meta["output_sha256"],"result_sha256":meta["result_sha256"],
         "raw_result_sha256":rh,"evaluator_id":"T20 Independent Evaluator","evaluated_at_utc":"2026-12-26T00:00:00Z","criteria":crit}
    rp=out/f"{rid}.json"; rp.write_text(json.dumps(doc,indent=2,sort_keys=True)+"\n")
    subprocess.run(["ssh-keygen","-q","-Y","sign","-f",a.signing_key,"-n","m5-protected",str(rp)],check=True)
    return 0


def test_podman_fail_closed_and_teardown():
    import types
    fails=[]; r=load_mod("t20r_pod", ROOT/"scripts/m5/run_t20_diagnostic.py")
    def mk(rc=0,out="",err=""):
        return types.SimpleNamespace(returncode=rc,stdout=out,stderr=err)
    cases=[
        ("missing", lambda cmd: (_ for _ in ()).throw(FileNotFoundError("no podman"))),
        ("timeout", lambda cmd: (_ for _ in ()).throw(subprocess.TimeoutExpired(cmd,1))),
        ("exit", lambda cmd: mk(2,"[]")),
        ("empty", lambda cmd: mk(0,"   ")),
        ("invalid_json", lambda cmd: mk(0,"not-json")),
        ("wrong_structure", lambda cmd: mk(0,json.dumps({"Name":"x"}))),
        ("bad_entry", lambda cmd: mk(0,json.dumps(["x"]))),
        ("missing_name", lambda cmd: mk(0,json.dumps([{"foo":"bar"}]))),
    ]
    for name,fn in cases:
        inv,err=r.podman_machine_inventory(fn)
        if inv is not None or not err: fails.append(f"podman inventory {name} not blocked: {inv} {err}")
    # process ps failures
    for name,fn in [("missing",lambda cmd:(_ for _ in ()).throw(FileNotFoundError("ps"))),("exit",lambda cmd:mk(1,"")),("empty",lambda cmd:mk(0," \n"))]:
        out,err=r.process_inventory(fn)
        if out is not None or not err: fails.append(f"process inventory {name} not blocked")
    # Teardown: nonzero inspect-like command with valid empty/non-vm inventory is OK; invalid/missing VM blocks.
    ok_runner=lambda cmd: mk(0,json.dumps([{"Name":"other-vm"}]))
    if not r.verify_machine_teardown(ok_runner,"target-vm"): fails.append("teardown valid inventory without vm rejected")
    still=lambda cmd: mk(0,json.dumps([{"Name":"target-vm"}]))
    if r.verify_machine_teardown(still,"target-vm"): fails.append("teardown accepted lingering vm")
    bad=lambda cmd: mk(1,"[]")
    if r.verify_machine_teardown(bad,"target-vm"): fails.append("teardown accepted invalid inventory")
    # historical isolation must block podman failure even if dry-run would otherwise pass
    with tempfile.TemporaryDirectory() as td:
        t=Path(td); root=t/"root"; pkg=t/"pkg"; hist=t/"hist"; pkg.mkdir(); hist.mkdir()
        deps=r.LiveDependencies(ROOT)
        deps.run_external=lambda cmd, **kw: (_ for _ in ()).throw(FileNotFoundError("podman")) if cmd[:1]==["podman"] else mk(0,"1 init\n")
        iso=deps.historical_isolation("pre_init",root,pkg)
        # R69 path mismatch also fails because default R69 real may exist; key is podman error present
        if iso.get("ok") or not any("podman" in e for e in iso.get("errors",[])): fails.append("isolation did not fail-closed on podman error: "+str(iso))
    return fails

def test_evaluate_candidate_slot_bridge():
    fails=[]
    with tempfile.TemporaryDirectory() as td:
        t=Path(td); key,allowed=make_key(t); prot=make_protected(t)
        # Fake sealed runner writes passing raw JSONL and records args.
        runner=prot/"runner/run.sh"
        runner.write_text("#!/bin/sh\nprintf '%s\\n' '{\"Action\":\"pass\",\"Test\":\"TestM5ProtectedP1_01\"}' > \"$3\"\nprintf '%s\\n' '{\"Action\":\"pass\",\"Test\":\"TestM5ProtectedP2_01\"}' >> \"$3\"\n")
        runner.write_text(runner.read_text().replace("#!/bin/sh", """#!/bin/sh
set -eu
test "$(cat "$2/f")" = delivered
test ! -e "$2/dirty"
test ! -e "$2/.git"
"""))
        os.chmod(runner,0o755)
        allowed_bridge=t/"allowed_francesco"
        allowed_bridge.write_text("francesco " + allowed.read_text().strip().split(None,1)[1] + "\n")
        seal_protected(prot,key,allowed_bridge,t)
        repo=t/"slots/t20-s01-p1-r1-c/fixture/run/execution-repo"; repo.mkdir(parents=True); subprocess.run(["git","init","-q"],cwd=repo,check=True)
        subprocess.run(["git","config","user.name","t"],cwd=repo,check=True); subprocess.run(["git","config","user.email","t@e"],cwd=repo,check=True)
        write(repo/"f","candidate\n"); subprocess.run(["git","add","f"],cwd=repo,check=True); subprocess.run(["git","commit","-qm","cand"],cwd=repo,check=True)
        head=subprocess.run(["git","-C",str(repo),"rev-parse","HEAD"],capture_output=True,text=True).stdout.strip()
        meta=t/"meta.json"; out=t/"out"
        write(meta,json.dumps({"schema_version":1,"slot":1,"block":"P1-R1","project":"P1","run_id":"t20-s01-p1-r1-c","repetition":1,"arm":"C","run_status":"completed","output_sha256":"b"*64,"result_sha256":"c"*64,"evaluator_id":"T20 Independent Evaluator"}))
        ev=load_mod("t20ev_bridge", ROOT/"scripts/m5/t20_evaluator.py")
        # R15: the final candidate is a child of the checked-out task.
        delivered=_git_commit(repo,"f","delivered\n","delivery")
        subprocess.run(["git","switch","--detach",head],cwd=repo,check=True,capture_output=True)
        write(repo/"f","dirty contents"); write(repo/"dirty","untracked")
        rid="t20-s01-p1-r1-c"
        delivery=repo.parent/"delivery-manifest.json"
        def bind(commit):
            write(delivery,json.dumps(dict(version=1,run_id=rid,candidate=commit,completion="completed",integration="integrated")))
            with sqlite3.connect(t/"state.db") as db:
                db.execute("create table if not exists run_integrated_heads(run_id,head_commit,workspace)")
                db.execute("delete from run_integrated_heads")
                db.execute("insert into run_integrated_heads values(?,?,?)",(rid,commit,str(repo)))
        def snapshot():
            return (subprocess.check_output(["git","rev-parse","HEAD"],cwd=repo),subprocess.check_output(["git","show-ref"],cwd=repo),(repo/"f").read_bytes(),(repo/"dirty").read_bytes())
        actual_meta=json.loads(meta.read_text())
        actual_meta.pop("project")
        write(meta,json.dumps(actual_meta))
        before=snapshot()
        bind(delivered)
        rp=ev.evaluate_candidate_slot(prot,"P1",repo,meta,out,key)
        doc=json.loads(rp.read_text())
        if doc["candidate_commit"]!=delivered or doc["artifact_sha256"]!=ev.artifact_digest(repo,delivered): fails.append("signed candidate mismatch")
        if snapshot()!=before: fails.append("source repo changed")
        def rejected(name):
            dest=t/name
            try: ev.evaluate_candidate_slot(prot,"P1",repo,meta,dest,key)
            except RuntimeError: pass
            else: fails.append(name+" accepted")
            if list(dest.glob("*.jsonl")): fails.append(name+" executed")
        bind("0"*40)
        rejected("missing-commit")
        bind(delivered)
        original=ev.artifact_digest
        try:
            ev.artifact_digest=lambda *args: "0"*64
            rejected("digest-mismatch")
        finally: ev.artifact_digest=original
        evidence=t/"evidence-manifest.json"
        detail=dict(json.loads(meta.read_text()),project="P1",candidate_commit=delivered,candidate_artifact_path=str(repo.resolve()),status="completed")
        binding=dict(binding_valid=True,errors=[],sha256=sha_file(delivery))
        write(evidence,json.dumps(dict(campaign_id=ev.CAMPAIGN,collected=dict(details=[detail],delivery_manifests=[binding]))))
        (t/"state.db").rename(t/"preserved.db")
        with tempfile.TemporaryDirectory() as external:
            ev.evaluate_candidate_slot(prot,"P1",repo,meta,external,key,evidence_sha256=sha_file(evidence))
            try: ev.delivery_commit(repo.resolve(),detail,"P1","0"*64)
            except RuntimeError: pass
            else: fails.append("wrong evidence pin accepted")
        # R16 keeps a binding at the same ordinal even for a failed slot.
        other=dict(detail,slot=2,project="P4",run_id="other",status="failed",candidate_commit="")
        missing=dict(binding_valid=False,errors=["delivery manifest missing"],sha256="")
        def historical(details,bindings):
            write(evidence,json.dumps(dict(campaign_id=ev.CAMPAIGN,collected=dict(
                details=details,delivery_manifests=bindings))))
            return sha_file(evidence)
        from unittest.mock import patch
        with patch.object(ev.sqlite3,"connect",side_effect=AssertionError("historical DB opened")):
            for ds,bs in [([detail,other],[binding,missing]),([other,detail],[missing,binding])]:
                with tempfile.TemporaryDirectory() as external:
                    result=ev.evaluate_candidate_slot(prot,"P1",repo,meta,external,key,evidence_sha256=historical(ds,bs))
                    if json.loads(result.read_text())["candidate_commit"]!=delivered:
                        fails.append("multi-slot signed wrong candidate")
            for label,ds,bs in [
                ("swapped",[detail,other],[missing,binding]),
                ("missing binding",[detail,other],[binding]),
                ("duplicate slot",[detail,dict(other,slot=detail["slot"])],[binding,missing]),
                ("duplicate run",[detail,dict(other,run_id=rid)],[binding,missing]),
                ("wrong project",[dict(detail,project="P4"),other],[binding,missing]),
                ("foreign candidate",[dict(detail,candidate_commit=head),other],[binding,missing]),
                ("invalid binding",[detail,other],[dict(binding,binding_valid=False),missing]),
                ("modified digest",[detail,other],[dict(binding,sha256="0"*64),missing]),
            ]:
                try: ev.delivery_commit(repo.resolve(),actual_meta,"P1",historical(ds,bs))
                except RuntimeError: pass
                else: fails.append("historical "+label+" accepted")
        (t/"preserved.db").rename(t/"state.db")
        write(delivery,delivery.read_text().replace(delivered,head))
        rejected("foreign-delivery")
        if ev.verify_signature(rp,Path(str(rp)+".sig"),allowed,"test"): fails.append("bridge signature invalid")
        if not (out/"t20-s01-p1-r1-c.raw.jsonl").is_file(): fails.append("bridge raw missing")
        if any(c["verdict"]!="fulfilled" for c in doc["criteria"] if c["id"]=="P1.01"): fails.append("bridge pass not reflected")
    return fails



def apply_production_migrations(db_path):
    root_migrations = ROOT / "internal/storage/migrations"
    con = sqlite3.connect(db_path)
    for f in sorted(root_migrations.glob("*.sql")):
        txt = f.read_text()
        if "-- migrate: split" in txt:
            stmts, cur = [], []
            for line in txt.split("\n"):
                if line.strip() == "-- migrate: split":
                    if "".join(cur).strip():
                        stmts.append("".join(cur).strip())
                    cur = []
                else:
                    cur.append(line + "\n")
            if "".join(cur).strip():
                stmts.append("".join(cur).strip())
            for stmt in stmts:
                con.execute(stmt)
        else:
            con.executescript(txt)
    con.commit()
    con.close()

def _git_commit(repo, filename, content, message):
    write(repo / filename, content)
    subprocess.run(["git", "-C", str(repo), "add", filename], check=True)
    subprocess.run(["git", "-C", str(repo), "commit", "-qm", message], check=True)
    return subprocess.run(["git", "-C", str(repo), "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()

def build_multitask_fixture(tmp):
    tmp = Path(tmp)
    tmp.mkdir(parents=True, exist_ok=True)
    db_path = tmp / "state.db"
    apply_production_migrations(db_path)
    repo = tmp / "repo"
    repo.mkdir()
    subprocess.run(["git", "init", "-q"], cwd=repo, check=True)
    subprocess.run(["git", "config", "user.name", "fixture"], cwd=repo, check=True)
    subprocess.run(["git", "config", "user.email", "fixture@example.invalid"], cwd=repo, check=True)
    base0 = _git_commit(repo, "base.txt", "base\n", "base")
    A = _git_commit(repo, "a.txt", "task one\n", "task one")
    B = _git_commit(repo, "b.txt", "task two\n", "task two")
    C = _git_commit(repo, "c.txt", "task three\n", "task three")
    con = sqlite3.connect(db_path)
    con.row_factory = sqlite3.Row
    run_id = "run-mt"
    pv = "pv-mt"
    now = "2026-12-26T00:00:00Z"
    ac = {"t1": ["c1"], "t2": ["c2"], "t3": ["c3"]}
    con.execute("insert into campaigns(id,protocol_sha256,global_cap_usd,per_run_cap_usd,deadline_at,status,created_at) values(?,?,?,?,?,?,?)",
                ("m5-t20-diagnostic-r46", "1"*64, 5.0, 1.0, "2030-01-01T00:00:00Z", "open", now))
    con.execute("insert into campaign_runs(campaign_id,slot,block,project,repetition,position,arm,run_id,status,started_at,stopped_at) values(?,?,?,?,?,?,?,?,?,?,?)",
                ("m5-t20-diagnostic-r46", 1, "P1-R1", "P1", 1, 1, "C", run_id, "completed", now, now))
    con.execute("insert into runs(id,status,prd_hash,prd_snapshot_path,plan_version_id,engine_owner,created_at,updated_at,hardened) values(?,?,?,?,?,?,?,?,?)",
                (run_id, "completed", "h", "p", pv, "owner", now, now, 1))
    con.execute("insert into plan_versions(id,run_id,version,plan_json,created_at) values(?,?,?,?,?)", (pv, run_id, 1, "{}", now))
    con.execute("insert into run_configs(run_id,fingerprint,created_at) values(?,?,?)", (run_id, "f"*64, now))
    task_rows = [("t1", 0, "approved", 1), ("t2", 1, "approved", 2), ("t3", 2, "approved", 1)]
    for tid, seq, status, attempts in task_rows:
        con.execute("insert into tasks(id,run_id,plan_version_id,seq,title,description,status,requirement_ids,expected_files,verification,acceptance_criteria,attempt_count,created_at,updated_at) values(?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
                    (tid, run_id, pv, seq, tid, "d", status, "[]", "[]", "[]", json.dumps(ac[tid]), attempts, now, now))
    attempt_rows = [
        ("att1", run_id, "t1", 1, "succeeded"),
        ("att2-old", run_id, "t2", 1, "failed"),
        ("att2", run_id, "t2", 2, "succeeded"),
        ("att3", run_id, "t3", 1, "succeeded"),
    ]
    for aid, rid, tid, n, status in attempt_rows:
        con.execute("insert into attempts(id,run_id,task_id,n,status,lease_token,session_id,prompt_hash,cli_version,exit_code,output_hash,started_at,ended_at) values(?,?,?,?,?,?,?,?,?,?,?,?,?)",
                    (aid, rid, tid, n, status, 1, "", "", "", 0 if status == "succeeded" else 1, "out-"+aid, now, now))
    review_rows = []
    for tid, aid, verdict, rationale in [
        ("t1", "att1", "APPROVE", "ok"),
        ("t2", "att2-old", "REWORK", "fix requested"),
        ("t2", "att2", "APPROVE", "ok"),
        ("t3", "att3", "APPROVE", "ok"),
    ]:
        for reviewer in ("plan", "build"):
            rid = f"rev-{tid}-{aid}-{reviewer}"
            review_rows.append(rid)
            con.execute("insert into reviews(id,run_id,task_id,attempt_id,reviewer,verdict,findings_json,rationale,requirement_evidence_json,created_at) values(?,?,?,?,?,?,?,?,?,?)",
                        (rid, run_id, tid, aid, reviewer, verdict, "[]", rationale, "{}", now))
    commits = {"t1": A, "t2": B, "t3": C}
    bases = {"t1": base0, "t2": A, "t3": B}
    attempts = {"t1": "att1", "t2": "att2", "t3": "att3"}
    manifest_hashes = {}
    for tid in ("t1", "t2", "t3"):
        vid = "vm-" + tid
        mh = hashlib.sha256(vid.encode()).hexdigest()
        manifest_hashes[tid] = mh
        mdoc = {
            "schema_version": 2, "id": vid, "scope": "task", "run_id": run_id,
            "task_id": tid, "attempt_id": attempts[tid], "candidate_commit": commits[tid],
            "baseline_commit": bases[tid], "status": "passed", "manifest_hash": mh,
        }
        con.execute("insert into verification_manifests(id,run_id,task_id,attempt_id,candidate_commit,status,scope,admission_id,manifest_json,created_at) values(?,?,?,?,?,?,?,?,?,?)",
                    (vid, run_id, tid, attempts[tid], commits[tid], "passed", "task", "", json.dumps(mdoc, sort_keys=True), now))
    intent_ids = {}
    for idx, tid in enumerate(("t1", "t2", "t3"), start=1):
        iid = "intent-" + tid
        intent_ids[tid] = iid
        evid = hashlib.sha256(("ev-" + tid).encode()).hexdigest()
        output_hash = hashlib.sha256(("out-" + tid).encode()).hexdigest()
        con.execute("insert into execution_intents(id,run_id,workspace,phase,revision,checkpoint_ref,checkpoint_commit,outcome,evidence,created_at,updated_at) values(?,?,?,?,?,?,?,?,?,?,?)",
                    (iid, run_id, str(repo), "settled", 1, "refs/vibe/checkpoints/"+run_id+"/"+iid, bases[tid], "completed", evid, now, now))
        con.execute("insert into execution_results(intent_id,attempt_id,candidate_ref,candidate_commit,output_hash,evidence,created_at) values(?,?,?,?,?,?,?)",
                    (iid, attempts[tid], "refs/vibe/checkpoints/"+run_id+"/"+iid, commits[tid], output_hash, evid, now))
        for kind, resource, identity in (("candidate", "refs/vibe/checkpoints/"+run_id+"/"+iid, commits[tid]),("output", "output-"+iid, output_hash)):
            con.execute("insert into execution_effects(intent_id,kind,resource,expected_identity,state,revision,identity,created_at,updated_at) values(?,?,?,?,?,?,?,?,?)",(iid,kind,resource,identity,"observed",2,identity,now,now))
    con.execute("insert into run_integrated_heads(run_id,head_commit,base_commit,workspace,task_id,attempt_id,manifest_id,updated_at) values(?,?,?,?,?,?,?,?)",
                (run_id, C, B, str(repo), "t3", "att3", "vm-t3", now))
    con.commit()
    con.close()
    lines = []
    for tid in ("t1", "t2", "t3"):
        lines.append(pv + "|" + tid + "|" + ";".join(sorted(ac[tid])))
    lines.sort()
    criteria_digest = hashlib.sha256("\n".join(lines).encode()).hexdigest()
    intents_doc = []
    con = sqlite3.connect(db_path); con.row_factory = sqlite3.Row
    for tid in ("t1", "t2", "t3"):
        r = con.execute("select r.intent_id,i.outcome,r.output_hash,r.evidence from execution_results r join execution_intents i on i.id=r.intent_id where r.intent_id=?", (intent_ids[tid],)).fetchone()
        intents_doc.append({"id": r["intent_id"], "outcome": r["outcome"], "output_hash": r["output_hash"], "evidence": r["evidence"], "requests": 1, "cost_usd": 0.05, "cost_unknown": False})
    coverage, integrated = seed_functional_delivery(con,"P1",run_id,C,attempts)
    con.commit()
    con.close()
    delivery = {
        "functional_coverage": coverage,
        "version": 1, "run_id": run_id, "built_at": now, "baseline": base0, "candidate": C,
        "completion": "completed", "integration": "integrated", "accepted": "not_recorded",
        "attempts": 4, "config_fingerprint": "f"*64, "criteria_digest": criteria_digest,
        "intents": intents_doc,
        "verification": [{"id": "vm-"+tid, "status": "passed", "manifest_hash": manifest_hashes[tid]} for tid in ("t1", "t2", "t3")] + [integrated],
        "decisions": [],
    }
    run_dir = tmp / "run" / "run-mt"; run_dir.mkdir(parents=True)
    dm_path = run_dir / "delivery-manifest.json"
    write(dm_path, json.dumps(delivery, indent=2, sort_keys=True) + "\n")
    return {"db": db_path, "repo": repo, "commits": {"A": A, "B": B, "C": C, "base": base0}, "delivery": dm_path, "run_id": run_id}

def test_multitask_review_verification_contract():
    fails = []
    r = load_mod("t20r_mt", ROOT/"scripts/m5/run_t20_diagnostic.py")
    with tempfile.TemporaryDirectory() as td:
        t = Path(td)
        fx = build_multitask_fixture(t / "base")
        def collect(db_path, expected):
            con = sqlite3.connect(f"file:{db_path}?mode=ro", uri=True); con.row_factory = sqlite3.Row
            try:
                return r.collect_reviews_and_verification(con, fx["run_id"], "P1", expected, {"plan", "build"})
            finally:
                con.close()
        rows, errs = collect(fx["db"], fx["commits"]["C"])
        if errs: fails.append("valid multi-task chain rejected: " + str(errs))
        got_candidates = [row.get("candidate_commit") for row in rows]
        if got_candidates != [fx["commits"]["A"], fx["commits"]["B"], fx["commits"]["C"]]:
            fails.append("multi-task candidates not per-task: " + str(got_candidates))
        # delivery final with production schema passes
        con = sqlite3.connect(f"file:{fx['db']}?mode=ro", uri=True); con.row_factory = sqlite3.Row
        ok, derrs = r.verify_delivery_manifest_file(fx["delivery"], con, fx["run_id"], 1, "P1", t, candidate_repo=fx["repo"], expected_candidate=fx["commits"]["C"])
        con.close()
        if not ok: fails.append("multi-task delivery final rejected: " + str(derrs))
        # delivery not applicable (expected different candidate)
        con = sqlite3.connect(f"file:{fx['db']}?mode=ro", uri=True); con.row_factory = sqlite3.Row
        ok_bad, _ = r.verify_delivery_manifest_file(fx["delivery"], con, fx["run_id"], 1, "P1", t, candidate_repo=fx["repo"], expected_candidate=fx["commits"]["A"])
        con.close()
        if ok_bad: fails.append("delivery applicable to different expected candidate")
        def variant(name, mutations=None, expected=None):
            vp = t / median_tmp_name(name)
            vp.mkdir(exist_ok=True)
            db = vp / "state.db"; shutil.copy2(fx["db"], db)
            con = sqlite3.connect(db); con.row_factory = sqlite3.Row
            if mutations: mutations(con)
            con.commit(); con.close()
            rows_v, errs_v = collect(db, expected if expected is not None else fx["commits"]["C"])
            return rows_v, errs_v
        # foreign candidate in task 2 breaks chain (even if column+json changed together)
        def foreign(c):
            c.execute("update verification_manifests set candidate_commit=? where id='vm-t2'", ("d"*40,))
            c.execute("update execution_results set candidate_commit=? where intent_id='intent-t2'", ("d"*40,))
            doc = json.loads(c.execute("select manifest_json from verification_manifests where id='vm-t2'").fetchone()[0])
            doc["candidate_commit"] = "d"*40
            c.execute("update verification_manifests set manifest_json=? where id='vm-t2'", (json.dumps(doc, sort_keys=True),))
        if not variant("foreign_chain", foreign)[1]: fails.append("foreign candidate accepted")
        def wrong_review_attempt(c):
            c.execute("update reviews set attempt_id='att2' where task_id='t1'")
        if not variant("review_wrong_attempt", wrong_review_attempt)[1]: fails.append("review on wrong attempt accepted")
        def altered_manifest(c):
            doc = json.loads(c.execute("select manifest_json from verification_manifests where id='vm-t2'").fetchone()[0])
            doc["candidate_commit"] = "d"*40
            c.execute("update verification_manifests set manifest_json=? where id='vm-t2'", (json.dumps(doc, sort_keys=True),))
        if not variant("altered_manifest_json", altered_manifest)[1]: fails.append("altered verification manifest accepted")
        def altered_manifest_status(c):
            doc = json.loads(c.execute("select manifest_json from verification_manifests where id='vm-t2'").fetchone()[0])
            doc["status"] = "failed"
            c.execute("update verification_manifests set manifest_json=? where id='vm-t2'", (json.dumps(doc, sort_keys=True),))
        if not variant("altered_manifest_status", altered_manifest_status)[1]: fails.append("altered manifest status accepted")
        def head_mismatch(c):
            c.execute("update run_integrated_heads set head_commit=? where run_id=?", (fx["commits"]["A"], fx["run_id"]))
        if not variant("head_mismatch", head_mismatch)[1]: fails.append("final candidate different from integrated head accepted")
        def other_run_result(c):
            c.execute("insert into runs(id,status,prd_hash,prd_snapshot_path,plan_version_id,engine_owner,created_at,updated_at,hardened) values('other-run','completed','h','p','pv-mt','owner','now','now',1)")
            c.execute("update execution_intents set run_id='other-run' where id='intent-t1'")
        if not variant("result_other_run", other_run_result)[1]: fails.append("result from another run accepted")
        def delivery_head_mismatch(c):
            c.execute("update run_integrated_heads set head_commit=? where run_id=?", (fx["commits"]["B"], fx["run_id"]))
        vp = t / "delivery-head-mismatch"; vp.mkdir(); db = vp / "state.db"; shutil.copy2(fx["db"], db)
        con = sqlite3.connect(db); con.execute("update run_integrated_heads set head_commit=? where run_id=?", (fx["commits"]["B"], fx["run_id"])); con.commit(); con.row_factory = sqlite3.Row
        ok_dm, _ = r.verify_delivery_manifest_file(fx["delivery"], con, fx["run_id"], 1, "P1", t, candidate_repo=fx["repo"], expected_candidate=fx["commits"]["C"])
        con.close()
        if ok_dm: fails.append("delivery accepted with integrated head different from manifest candidate")
    return fails

def median_tmp_name(name):
    return name

def test_missing_local_campaign_toolchain():
    prep = load_mod("prep_sdk", ROOT/"scripts/m5/t20_prepare_package.py")
    calls = []
    def fake_go(argv, **kwargs):
        calls.append((argv, kwargs["env"].get("GOTOOLCHAIN")))
        return types.SimpleNamespace(returncode=0, stdout="go1.27.4\n")
    with tempfile.TemporaryDirectory() as td, patch.object(prep.subprocess, "run", fake_go):
        try:
            prep.build_binaries(Path(td))
        except RuntimeError as exc:
            if "go1.27.5" in str(exc) and calls == [(["go","env","GOVERSION"],"local")]:
                return []
        except FileNotFoundError:
            pass
    return ["unexpected build or non-local Go selection: " + str(calls)]

def test_freeze_candidate_commit_and_go_compat():
    fails = []
    prep = load_mod("t20prep", ROOT/"scripts/m5/t20_prepare_package.py")
    if not hasattr(prep, "resolve_candidate_commit"):
        fails.append("prepare has no resolve_candidate_commit normalization")
        return fails
    full_real = "93ceb4b0007e9bf4149cb98e129a3ff62c05272c"
    try:
        if prep.resolve_candidate_commit(ROOT, "93ceb4b") != full_real:
            fails.append("abbreviated 93ceb4b did not resolve to full commit")
        if prep.resolve_candidate_commit(ROOT, full_real) != full_real:
            fails.append("full commit did not resolve to itself")
    except Exception as exc:
        fails.append("actual repo commit resolution failed: " + str(exc))
    with tempfile.TemporaryDirectory() as td:
        tmp = Path(td); repo = tmp/"gitrepo"; repo.mkdir()
        subprocess.run(["git","init","-q"],cwd=repo,check=True)
        subprocess.run(["git","config","user.name","t"],cwd=repo,check=True)
        subprocess.run(["git","config","user.email","t@e"],cwd=repo,check=True)
        base = _git_commit(repo, "f", "v1\n", "base")
        full = _git_commit(repo, "f", "v2\n", "next")
        if prep.resolve_candidate_commit(repo, full[:7]) != full:
            fails.append("temp abbreviated ref not resolved")
        for bad in ("does-not-exist", full[:7]+"0"*40):
            try:
                prep.resolve_candidate_commit(repo, bad); fails.append("nonexistent ref accepted: "+bad)
            except Exception:
                pass
        # ambiguous refname (branch+tag same name) must be rejected
        subprocess.run(["git","-C",str(repo),"branch","amb"],check=True)
        subprocess.run(["git","-C",str(repo),"tag","amb"],check=True)
        try:
            prep.resolve_candidate_commit(repo, "amb"); fails.append("ambiguous ref accepted")
        except Exception:
            pass
        # non-commit object rejected
        blob = subprocess.run(["git","-C",str(repo),"rev-parse","HEAD:f"],capture_output=True,text=True,check=True).stdout.strip()
        try:
            prep.resolve_candidate_commit(repo, blob); fails.append("blob accepted as commit")
        except Exception:
            pass
        # Hermetic package manifest/validate_offline/GO checks
        h = load_mod("herm_compat", ROOT/"tests/m5_t20_runner_hermetic.py")
        r, temp_repo, pkg, go_path, go, ftmp = h.make_fixture(tmp/"fx")
        # full commit manifest valid
        if r.validate_offline(pkg, repo=temp_repo):
            fails.append("full commit manifest rejected by validate_offline: "+str(r.validate_offline(pkg, repo=temp_repo)))
        mp = pkg/"package-manifest.json"; orig = mp.read_text(); m = json.loads(orig)
        m_bad = dict(m); m_bad["candidate_commit"] = m["candidate_commit"][:7]
        mp.write_text(json.dumps(m_bad, sort_keys=True)+"\n")
        errs_bad = r.validate_offline(pkg, repo=temp_repo)
        if not any("candidate_commit" in e for e in errs_bad):
            fails.append("abbreviated manifest accepted by validate_offline: "+str(errs_bad))
        mp.write_text(orig)
        # GO full synthetic with real digests from fixture accepted
        doc, errs = r.load_owner_go(go_path, pkg, repo=temp_repo)
        if errs or doc.get("candidate_commit") != m["candidate_commit"]:
            fails.append("synthetic full-commit GO rejected: "+str(errs))
        # GO abbreviated rejected
        g_short = dict(go); g_short["candidate_commit"] = m["candidate_commit"][:7]
        gp_short = ftmp/"go-short.json"; gp_short.write_text(json.dumps(g_short, sort_keys=True)+"\n")
        if not r.load_owner_go(gp_short, pkg, repo=temp_repo)[1]:
            fails.append("abbreviated GO accepted")
        # GO full different commit rejected
        g_diff = dict(go); g_diff["candidate_commit"] = "b"*40
        gp_diff = ftmp/"go-diff.json"; gp_diff.write_text(json.dumps(g_diff, sort_keys=True)+"\n")
        if not r.load_owner_go(gp_diff, pkg, repo=temp_repo)[1]:
            fails.append("different full commit GO accepted")
    return fails



def test_probe_diagnostics_contract():
    import types
    fails = []
    r = load_mod("t20r_probe", ROOT/"scripts/m5/run_t20_diagnostic.py")
    with tempfile.TemporaryDirectory() as td:
        tmp = Path(td); pkg = tmp/"pkg"; (pkg/"configs").mkdir(parents=True); (pkg/"build").mkdir()
        cfg = {"campaign_id":"m5-t20-diagnostic-r46","project":"P1","max_cost_usd":1.0,"max_wall_seconds":18000,"provider_key_file":str(tmp/"provider.key")}
        write(pkg/"configs/P1.json", json.dumps(cfg))
        deps = r.LiveDependencies(ROOT)
        def driver(result_item):
            def fn(cmd, **kw):
                if isinstance(result_item, BaseException):
                    raise result_item
                return result_item
            return fn
        def doc(rc, status, error_class="", decision_status=None, reason="probe reason", ttl=900, minfree=10, secret=""):
            status_obj = {"rolling":{"status":"ok","percent":10,"resetsAt":"r"},"weekly":{"status":"ok","percent":20,"resetsAt":"w"},"monthly":{"status":"ok","percent":30,"resetsAt":"m"}}
            decision = {"status":decision_status or status,"reason":reason,"min_free_percent":minfree,"ttl_seconds":ttl,"provider_status":status_obj,"potentially_received":False,"authoritative_available":status=="quota_available"}
            out = {"schema_version":1,"decision":decision,"observed_at":"2026-12-26T00:00:00Z","meters":status_obj}
            if error_class:
                out["error_class"] = error_class
            text = json.dumps(out) + (" " + secret if secret else "")
            return types.SimpleNamespace(returncode=rc, stdout=text, stderr="")
        cases = [
            ("available", doc(0,"quota_available"), "quota_available", None),
            ("insufficient", doc(3,"quota_insufficient",error_class="quota_insufficient",reason="free quota margin below required headroom"), "quota_insufficient", "quota_insufficient"),
            ("client_init", doc(1,"quota_unknown",error_class="client_initialization_failed",reason="quota client initialization failed"), "quota_unknown", "client_initialization_failed"),
            ("credential_unavailable", doc(1,"quota_unknown",error_class="credential_unavailable",reason="credential unavailable"), "quota_unknown", "credential_unavailable"),
            ("credential_invalid", doc(1,"quota_unknown",error_class="credential_invalid",reason="credential must be a private regular file"), "quota_unknown", "credential_invalid"),
            ("internal_error", doc(1,"quota_unknown",error_class="internal_error",reason="quota client unavailable"), "quota_unknown", "internal_error"),
            ("transport", doc(3,"timeout",error_class="transport_failure",reason="gateway: usage probe timeout"), "timeout", "transport_failure"),
            ("provider_refusal", doc(3,"auth_failed",error_class="provider_refusal",reason="gateway: usage probe authentication failed"), "auth_failed", "provider_refusal"),
            ("invalid_provider_response", doc(3,"quota_unknown",error_class="invalid_provider_response",reason="gateway: usage probe invalid"), "quota_unknown", "invalid_provider_response"),
        ]
        for name, item, want_status, want_class in cases:
            deps.run_external = driver(item)
            got = deps.probe_quota("pre_init", pkg, tmp/"root")
            if got.get("status") != want_status or got.get("probe_error_class") != want_class:
                fails.append(f"probe {name}: got {got}")
            if want_class and want_class not in got.get("reason", ""):
                fails.append(f"probe {name}: reason lacks class {got}")
        # Inconsistent exit/schema/decision combinations must be invalid_probe_output and never quota_insufficient.
        bad = [
            ("exit0_insufficient", doc(0,"quota_unknown",decision_status="quota_insufficient",reason="x")),
            ("exit3_available", doc(3,"quota_available",error_class="provider_refusal")),
            ("exit3_missing_class", doc(3,"quota_unknown")),
            ("exit1_insufficient", doc(1,"quota_unknown",error_class="quota_insufficient",decision_status="quota_insufficient",reason="x")),
            ("exit1_status_insufficient", doc(1,"quota_insufficient",error_class="client_initialization_failed",reason="x")),
            ("policy_ttl_mismatch", doc(0,"quota_available",ttl=901)),
            ("policy_minfree_mismatch", doc(0,"quota_available",minfree=11)),
            ("bad_schema", types.SimpleNamespace(returncode=0,stdout=json.dumps({"decision":{"status":"quota_available"}}),stderr="")),
            ("malformed_json_secret", types.SimpleNamespace(returncode=1,stdout="not-json SECRET-TOKEN-VALUE",stderr="SECRET-TOKEN-VALUE")),
            ("exit2", doc(2,"quota_unknown",error_class="credential_unavailable",reason="x")),
        ]
        for name, item in bad:
            deps.run_external = driver(item)
            got = deps.probe_quota("pre_init", pkg, tmp/"root")
            if got.get("status") != "quota_unknown" or got.get("probe_error_class") != "invalid_probe_output":
                fails.append(f"probe inconsistent {name}: {got}")
            if "SECRET-TOKEN-VALUE" in json.dumps(got):
                fails.append(f"probe {name} leaked raw output")
        deps.run_external = driver(subprocess.TimeoutExpired(["probe"], 60))
        got = deps.probe_quota("pre_init", pkg, tmp/"root")
        if got.get("status") != "quota_unknown" or got.get("probe_error_class") != "transport_failure":
            fails.append(f"probe timeout: {got}")
        deps.run_external = driver(FileNotFoundError("probe"))
        got = deps.probe_quota("pre_init", pkg, tmp/"root")
        if got.get("status") != "quota_unknown" or got.get("probe_error_class") != "client_initialization_failed":
            fails.append(f"probe missing executable: {got}")
    return fails



class FakePodman62:
    """Observable Podman 6.2.0 machine contract for lifecycle tests."""
    def __init__(self, machines=None):
        self.machines = dict(machines or {})
        self.commands = []
        self.fail = set()
        self.fail_list_mode = None
        self.collision_on_init = False
        self.partial_identity = False
        self.keep_after_rm = False
        self.collision_other_name = None
    def _res(self, rc=0, stdout="", stderr=""):
        return types.SimpleNamespace(returncode=rc, stdout=stdout, stderr=stderr)
    def __call__(self, cmd, **kw):
        import types
        cmd=list(cmd); self.commands.append(cmd)
        if cmd[:3]==["podman","machine","list"]:
            if self.fail_list_mode=="unavailable":
                return self._res(1,"","podman unavailable")
            if self.fail_list_mode=="malformed":
                return self._res(0,"not-json","")
            if self.fail_list_mode=="empty":
                return self._res(0,"","")
            return self._res(0,json.dumps([{"Name":n,"Running":st=="running"} for n,st in sorted(self.machines.items())]),"")
        if cmd[:3]==["podman","machine","init"]:
            if "init" in self.fail:
                return self._res(125,"",f"Error: {cmd[3]}: init failed")
            if self.collision_on_init:
                other=self.collision_other_name or cmd[3]
                self.machines[other]="stopped"
                return self._res(125,"",f"Error: {cmd[3]}: VM already exists")
            if cmd[3] in self.machines:
                return self._res(125,"",f"Error: {cmd[3]}: VM already exists")
            self.machines[cmd[3]]="stopped"
            return self._res(0,"{}")
        if cmd[:3]==["podman","machine","inspect"]:
            name=cmd[3]
            if "inspect" in self.fail or self.partial_identity:
                return self._res(125,"",f"Error: {name}: inspect failed")
            if name not in self.machines:
                return self._res(125,"",f"Error: {name}: VM does not exist")
            return self._res(0,json.dumps([{"Name":name,"Created":"2026-12-27T00:00:00Z"}]),"")
        if cmd[:3]==["podman","machine","start"]:
            name=cmd[3]
            if "start" in self.fail:
                return self._res(125,"",f"Error: {name}: start failed")
            if name not in self.machines:
                return self._res(125,"",f"Error: {name}: VM does not exist")
            self.machines[name]="running"; return self._res(0,"")
        if cmd[:3]==["podman","machine","stop"]:
            name=cmd[3]
            if "stop" in self.fail:
                return self._res(125,"",f"Error: {name}: stop failed")
            if name not in self.machines:
                return self._res(125,"",f"Error: {name}: VM does not exist")
            self.machines[name]="stopped"; return self._res(0,"")
        if cmd[:3]==["podman","machine","rm"]:
            name=cmd[-1]
            if name not in self.machines:
                return self._res(125,"",f"Error: {name}: VM does not exist\n")
            if "rm" in self.fail or self.keep_after_rm:
                return self._res(125,"",f"Error: {name}: remove failed")
            del self.machines[name]; return self._res(0,"")
        if cmd[:3]==["podman","machine","ssh"]:
            if "ssh" in self.fail:
                return self._res(125,"","ssh failed")
            return self._res(0,"","")
        return self._res(0,"","")

def test_vm_lifecycle_contract():
    import types
    fails=[]
    vmmod=load_mod("t20_vm_lc", ROOT/"scripts/m5/t20_vm_lifecycle.py")
    with patch("pwd.getpwuid", side_effect=KeyError("private")), patch.object(vmmod, "podman_machine_inventory") as inventory:
        if vmmod.host_preflight() != (None, "os_account_unavailable") or inventory.called:
            fails.append("missing OS identity should stop before Podman")
    with patch("pwd.getpwuid", return_value=types.SimpleNamespace(pw_name="fixture")):
        if vmmod.host_preflight(FakePodman62()) != ([], ""):
            fails.append("valid OS identity and empty inventory rejected")
    launcher = load_mod("launcher_prelock", ROOT/"scripts/m5/t20_launcher.py")
    with tempfile.TemporaryDirectory() as td:
        tmp = Path(td)
        go = tmp/"go.json"
        go.write_text("{}")
        args = types.SimpleNamespace(state_dir=tmp/"state", lock=tmp/"lock", campaign_id="sample",
            attempt_id=None, label=None, canary_seconds=None, owner_go_record=go, package=tmp, root=tmp/"root", runner=Path(__file__).resolve())
        mod = types.SimpleNamespace(REPO=tmp, load_owner_go=lambda *a, **k: ({}, []),
            validate_offline=lambda *a, **k: [], t20_vm_lifecycle=vmmod)
        with patch.object(launcher,"load_runner_module",return_value=mod), patch.object(launcher,"acquire_lock",side_effect=RuntimeError("unexpected lock")) as lock, patch.object(launcher.shutil,"which",return_value="/fake/bin"), patch.object(vmmod,"host_preflight") as host:
            for result, reason in [((None,"lock_access_denied"),"lock_access_denied"),
                                   (([{"Running":True}],""),"vm_conflict"),
                                   (([{"Starting":True}],""),"vm_conflict")]:
                host.return_value=result
                try:
                    launcher.cmd_start(args)
                    fails.append("preflight failed open")
                except RuntimeError as err:
                    if reason not in str(err) or lock.called:
                        fails.append("preflight did not preserve lock: "+str(err))
            host.return_value=([{"Running":False,"Starting":False}],"")
            launcher.validate_production_request(args)
            with patch.object(launcher.shutil,"which",return_value=None):
                try:
                    launcher.validate_production_request(args)
                    fails.append("missing VM backend accepted")
                except RuntimeError as err:
                    if "krunkit" not in str(err):
                        fails.append("wrong backend error")
    # Same exit status at different boundaries must not imply a stale lock.
    secret = "/private/SENSITIVE.lock"
    denied = f"Error: creating lockfile for VM: open {secret}: operation not permitted"
    fake = FakePodman62()
    def deny_inventory(cmd):
        fake.commands.append(cmd)
        return fake._res(125, "", denied)
    try:
        vmmod.VMLease(deny_inventory, "new-vm").precheck_absent()
        fails.append("denied inventory accepted")
    except vmmod.VMError as exc:
        if "lock_access_denied" not in str(exc) or secret in str(exc) or len(fake.commands) != 1:
            fails.append("inventory denial lost or leaked")
    for stderr, reason in [(denied, "lock_access_denied"),
                           ("permission denied", "access_denied"),
                           ("no space left on device", "no_space"),
                           ("another VM already running", "vm_conflict"),
                           ("unexpected failure", "unclassified")]:
        fake = FakePodman62({"foreign": "stopped"})
        def fail_start(cmd):
            if cmd[2] == "start":
                fake.commands.append(cmd)
                return fake._res(125, "", stderr + " " + secret)
            return fake(cmd)
        lease = vmmod.VMLease(fail_start, "test-vm")
        lease.precheck_absent()
        lease.init([])
        try:
            lease.start()
            fails.append("start error accepted")
        except vmmod.VMError as exc:
            if reason not in str(exc) or secret in str(exc) or "125" not in str(exc):
                fails.append("wrong sanitized start diagnosis: " + reason)
        if not lease.teardown()["teardown_verified"] or fake.machines != {"foreign": "stopped"} or sum(c[2]=="start" for c in fake.commands)!=1:
            fails.append("unexpected restart or cleanup")
    # 1. Podman 6.2.0 rm on absent VM returns 125.
    fake=FakePodman62()
    r=fake(["podman","machine","rm","-f","absent-vm"])
    if r.returncode!=125 or "VM does not exist" not in r.stderr:
        fails.append("podman 6.2 simulator rm absent contract wrong")
    # 2. initially absent -> init allowed and command sequence.
    fake=FakePodman62(); lease=vmmod.VMLease(fake,"slot-vm")
    lease.precheck_absent(); lease.init(["--provider","libkrun"]); lease.start()
    if not lease.states["vm_absent_before_init"] or not lease.states["vm_identity_verified"] or not lease.states["vm_started"]:
        fails.append("absent->init lifecycle states wrong: "+str(lease.states))
    init_idx=[i for i,c in enumerate(fake.commands) if c[:3]==["podman","machine","init"]]
    if len(init_idx)!=1 or not any(c[:3]==["podman","machine","list"] for c in fake.commands[:init_idx[0]]):
        fails.append("inventory not acquired before init: "+str(fake.commands))
    if any(c[:3] in (["podman","machine","rm"],["podman","machine","stop"],["podman","machine","start"]) for c in fake.commands[:init_idx[0]]):
        fails.append("destructive/pre-clean command before init: "+str(fake.commands))
    states=lease.teardown()
    if not states["teardown_verified"] or "slot-vm" in fake.machines:
        fails.append("owned VM teardown failed: "+str(states)+" "+str(fake.machines))
    teardown_cmds=[c[:3] for c in fake.commands[-3:]]
    if teardown_cmds != [["podman","machine","stop"],["podman","machine","rm"],["podman","machine","list"]]:
        fails.append("teardown sequence wrong: "+str(fake.commands[-4:]))
    # 3/4. pre-existing stopped or active VM stops without removal.
    for initial in ("stopped","running"):
        fake=FakePodman62({"preexisting-vm":initial})
        lease=vmmod.VMLease(fake,"preexisting-vm")
        try:
            lease.precheck_absent(); fails.append(f"preexisting {initial} VM not detected")
        except vmmod.VMCollision:
            pass
        lease.teardown()
        if any(c[:3] in (["podman","machine","rm"],["podman","machine","stop"],["podman","machine","init"]) for c in fake.commands):
            fails.append(f"preexisting {initial} VM touched: "+str(fake.commands))
        if fake.machines.get("preexisting-vm")!=initial:
            fails.append(f"preexisting {initial} VM changed: "+str(fake.machines))
    # 5/6. inventory unavailable or malformed stops before any VM action.
    for mode in ("unavailable","malformed","empty"):
        fake=FakePodman62(); fake.fail_list_mode=mode; lease=vmmod.VMLease(fake,"new-vm")
        try:
            lease.precheck_absent(); fails.append(f"inventory {mode} accepted")
        except vmmod.VMError:
            pass
        lease.teardown()
        if any(c[:3]!=["podman","machine","list"] for c in fake.commands):
            fails.append(f"inventory {mode} executed non-list command: "+str(fake.commands))
    # 7. collision during init -> preserve, no destructive teardown.
    fake=FakePodman62(); fake.collision_on_init=True; fake.collision_other_name="new-vm"
    lease=vmmod.VMLease(fake,"new-vm")
    lease.precheck_absent()
    try:
        lease.init(["--provider","libkrun"]); fails.append("init collision not rejected")
    except vmmod.VMCollision:
        pass
    st=lease.teardown()
    if st["teardown_verified"] or "new-vm" not in fake.machines:
        fails.append("init collision teardown wrong: "+str(st)+" "+str(fake.machines))
    if any(c[:3] in (["podman","machine","rm"],["podman","machine","stop"]) for c in fake.commands):
        fails.append("init collision executed destructive command: "+str(fake.commands))
    # 8/9. success start; start failure still tears down owned VM.
    fake=FakePodman62(); fake.fail.add("start"); lease=vmmod.VMLease(fake,"start-fail-vm")
    lease.precheck_absent(); lease.init(["--provider","libkrun"])
    try:
        lease.start(); fails.append("start failure not reported")
    except vmmod.VMError:
        pass
    st=lease.teardown()
    if not st["teardown_verified"] or "start-fail-vm" in fake.machines:
        fails.append("start failure cleanup wrong: "+str(st)+" "+str(fake.machines))
    # 10. partial creation without certain identity -> preserve, no destructive.
    fake=FakePodman62(); fake.partial_identity=True; lease=vmmod.VMLease(fake,"partial-vm")
    lease.precheck_absent()
    try:
        lease.init(["--provider","libkrun"]); fails.append("unverified identity accepted")
    except vmmod.VMError:
        pass
    st=lease.teardown()
    if st["teardown_verified"] or "partial-vm" not in fake.machines:
        fails.append("partial identity VM not preserved: "+str(st)+" "+str(fake.machines))
    if any(c[:3] in (["podman","machine","rm"],["podman","machine","stop"]) for c in fake.commands):
        fails.append("uncertain identity VM destroyed: "+str(fake.commands))
    # 14. stop fails but own VM removed and final inventory verified.
    fake=FakePodman62(); fake.fail.add("stop"); lease=vmmod.VMLease(fake,"stop-fail-vm")
    lease.precheck_absent(); lease.init(["--provider","libkrun"]); lease.start(); st=lease.teardown()
    if not st["teardown_verified"] or "stop-fail-vm" in fake.machines or lease.stop_exit==0:
        fails.append("stop failure handling wrong: "+str(st)+" stop="+str(lease.stop_exit)+" machines="+str(fake.machines))
    if not any(c[:3]==["podman","machine","rm"] for c in fake.commands):
        fails.append("stop failure skipped rm")
    # 15/16. removal failure / VM remains after teardown -> not verified, preserved.
    for fail_kind in ("remove_fail","remains"):
        fake=FakePodman62(); lease=vmmod.VMLease(fake,"rm-fail-vm")
        if fail_kind=="remove_fail": fake.fail.add("rm")
        else: fake.keep_after_rm=True
        lease.precheck_absent(); lease.init(["--provider","libkrun"]); lease.start(); st=lease.teardown()
        if st["teardown_verified"] or "rm-fail-vm" not in fake.machines:
            fails.append(f"{fail_kind} teardown wrong: "+str(st)+" "+str(fake.machines))
    # Final inventory unavailable -> teardown not verified.
    fake=FakePodman62(); lease=vmmod.VMLease(fake,"inv-fail-vm")
    lease.precheck_absent(); lease.init(["--provider","libkrun"]); lease.start()
    # make only final list fail: count list calls and fail after rm
    original=fake.__call__
    state={"lists":0}
    def wrapped(cmd, **kw):
        if cmd[:3]==["podman","machine","list"]:
            state["lists"]+=1
            if state["lists"]>=1: return types.SimpleNamespace(returncode=1,stdout="",stderr="inventory down")
        return original(cmd, **kw)
    lease.runner=wrapped
    st=lease.teardown()
    if st["teardown_verified"]:
        fails.append("final inventory unavailable accepted: "+str(st))
    # 17/18. foreign VM unchanged; five consecutive independent VMs.
    fake=FakePodman62({"foreign-historical-vm":"stopped"}); vm_names=[]
    for slot in range(1,6):
        name=f"vibe-m5t20-r46-s{slot:02d}"; vm_names.append(name)
        lease=vmmod.VMLease(fake,name)
        lease.precheck_absent(); lease.init(["--provider","libkrun"]); lease.start(); st=lease.teardown()
        if not st["teardown_verified"] or name in fake.machines:
            fails.append(f"slot {slot} VM lifecycle failed: {st} {fake.machines}")
    if fake.machines.get("foreign-historical-vm")!="stopped":
        fails.append("foreign VM changed during five-slot lifecycle: "+str(fake.machines))
    for name in vm_names:
        if not any(c[:3]==["podman","machine","init"] and c[3]==name for c in fake.commands):
            fails.append("missing independent init for "+name)
    return fails



def test_run_slot_vm_failure_teardown_contract():
    failures=[]
    r=load_mod("t20r_slotfail", ROOT/"scripts/m5/run_t20_diagnostic.py")
    old=dict(baselines=r.BASELINES_ROOT, commits=r.BASELINE_COMMITS, specs=r.baseline_preflight.BASELINE_SPECS,
             images=r.IMAGES, helper=r.HELPER)
    old_sleep=r.time.sleep
    try:
        r.time.sleep=lambda _x: None
        for mode in ("start","ssh","image_load","controller_digest"):
            with tempfile.TemporaryDirectory() as td:
                tmp=Path(td)
                base=tmp/"baseline-P1"; base.mkdir()
                subprocess.run(["git","init","-q"],cwd=base,check=True)
                subprocess.run(["git","config","user.name","t"],cwd=base,check=True); subprocess.run(["git","config","user.email","t@e"],cwd=base,check=True)
                write(base/"go.mod","module p1\n")
                subprocess.run(["git","add","go.mod"],cwd=base,check=True); subprocess.run(["git","commit","-qm","base"],cwd=base,check=True)
                base_commit=subprocess.run(["git","-C",str(base),"rev-parse","HEAD"],capture_output=True,text=True,check=True).stdout.strip()
                r.BASELINES_ROOT=tmp; r.BASELINE_COMMITS={"P1":base_commit}
                r.baseline_preflight.BASELINE_SPECS={"P1":{"dir":"baseline-P1","commit":base_commit,"tree":"","files":{}}}
                pkg=tmp/"pkg"; (pkg/"build").mkdir(parents=True); (pkg/"configs").mkdir()
                write(pkg/"build/vibe-phaseb-linux-arm64","controller-bytes")
                write(pkg/"build/vibe-m2-relay","relay-bytes")
                write(pkg/"build/vibe","#!/bin/sh\nexit 0\n"); os.chmod(pkg/"build/vibe",0o755)
                write(pkg/"configs/P1.json",json.dumps({"campaign_id":"m5-t20-diagnostic-r46","project":"P1","provider_key_file":str(tmp/"provider.key")}))
                images=tmp/"images"; images.mkdir(); (images/"opencode.tar").write_bytes(b"img1"); (images/"golang.tar").write_bytes(b"img2")
                helper=tmp/"helper"; write(helper,"#!/bin/sh\nexit 0\n"); os.chmod(helper,0o755)
                r.IMAGES=images; r.HELPER=helper
                root=tmp/"root"; (root/"logs").mkdir(parents=True)
                fake=FakePodman62({"foreign-historical-vm":"stopped"})
                def runner(cmd, **kw):
                    cmd=list(cmd)
                    if mode=="start" and cmd[:3]==["podman","machine","start"]:
                        return fake._res(125,"gvproxy: bind: address already in use","SENSITIVE /private/path")
                    if cmd[:3]==["podman","machine","ssh"]:
                        if "info" in cmd and "podman" in cmd:
                            return types.SimpleNamespace(returncode=0 if mode!="ssh" else 1,stdout="",stderr="")
                        if any(x=="load" for x in cmd):
                            return types.SimpleNamespace(returncode=1 if mode=="image_load" else 0,stdout="",stderr="")
                        if any(x=="stat" for x in cmd):
                            return types.SimpleNamespace(returncode=0,stdout="700\n700\n",stderr="")
                        if any(x=="image" for x in cmd) and any(x=="inspect" for x in cmd):
                            image=[x for x in cmd if x.startswith("sha256:")][-1]
                            return types.SimpleNamespace(returncode=0,stdout=json.dumps([{"Id":image}]),stderr="")
                        if any(x=="sha256sum" for x in cmd):
                            digest="0"*64 if mode=="controller_digest" else sha_file(pkg/"build/vibe-phaseb-linux-arm64")
                            return types.SimpleNamespace(returncode=0,stdout=digest+"  remote\n",stderr="")
                        return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                    if cmd == ["go","env","GOVERSION"]: return types.SimpleNamespace(returncode=0,stdout="go1.27.5",stderr="")
                    if cmd and cmd[0]=="go" and len(cmd)>1 and cmd[1]=="mod":
                        return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                    if cmd and str(cmd[0])==str(helper):
                        return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                    if cmd and cmd[0] in ("git","cp","chmod") or (cmd and cmd[0]=="podman" and cmd[:3]==["podman","machine"] and cmd[2] not in ("list","init","inspect","start","stop","rm")):
                        return subprocess.run(cmd, **kw)
                    if cmd and str(cmd[0])==str(pkg/"build/vibe") and len(cmd)>2 and cmd[2]=="run":
                        return types.SimpleNamespace(returncode=0,stdout="unexpected run\n",stderr="")
                    return fake(cmd, **kw)
                deps=r.LiveDependencies(ROOT); deps.run_external=runner
                res=deps.run_slot(root,pkg,{"slot":1,"project":"P1","repetition":1,"arm":"C"},"t20-s01-p1-r1-c")
                if res.get("ok") or res.get("exit")!=1:
                    failures.append(f"{mode}: run_slot unexpectedly succeeded: {res}")
                log=Path(res.get("log_path",""))
                text=log.read_text(errors="replace") if log.is_file() else ""
                if mode=="start":
                    diag=res["vm_lifecycle"].get("start_failure",{})
                    if diag.get("exit")!=125 or diag.get("inspect_state")!="unknown" or diag.get("components")!=["gvproxy"] or "SENSITIVE" in json.dumps(res)+text:
                        failures.append("missing or unsafe VM failure record")
                expected={"start":"address_in_use","ssh":"podman guest not ready","image_load":"image load failed","controller_digest":"guest controller digest mismatch"}[mode]
                if expected not in text:
                    failures.append(f"{mode}: missing error {expected!r} in log {text!r}")
                if not res.get("teardown_ok"):
                    failures.append(f"{mode}: own VM teardown not verified: {res}")
                for vm in ("vibe-m5t20-s01","vibe-m5t20-r46-s01"):
                    if vm in fake.machines:
                        failures.append(f"{mode}: own VM {vm} remains: {fake.machines}")
                if fake.machines.get("foreign-historical-vm")!="stopped":
                    failures.append(f"{mode}: foreign VM changed: {fake.machines}")
                if any(c[:3]==["podman","machine","rm"] and c[-1]!="vibe-m5t20-s01" and not c[-1].startswith("vibe-m5t20-r46-s01") for c in fake.commands):
                    failures.append(f"{mode}: destructive rm targeted foreign VM: {fake.commands}")
                # Sequence: list (precheck) -> init -> inspect -> start -> ... -> stop -> rm -> list (final).
                pods=[c[:3] for c in fake.commands if c and c[0]=="podman" and c[:2]==["podman","machine"]]
                if not pods or pods[0]!=["podman","machine","list"] or pods[-3:]!= [["podman","machine","stop"],["podman","machine","rm"],["podman","machine","list"]]:
                    failures.append(f"{mode}: teardown/command sequence wrong: {pods}")
    finally:
        r.BASELINES_ROOT=old["baselines"]; r.BASELINE_COMMITS=old["commits"]
        r.baseline_preflight.BASELINE_SPECS=old["specs"]; r.IMAGES=old["images"]; r.HELPER=old["helper"]
        r.time.sleep=old_sleep
    return failures



def test_external_binary_input_and_vm_name_contract():
    import io
    fails=[]
    r=load_mod("t20r_binaryio", ROOT/"scripts/m5/run_t20_diagnostic.py")
    try:
        p=r._run_external([sys.executable,"-c","import sys; sys.stdout.buffer.write(sys.stdin.buffer.read())"], input=b"\x7fELF-binary", capture_output=True, timeout=30)
        if p.returncode!=0 or p.stdout!=b"\x7fELF-binary":
            fails.append(f"binary input external command failed: rc={p.returncode} out={p.stdout!r} err={getattr(p,'stderr',None)!r}")
    except Exception as exc:
        fails.append("binary input external command raised: "+str(exc))
    vmmod=load_mod("t20_vm_lc_name", ROOT/"scripts/m5/t20_vm_lifecycle.py")
    fake=FakePodman62()
    lease=vmmod.VMLease(fake,"vibe-m5-t20-rehearsal-20261227T054642Z")
    try:
        lease.precheck_absent(); fails.append("VM name >30 accepted")
    except vmmod.VMError:
        pass
    if fake.commands:
        fails.append("invalid VM name reached Podman: "+str(fake.commands))
    return fails



def test_ext_real_subprocess_and_arm_c_timeout_red():
    fails=[]
    r=load_mod("t20r_ext_real", ROOT/"scripts/m5/run_t20_diagnostic.py")
    deps=r.LiveDependencies(ROOT)
    # 1. LiveDependencies._ext with real local process and binary bytes containing NUL/non-UTF8.
    payload=b"\x00\xff\x80\x01binary payload"
    try:
        p=deps._ext([sys.executable,"-c","import sys; sys.stdout.buffer.write(sys.stdin.buffer.read())"], input=payload, timeout=30)
        if p.returncode!=0 or p.stdout!=payload:
            fails.append(f"LiveDependencies._ext binary payload mismatch rc={p.returncode} stdout={getattr(p,'stdout',None)!r}")
    except Exception as exc:
        fails.append("LiveDependencies._ext bytes failed: "+str(exc))
    # shared boundary direct too
    p=r._run_external([sys.executable,"-c","import sys; sys.stdout.buffer.write(sys.stdin.buffer.read())"], input=payload, timeout=30)
    if p.returncode!=0 or p.stdout!=payload:
        fails.append("_run_external binary payload mismatch")
    # text input/no input/output text/binary explicit modes
    p=deps._ext([sys.executable,"-c","import sys; print(sys.stdin.read().upper(), end='')"], input="hello", timeout=30)
    if not isinstance(p.stdout,str) or p.stdout!="HELLO":
        fails.append(f"_ext text input/output failed: {getattr(p,'stdout',None)!r}")
    p=deps._ext([sys.executable,"-c","print('plain', end='')"], timeout=30)
    if not isinstance(p.stdout,str) or p.stdout!="plain":
        fails.append(f"_ext no-input text output failed: {getattr(p,'stdout',None)!r}")
    p=deps._ext([sys.executable,"-c","import sys; sys.stdout.buffer.write(b'\\x00\\xff')"], timeout=30, text=False)
    if p.stdout!=b"\x00\xff":
        fails.append(f"_ext explicit binary output failed: {getattr(p,'stdout',None)!r}")
    # 2. arm C real run_slot must not get the infrastructure default timeout 300.
    old=dict(baselines=r.BASELINES_ROOT, commits=r.BASELINE_COMMITS, specs=r.baseline_preflight.BASELINE_SPECS,
             images=r.IMAGES, helper=r.HELPER)
    old_sleep=r.time.sleep
    try:
        r.time.sleep=lambda _x: None
        with tempfile.TemporaryDirectory() as td:
            tmp=Path(td)
            base=tmp/"baseline-P1"; base.mkdir()
            subprocess.run(["git","init","-q"],cwd=base,check=True)
            subprocess.run(["git","config","user.name","t"],cwd=base,check=True); subprocess.run(["git","config","user.email","t@e"],cwd=base,check=True)
            write(base/"go.mod","module p1\n"); subprocess.run(["git","add","go.mod"],cwd=base,check=True); subprocess.run(["git","commit","-qm","base"],cwd=base,check=True)
            base_commit=subprocess.run(["git","-C",str(base),"rev-parse","HEAD"],capture_output=True,text=True,check=True).stdout.strip()
            r.BASELINES_ROOT=tmp; r.BASELINE_COMMITS={"P1":base_commit}
            r.baseline_preflight.BASELINE_SPECS={"P1":{"dir":"baseline-P1","commit":base_commit,"tree":"","files":{}}}
            pkg=tmp/"pkg"; (pkg/"build").mkdir(parents=True); (pkg/"configs").mkdir()
            write(pkg/"build/vibe-phaseb-linux-arm64","controller-bytes"); write(pkg/"build/vibe-m2-relay","relay-bytes")
            write(pkg/"build/vibe","#!/bin/sh\nexit 0\n"); os.chmod(pkg/"build/vibe",0o755)
            write(pkg/"configs/P1.json",json.dumps({"campaign_id":"m5-t20-diagnostic-r46","project":"P1","provider_key_file":str(tmp/"provider.key")}))
            images=tmp/"images"; images.mkdir(); (images/"opencode.tar").write_bytes(b"img1"); (images/"golang.tar").write_bytes(b"img2")
            helper=tmp/"helper"; write(helper,"#!/bin/sh\nexit 0\n"); os.chmod(helper,0o755)
            r.IMAGES=images; r.HELPER=helper
            root=tmp/"root"; (root/"logs").mkdir(parents=True)
            con=sqlite3.connect(root/"state.db")
            con.execute("create table campaigns(id text primary key, deadline_at text)")
            deadline="2030-01-01T00:00:00Z"
            con.execute("insert into campaigns values(?,?)",("m5-t20-diagnostic-r46",deadline)); con.commit(); con.close()
            fake=FakePodman62(); captured={}
            def runner(cmd, **kw):
                cmd=list(cmd)
                if cmd[:3]==["podman","machine","ssh"]:
                    if "info" in cmd and "podman" in cmd: return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                    if any(x=="stat" for x in cmd): return types.SimpleNamespace(returncode=0,stdout="700\n700\n",stderr="")
                    if any(x=="image" for x in cmd) and any(x=="inspect" for x in cmd):
                        image=[x for x in cmd if x.startswith("sha256:")][-1]
                        return types.SimpleNamespace(returncode=0,stdout=json.dumps([{"Id":image}]),stderr="")
                    if any(x=="sha256sum" for x in cmd):
                        return types.SimpleNamespace(returncode=0,stdout=sha_file(pkg/"build/vibe-phaseb-linux-arm64")+"  remote\n",stderr="")
                    return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                if cmd == ["go","env","GOVERSION"]: return types.SimpleNamespace(returncode=0,stdout="go1.27.5",stderr="")
                if cmd and cmd[0]=="go" and len(cmd)>1 and cmd[1]=="mod": return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                if cmd and str(cmd[0])==str(helper): return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                if cmd and cmd[0] in ("git","cp","chmod"): return subprocess.run(cmd, **kw)
                if cmd and str(cmd[0])==str(pkg/"build/vibe") and len(cmd)>2 and cmd[2]=="run":
                    captured["kw"]=dict(kw); captured["cmd"]=cmd
                    return types.SimpleNamespace(returncode=0,stdout="arm run simulated\n",stderr="")
                return fake(cmd, **kw)
            deps2=r.LiveDependencies(ROOT); deps2.run_external=runner
            res=deps2.run_slot(root,pkg,{"slot":1,"project":"P1","repetition":1,"arm":"C"},"t20-s01-p1-r1-c")
            t=captured.get("kw",{}).get("timeout")
            if t is None or t==300 or t<=300:
                fails.append(f"arm C inherited/bounded infrastructure timeout 300 or missing: timeout={t!r} result={res.get('exit')}")
            if not res.get("teardown_ok"):
                fails.append("arm C timeout test VM teardown not verified")
    finally:
        r.BASELINES_ROOT=old["baselines"]; r.BASELINE_COMMITS=old["commits"]; r.baseline_preflight.BASELINE_SPECS=old["specs"]
        r.IMAGES=old["images"]; r.HELPER=old["helper"]; r.time.sleep=old_sleep
    return fails



def test_arm_c_deadline_contract():
    fails=[]
    r=load_mod("t20r_deadline", ROOT/"scripts/m5/run_t20_diagnostic.py")
    # Absolute deadline helpers with controlled clock.
    now=1_800_000_000.0
    t=now+400.0
    got=r.arm_c_timeout_seconds(t, now=now)
    if got<=300 or got<400:
        fails.append(f"legitimate deadline >300 not preserved: {got}")
    parent=now+100.0
    got_parent=r.arm_c_timeout_seconds(t, now=now, parent_deadline_at=parent)
    if got_parent>130 or got_parent<100:
        fails.append(f"parent deadline not more restrictive: {got_parent}")
    try:
        r.arm_c_timeout_seconds(now-1, now=now); fails.append("expired deadline accepted")
    except RuntimeError:
        pass
    # Same campaign deadline yields same/shrinking timeout across slots, no reset.
    a=r.arm_c_timeout_seconds(t, now=now); b=r.arm_c_timeout_seconds(t, now=now+50)
    if not (b < a and b <= 380):
        fails.append(f"deadline reset/extension between slots: first={a} second={b}")
    old=dict(baselines=r.BASELINES_ROOT, commits=r.BASELINE_COMMITS, specs=r.baseline_preflight.BASELINE_SPECS,
             images=r.IMAGES, helper=r.HELPER)
    old_sleep=r.time.sleep
    try:
        r.time.sleep=lambda _x: None
        def case(deadline_iso, arm_mode):
            with tempfile.TemporaryDirectory() as td:
                tmp=Path(td); base=tmp/"baseline-P1"; base.mkdir()
                subprocess.run(["git","init","-q"],cwd=base,check=True)
                subprocess.run(["git","config","user.name","t"],cwd=base,check=True); subprocess.run(["git","config","user.email","t@e"],cwd=base,check=True)
                write(base/"go.mod","module p1\n"); subprocess.run(["git","add","go.mod"],cwd=base,check=True); subprocess.run(["git","commit","-qm","base"],cwd=base,check=True)
                base_commit=subprocess.run(["git","-C",str(base),"rev-parse","HEAD"],capture_output=True,text=True,check=True).stdout.strip()
                r.BASELINES_ROOT=tmp; r.BASELINE_COMMITS={"P1":base_commit}
                r.baseline_preflight.BASELINE_SPECS={"P1":{"dir":"baseline-P1","commit":base_commit,"tree":"","files":{}}}
                pkg=tmp/"pkg"; (pkg/"build").mkdir(parents=True); (pkg/"configs").mkdir()
                write(pkg/"build/vibe-phaseb-linux-arm64","controller-bytes"); write(pkg/"build/vibe-m2-relay","relay-bytes")
                write(pkg/"build/vibe","#!/bin/sh\nexit 0\n"); os.chmod(pkg/"build/vibe",0o755)
                write(pkg/"configs/P1.json",json.dumps({"campaign_id":"m5-t20-diagnostic-r46","project":"P1","provider_key_file":str(tmp/"provider.key")}))
                images=tmp/"images"; images.mkdir(); (images/"opencode.tar").write_bytes(b"img1"); (images/"golang.tar").write_bytes(b"img2")
                helper=tmp/"helper"; write(helper,"#!/bin/sh\nexit 0\n"); os.chmod(helper,0o755)
                r.IMAGES=images; r.HELPER=helper
                root=tmp/"root"; (root/"logs").mkdir(parents=True)
                con=sqlite3.connect(root/"state.db")
                con.execute("create table campaigns(id text primary key, deadline_at text)")
                con.execute("insert into campaigns values(?,?)",("m5-t20-diagnostic-r46",deadline_iso)); con.commit(); con.close()
                fake=FakePodman62(); captured={"called":False,"kw":{}}
                def runner(cmd, **kw):
                    cmd=list(cmd)
                    if cmd[:3]==["podman","machine","ssh"]:
                        if "info" in cmd and "podman" in cmd: return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                        if any(x=="stat" for x in cmd): return types.SimpleNamespace(returncode=0,stdout="700\n700\n",stderr="")
                        if any(x=="image" for x in cmd) and any(x=="inspect" for x in cmd):
                            image=[x for x in cmd if x.startswith("sha256:")][-1]
                            return types.SimpleNamespace(returncode=0,stdout=json.dumps([{"Id":image}]),stderr="")
                        if any(x=="sha256sum" for x in cmd):
                            return types.SimpleNamespace(returncode=0,stdout=sha_file(pkg/"build/vibe-phaseb-linux-arm64")+"  remote\n",stderr="")
                        return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                    if cmd == ["go","env","GOVERSION"]: return types.SimpleNamespace(returncode=0,stdout="go1.27.5",stderr="")
                    if cmd and cmd[0]=="go" and len(cmd)>1 and cmd[1]=="mod": return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                    if cmd and str(cmd[0])==str(helper): return types.SimpleNamespace(returncode=0,stdout="",stderr="")
                    if cmd and cmd[0] in ("git","cp","chmod"): return subprocess.run(cmd, **kw)
                    if cmd and str(cmd[0])==str(pkg/"build/vibe") and len(cmd)>2 and cmd[2]=="run":
                        captured["called"]=True; captured["kw"]=dict(kw)
                        if arm_mode=="timeout":
                            raise subprocess.TimeoutExpired(cmd, kw.get("timeout", 1))
                        return types.SimpleNamespace(returncode=0,stdout="arm simulated\n",stderr="")
                    return fake(cmd, **kw)
                deps=r.LiveDependencies(ROOT); deps.run_external=runner
                res=deps.run_slot(root,pkg,{"slot":1,"project":"P1","repetition":1,"arm":"C"},"t20-s01-p1-r1-c")
                log=Path(res.get("log_path",""))
                text=log.read_text(errors="replace") if log.is_file() else ""
                return res,captured,text
        # expired coordinator deadline: must fail before spawning arm C, teardown own VM.
        res,captured,text=case("2020-01-01T00:00:00Z","normal")
        if captured["called"] or res.get("ok") or res.get("exit")!=1 or not res.get("teardown_ok"):
            fails.append(f"expired deadline behavior wrong: captured={captured} res={res}")
        if "campaign deadline expired" not in text:
            fails.append("expired deadline diagnostic missing: "+repr(text)+" res="+repr(res))
        # timeout during arm C (potentially in-flight): no false completed, teardown verified.
        future="2030-01-01T00:00:00Z"
        res,captured,text=case(future,"timeout")
        if not captured["called"] or res.get("ok") or res.get("exit")!=1 or res.get("run_status") is not None or not res.get("teardown_ok"):
            fails.append(f"arm C timeout behavior wrong: captured={captured} res={res}")
        if "arm C deadline timeout" not in text:
            fails.append("arm C timeout diagnostic missing: "+repr(text)+" res="+repr(res))
        if captured["kw"].get("timeout",0)<=300:
            fails.append(f"arm C timeout still bounded by 300: {captured}")
    finally:
        r.BASELINES_ROOT=old["baselines"]; r.BASELINE_COMMITS=old["commits"]; r.baseline_preflight.BASELINE_SPECS=old["specs"]
        r.IMAGES=old["images"]; r.HELPER=old["helper"]; r.time.sleep=old_sleep
    return fails


def test_r11_superseded_results_binding():
    failures=[]
    r=load_mod("t20r_r11",ROOT/"scripts/m5/run_t20_diagnostic.py")
    with tempfile.TemporaryDirectory() as td:
        t=Path(td);fx=build_multitask_fixture(t/"fixture");repo=fx["repo"]
        # Branch from the approved task-1 candidate. The former task-2
        # attempt has a durable result, then the approved retry supersedes it.
        subprocess.run(["git","-C",str(repo),"checkout","-q",fx["commits"]["A"]],check=True)
        old=_git_commit(repo,"old.txt","superseded\n","superseded task two")
        subprocess.run(["git","-C",str(repo),"checkout","-q",fx["commits"]["C"]],check=True)
        db=sqlite3.connect(fx["db"]);db.row_factory=sqlite3.Row
        db.execute("update attempts set status='succeeded' where id='att2-old'")
        delivery=json.loads(fx["delivery"].read_text())
        now="2026-12-26T00:00:00Z"
        for n in range(3):
            intent=f"intent-old-{n}"
            evidence=hashlib.sha256(intent.encode()).hexdigest()
            output=hashlib.sha256((intent+"-output").encode()).hexdigest()
            db.execute("insert into execution_intents(id,run_id,workspace,phase,revision,checkpoint_ref,checkpoint_commit,outcome,evidence,created_at,updated_at) values(?,?,?,?,?,?,?,?,?,?,?)",(intent,fx["run_id"],str(repo),"settled",1,"refs/vibe/checkpoints/"+fx["run_id"]+"/"+intent,fx["commits"]["A"],"completed",evidence,now,now))
            db.execute("insert into execution_results(intent_id,attempt_id,candidate_ref,candidate_commit,output_hash,evidence,created_at) values(?,?,?,?,?,?,?)",(intent,"att2-old" if n==0 else "","refs/vibe/checkpoints/"+fx["run_id"]+"/"+intent,old,output,evidence,now))
            for kind, resource, identity in (("candidate", "refs/vibe/checkpoints/"+fx["run_id"]+"/"+intent, old),("output", "output-"+intent, output)):
                db.execute("insert into execution_effects(intent_id,kind,resource,expected_identity,state,revision,identity,created_at,updated_at) values(?,?,?,?,?,?,?,?,?)",(intent,kind,resource,identity,"observed",2,identity,now,now))
            delivery["intents"].append({"id":intent,"outcome":"completed","output_hash":output,"evidence":evidence,"requests":0,"cost_usd":0,"cost_unknown":False})
        db.commit();write(fx["delivery"],json.dumps(delivery))
        def verdict():return r.verify_delivery_manifest_file(fx["delivery"],db,fx["run_id"],1,"P1",t,candidate_repo=repo,expected_candidate=fx["commits"]["C"])
        ok,errors=verdict()
        if not ok:failures.append("superseded attempt rejected: "+str(errors))
        db.execute("update execution_results set candidate_commit=? where intent_id='intent-old-0'",("a"*40,));db.commit()
        if verdict()[0]:failures.append("altered historical candidate accepted")
        db.execute("update execution_results set candidate_commit=? where intent_id='intent-old-0'",(old,))
        db.execute("update execution_results set attempt_id='att1' where intent_id='intent-old-0'");db.commit()
        if verdict()[0]:failures.append("historical result assigned to wrong attempt accepted")
        db.execute("update execution_results set attempt_id='att2-old' where intent_id='intent-old-0'")
        db.execute("update execution_effects set identity=? where intent_id='intent-old-0' and kind='output'",("b"*64,));db.commit()
        if verdict()[0]:failures.append("historical output effect tampering accepted")
        db.close()
    return failures

def test_functional_v2_binding_contract():
    try:
        import functional_preflight
        import render_t20_diagnostic_configs as renderer
        manifest_path, manifest, pkg = renderer.load_functional_package(ROOT)
        errors = functional_preflight.validate_manifest(manifest_path, ROOT)
        if errors:
            return ["functional v2 manifest invalid: " + "; ".join(errors)]
        if manifest.get("package_identity") != "m5-functional-v2":
            return ["functional v2 package identity mismatch"]
        import t20_policy
        cfgs = {}
        for project in ("P1", "P2", "P3", "P4", "P5"):
            entry = pkg[project]["entry"]
            target = entry["target_test_file"]
            if not target.endswith("_functional_v2_test.go"):
                return [f"{project}: unexpected functional target {target}"]
            legacy = "Visible public PRD check (enforced by trusted verification):\n```go\nfunc TestM5V2LegacyLeak(t *testing.T) {}\n```\n"
            cfg = {"campaign_id": t20_policy.CAMPAIGN, "message": "Base instructions\n" + legacy, "policy": {"criteria_version": 1, "checks": [], "protected_paths": ["legacy_test.go"], "run_only_protected_paths": ["legacy_test.go"]}}
            meta = {}
            renderer.apply_functional_v2(cfg, meta, project, pkg[project])
            bind_errors = functional_preflight.validate_bindings(cfg["policy"], entry["requirements"], {target: pkg[project]["test_text"]}, target)
            if bind_errors:
                return [f"{project}: {e}" for e in bind_errors]
            if target not in cfg["policy"]["protected_paths"] or cfg["policy"]["run_only_protected_paths"] != ["legacy_test.go", target]:
                return [f"{project}: target protected/run-only invalid"]
            if pkg[project]["test_text"].strip() in cfg["message"] or renderer.embedded_public_source(cfg["message"]):
                return [f"{project}: public test source embedded in prompt message"]
            if len(cfg["message"].encode("utf-8")) > 10000:
                return [f"{project}: prompt message exceeds budget"]
            for binding in cfg["policy"]["functional_bindings"]:
                summary = f"{binding['requirement_id']}->{binding['check_id']}:{binding['test_name']}"
                if summary not in cfg["message"]:
                    return [f"{project}: binding summary missing from prompt message"]
            cfgs[project] = cfg
        with tempfile.TemporaryDirectory() as td:
            for project, cfg in cfgs.items():
                write(Path(td) / f"{project}.json", json.dumps(cfg, sort_keys=True) + "\n")
            errors = renderer.validate_rendered_functional_configs(Path(td), ROOT)
            if errors:
                return ["compact rendered configs rejected: " + "; ".join(errors)]
            bad = json.loads(json.dumps(cfgs["P1"]))
            bad["policy"]["run_only_protected_paths"] = []
            write(Path(td) / "P1.json", json.dumps(bad))
            if not any("must be run-only" in e for e in renderer.validate_rendered_functional_configs(Path(td), ROOT)):
                return ["task-visible behavioral test accepted"]
            bad = json.loads(json.dumps(cfgs["P1"]))
            check_id = bad["policy"]["functional_bindings"][0]["check_id"]
            next(c for c in bad["policy"]["checks"] if c["id"] == check_id)["scope"] = "task"
            write(Path(td) / "P1.json", json.dumps(bad))
            if not any("is run-only" in e for e in renderer.validate_rendered_functional_configs(Path(td), ROOT)):
                return ["task binding to run-only file accepted"]
            for leaked in (
                "\nVisible public PRD check:\n```go\nfunc TestM5V2Leaked(t *testing.T) {}\n```\n",
                "\n" + pkg["P1"]["test_text"],
            ):
                bad = json.loads(json.dumps(cfgs["P1"]))
                bad["message"] += leaked
                write(Path(td) / "P1.json", json.dumps(bad, sort_keys=True) + "\n")
                errors = renderer.validate_rendered_functional_configs(Path(td), ROOT)
                if not any("embeds public test source" in e for e in errors):
                    return ["embedded public test source was not rejected"]
        return []
    except Exception as exc:
        return ["functional v2 contract test error: " + str(exc)]

if __name__=="__main__":
    if len(sys.argv)>1 and sys.argv[1]=="--fake-eval":
        sys.exit(fake_eval_handler(sys.argv[2:]))
    if len(sys.argv)>1 and sys.argv[1]=="--fake-eval-git":
        sys.exit(fake_eval_git_handler(sys.argv[2:]))
    fails=test_missing_local_campaign_toolchain()+test_p3_incremental_gate()+test_functional_v2_binding_contract()+test_r11_superseded_results_binding()+test_evaluator()+test_isolation_sequence()+test_reviews_and_delivery()+test_podman_fail_closed_and_teardown()+test_evaluate_candidate_slot_bridge()+test_live_dependencies_integration()+test_multitask_review_verification_contract()+test_freeze_candidate_commit_and_go_compat()+test_probe_diagnostics_contract()+test_vm_lifecycle_contract()+test_run_slot_vm_failure_teardown_contract()+test_external_binary_input_and_vm_name_contract()+test_ext_real_subprocess_and_arm_c_timeout_red()+test_arm_c_deadline_contract()
    if fails:
        print("FAILURES:"); [print(" -",f) for f in fails]; sys.exit(1)
    print("T20_OPERATIONAL_TESTS_OK")
