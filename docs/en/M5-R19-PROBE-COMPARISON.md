# M5 R19 failed probe vs R18 successful probe (read-only comparison)

Date: 2026-12-20. Status: read-only evidence review; R19 campaign root/DB/VM
were not modified and no new live provider request is made by this review.
R18 and all historical evidence remain unchanged; release remains **NO-GO**.

## What can and cannot be established from the existing evidence

The R18 probe artifacts record the endpoint, provider, model, timestamps,
response id/model/text, usage and raw-response SHA-256, but **do not record
the R18 client binary, User-Agent, request headers or proxy environment**. No
R18 probe script or shell-history entry preserves them. Therefore a read-only
comparison cannot prove which request detail caused Cloudflare's rejection;
the client/User-Agent difference below is the observed difference, not a
proven cause.

| Field | R18 successful probe | R19 failed probe |
|---|---|---|
| Endpoint | `https://opencode.ai/inference/go/openai/v1/chat/completions` | Same endpoint |
| Method / body | OpenAI-compatible POST; model `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`; model responses returned | POST JSON with `model=opencode-go/deepseek-v4.1-flash`, one user message `Reply with exactly: OK`, `max_tokens=32`, `stream=false` |
| Client | **Not recorded in R18 evidence** (unknown) | Python `3.14.6` `urllib.request.urlopen` |
| User-Agent | **Not recorded** (unknown) | Implicit `Python-urllib/3.14` (no explicit UA header) |
| Proxy environment | **Not recorded**; current environment has no `HTTP_PROXY`/`HTTPS_PROXY`/`ALL_PROXY`, only `NO_PROXY=127.0.0.1,localhost,::1` and macOS proxy config has no HTTP(S) proxy | Same observed environment: no proxy vars; Python `getproxies()` returned only `{'no': '127.0.0.1,localhost,::1'}`; macOS `scutil --proxy` has no HTTP(S) proxy |
| Non-secret request headers | **Not recorded** | Only `Content-Type: application/json`; `Authorization: Bearer [redacted]` was sent but never stored |
| Response | HTTP 200 with `usage.opencode.list_cost` `1.005e-05` (DeepSeek) / `3.6e-06` (Haiku), `cost=0`, `billing_source=go`; raw SHA recorded | HTTP **403**, `Server: cloudflare`, body `error code: 1010`, `CF-RAY: a6cf9a6edd03ee5c-MXP`; no usage/list_cost, no campaign spend |

Sanitized failed-probe diagnostic (no credentials):
[M5-R19-PROBE-FAILED.json](evidence/M5-R19-PROBE-FAILED.json). The first R19
attempt produced the same HTTP 403/body shape; the Cloudflare ray was captured
by a read-only diagnostic follow-up with the same Python-urllib client.

## Prospective corrected probe client and diagnostic contract

`scripts/m5/usd_probe.py` replaced the ad-hoc Python-urllib probe and stays
frozen for R20. `scripts/m5/usd_probe_v2.py` is the prospective corrected
client adding the R20-diagnosed provider session header:

- uses the system `curl` binary with explicit headers `User-Agent:
  curl/8.7.1`, `Accept: application/json`, `Content-Type: application/json`,
  and `x-opencode-session` derived with the production gateway rule
  `sha256("vibe-provider-session:"+intent)[0:16]` hex from its own probe
  identity `probe:<campaign>:<model>` (unique per campaign/model, never a
  slot ID or R20); the bearer key is read from a private file and passed
  through a private curl config file (never argv, stdout, stderr or
  diagnostics);
- records the sanitized request metadata (client, User-Agent, non-secret
  headers, proxy environment with credentials stripped) and one sanitized JSON
  diagnostic for **every** outcome (success, HTTP error, invalid usage,
  transport/client error), including `http_status`, `error_code`,
  `cloudflare_ray` when present, response header subset, body excerpt and raw
  response SHA-256; it makes a single attempt and never retries;
- v1 is pinned by `TestUSDProbeCurlRequestAndSanitizedDiagnostics` and v2 by
  `TestUSDProbeV2SessionDerivationAndDiagnostics` against a loopback HTTP
  server, checking the real curl request headers/body (including the
  gateway-derived session header and distinct per-model probe identities),
  success metering parsing, 403/1010/CF-RAY diagnostic recording and absence
  of the credential from output and diagnostics.

A future C-only package must use this client, a new campaign/root/freeze and an
explicit owner GO; R19 stays failed/untouched and no identical retry is
authorized.
