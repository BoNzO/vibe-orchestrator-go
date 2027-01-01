#!/usr/bin/env python3
"""Shared Podman VM lifecycle guard for T20 runner and infrastructure rehearsal.

Only a VM created and identity-verified by this lease may be stopped/removed.
Pre-existing or uncertain-ownership VMs are always preserved and reported.
"""
import hashlib, json, subprocess, time
from pathlib import Path, sys
sys.path.insert(0, str(Path(__file__).resolve().parent))
import t20_subprocess


class VMError(RuntimeError):
    def __init__(self, message, uncertain=False):
        super().__init__(message)
        self.uncertain = uncertain


class VMCollision(VMError):
    pass


def _run_external(cmd, **kw):
    return t20_subprocess.run_external(cmd, default_timeout=120, **kw)


def _diagnosis(result):
    """Only allowlisted labels and hashes leave the subprocess boundary."""
    streams = {key: str(getattr(result, key, "") or "") for key in ("stderr", "stdout")}
    msg = "\n".join(streams.values()).lower()
    reason = "unclassified"
    if "operation not permitted" in msg or "permission denied" in msg:
        reason = "lock_access_denied" if "lockfile" in msg or ".lock:" in msg else "access_denied"
    elif "no space left on device" in msg:
        reason = "no_space"
    elif "already running" in msg or "already active" in msg:
        reason = "vm_conflict"
    elif "address already in use" in msg:
        reason = "address_in_use"
    elif "no such file or directory" in msg or "executable file not found" in msg:
        reason = "missing_resource"
    elif "connection refused" in msg:
        reason = "connection_refused"
    elif "too many open files" in msg:
        reason = "file_limit"
    elif "cannot allocate memory" in msg or "out of memory" in msg:
        reason = "memory"
    elif "timeout" in msg or "timed out" in msg:
        reason = "timeout"
    components = ("gvproxy", "krunkit", "libkrun", "ssh", "vfkit", "virtiofs", "hypervisor", "socket")
    return {"exit": getattr(result, "returncode", None), "reason": reason,
            "components": [name for name in components if name in msg],
            "stream_sha256": {k: hashlib.sha256(v.encode()).hexdigest() for k,v in streams.items() if v}}


def _failure(result):
    diag = _diagnosis(result)
    return f"exit {diag['exit']}, reason={diag['reason']}"


def podman_machine_inventory(runner=None):
    runner = runner or _run_external
    try:
        p = runner(["podman", "machine", "list", "--format", "json"])
    except FileNotFoundError:
        return None, "podman command unavailable"
    except subprocess.TimeoutExpired:
        return None, "podman machine list timeout"
    except Exception as exc:
        return None, f"podman machine list error: {exc}"
    if getattr(p, "returncode", 1) != 0:
        return None, f"podman machine list {_failure(p)}"
    if not isinstance(getattr(p, "stdout", None), str) or not p.stdout.strip():
        return None, "podman machine list empty output"
    try:
        data = json.loads(p.stdout)
    except Exception as exc:
        return None, f"podman machine list invalid JSON: {exc}"
    if not isinstance(data, list):
        return None, "podman machine inventory structure invalid"
    for item in data:
        if not isinstance(item, dict):
            return None, "podman machine inventory entry invalid"
        name = item.get("Name") if "Name" in item else item.get("name")
        if not isinstance(name, str) or not name:
            return None, "podman machine inventory entry missing name"
    return data, ""


def machine_names(machines):
    return [(m.get("Name") if "Name" in m else m.get("name")) for m in machines]


def verify_machine_teardown(runner, vm_name):
    inv, err = podman_machine_inventory(runner)
    if err or inv is None:
        return False
    return vm_name not in machine_names(inv)


def podman_machine_inspect(runner, vm_name):
    try:
        p = runner(["podman", "machine", "inspect", vm_name])
    except Exception as exc:
        return None, f"podman machine inspect error: {exc}"
    if getattr(p, "returncode", 1) != 0:
        return None, f"podman machine inspect exit {getattr(p, 'returncode', '?')}"
    try:
        data = json.loads(getattr(p, "stdout", "") or "")
    except Exception as exc:
        return None, f"podman machine inspect invalid JSON: {exc}"
    if isinstance(data, list):
        if len(data) != 1:
            return None, "podman machine inspect must identify one VM"
        data = data[0]
    if not isinstance(data, dict):
        return None, "podman machine inspect structure invalid"
    name = data.get("Name") if "Name" in data else data.get("name")
    if not isinstance(name, str) or not name:
        return None, "podman machine inspect missing name"
    return data, ""


class VMLease:
    """Lifecycle state for one slot/rehearsal-owned Podman VM."""

    def __init__(self, runner, vm_name):
        self.runner = runner or _run_external
        self.vm_name = vm_name
        self.owned = False
        self.uncertain = False
        self.no_vm_created = False
        self.stop_exit = None
        self.rm_exit = None
        self.teardown_error = ""
        self.states = {
            "inventory_verified": False,
            "vm_absent_before_init": False,
            "vm_creation_attempted": False,
            "vm_creation_confirmed": False,
            "vm_identity_verified": False,
            "vm_started": False,
            "teardown_required": False,
            "teardown_verified": False,
        }

    def precheck_absent(self):
        if not isinstance(self.vm_name, str) or not self.vm_name or len(self.vm_name) > 30:
            raise VMError(f"invalid Podman machine name length (must be 1..30): {self.vm_name!r}")
        inv, err = podman_machine_inventory(self.runner)
        if err or inv is None:
            raise VMError(f"podman inventory unavailable: {err}")
        self.states["inventory_verified"] = True
        if self.vm_name in machine_names(inv):
            raise VMCollision(f"VM name collision: {self.vm_name} already exists; preserved")
        self.states["vm_absent_before_init"] = True

    def init(self, extra_args):
        if not self.states["vm_absent_before_init"]:
            raise VMError("VM init refused without verified absence")
        self.states["vm_creation_attempted"] = True
        try:
            r = self.runner(["podman", "machine", "init", self.vm_name, *extra_args])
        except Exception as exc:
            r = None
            init_err = str(exc)
        else:
            init_err = _failure(r)
        if r is None or getattr(r, "returncode", 1) != 0:
            inv, err = podman_machine_inventory(self.runner)
            if err or inv is None:
                self.uncertain = True
                raise VMError(f"VM init failed ({init_err}); inventory unavailable; ownership uncertain; preserved", uncertain=True)
            if self.vm_name in machine_names(inv):
                self.uncertain = True
                raise VMCollision(f"VM init failed ({init_err}); VM exists with uncertain ownership; preserved", uncertain=True)
            self.no_vm_created = True
            raise VMError(f"VM init failed ({init_err}) before creation")
        self.states["vm_creation_confirmed"] = True
        obj, ierr = podman_machine_inspect(self.runner, self.vm_name)
        if ierr or obj is None or (obj.get("Name") if "Name" in obj else obj.get("name")) != self.vm_name:
            self.uncertain = True
            raise VMError(f"VM identity not verified ({ierr or 'name mismatch'}); preserved", uncertain=True)
        self.states["vm_identity_verified"] = True
        self.owned = True
        self.states["teardown_required"] = True

    def start(self):
        if not self.owned or not self.states["vm_identity_verified"]:
            raise VMError("VM start refused without verified ownership")
        started = time.monotonic()
        try:
            r = self.runner(["podman", "machine", "start", self.vm_name])
        except subprocess.TimeoutExpired as exc:
            self._start_failure(exc, started, "timeout")
        except OSError as exc:
            self._start_failure(exc, started, "spawn_error")
        if getattr(r, "returncode", 1) != 0:
            self._start_failure(r, started)
        self.states["vm_started"] = True


    def _start_failure(self, result, started, reason=None):
        diag = _diagnosis(result)
        if reason:
            diag["reason"] = reason
        diag["elapsed_ms"] = int(1000 * (time.monotonic() - started))
        self.states["start_failure"] = diag
        # Snapshot before teardown. Even a running VM cannot turn an error into success.
        obj, _ = podman_machine_inspect(self.runner, self.vm_name)
        state = obj.get("State") if obj else None
        diag["inspect_state"] = state if state in ("running", "starting", "stopped") else "unknown"
        raise VMError(f"podman machine start failed (exit {diag['exit']}, reason={diag['reason']})") from None

    def ssh(self, args, **kw):
        return self.runner(["podman", "machine", "ssh", self.vm_name, "--", *args], **kw)

    def must_ssh(self, args, **kw):
        r = self.ssh(args, **kw)
        if getattr(r, "returncode", 1) != 0:
            raise VMError(f"guest command failed ({getattr(r, 'returncode', '?')}): {args[:3]}")
        return r

    def provision_guest(self, *, storage, runroot, images_dir, image_ids,
                        controller_host, controller_source, controller_guest, info_attempts=60, sleep=time.sleep):
        """Run the shared guest provisioning sequence after VM start."""
        if not self.owned or not self.states["vm_started"]:
            raise VMError("guest provisioning requires a started owned VM")
        for attempt in range(info_attempts):
            if self.ssh(["podman", "info"]).returncode == 0:
                break
            if attempt + 1 < info_attempts:
                sleep(1)
        else:
            raise VMError("podman guest not ready")
        self.must_ssh(["test", "-f", controller_source])
        self.must_ssh(["mkdir", "-p", storage, runroot])
        self.must_ssh(["chmod", "700", storage, runroot])
        modes = [line.strip() for line in (self.must_ssh(["stat", "-c", "%a", storage, runroot]).stdout or "").splitlines() if line.strip()]
        if modes != ["700", "700"]:
            raise VMError(f"guest storage/runroot permissions mismatch: {modes}")
        images_dir = Path(images_dir)
        for tar in ("opencode.tar", "golang.tar"):
            with open(images_dir / tar, "rb") as inp:
                payload = inp.read()
                r = self.runner(["podman", "machine", "ssh", self.vm_name, "--", "podman", "--root", storage, "--runroot", runroot, "load"], input=payload, capture_output=True, timeout=300)
            if getattr(r, "returncode", 1) != 0:
                raise VMError(f"image load failed {tar}")
        for image in image_ids:
            self.must_ssh(["podman", "--root", storage, "--runroot", runroot, "image", "exists", image])
            insp = self.must_ssh(["podman", "--root", storage, "--runroot", runroot, "image", "inspect", image])
            try:
                data = json.loads(insp.stdout or "")
            except Exception as exc:
                raise VMError(f"image inspect invalid for {image}: {exc}")
            expected = image.split(":", 1)[1] if image.startswith("sha256:") else image
            values = []
            def walk(v):
                if isinstance(v, str):
                    values.append(v)
                elif isinstance(v, dict):
                    for x in v.values():
                        walk(x)
                elif isinstance(v, list):
                    for x in v:
                        walk(x)
            walk(data)
            if not any((s.split(":", 1)[1] if s.startswith("sha256:") else s) == expected for s in values):
                raise VMError(f"image digest mismatch {image}")
        self.must_ssh(["cp", controller_source, controller_guest])
        self.must_ssh(["chmod", "700", controller_guest])
        digest = (self.must_ssh(["sha256sum", controller_guest]).stdout or "").split()[0]
        expected_controller = hashlib.sha256(Path(controller_host).read_bytes()).hexdigest()
        if digest != expected_controller:
            raise VMError("guest controller digest mismatch")
        return {"storage": storage, "runroot": runroot, "modes": modes, "image_ids": list(image_ids), "controller_sha256": digest}

    def teardown(self):
        if self.owned and self.states["teardown_required"]:
            try:
                stop = self.runner(["podman", "machine", "stop", self.vm_name])
                self.stop_exit = getattr(stop, "returncode", None)
            except Exception as exc:
                self.stop_exit = -1
                self.teardown_error = f"stop error: {exc}"
            try:
                rm = self.runner(["podman", "machine", "rm", "-f", self.vm_name])
                self.rm_exit = getattr(rm, "returncode", None)
            except Exception as exc:
                self.rm_exit = -1
                self.teardown_error = (self.teardown_error + "; " if self.teardown_error else "") + f"rm error: {exc}"
            inv, err = podman_machine_inventory(self.runner)
            if err or inv is None:
                self.teardown_error = (self.teardown_error + "; " if self.teardown_error else "") + f"final inventory unavailable: {err}"
                self.states["teardown_verified"] = False
            else:
                absent = self.vm_name not in machine_names(inv)
                self.states["teardown_verified"] = absent
                if not absent:
                    self.teardown_error = (self.teardown_error + "; " if self.teardown_error else "") + "VM remains after teardown"
        elif self.no_vm_created:
            self.states["teardown_verified"] = verify_machine_teardown(self.runner, self.vm_name)
        else:
            # Pre-existing collision or uncertain ownership: never touch the VM.
            if self.uncertain:
                self.teardown_error = self.teardown_error or "VM ownership uncertain; preserved"
            self.states["teardown_verified"] = False
        return dict(self.states)


def host_preflight(runner=None):
    """Check OS identity needed by SSH before querying the VM inventory."""
    import os
    import pwd
    try:
        if not pwd.getpwuid(os.getuid()).pw_name:
            return None, "os_account_unavailable"
    except (KeyError, OSError):
        return None, "os_account_unavailable"
    return podman_machine_inventory(runner)


if __name__ == "__main__":
    import argparse
    parser = argparse.ArgumentParser(description="Check OS account and Podman inventory access, without starting a VM.")
    parser.add_argument("--preflight", action="store_true", required=True)
    parser.parse_args()
    machines, error = host_preflight()
    if error:
        sys.exit(error)
    print(f"Podman inventory accessible: {len(machines)} machine(s). VM start not tested.")
