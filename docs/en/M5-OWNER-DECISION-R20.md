# M5 R20 owner decision — GO for targeted C-only two-domain settlement verification

Status: final owner decision recorded on 2026-12-20 under the owner message
that after the read-only R19 probe comparison, the missing sanitized failed
diagnostic, and a corrected probe client with a hermetic request test, there
must be “poi nuovo freeze e GO per la sola prova C-only”, avoiding identical
retries and leaving R19 untouched. **GO** only for the targeted R20 C-only
two-slot settlement verification `m5-measured-r20` under the frozen R20
protocol, freeze, runner, policy v3, corrected probe client, persistent
baselines, configs, run order, helper, binaries, evaluator and capacity plan.
Release remains **NO-GO / withheld**; R19 remains failed/untouched (zero
slots, zero campaign spend, no state.db); R18/R17/R16/R15/R12 and all
historical evidence remain preserved; no historical probe/result is reused and
no A/B is authorized.

## Recorded owner decisions

1. **R20 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r20-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r20-s02-p2-r1-c`), campaign `m5-measured-r20`, on code candidate
   `f8bb299217fc1c3c7b1733454f83e6bdc58107a9` (`f8bb299`). No A/B slot; no
   R19/R18/R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; short deadline
   **2 hours**; unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R20 non-counted provider USD
   probe for both `opencode-go/deepseek-v4.1-flash` and
   `opencode-go/claude-haiku-5-5` through `scripts/m5/usd_probe.py` (system
   curl, explicit User-Agent/headers, private key config, single attempt, no
   retry, sanitized diagnostic saved for success or failure including status,
   error code and Cloudflare ray when present, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (local preparation observed `90489462784` bytes free, above threshold),
   Podman policy only stopped default + exact stopped R12 with no active R12
   processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks both
   slots and is recorded; R19 is not retried.
4. **Policy v3:** I169 verdict depends on recorded lifecycle admission passage
   (`admission_passed`) rather than a generic later `discovery:` recovery
   word; specific historical-audit failures still stop before slot 2; no
   automatic resume/replay.
5. **Success boundary:** R20 verifies the cross-domain settlement fix (I172)
   and recorded I169 verdict (I173) only. Slot-2 product-level failure after a
   durable settled lifecycle result is distinct and does not trigger A/B. Even
   a pass does not demonstrate the functional release threshold; release
   remains NO-GO pending full independent C evaluation and owner sign-off.
6. **Historical preservation:** R19, R18 and R17/R16/R15/R12 remain untouched;
   R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `f8bb299217fc1c3c7b1733454f83e6bdc58107a9` |
| Freeze package docs commit | `64d0ded573b11e6cf3f65359250ae26afb818dc9` |
| R20 protocol body SHA-256 | `bfd34be21f88837c9493e84e0bfde7b07df9dcfbe1441c226cfc2ab5215048bc` |
| R20 protocol file SHA-256 | `3d04b518003afb1a552f6ed0d49e5df5ed97505459cbfa8e4b66628e0cb7d108` |
| R20 freeze record SHA-256 | `1ab20438b306f809f41b95c1ea48e1d810efc0b0c54be6c3c30401360f3fe332` |
| R20 capacity plan SHA-256 | `74cf70b561e0465364ad0a65dbf76e6d0651a9ecc2e9dadf61ecd56c4553dacf` |
| R20 runner SHA-256 | `cfb04718c9849bc8371da47b3e033a6b12c2bb7112ead4ab9f2cc11cf91067dd` |
| R20 corrected probe client SHA-256 | `37caf4ca87a76529559dcdfa494941288a15967f1f40f0ad6ca0574b055791c3` |
| R20 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R20 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R20 arm C configs manifest | `e1c72e1ad3e642a6d6a62b5afc28571f43bab4010ddca604633446b87901652c` |
| R20 arm C configs `manifest.sha256` | `eadfec69b6089a9000d351258f580b0464e7074b0358d48439f911b74fb8b068` |
| Host / guest / relay binaries | `ef079efb…0038b` / `34cbd634…2fb5b` / `be031bd7…5fb` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r20` / `r20-s01-p1-r1-c`, `r20-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r20/20261220T170000Z` |
| R20 preparation evidence | `~/AIorchestrator/m5-freeze-r20/20261220T170000Z/` |

This decision authorizes only the targeted two-slot C-only settlement
verification; release remains NO-GO and the functional threshold still
requires a later full demonstration.
