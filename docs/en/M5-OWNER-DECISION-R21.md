# M5 R21 owner decision — GO for targeted C-only two-domain settlement verification

Status: final owner decision recorded on 2026-12-20 under the owner message
that R20 confirmed the client passes Cloudflare, that the provider requires
`x-opencode-session` derived from a trustworthy intent identity, that the
probe must use its own unique per-campaign/model identity with the same rule
and a hermetic test, and that after the test: “nuovo pacchetto e GO, quindi
probe per entrambi i modelli e preflight live. Nessuno slot R20 va ripreso”.
**GO** only for the targeted R21 C-only two-slot settlement verification
`m5-measured-r21` under the frozen R21 protocol, freeze, runner, policy v3,
probe v2, persistent baselines, configs, run order, helper, binaries,
evaluator and capacity plan. Release remains **NO-GO / withheld**; R20 and
R19 remain failed/untouched (zero slots, zero campaign spend, no state.db);
R18/R17/R16/R15/R12 and all historical evidence remain preserved; no
historical probe/result is reused and no A/B is authorized.

## Recorded owner decisions

1. **R21 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r21-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r21-s02-p2-r1-c`), campaign `m5-measured-r21`, on code candidate
   `b93edacebee5a1541562bad249d8f135c24d35f0` (`b93edac`). No A/B slot; no
   R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; deadline **2 hours**;
   unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R21 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v2.py` (own identity
   `probe:m5-measured-r21:<model>`, production gateway derivation
   `sha256("vibe-provider-session:"+intent)[0:16]` hex for
   `x-opencode-session`, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics saved for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (local preparation observed `90292375552` bytes free, above threshold),
   Podman policy only stopped default + exact stopped R12 with no active R12
   processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks both
   slots and is recorded; R20/R19 are not retried.
4. **Policy v3:** I169 verdict depends on recorded lifecycle admission passage
   (`admission_passed`) rather than a generic later `discovery:` recovery
   word; specific historical-audit failures still stop before slot 2; no
   automatic resume/replay.
5. **Success boundary:** R21 verifies the cross-domain settlement fix (I172)
   and recorded I169 verdict (I173) only. Slot-2 product-level failure after a
   durable settled lifecycle result is distinct and does not trigger A/B. Even
   a pass does not demonstrate the functional release threshold; release
   remains NO-GO pending full independent C evaluation and owner sign-off.
6. **Historical preservation:** R20, R19, R18 and R17/R16/R15/R12 remain
   untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `b93edacebee5a1541562bad249d8f135c24d35f0` |
| Freeze package docs commit | `124676ab56a80a19b4d31dff41870cfa9b6e75f7` |
| R21 protocol body SHA-256 | `d71a67f50d148fd75d85a84b500508a19acbf285925a654a9343103fac6d7d12` |
| R21 protocol file SHA-256 | `37352705ae6f780bd42d2d8e21fb594b212dfbca92d795fac6078256165a7fdf` |
| R21 freeze record SHA-256 | `5bdcda1d106292bfcd75abe46d0c27dfd9c1dfb8fae8de31f46c8faf115092ea` |
| R21 capacity plan SHA-256 | `dff3335b15e18288955314ba2e836eec3b89fa3bff8893ee432e1dcc39e680f8` |
| R21 runner SHA-256 | `5b5aa2f3294fd4e7136efb6c14313338038d73622349b7a0fbb7b6df244b4bce` |
| Probe v2 client SHA-256 | `53c4f3cbd2f22b521b113c2d49e245b17be7027ebce18ff66f729f2d54dab36d` |
| R21 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R21 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R21 arm C configs manifest | `ad95e15812084093e36d9f4466e73f81a2f723d1d6faf35eaaa9b0d4cfe0392b` |
| R21 arm C configs `manifest.sha256` | `c894ae04fc43520da0c8a5053a35659a1763eb3893b742f79947df81d3f2f0ea` |
| Host / guest / relay binaries | `ef079efb…0038b` / `34cbd634…2fb5b` / `be031bd7…5fb` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r21` / `r21-s01-p1-r1-c`, `r21-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r21/20261220T180000Z` |
| R21 preparation evidence | `~/AIorchestrator/m5-freeze-r21/20261220T180000Z/` |

This decision authorizes only the targeted two-slot C-only settlement
verification; release remains NO-GO and the functional threshold still
requires a later full demonstration.
