# M5 R22 owner decision — GO for targeted C-only two-domain settlement verification

Status: final owner decision recorded on 2026-12-20 under the owner message
that before another package we run a local full HTTP request test for both
models (endpoint, body, derived session, headers, `usage.opencode.list_cost`
reading), then corrected client, gate, new freeze and GO for only the C-only
trial, keeping R21 stopped with zero slots and release NO-GO. **GO** only for
the targeted R22 C-only two-slot settlement verification `m5-measured-r22`
under the frozen R22 protocol, freeze, runner, policy v3, probe v3, persistent
baselines, configs, run order, helper, binaries, evaluator and capacity plan.
Release remains **NO-GO / withheld**; R21/R20/R19 remain failed/untouched
(zero slots, zero campaign spend, no state.db); R18/R17/R16/R15/R12 and all
historical evidence remain preserved; no historical probe/result is reused
and no A/B is authorized.

## Recorded owner decisions

1. **R22 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r22-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r22-s02-p2-r1-c`), campaign `m5-measured-r22`, on code candidate
   `cebfc7abd2041a8f253eaae11da2e9e3dbf0fffc` (`cebfc7a`). No A/B slot; no
   R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; deadline **2 hours**;
   unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R22 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r22:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id `deepseek-v4.1-flash` / `claude-haiku-5-5`, system
   curl, private key config, one attempt per model, no retry, sanitized
   diagnostics for success/failure including status/code/Cloudflare ray, no
   credentials); positive `usage.opencode.list_cost` with
   `billing_source=go`; live capacity >= 80 GiB (preparation observed
   `88938389504` bytes free, above threshold), Podman policy only stopped
   default + exact stopped R12 with no active R12 processes, persistent
   baseline/config/order/cap/policy/binary/helper/evaluator verification. Any
   probe or live preflight failure blocks both slots and is recorded; R21/R20/
   R19 are not retried.
4. **Policy v3:** I169 verdict depends on recorded lifecycle admission passage
   (`admission_passed`) rather than a generic later `discovery:` recovery
   word; specific historical-audit failures still stop before slot 2; no
   automatic resume/replay.
5. **Success boundary:** R22 verifies the cross-domain settlement fix (I172)
   and recorded I169 verdict (I173) only. Slot-2 product-level failure after a
   durable settled lifecycle result is distinct and does not trigger A/B. Even
   a pass does not demonstrate the functional release threshold; release
   remains NO-GO pending full independent C evaluation and owner sign-off.
6. **Historical preservation:** R21, R20, R19, R18 and R17/R16/R15/R12 remain
   untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `cebfc7abd2041a8f253eaae11da2e9e3dbf0fffc` |
| Freeze package docs commit | `d7b552bb6c5af708d709650106f7aa69bf51a73a` |
| R22 protocol body SHA-256 | `d3f790f0fbd899df32e1231cccb5895342f0b4f8f91992ec126b0ae69a5a2dbb` |
| R22 protocol file SHA-256 | `e419815362e28b0c6b1bb25d1d4c4ef9cf9b002d060d91fb3ce4ae6216fbdcc6` |
| R22 freeze record SHA-256 | `62a0bfd3f66669c3ce18b4f390c8ca8573e1ce5f4d0855102eb305003b30289f` |
| R22 capacity plan SHA-256 | `7a786621638090641997476b1ba38a6d646bdb7e3d0f936b818461164badc25b` |
| R22 runner SHA-256 | `e46c51c0c6851f27bb1f59141f59ffd5b35de1699c33f07a1d29b8b109ef80fe` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R22 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R22 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R22 arm C configs manifest | `9c2ca92cf3f88a3e43cf94ffb638322776e61f68a4ace9c65f77a1485d768424` |
| R22 arm C configs `manifest.sha256` | `25e3e05feffb181231196c856c06815db90087854bb53b140bb4a8fd33da9a8a` |
| Host / guest / relay binaries | `ef079efb…0038b` / `34cbd634…2fb5b` / `be031bd7…5fb` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r22` / `r22-s01-p1-r1-c`, `r22-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r22/20261220T190000Z` |
| R22 preparation evidence | `~/AIorchestrator/m5-freeze-r22/20261220T190000Z/` |

This decision authorizes only the targeted two-slot C-only settlement
verification; release remains NO-GO and the functional threshold still
requires a later full demonstration.
