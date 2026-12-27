#!/usr/bin/env python3
"""Single local Podman VM infrastructure rehearsal using the shared T20 VM lifecycle.

No provider credential is read or mounted; no provider call, quota probe, campaign
DB or arm C execution occurs. The only real VM is identity-verified and removed
through the same VMLease used by the T20 runner.
"""
import argparse, datetime, hashlib, json, os, shutil, subprocess, sys, tempfile
from pathlib import Path
SCRIPT_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPT_DIR))
import t20_vm_lifecycle as vm

IMAGES = (
    "sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8",
    "sha256:85748d6371188f0d940e4ed13d55acf79f4cc80b64c5a58cd0ad2aa316140258",
)

def sha_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()

def make_runner(log, results):
    def run(cmd, **kw):
        argv = [str(x) for x in cmd]
        log.append(argv)
        kw.setdefault("capture_output", True)
        if isinstance(kw.get("input"), str):
            kw.setdefault("text", True)
        elif kw.get("input") is not None:
            kw.setdefault("text", False)
        else:
            kw.setdefault("text", True)
        kw.setdefault("timeout", 300)
        res = subprocess.run(argv, **kw)
        results.append({"cmd": argv[:6], "returncode": res.returncode,
                        "stderr": (getattr(res, "stderr", "") or "")[:500],
                        "stdout": (getattr(res, "stdout", "") or "")[:500]})
        return res
    return run

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--package", default=str(Path.home() / "AIorchestrator/m5-t20-package"))
    ap.add_argument("--images-dir", default=str(Path.home() / "AIorchestrator/m5-runtime/images"))
    ap.add_argument("--report", default="")
    a = ap.parse_args()
    package = Path(a.package)
    images_dir = Path(a.images_dir)
    now = datetime.datetime.now(datetime.timezone.utc)
    ts = now.strftime("%Y%m%dT%H%M%SZ")
    vm_name = f"vibe-m5t20-reh-{now.strftime('%m%dT%H%M%S')}"
    if len(vm_name) > 30:
        raise SystemExit(f"Podman 6.2.0 machine name must be <=30 chars: {vm_name}")
    report_path = Path(a.report) if a.report else Path.home() / f"AIorchestrator/m5-t20-rehearsal-report-{ts}.json"
    if report_path.exists():
        raise SystemExit(f"report path already exists: {report_path}")
    commands = []
    results = []
    runner_raw = make_runner(commands, results)
    report = {
        "rehearsal": "T20_PODMAN_INFRA_REHEARSAL",
        "timestamp_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "vm_name": vm_name,
        "package": str(package),
        "status": "RUNNING",
        "steps": {},
        "lifecycle": {},
        "commands": commands,
        "command_results": results,
        "provider_calls": 0,
        "provider_credentials_mounted": False,
    }
    lease = None
    fixture_tmp = None
    error = ""
    try:
        report["podman_version"] = (runner_raw(["podman", "--version"]).stdout or "").strip()
        # 1-2. inventory + absence/identity verification
        lease = vm.VMLease(runner_raw, vm_name)
        inv_before, err = vm.podman_machine_inventory(runner_raw)
        if err:
            raise RuntimeError(f"initial inventory unavailable: {err}")
        before_names = sorted(vm.machine_names(inv_before))
        report["steps"]["initial_inventory"] = {"count": len(before_names), "names": before_names}
        if vm_name in before_names:
            raise RuntimeError(f"rehearsal VM name collision: {vm_name}")
        lease.precheck_absent()
        report["steps"]["vm_absent_before_init"] = True
        # 3. capacity check (same policy module as T20)
        import t20_capacity
        ok_cap, free = t20_capacity.check_preflight(Path.home() / "AIorchestrator")
        if not ok_cap:
            raise RuntimeError(f"insufficient disk capacity: free={free}")
        report["steps"]["capacity"] = {"ok": ok_cap, "free_bytes": free, "min_free_bytes": t20_capacity.PREFLIGHT_MIN_FREE_BYTES}
        # 4-15. fixture + real VM create/start/SSH/guest prep
        fixture = Path(tempfile.mkdtemp(prefix="m5-t20-rehearsal-fixture-", dir=str(Path.home() / "AIorchestrator")))
        fixture_tmp = fixture
        for d in ("bin", "control", "records", "proofs", "stages", "stages/.outputs", "protected", "run", "source"):
            (fixture / d).mkdir(parents=True, exist_ok=True); os.chmod(fixture / d, 0o700)
        controller = package / "build/vibe-phaseb-linux-arm64"
        shutil.copy2(controller, fixture / "bin/vibe-phaseb-linux-arm64")
        os.chmod(fixture / "bin/vibe-phaseb-linux-arm64", 0o700)
        controller_sha = sha_file(controller)
        report["controller_sha256"] = controller_sha
        # Ensure no provider key or credential-like files are available to the mounted fixture.
        fixture_files = sorted(str(p.relative_to(fixture)) for p in fixture.rglob("*") if p.is_file())
        if any("provider" in n.lower() or n.lower().endswith(".key") for n in fixture_files):
            raise RuntimeError("fixture unexpectedly contains credential-like file")
        lease.init(["--provider", "libkrun", "--cpus", "2", "--memory", "4096", "--disk-size", "20", "-v", f"{fixture}:/fence"])
        report["steps"]["init"] = {"ok": True, "states": dict(lease.states)}
        lease.start()
        report["steps"]["start"] = {"ok": True, "states": dict(lease.states)}
        storage = f"/var/tmp/m5-rehearsal-{os.getpid()}-storage"
        runroot = f"/var/tmp/m5-rehearsal-{os.getpid()}-runroot"
        remote = f"/var/tmp/m5-rehearsal-{os.getpid()}-controller"
        guest = lease.provision_guest(
            storage=storage, runroot=runroot, images_dir=images_dir,
            image_ids=IMAGES, controller_host=controller,
            controller_source="/fence/bin/vibe-phaseb-linux-arm64",
            controller_guest=remote,
        )
        report["steps"]["ssh_info"] = {"ok": True}
        report["steps"]["fence_mount"] = {"ok": lease.ssh(["test", "-f", "/fence/bin/vibe-phaseb-linux-arm64"]).returncode == 0,
                                          "visible_controller_sha256": (lease.ssh(["sha256sum", "/fence/bin/vibe-phaseb-linux-arm64"]).stdout or "").split()[0]}
        if not report["steps"]["fence_mount"]["ok"] or report["steps"]["fence_mount"]["visible_controller_sha256"] != controller_sha:
            raise RuntimeError("guest /fence mount not verified")
        report["steps"]["guest_provisioning"] = guest
        # 15. local preconditions for the subsequent frozen runner command (no campaign run).
        local_checks = {
            "vibe_binary": (package / "build/vibe").is_file() and os.access(package / "build/vibe", os.X_OK),
            "quota_probe_binary": (package / "build/m5-quota-probe").is_file() and os.access(package / "build/m5-quota-probe", os.X_OK),
            "relay_binary": (package / "build/vibe-m2-relay").is_file(),
            "controller_binary": controller.is_file(),
            "fixture_dirs": all((fixture / d).is_dir() for d in ("control", "records", "proofs", "stages", "protected", "run", "source")),
            "fence_mount": report["steps"]["fence_mount"]["ok"],
            "guest_controller_verified": guest["controller_sha256"] == controller_sha,
            "images_loaded_and_digests_verified": len(guest["image_ids"]) == 2,
            "no_provider_credentials_mounted": True,
        }
        report["steps"]["local_preconditions"] = local_checks
        if not all(local_checks.values()):
            raise RuntimeError(f"local preconditions failed: {local_checks}")
        report["status"] = "PASS"
    except Exception as exc:
        error = str(exc)
        report["status"] = "FAILED"
        report["error"] = error
    finally:
        if lease is not None:
            try:
                states = lease.teardown()
            except Exception as exc:
                states = dict(lease.states); states["teardown_error"] = str(exc)
            report["lifecycle"] = states
            try:
                inv_after, ierr = vm.podman_machine_inventory(runner_raw)
                after_names = sorted(vm.machine_names(inv_after)) if inv_after is not None else []
                report["final_inventory"] = {"error": ierr, "count": len(after_names), "names": after_names,
                                              "vm_present": vm_name in after_names}
                if not ierr:
                    if report["steps"].get("initial_inventory"):
                        foreign_before = [n for n in report["steps"]["initial_inventory"]["names"] if n != vm_name]
                        foreign_after = [n for n in after_names if n != vm_name]
                        report["final_inventory"]["foreign_vms_unchanged"] = foreign_before == foreign_after
                    else:
                        report["final_inventory"]["foreign_vms_unchanged"] = False
                else:
                    report["final_inventory"]["foreign_vms_unchanged"] = False
            except Exception as exc:
                report["final_inventory"] = {"error": str(exc), "vm_present": True, "foreign_vms_unchanged": False}
            try:
                ps = subprocess.run(["ps", "-ef"], capture_output=True, text=True, timeout=30).stdout
                leftovers = [line for line in ps.splitlines() if vm_name in line and "t20_rehearsal.py" not in line]
                report["residual_processes"] = leftovers
            except Exception as exc:
                report["residual_processes"] = [f"ps error: {exc}"]
        if fixture_tmp is not None:
            try:
                shutil.rmtree(fixture_tmp)
            except Exception:
                pass
        # Final status requires teardown verified, final inventory valid/absent, foreign preserved, no residual processes.
        if report["status"] == "PASS":
            fin = report.get("final_inventory", {})
            if (not report.get("lifecycle", {}).get("teardown_verified") or fin.get("error") or
                fin.get("vm_present", True) or not fin.get("foreign_vms_unchanged") or report.get("residual_processes")):
                report["status"] = "FAILED"
                report["error"] = report.get("error") or "rehearsal teardown/final inventory verification failed"
        report["finished_at_utc"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
        report_path.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
        os.chmod(report_path, 0o600)
        print(json.dumps({"status": report["status"], "vm_name": vm_name, "report": str(report_path), "error": error}, sort_keys=True))
    return 0 if report["status"] == "PASS" else 1

if __name__ == "__main__":
    sys.exit(main())
