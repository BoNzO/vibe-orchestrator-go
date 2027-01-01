#!/usr/bin/env python3
"""Shared external-command parameter construction for T20 runner and rehearsal.

One place decides text/binary mode, capture defaults, timeout defaults and
sanitized result diagnostics. Callers retain explicit mode/timeout choices.
"""
import subprocess


def build_subprocess_kwargs(*, default_timeout=None, **kw):
    out = dict(kw)
    out.setdefault("capture_output", True)
    if not any(k in out for k in ("text", "universal_newlines", "encoding", "errors")):
        inp = out.get("input")
        out["text"] = isinstance(inp, str) if inp is not None else True
    if "timeout" not in out and default_timeout is not None:
        out["timeout"] = default_timeout
    return out


def _safe_excerpt(value, limit=500):
    if value is None:
        return ""
    if isinstance(value, bytes):
        value = value.decode(errors="replace")
    if not isinstance(value, str):
        value = str(value)
    return value[:limit]


def run_external(cmd, *, default_timeout=120, log=None, results=None, **kw):
    argv = [str(x) for x in cmd]
    if log is not None:
        log.append(argv)
    p = subprocess.run(argv, **build_subprocess_kwargs(default_timeout=default_timeout, **kw))
    if results is not None:
        results.append({
            "cmd": argv[:6],
            "returncode": p.returncode,
            "stderr": _safe_excerpt(getattr(p, "stderr", "")),
            "stdout": _safe_excerpt(getattr(p, "stdout", "")),
        })
    return p
