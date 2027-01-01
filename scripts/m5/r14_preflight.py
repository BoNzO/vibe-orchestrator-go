#!/usr/bin/env python3
"""R14 Podman preflight policy.

Allows only the stopped owner-default machine and the exact historical R12
machine in stopped state. Unknown machines, any running machine, and active
R12 VM processes are refused. The R12 VM/disk/config are never modified here.
"""
import json
import sys

R12_VM_NAME = "vibe-m5r12-20261218T172000Z"
DEFAULT_VM_NAME = "podman-machine-default"


def validate_machines(machines, r12_name=R12_VM_NAME):
    errors = []
    names = []
    for m in machines:
        name = m.get("Name")
        names.append(name)
        if name not in (DEFAULT_VM_NAME, r12_name):
            errors.append(f"unknown Podman machine present: {name}")
        if m.get("Running") or m.get("Starting"):
            errors.append(f"Podman machine is running/starting: {name}")
    if DEFAULT_VM_NAME not in names:
        errors.append(f"required Podman machine missing: {DEFAULT_VM_NAME}")
    return errors


def active_r12_processes(ps_text, r12_name=R12_VM_NAME):
    lines = []
    for raw in ps_text.splitlines():
        line = raw.strip()
        if not line or r12_name not in line:
            continue
        if "python" in line and "r14_preflight" in line:
            continue
        lines.append(line)
    return lines


if __name__ == "__main__":
    payload = json.load(sys.stdin)
    machines = payload.get("machines", [])
    ps_text = payload.get("ps", "")
    errors = validate_machines(machines)
    errors += [f"active R12 process present: {line}" for line in active_r12_processes(ps_text)]
    print(json.dumps({"allowed": not errors, "errors": errors}, sort_keys=True))
