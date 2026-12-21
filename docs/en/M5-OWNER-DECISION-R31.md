# M5 R31 owner decision — GO for targeted C-only P1/P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-21 after the owner confirmed
explicit GO for the frozen R31 package (`17242bc` code candidate, `8c59968`
prospective freeze package) for only the two C-only P1/P2 slots, with the
same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`, and token
caps `max_input_tokens=16000000`, `max_output_tokens=393216`. **GO** only for
the targeted R31 C-only two-slot trial `m5-measured-r31`. Release remains
**NO-GO / withheld**; R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved
(DB `open`, never resumed; R27 unrun after NO-GO); R22 remains closed and
preserved; R21/R20/R19 remain stopped/failed untouched; R18/R17/R16/R15/R12
and all historical evidence remain preserved; no historical probe/result is
reused and no A/B is authorized.

## Recorded owner decisions

1. **R31 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r31-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r31-s02-p2-r1-c`), campaign `m5-measured-r31`, on code candidate
   `17242bcbd2839641b2f91bab2a183587f0166646` (`17242bc`). No A/B slot; no
   R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12
   fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   remains frozen per `M5-RATIFICATION`; deadline **2 hours**; unknown/
   unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R31 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r31:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (preparation observed `86991749120` bytes free, `81.02 GiB`, after
   clearing regenerable Go/staticcheck/updater caches), Podman policy only
   stopped default + exact stopped R12 with no active R12 processes,
   persistent baseline/config/order/cap/policy/binary/helper/evaluator
   verification. Any probe or live preflight failure blocks both slots and is
   recorded; R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete changes being live-verified:** guest loops stop blocked with
   `replan requested; owner replan required` without local replan error
   (I181); Planner X prompt resolves contradictions/open questions into
   concrete internally consistent acceptance criteria and exact compatibility
   rules such as absent JSON field vs empty value (I180); reviewer R and
   supervisor X reserve REPLAN for plans unsatisfiable in task scope and
   request REWORK with concrete in-scope fix when compatible implementation
   exists (I148). Per-model response ceiling (2 MiB token-priced / 1 MiB
   character-priced, I162) and planner expected-files completeness/no
   cross-task placeholder stubs (I180) remain from R30.
5. **Gate split and repair:** task-scope verification runs repository
   `go build ./...`, `go vet ./...`, and repository `go test ./...` without
   the run-only public PRD acceptance file; run scope restores the public
   acceptance file and runs `go test ./...` including it. Failed run-scope
   manifests create at most `MaxAttempts` durable repair tasks over the union
   of plan-authorized expected files with the finding in the developer prompt;
   completion remains blocked until fresh run manifest green or repair budget
   exhausted (I177), including through the guest remote loop protocol via the
   typed `loop_checks_failed` class; repair task IDs are run-namespaced and
   absent run-only protected tests never justify BLOCKED/REWORK (I148/I177).
   Failure-focused excerpts remain bounded/redacted (I175). Developer prompts
   carry mapped PRD constraints and bounded review/gate feedback (I179).
6. **Task-increment review scope:** reviewer R and supervisor X judge only the
   listed task files against task acceptance criteria at their interfaces;
   unchanged callers and later-task wiring outside the task file list are out
   of scope, a concern requiring outside files is not blocking and must not
   choose REWORK, and REWORK is reserved for critical/major in-scope findings
   while minor notes never block APPROVE (I148).
7. **Success boundary:** R31 live pass requires both runs `completed`,
   verification and review successful, `public_checks_passed: true` for both
   slots, no open incident/pending intent/unknown call/reservation, and P1/P2
   public contract satisfaction; the independent protected evaluator remains
   separate and signed. Even a pass triggers only a separately authorized
   C-only 15-slot qualification (P1–P5 x3); release remains NO-GO pending
   >=135/150 signed independent C evaluation, applicable security/recovery
   gates and separate owner release sign-off. A failure leaves R31 preserved
   and does not start A/B or resume R30/R29/R28/R27/R26/R25/R24/R23/R22.
8. **Historical preservation:** R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/
   R19/R18/R17/R16/R15/R12 remain untouched; R12 VM remains stopped and
   preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `17242bcbd2839641b2f91bab2a183587f0166646` |
| Freeze package docs commit | `8c59968` |
| R31 protocol body SHA-256 | `f0a283f1a9af0e2bc27f935975fc112854645728bb43cf3c1be51cafdea10d64` |
| R31 protocol file SHA-256 | `0f2f75e04366baf3777b35c3a5e3b5ec08eae726fd8b4db333af17e511431652` |
| R31 freeze record SHA-256 | `f27fbe75ac5474131c023219075a3d06baa646db5b6018b0dc500ccf9fae9235` |
| R31 capacity plan SHA-256 | `5fed409264698ee61415bc115475a800ad29c4f37f740adec79c5ccdb750bca4` |
| R31 runner SHA-256 | `680ce6a12cd9ae706e0d77f00b0a0eb678934d843bf95b0f29a62cc377dfb279` |
| R31 config renderer SHA-256 | `ae1f2bcfe7a06e893701d55757ba8bf503f3fca9b4f470bfc817716cac8ba861` |
| R31 package anti-drift test SHA-256 | `b982a8ab922a700f25bc46127fb0a14b759e28ae6fb9f74419c014e4400da9ef` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R31 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R31 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R31 arm C configs manifest | `589b111da4e76e3cf952efa57f18326f79804faab8e28d1b9f38ff2438f818a5` |
| R31 arm C configs `manifest.sha256` | `4d1f3d6227277d8249e94c0f40fe38691013a067c0a3ba52545b3775f5a8dd3a` |
| Host / guest / relay binaries | `7f668f88…b2e2` / `213554b0…0fbe` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r31` / `r31-s01-p1-r1-c`, `r31-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r31/20261221T150000Z` |
| R31 preparation evidence | `~/AIorchestrator/m5-freeze-r31/20261221T150000Z/` |

This decision authorizes only the targeted two-slot P1/P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only qualification and owner release sign-off.
