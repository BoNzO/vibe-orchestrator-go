"""Inspect pinned campaign modules without entering their run commands."""
import hashlib
import importlib.util
import json
from pathlib import Path
import sys


def main():
    runner, order, protocol, validator, vm_count, *projects = sys.argv[1:]
    spec = importlib.util.spec_from_file_location("archived_campaign", runner)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    body = b"".join(Path(protocol).read_bytes().splitlines(keepends=True)[:-1])
    if module.PROTOCOL_BODY != hashlib.sha256(body).hexdigest():
        raise ValueError("protocol body digest mismatch")
    print(json.dumps({
        "campaign": module.CAMPAIGN,
        "stamp": module.STAMP,
        "code_commit": module.CODE_COMMIT,
        "run_order_sha": module.RUN_ORDER_SHA,
        "policy_sha": module.POLICY_SHA,
        "protocol_body": module.PROTOCOL_BODY,
        "slots": [
            module.slot_run_id({"slot": i, "project": p, "repetition": 1, "arm": "C"})
            for i, p in enumerate(projects, 1)
        ],
        "vms": [module.vm_name(i) for i in range(1, int(vm_count) + 1)],
        "order_errors": getattr(module, validator)(module.load_slots_from(Path(order))) if validator else [],
        "public_checks": module.PUBLIC_CHECKS,
    }))


if __name__ == "__main__":
    main()
