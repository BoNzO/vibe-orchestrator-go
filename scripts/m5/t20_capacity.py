#!/usr/bin/env python3
"""T20 capacity policy derived from read-only historical R69 evidence.

Measured read-only (2026-12-26): R69 retained tree 1.5 GiB for 2 slots
(modcache 1.4 GiB shared/hardlinked, slots 137 MiB apparent unique), fixture
apparent ~0.9 GiB/slot with hardlinked verifier-modcache counted once; package
56 MiB, baselines 25 MiB, images 1.0 GiB; transient VM maximum configured disk
20 GiB (sparse growth headroom budgeted 12 GiB before slot floor stop);
SQLite/WAL/system margin 2 GiB. Five T20 slots: unique modcache/fixtures
~5.5 GiB retained cap 10 GiB + transient growth 12 GiB + SQLite/system 2 GiB
=> 24 GiB preflight floor; per-slot operational floor 16 GiB; offline prep
2 GiB. Hardlinks count once by (dev, inode); never delete evidence to free."""
import os, shutil
GIB = 1024 ** 3
OFFLINE_MIN_FREE_BYTES = 2 * GIB
PREFLIGHT_MIN_FREE_BYTES = 24 * GIB
SLOT_FLOOR_FREE_BYTES = 16 * GIB
MAX_RETAINED_BYTES = 10 * GIB
TRANSIENT_VM_HEADROOM_BYTES = 12 * GIB
SQLITE_SYSTEM_MARGIN_BYTES = 2 * GIB

def free_bytes(path):
    return shutil.disk_usage(path).free

def unique_bytes(path):
    """Hardlink-aware size: count each (dev,inode) once."""
    total = 0
    seen = set()
    for root, _dirs, files in os.walk(path):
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

def check_preflight(path, free=None):
    free = free_bytes(path) if free is None else free
    return free >= PREFLIGHT_MIN_FREE_BYTES, free

def check_slot(path, retained_path=None, free=None, retained=None):
    errors = []
    free = free_bytes(path) if free is None else free
    if free < SLOT_FLOOR_FREE_BYTES:
        errors.append(f"free {free} < slot floor {SLOT_FLOOR_FREE_BYTES}")
    if retained_path is not None:
        retained = unique_bytes(retained_path) if retained is None else retained
        if retained > MAX_RETAINED_BYTES:
            errors.append(f"retained {retained} > cap {MAX_RETAINED_BYTES}")
    return errors, free, retained

def policy_snapshot():
    return {
        "offline_min_free_bytes": OFFLINE_MIN_FREE_BYTES,
        "preflight_min_free_bytes": PREFLIGHT_MIN_FREE_BYTES,
        "slot_floor_free_bytes": SLOT_FLOOR_FREE_BYTES,
        "max_retained_bytes": MAX_RETAINED_BYTES,
        "transient_vm_headroom_bytes": TRANSIENT_VM_HEADROOM_BYTES,
        "sqlite_system_margin_bytes": SQLITE_SYSTEM_MARGIN_BYTES,
    }
