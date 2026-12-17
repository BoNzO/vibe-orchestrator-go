#!/usr/bin/env python3
"""Free-space and retained-evidence guard for M5 campaign runners.

The campaign floor is 48 GiB free before VM preparation and before every slot
admission. The preflight capacity requirement is 80 GiB free for the planned
45-slot campaign while retaining every slot fixture, cache, log and database
for the whole run. The guard never deletes evidence; if the floor or retained
budget is exceeded the runner stops before starting another slot.
"""
import os
import shutil
import sys

GIB = 1024 ** 3
# Hard floor checked before VM preparation and before slot admission. With a
# 20 GiB VM transient this leaves >= 28 GiB for SQLite/log writes.
SLOT_FLOOR_FREE_BYTES = 48 * GIB
DEFAULT_MIN_FREE_BYTES = SLOT_FLOOR_FREE_BYTES
# Retained campaign data budget: 45 slots (worst observed C ~0.75 GiB, A/B
# ~0.4 GiB) + P1-P5 module caches + logs/evaluation/DB, all preserved.
MAX_RETAINED_BYTES = 31 * GIB
TRANSIENT_VM_BYTES = 20 * GIB
SQLITE_RESERVE_BYTES = 10 * GIB
# Need the 48 GiB floor to survive at the last slot with retained fixtures
# preserved: 48 + 31 = 79 GiB, rounded up to 80 GiB.
PREFLIGHT_MIN_FREE_BYTES = 80 * GIB


def free_bytes(path):
    return shutil.disk_usage(path).free


def retained_bytes(path):
    """Sum file sizes once per inode; hardlinked module-cache copies count once."""
    total = 0
    seen = set()
    for root, dirs, files in os.walk(path):
        for name in files:
            try:
                st = os.lstat(os.path.join(root, name))
            except FileNotFoundError:
                continue
            key = (st.st_dev, st.st_ino)
            if key in seen:
                continue
            seen.add(key)
            total += st.st_size
    return total


def require_free_space(path, min_bytes=DEFAULT_MIN_FREE_BYTES):
    free = free_bytes(path)
    if free < min_bytes:
        raise RuntimeError(
            f"insufficient free disk space at {path}: free={free} required={min_bytes}"
        )
    return free


def require_preflight(path):
    return require_free_space(path, PREFLIGHT_MIN_FREE_BYTES)


def require_slot_start(path, retained_path=None):
    free = require_free_space(path, SLOT_FLOOR_FREE_BYTES)
    if retained_path is not None:
        retained = retained_bytes(retained_path)
        if retained > MAX_RETAINED_BYTES:
            raise RuntimeError(
                f"retained campaign evidence exceeded budget at {retained_path}: "
                f"retained={retained} max={MAX_RETAINED_BYTES}"
            )
    return free


if __name__ == "__main__":
    if len(sys.argv) < 2:
        raise SystemExit("usage: disk_guard.py [--preflight] PATH [MIN_BYTES]")
    args = sys.argv[1:]
    if args[0] == "--preflight":
        print(require_preflight(args[1]))
    else:
        target = args[0]
        minimum = int(args[1]) if len(args) > 1 else DEFAULT_MIN_FREE_BYTES
        print(require_free_space(target, minimum))
