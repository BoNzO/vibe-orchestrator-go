#!/usr/bin/env python3
"""Free-space guard for M5 campaign runners.

The measured campaign must call require_free_space before VM/fixture
preparation and between slots. The product also persists the same threshold
with `vibe m5 init --min-free-bytes` and enforces it before every admission.
"""
import shutil
import sys

# 45-slot estimate from R3: evidence/cache/logs ~20 GiB plus transient VM
# disk headroom ~5 GiB per C slot and a safety margin -> 48 GiB frozen floor.
DEFAULT_MIN_FREE_BYTES = 48 * 1024 ** 3


def free_bytes(path):
    return shutil.disk_usage(path).free


def require_free_space(path, min_bytes=DEFAULT_MIN_FREE_BYTES):
    free = free_bytes(path)
    if free < min_bytes:
        raise RuntimeError(
            f"insufficient free disk space at {path}: free={free} required={min_bytes}"
        )
    return free


if __name__ == "__main__":
    target = sys.argv[1]
    minimum = int(sys.argv[2]) if len(sys.argv) > 2 else DEFAULT_MIN_FREE_BYTES
    print(require_free_space(target, minimum))
