# M5 R25 owner decision — GO for targeted C-only P1/P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-20 after the owner confirmed
explicit GO for the frozen R25 package (`afe239f` code candidate, `a7d5fe0`
prospective freeze package) for only the two C-only P1/P2 slots, with the same
1.00 USD campaign/per-run cost caps and prospective token headroom
`max_input_tokens=16000000`, `max_output_tokens=393216`. **GO** only for the
targeted R25 C-only two-slot trial `m5-measured-r25`. Release remains
**NO-GO / withheld**; R24/R23 are closed FAIL and preserved (DB `open`, never
resumed; R24 slot 2 pending); R22 remains closed and preserved; R21/R20/R19
remain stopped/failed untouched; R18/R17/R16/R15/R12 and all historical
evidence remain preserved; no historical probe/result is reused and no A/B is
authorized.

## Recorded owner decisions

1. **R25 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r25-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r25-s02-p2-r1-c`), campaign `m5-measured-r25`, on code candidate
   `afe239fe77ca27ab07af4c19eea6315410a71c16` (`afe239f`). No A/B slot; no
   R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root
   reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; prospective run token
   caps `max_input_tokens=16000000`, `max_output_tokens=393216` (headroom only;
   cost cap remains 1.00 USD); deadline **2 hours**; unknown/unverifiable cost
   fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R25 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r25:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (preparation observed `94484975616` bytes free, `88.0 GiB`), Podman
   policy only stopped default + exact stopped R12 with no active R12
   processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks both
   slots and is recorded; R24/R23/R22/R21/R20/R19 are not retried.
4. **Gate split and repair:** task-scope verification runs repository
   `go build ./...`, `go vet ./...`, and repository `go test ./...` without
   the run-only public PRD acceptance file; run scope restores the public
   acceptance file and runs `go test ./...` including it. Failed run-scope
   manifests create at most `MaxAttempts` durable repair tasks over the union
   of plan-authorized expected files with the finding in the developer prompt;
   completion remains blocked until fresh run manifest green or repair budget
   exhausted (I177). Failure-focused excerpts remain bounded/redacted (I175).
5. **Success boundary:** R25 live pass requires both runs `completed`,
   verification and review successful, `public_checks_passed: true` for both
   slots, no open incident/pending intent/unknown call/reservation, and P1/P2
   public contract satisfaction; the independent protected evaluator remains
   separate and signed. Even a pass triggers only a separately authorized
   C-only 15-slot qualification (P1–P5 x3); release remains NO-GO pending
   >=135/150 signed independent C evaluation, applicable security/recovery
   gates and separate owner release sign-off. A failure leaves R25 preserved
   and does not start A/B or resume R24/R23/R22.
6. **Historical preservation:** R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12
   remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `afe239fe77ca27ab07af4c19eea6315410a71c16` |
| Freeze package docs commit | `a7d5fe0` |
| R25 protocol body SHA-256 | `553a0a1cd8ea5bccdd41f86b820aa1f759ca2a17a540df2607656359bf41501b` |
| R25 protocol file SHA-256 | `45c9729e61fce26c2aacb59346c58d989d779190ac71cda8c9e2b2d2701aa98f` |
| R25 freeze record SHA-256 | `98d60cfb6bc731c8357c9bd7da0bc5e9bbc527b92851245a0827865dd6b2281f` |
| R25 capacity plan SHA-256 | `409cccad09911c548f133103d9ad35d7dbc860d9e988d9b1db1d8829e0aacdad` |
| R25 runner SHA-256 | `29a3f02255908905dd6ed762b0a92b7ce1f5948e2ecb9095b9a065db975f2085` |
| R25 config renderer SHA-256 | `e24b1982532499cacbefe7f767c1a7ef4f15fef63593f00ffc57d07f7c1c0b9f` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R25 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R25 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R25 arm C configs manifest | `b874194bbbbe93b2410c0b745d3fd3a9c7394f986e5b36324af93a301117add9` |
| R25 arm C configs `manifest.sha256` | `b3dd23a1c7a27b23af9f33f46538105352653c079c83d8868bdf569ee0af46e8` |
| Host / guest / relay binaries | `23ffbc8f…0d5e` / `d8002982…92cb` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r25` / `r25-s01-p1-r1-c`, `r25-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r25/20261220T220000Z` |
| R25 preparation evidence | `~/AIorchestrator/m5-freeze-r25/20261220T220000Z/` |

This decision authorizes only the targeted two-slot P1/P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only qualification and owner release sign-off.
