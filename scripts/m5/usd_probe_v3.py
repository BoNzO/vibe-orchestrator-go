#!/usr/bin/env python3
"""Sanitized, single-attempt OpenCode Go USD metering probe client v3 (API model id + gateway session identity).

Uses the system curl binary (explicit User-Agent, non-secret headers, key sent
through a private stdin config, never argv or diagnostics). Every outcome,
including HTTP and transport failures, writes one sanitized JSON diagnostic
with status, provider error code and Cloudflare ray when present. No retry.
"""
import argparse
import datetime
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import urllib.parse
from pathlib import Path

ENDPOINT = "https://opencode.ai/inference/go/openai/v1/chat/completions"
USER_AGENT = "curl/8.7.1"
PROVIDER = "opencode-go"
OPENCODE_VERSION = "1.18.34"


def read_private_key(path):
    p = Path(path)
    if not p.is_absolute() or str(p) != os.path.normpath(str(p)):
        raise ValueError("key path must be absolute and clean")
    st = os.lstat(p)
    if not os.path.isfile(p) or os.path.islink(p):
        raise ValueError("key must be a private regular file")
    if st.st_mode & 0o077:
        raise ValueError("key must not be group/world accessible")
    raw = p.read_text()
    key = raw.strip()
    if not key or len(key) > 4096 or any(ord(c) < 33 or ord(c) > 126 for c in key):
        raise ValueError("key content is invalid")
    return key


def sanitized_proxy_env():
    out = {}
    for name in ("HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "all_proxy", "no_proxy"):
        value = os.environ.get(name)
        if value is None:
            continue
        if "PROXY" in name.upper() and name.lower() != "no_proxy":
            parts = urllib.parse.urlsplit(value)
            if parts.scheme and parts.hostname:
                host = parts.hostname
                if parts.port:
                    host += f":{parts.port}"
                value = f"{parts.scheme}://{host}" + (" (credentials redacted)" if parts.username or parts.password else "")
            elif "@" in value:
                value = "[redacted]"
        out[name] = value
    return out



MODEL_API_IDS = {
    "opencode-go/deepseek-v4.1-flash": "deepseek-v4.1-flash",
    "opencode-go/claude-haiku-5-5": "claude-haiku-5-5",
}


def api_model(model):
    """Provider API body model id; the canonical label keeps its provider prefix."""
    api = MODEL_API_IDS.get(model)
    if api is None:
        raise ValueError("unsupported probe model")
    return api

def probe_intent(campaign, model):
    """Own probe identity, unique per campaign and model; never a slot ID."""
    if not campaign or not model or any(c in campaign + model for c in "\r\n"):
        raise ValueError("invalid probe campaign/model identity")
    return f"probe:{campaign}:{model}"


def provider_session(intent):
    """Same derivation as the production gateway trusted intent session."""
    return hashlib.sha256(("vibe-provider-session:" + intent).encode()).hexdigest()[:32]


def request_headers(campaign, model):
    return {
        "Accept": "application/json",
        "Content-Type": "application/json",
        "User-Agent": USER_AGENT,
        "x-opencode-session": provider_session(probe_intent(campaign, model)),
    }


def request_body(model, max_tokens):
    return json.dumps({
        "max_tokens": max_tokens,
        "messages": [{"role": "user", "content": "Reply with exactly: OK"}],
        "model": model,
        "stream": False,
    }, sort_keys=True, separators=(",", ":"))


def curl_version(curl):
    p = subprocess.run([curl, "--version"], capture_output=True, text=True, timeout=15)
    if p.returncode != 0:
        return "unknown"
    return p.stdout.splitlines()[0].strip()


def sanitize_text(text, key, limit=600):
    if key:
        text = text.replace(key, "[REDACTED]")
    return text[:limit]


def parse_headers(raw):
    blocks = re.split(r"\r?\n\r?\n", raw.strip())
    if not blocks:
        return {}
    headers = {}
    for line in blocks[-1].splitlines():
        if ":" not in line:
            continue
        name, value = line.split(":", 1)
        lname = name.strip().lower()
        if lname in ("content-type", "server", "cf-ray", "date"):
            headers[lname] = value.strip()
    return headers


def error_code_from_body(text):
    m = re.search(r"error code:\s*(\d+)", text, re.IGNORECASE)
    if m:
        return m.group(1)
    return None


def parse_response_headers(path):
    try:
        return parse_headers(Path(path).read_text(errors="replace"))
    except OSError:
        return {}


def write_diagnostic(path, diagnostic):
    path = Path(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    os.chmod(path.parent, 0o700)
    tmp = path.with_suffix(path.suffix + ".tmp")
    tmp.write_text(json.dumps(diagnostic, indent=2, sort_keys=True) + "\n")
    os.chmod(tmp, 0o600)
    os.replace(tmp, path)


def run_probe(args):
    requested_at = datetime.datetime.now(datetime.timezone.utc).isoformat()
    diagnostic = {
        "campaign": args.campaign,
        "purpose": args.purpose,
        "endpoint": args.endpoint,
        "provider": PROVIDER,
        "opencode_version": OPENCODE_VERSION,
        "requested_at_utc": requested_at,
        "requested_model": args.model,
        "client": {
            "name": "curl",
            "version": "unknown",
            "user_agent": USER_AGENT,
            "proxy_env": sanitized_proxy_env(),
        },
        "probe_intent": probe_intent(args.campaign, args.model),
        "request": {
            "method": "POST",
            "model": api_model(args.model),
            "max_tokens": args.max_tokens,
            "stream": False,
            "headers": request_headers(args.campaign, args.model),
        },
        "outcome": "transport_error",
        "http_status": None,
        "error_code": None,
        "cloudflare_ray": None,
        "response": {"headers": {}, "body_excerpt": "", "raw_sha256": None},
    }
    key = None
    try:
        key = read_private_key(args.key_file)
        curl = shutil.which("curl") or "/usr/bin/curl"
        diagnostic["client"]["version"] = curl_version(curl)
        body = request_body(api_model(args.model), args.max_tokens)
        headers = request_headers(args.campaign, args.model)
        config_lines = [
            "silent",
            "show-error",
            f"max-time = {int(args.timeout)}",
            'request = "POST"',
            f'header = "Accept: {headers["Accept"]}"',
            f'header = "Content-Type: {headers["Content-Type"]}"',
            f'header = "User-Agent: {USER_AGENT}"',
            f'header = "x-opencode-session: {headers["x-opencode-session"]}"',
            f'header = "Authorization: Bearer {key}"',
            'data-binary = "@-"',
            f'url = "{args.endpoint}"',
            'write-out = "%{http_code}\t%{content_type}\t%{remote_ip}\t%{time_total}"',
        ]
        with tempfile.TemporaryDirectory(prefix="vibe-usd-probe-") as tmp:
            cfg = Path(tmp) / "curl.cfg"
            hdr = Path(tmp) / "headers.txt"
            out = Path(tmp) / "body.bin"
            cfg.write_text("\n".join(config_lines) + f'\noutput = "{out}"\ndump-header = "{hdr}"\n')
            os.chmod(cfg, 0o600)
            p = subprocess.run([curl, "-K", str(cfg)], input=body, text=True, capture_output=True, timeout=args.timeout + 20)
            raw = out.read_bytes() if out.exists() else b""
            meta = p.stdout.strip().split("\t") if p.stdout.strip() else []
            status = int(meta[0]) if meta and meta[0].isdigit() else None
            headers = parse_response_headers(hdr)
            text = raw.decode("utf-8", errors="replace")
            diagnostic["http_status"] = status
            diagnostic["response"] = {
                "headers": headers,
                "body_excerpt": sanitize_text(text, key),
                "raw_sha256": hashlib.sha256(raw).hexdigest() if out.exists() else None,
            }
            diagnostic["cloudflare_ray"] = headers.get("cf-ray")
            diagnostic["error_code"] = error_code_from_body(text)
            if p.returncode != 0:
                diagnostic["outcome"] = "transport_error"
                diagnostic["curl_exit"] = p.returncode
                diagnostic["stderr_excerpt"] = sanitize_text(p.stderr, key, limit=300)
                return 1, diagnostic
            if status != 200:
                diagnostic["outcome"] = "http_error"
                if diagnostic["error_code"] is None and status is not None:
                    diagnostic["error_code"] = str(status)
                return 1, diagnostic
            try:
                data = json.loads(text)
            except Exception:
                diagnostic["outcome"] = "invalid_json"
                return 1, diagnostic
            usage = data.get("usage") or {}
            oc = usage.get("opencode") or {}
            list_cost = oc.get("list_cost")
            billing = oc.get("billing_source")
            diagnostic["response_id"] = data.get("id")
            diagnostic["response_model"] = data.get("model")
            diagnostic["response_created_utc"] = (
                datetime.datetime.fromtimestamp(data.get("created", 0), datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
                if data.get("created") else None
            )
            try:
                diagnostic["response_text"] = (data["choices"][0]["message"].get("content") or "")[:100]
            except Exception:
                diagnostic["response_text"] = ""
            diagnostic["usage"] = usage
            if not isinstance(list_cost, (int, float)) or isinstance(list_cost, bool) or list_cost <= 0 or billing != "go":
                diagnostic["outcome"] = "invalid_usage"
                return 1, diagnostic
            diagnostic["outcome"] = "ok"
            return 0, diagnostic
    except Exception as exc:
        diagnostic["outcome"] = "client_error"
        diagnostic["error_excerpt"] = sanitize_text(str(exc), key or "")
        return 1, diagnostic
    finally:
        # Never let the credential reach stdout/stderr or diagnostic files.
        key = None


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--campaign", required=True)
    ap.add_argument("--model", required=True)
    ap.add_argument("--key-file", required=True)
    ap.add_argument("--endpoint", default=ENDPOINT)
    ap.add_argument("--diagnostic-out", required=True)
    ap.add_argument("--purpose", default="non-counted provider USD metering probe")
    ap.add_argument("--max-tokens", type=int, default=32)
    ap.add_argument("--timeout", type=int, default=90)
    args = ap.parse_args()
    rc, diagnostic = run_probe(args)
    write_diagnostic(args.diagnostic_out, diagnostic)
    summary = {
        "outcome": diagnostic["outcome"],
        "http_status": diagnostic["http_status"],
        "error_code": diagnostic["error_code"],
        "cloudflare_ray": diagnostic["cloudflare_ray"],
        "diagnostic_out": args.diagnostic_out,
    }
    print(json.dumps(summary, sort_keys=True))
    return rc


if __name__ == "__main__":
    raise SystemExit(main())
