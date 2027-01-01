#!/usr/bin/env python3
"""Local isolated Podman diagnostic: baseline vs R5 candidate heartbeat test and
direct vs productive-like verifier command timing. No provider, no campaign."""
import argparse, hashlib, io, json, os, shutil, subprocess, sys, tarfile, time
from pathlib import Path
SCRIPT_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPT_DIR))
import t20_vm_lifecycle as vm
import t20_subprocess
import baseline_preflight

BASE = Path.home() / "AIorchestrator"
R5_ROOT = BASE / "m5-t20-diagnostic-r5-20261227T122353Z"
R5_REPO = R5_ROOT / "slots/t20-s01-p1-r1-c/fixture/run/execution-repo"
R4_CANDIDATE = "cfdb83c65dad85f0e161d2fe4f0ea8201a99be7a"
BASE_COMMIT = baseline_preflight.BASELINE_SPECS["P1"]["commit"]
BASE_DIR = Path(baseline_preflight.PERSISTENT_BASELINE_ROOT) / baseline_preflight.BASELINE_SPECS["P1"]["dir"]
CONTROLLER = BASE / "m5-t20-package-r5/build/vibe-phaseb-linux-arm64"
RELAY = BASE / "m5-t20-package-r5/build/vibe-m2-relay"
IMAGES = BASE / "m5-runtime/images"
IMAGE_IDS = ("sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8", "sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258")
VERIFIER = IMAGE_IDS[1]
MODCACHE = BASE / "m5-t20-bench-modcache"

def sha_file(p):
    h=hashlib.sha256()
    with open(p,'rb') as f:
        for c in iter(lambda: f.read(1<<20), b''): h.update(c)
    return h.hexdigest()

def extract(repo, commit, out):
    out=Path(out)
    if out.exists(): shutil.rmtree(out)
    out.mkdir(parents=True, mode=0o700)
    p=subprocess.run(["git","-C",str(repo),"archive","--format=tar",commit],capture_output=True,check=True)
    with tarfile.open(fileobj=io.BytesIO(p.stdout), mode="r:") as tf: tf.extractall(out)
    for d,_,fs in os.walk(out):
        os.chmod(d,0o755)
        for n in fs: os.chmod(os.path.join(d,n),0o644)
    return out

def make_runner(log, results):
    def run(cmd, **kw):
        return t20_subprocess.run_external(cmd, default_timeout=120, log=log, results=results, **kw)
    return run

def main():
    ap=argparse.ArgumentParser(); ap.add_argument("--out-dir", required=True); ap.add_argument("--perf-only", action="store_true"); a=ap.parse_args()
    out=Path(a.out_dir); out.mkdir(parents=True, exist_ok=True)
    ts=time.strftime("%Y%m%dT%H%M%S", time.gmtime())
    fixture=BASE/f"m5-t20-heartbeat-fixture-{ts}"; fixture.mkdir(mode=0o700)
    (fixture/"bin").mkdir(mode=0o700)
    shutil.copy2(CONTROLLER, fixture/"bin/vibe-phaseb-linux-arm64"); shutil.copy2(RELAY, fixture/"bin/vibe-m2-relay")
    os.chmod(fixture/"bin/vibe-phaseb-linux-arm64",0o700)
    base_src=extract(BASE_DIR, BASE_COMMIT, fixture/"base-P1")
    cand_src=extract(R5_REPO, R4_CANDIDATE, fixture/"cand-P1")
    # diff summary
    diff=subprocess.run(["git","-C",str(R5_REPO),"diff","--name-only",BASE_COMMIT,R4_CANDIDATE],capture_output=True,text=True).stdout.splitlines()
    subprocess.run(["cp","-al",str(MODCACHE),str(fixture/"modcache")],check=True)
    log=[]; cmds=[]; runner=make_runner(log,cmds)
    vm_name="vibe-t20-hb-"+time.strftime("%d%H%M")
    report={"schema_version":1,"created_utc":time.strftime("%Y-%m-%dT%H:%M:%SZ",time.gmtime()),"fixture":str(fixture),"vm_name":vm_name,"base_commit":BASE_COMMIT,"candidate_commit":R4_CANDIDATE,"candidate_diff_files":diff,"provider_calls":0,"provider_credentials":False,"runs":[]}
    outp=out/"results.json"
    def save(): outp.write_text(json.dumps(report,indent=2,sort_keys=True)+"\n")
    lease=None
    try:
        lease=vm.VMLease(runner, vm_name)
        lease.precheck_absent(); lease.init(["--provider","libkrun","--cpus","2","--memory","4096","--disk-size","20","-v",f"{fixture}:/fence"]); lease.start()
        storage=f"/var/tmp/m5hb-{os.getpid()}-storage"; runroot=f"/var/tmp/m5hb-{os.getpid()}-runroot"; remote=f"/var/tmp/m5hb-{os.getpid()}-controller"
        guest=lease.provision_guest(storage=storage,runroot=runroot,images_dir=IMAGES,image_ids=IMAGE_IDS,controller_host=fixture/"bin/vibe-phaseb-linux-arm64",controller_source="/fence/bin/vibe-phaseb-linux-arm64",controller_guest=remote)
        report["provisioning"]=guest; save()
        def run_container(name, source, command, timeout=900, env_override=None, work_path=None, cidfile="/var/tmp/cid", extra_env=None):
            args=["/usr/bin/podman","--root",storage,"--runroot",runroot,"run","--pull=never","--entrypoint=","--http-proxy=false","--name",name,"--network=none","--read-only","--cap-drop=ALL","--security-opt=no-new-privileges","--pids-limit=256","--memory=3072m","--cpus=2","--tmpfs=/tmp:rw,size=256m,exec,nosuid,nodev","--tmpfs=/go-cache:rw,size=1536m,exec,nosuid,nodev","--env=HOME=/go-cache","--env=TMPDIR=/go-cache","--env=GOCACHE=/go-cache/go-build","--env=GOPATH=/go-cache/go","--env=GOMODCACHE=/go/pkg/mod","--env=GOTOOLCHAIN=local","--env=GOPROXY=off","--env=GOSUMDB=off"]
            envs=extra_env or ["GOMAXPROCS=2","GOFLAGS=-p=2"]
            args += ["--env="+e for e in envs]
            args += ["-v",f"{work_path or '/fence/'+source}:/work:ro","-w","/work","-v","/fence/modcache:/go/pkg/mod:ro","--cidfile",cidfile,VERIFIER]+command
            start=time.monotonic()
            if env_override is not None:
                # Execute via guest shell with stripped environment matching production PodmanRuntime (PATH only).
                quoted=" ".join("'"+x.replace("'","'\\''")+"'" for x in args)
                r=lease.ssh([f"env -i PATH=/usr/local/bin:/usr/bin:/bin {quoted}"], timeout=timeout)
            else:
                r=lease.ssh(args, timeout=timeout)
            elapsed=round(time.monotonic()-start,3)
            rec={"name":name,"source":source,"command":command,"elapsed_seconds":elapsed,"returncode":r.returncode,"stdout_tail":(r.stdout or "")[-4000:],"stderr_tail":(r.stderr or "")[-2000:],"env_override":env_override,"work_path":work_path or ('/fence/'+source),"cidfile":cidfile}
            # inspect + cleanup
            try:
                ins=lease.ssh(["podman","--root",storage,"--runroot",runroot,"container","inspect",name],timeout=30)
                if ins.returncode==0:
                    data=json.loads(ins.stdout or "[]"); st=(data[0].get("State",{}) if data else {})
                    rec["container_state"]={"status":st.get("Status"),"exit_code":st.get("ExitCode"),"oom_killed":st.get("OOMKilled")}
            except Exception as exc: rec["inspect_error"]=str(exc)[:200]
            try: lease.ssh(["podman","--root",storage,"--runroot",runroot,"rm","-f",name],timeout=30)
            except Exception: pass
            report["runs"].append(rec); save(); return rec
        if not a.perf_only:
            # Targeted heartbeat repeats baseline/candidate GOMAXPROCS 1 and 2
            for label,src in (("baseline",base_src),("candidate",cand_src)):
                for gm in ("1","2"):
                    name=f"hb-{label}-g{gm}-{os.getpid()}"
                    run_container(name, src.name, ["go","test","./engine/reconcile","-run","^TestTelemetryHeartbeatUsesWallClockCadence$","-count=500","-timeout=120s"], timeout=600, extra_env=[f"GOMAXPROCS={gm}","GOFLAGS=-p=2"])
            # Full suite baseline/candidate E
            for label,src in (("baseline",base_src),("candidate",cand_src)):
                name=f"full-{label}-{os.getpid()}"
                run_container(name, src.name, ["go","test","./..."], timeout=900, extra_env=["GOMAXPROCS=2","GOFLAGS=-p=2"])
        # Performance: direct vs productive-like build on candidate
        direct=run_container(f"perf-direct-{os.getpid()}", cand_src.name, ["go","build","./..."], timeout=900)
        # Prepare production-like snapshot under /fence/verification-scratch (virtiofs) via guest cp
        proc_dir="/fence/verification-scratch/investigation-input"
        lease.ssh([f"rm -rf /fence/verification-scratch && mkdir -p /fence/verification-scratch && cp -a /fence/{cand_src.name} {proc_dir} && chmod -R a-w {proc_dir} && mkdir -p /fence/verification-scratch/cid"], timeout=180)
        prod=run_container(f"perf-prodlike-{os.getpid()}", cand_src.name, ["go","build","./..."], timeout=900, env_override="PATH=/usr/local/bin:/usr/bin:/bin", work_path=proc_dir, cidfile="/fence/verification-scratch/cid/cid")
        report["performance"]={"direct":direct,"productive_like":prod}
        save()
    except Exception as exc:
        report["error"]=str(exc)[:1000]; save(); raise
    finally:
        if lease is not None:
            report["vm_lifecycle"]=lease.teardown(); save()
    print(json.dumps({"out":str(outp),"runs":[(r["name"],r["elapsed_seconds"],r["returncode"]) for r in report["runs"]],"vm":report.get("vm_lifecycle")},indent=2))

if __name__=="__main__":
    main()
