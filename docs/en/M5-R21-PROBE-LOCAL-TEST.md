# M5 R21 probe local full-request test and v3 client

Date: 2026-12-20. Status: local hermetic test and prospective client only; no
provider call, no R21 retry and no historical artifact change. R21 remains
stopped with zero slots; release remains **NO-GO**.

R21's diagnostic showed the curl client and gateway-derived
`x-opencode-session` were accepted, but the provider rejected the
provider-prefixed body model id (`opencode-go/deepseek-v4.1-flash`) as not
included in OpenCode Go.

`scripts/m5/usd_probe_v3.py` keeps the frozen v1/v2 clients untouched and
corrects the full API request:

- endpoint `https://opencode.ai/inference/go/openai/v1/chat/completions`;
- canonical configured model label used only for the own probe identity
  `probe:<campaign>:<model>` and derived `x-opencode-session`
  (`sha256("vibe-provider-session:"+intent)[0:16]` hex);
- body API model id without provider prefix: `deepseek-v4.1-flash` and
  `claude-haiku-5-5`;
- explicit non-secret headers `User-Agent: curl/8.7.1`, `Accept:
  application/json`, `Content-Type: application/json`, derived
  `x-opencode-session`; private key through private curl config; single
  attempt with sanitized diagnostic on every outcome; reads
  `usage.opencode.list_cost` and requires positive value + `billing_source=go`.

Hermetic test `TestUSDProbeV3EntireRequestBothModelsAndDiagnostics` stands up a
loopback HTTP server and exercises the complete curl request for **both**
models, checking endpoint path, method, headers/session derivation (distinct
per model), JSON body (bare API model, messages, max_tokens, stream), response
`usage.opencode.list_cost` parsing, sanitized diagnostics and absence of the
credential; it also checks a 403/1010/CF-RAY failure diagnostic. No external
network or provider call is made by the test.
