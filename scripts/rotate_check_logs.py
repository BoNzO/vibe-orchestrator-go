"""Keep the five most recent completed gate logs, including failed gates."""
import os
from pathlib import Path
import re
import stat
import sys

MARK = ".vibe-complete"
FILES = {MARK, "cover.out"} | {
    name + ".log" for name in (
        "build", "deadcode", "docs", "evals", "leak", "lint", "ratchet",
        "staticcheck", "test", "tidy", "vet", "vuln", "web-ui",
    )
}


def private_dir(path):
    if not re.fullmatch(r"vibe-check\.[a-zA-Z0-9]{10}", path.name):
        return False
    info = path.lstat()
    return (stat.S_ISDIR(info.st_mode) and info.st_uid == os.getuid()
            and stat.S_IMODE(info.st_mode) == 0o700)


def completed(path):
    if not private_dir(path):
        return None
    names = set(os.listdir(path))
    if MARK not in names or not names <= FILES:
        return None
    for name in names:
        info = (path / name).lstat()
        if not stat.S_ISREG(info.st_mode) or info.st_uid != os.getuid():
            return None
    return (path / MARK).lstat().st_mtime_ns


def rotate(current):
    if not private_dir(current):
        raise ValueError("invalid gate log directory")
    (current / MARK).touch(mode=0o600, exist_ok=False)
    history = []
    for path in current.parent.glob("vibe-check.*"):
        try:
            stamp = completed(path)
            if stamp is not None:
                history.append((stamp, path))
        except FileNotFoundError:
            continue  # Another gate may also be rotating.
    for stamp, path in sorted(history, reverse=True)[5:]:
        try:
            if completed(path) != stamp:
                continue
            # Claim the marker before unlinking only known files. Never recurse.
            (path / MARK).unlink()
            for name in FILES - {MARK}:
                (path / name).unlink(missing_ok=True)
            path.rmdir()
        except FileNotFoundError:
            continue


if __name__ == "__main__":
    rotate(Path(sys.argv[1]))
