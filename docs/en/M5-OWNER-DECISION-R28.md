# M5 R28 owner decision — GO for targeted C-only P1/P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-21 after the owner confirmed
explicit GO for the frozen R28 package (`bd73548` code candidate, `7cea4aa`
prospective freeze package) for only the two C-only P1/P2 slots, with the
same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`, and token
caps `max_input_tokens=16000000`, `max_output_tokens=393216`. **GO** only for
the targeted R28 C-only two-slot trial `m5-measured-r28`. Release remains
**NO-GO / withheld**; R27 remains frozen and unrun after owner NO-GO; R26/
R25/R24/R23 are closed FAIL and preserved (DB `open`, never resumed); R22
remains closed and preserved; R21/R20/R19 remain stopped/failed untouched;
R18/R17/R16/R15/R12 and all historical evidence remain preserved; no
historical probe/result is reused and no A/B is authorized.

## Recorded owner decisions

1. **R28 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r28-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r28-s02-p2-r1-c`), campaign `m5-measured-r28`, on code candidate
   `bd7354882241e2488bc0ee1a5c9ce2bf661f3933` (`bd73548`). No A/B slot; no
   R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe,
   result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   remains frozen per `M5-RATIFICATION`; deadline **2 hours**; unknown/
   unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R28 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r28:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (preparation observed `86845104128` bytes free, `80.88 GiB`, with
   regenerable Go caches cleared), Podman policy only stopped default + exact
   stopped R12 with no active R12 processes, persistent baseline/config/order/
   cap/policy/binary/helper/evaluator verification. Any probe or live preflight
   failure blocks both slots and is recorded; R27/R26/R25/R24/R23/R22/R21/R20/
   R19 are not retried.
4. **Concrete P1/P2 changes being live-verified:** P1 planner prompt requires
   canonical repository-relative file paths in `expected_files` (I178);
   P2 developer attempt prompts carry authoritative mapped PRD requirement
   text and acceptance criteria plus bounded latest-attempt review and
   failed-gate feedback (I179). The prompt audit confirmed R26 P2 task 2
   attempt 2 received the review rework reason but not the mapped PRD
   constraint, and no failed test existed before attempt 2.
5. **Gate split and repair:** task-scope verification runs repository
   `go build ./...`, `go vet ./...`, and repository `go test ./...` without
   the run-only public PRD acceptance file; run scope restores the public
   acceptance file and runs `go test ./...` including it. Failed run-scope
   manifests create at most `MaxAttempts` durable repair tasks over the union
   of plan-authorized expected files with the finding in the developer prompt;
   completion remains blocked until fresh run manifest green or repair budget
   exhausted (I177), including through the guest remote loop protocol via the
   typed `loop_checks_failed` class. Failure-focused excerpts remain
   bounded/redacted (I175).
6. **Task-increment review scope:** reviewer R and supervisor X judge only the
   listed task files against task acceptance criteria at their interfaces;
   unchanged callers and later-task wiring outside the task file list are out
   of scope, a concern requiring outside files is not blocking and must not
   choose REWORK, and REWORK is reserved for critical/major in-scope findings
   while minor notes never block APPROVE (I148).
7. **Success boundary:** R28 live pass requires both runs `completed`,
   verification and review successful, `public_checks_passed: true` for both
   slots, no open incident/pending intent/unknown call/reservation, and P1/P2
   public contract satisfaction; the independent protected evaluator remains
   separate and signed. Even a pass triggers only a separately authorized
   C-only 15-slot qualification (P1–P5 x3); release remains NO-GO pending
   >=135/150 signed independent C evaluation, applicable security/recovery
   gates and separate owner release sign-off. A failure leaves R28 preserved
   and does not start A/B or resume R27/R26/R25/R24/R23/R22.
8. **Historical preservation:** R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/
   R16/R15/R12 remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `bd7354882241e2488bc0ee1a5c9ce2bf661f3933` |
| Freeze package docs commit | `7cea4aa` |
| R28 protocol body SHA-256 | `67185fc124a74166cfbcb69a4830641dd07a00befb0acfa64bca0dbe814eb2b7` |
| R28 protocol file SHA-256 | `92baeb33e0d4a01c513365db9448ab0bae356a6488d89a9ae0366bb8c0f1a54d` |
| R28 freeze record SHA-256 | `05e9870a330334ba32db0a3a080b262e9dc005bd80b91822b5d19a1bc3c4b33d` |
| R28 capacity plan SHA-256 | `317ed5963b4ccb0424868be22a71cb86e37c030ac679c0f6f6e2c9968a0a8b8d` |
| R28 runner SHA-256 | `045219a4ac76731aca2a8ef4425f3edbbda55466828db3c1f4c7a8f374bdfcc0` |
| R28 config renderer SHA-256 | `a137c31799fb32d3ad26710a702fd406b9c1e88d3e9e874c6cfb1a741bd0be4a` |
| R28 package anti-drift test SHA-256 | `2fd214c34215823f25cce040b360b26320d9768a214989e7f037cca76916e834` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R28 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R28 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R28 arm C configs manifest | `3ea3a2fde249c108c333808b9631f743008b623fc5650bacf04e38e2e9dd6ed3` |
| R28 arm C configs `manifest.sha256` | `0799c252d32b6d5e735771485e46ac278fd8386f385c5badb0f88c112b8f0f5d` |
| Host / guest / relay binaries | `1295f35a…439f` / `09d45c9a…6e44` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r28` / `r28-s01-p1-r1-c`, `r28-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r28/20261221T090000Z` |
| R28 preparation evidence | `~/AIorchestrator/m5-freeze-r28/20261221T090000Z/` |

This decision authorizes only the targeted two-slot P1/P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only qualification and owner release sign-off.
