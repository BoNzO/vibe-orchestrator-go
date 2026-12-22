# M5 R39 P3-P5 owner decision — GO for targeted C-only P3–P5 quality and reliable completion

Status: final owner decision recorded on 2026-12-22 (UTC) after the owner
confirmed explicit GO for the frozen R39 P3-P5 package (`07ffa4d` code
candidate, `8e932e4` freeze package) for only the three C-only P3–P5 slots,
with the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`
productive attempts per task, and token caps `max_input_tokens=16000000`,
`max_output_tokens=393216`. **GO** only for the targeted R39 P3-P5 trial
`m5-measured-r39` / `r39-s01-p3-r1-c`, `r39-s02-p4-r1-c`, `r39-s03-p5-r1-c`.
Release remains **NO-GO / withheld**; R38 is closed FAIL and preserved (DB
`open`, never resumed; 1 unknown call/open incident/pending intent preserved
fail-closed); R37/R36 closed FAIL and preserved; R35 P2-only closed PASS and
preserved; R34 was never run (NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/
R23/R22 are closed and preserved (R28/R27 etc. never resumed); R21/R20/R19
remain stopped/failed untouched; R18/R17/R16/R15/R12 and all historical
evidence remain preserved; no historical probe/result is reused and no A/B is
authorized. All prior live results remain diagnostic only and are not
transferable to the final C-only 15-slot qualification.

## Recorded owner decisions

1. **R39 P3-P5 GO:** authorize exactly three consecutive arm C slots on fresh
   fixtures and fresh per-slot VMs: slot 1 `P3-R1-C` (`r39-s01-p3-r1-c`),
   slot 2 `P4-R1-C` (`r39-s02-p4-r1-c`), slot 3 `P5-R1-C`
   (`r39-s03-p5-r1-c`), campaign `m5-measured-r39`, on code candidate
   `07ffa4deec7a2744aea59c3332bf6c70ce1736c7` (`07ffa4d`). No P1/P2 slot; no
   A/B slot; no R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/
   R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root
   reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   productive attempts per task remains frozen per `M5-RATIFICATION` (contained
   aborted `unknown` attempts stay in audit but do not consume productive
   budget); deadline **2 hours**; unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R39 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r39:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks all
   slots and is recorded; R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/
   R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete fixes being live-verified:** M2 real-provider per-request timeout
   cap 300s and contained cleanup always stopping/removing the per-intent relay
   even when grant revocation reports upstream uncertainty, returning joined
   revoke error fail-closed (I187); planner expected_files including existing
   test files whose assertions on changed CLI or JSON output become stale and
   reviewer/supervisor forbidding blocking REWORK incompatible with existing
   tests outside the task files list (I188); all R38-passing fixes retained
   (verifier `/tmp` 256m exec + 3072m memory, 4096m VM, productive attempt
   budget I186, contained worker bounded rework I185, task-scope P3–P5 checks
   I177, contained read-only relay cleanup I183, reverted planner prompt I180,
   bounded planner retry I182, clean guest REPLAN stop I181, reviewer REPLAN
   boundary I148, response ceiling I162, run-namespaced repair I177, PRD
   constraints I179, failure excerpts I175, task-increment review scope I148).
5. **Gate split and repair:** task-scope verification runs repository
   build/vet/test checks; run scope runs project go-test. Failed run-scope
   manifests create at most `MaxAttempts` durable repair tasks over plan
   authorized expected files with the finding in the developer prompt;
   completion remains blocked until fresh run manifest green or repair budget
   exhausted (I177); repair task IDs are run-namespaced.
6. **Task-increment review scope:** reviewer R and supervisor X judge only the
   listed task files against task acceptance criteria at their interfaces;
   unchanged callers and later-task wiring outside the task file list are out
   of scope, a concern requiring outside files is not blocking and must not
   choose REWORK, and REWORK is reserved for critical/major in-scope findings
   while minor notes never block APPROVE (I148).
7. **Slot continuation and success boundary:** the runner proceeds to the next
   fresh-domain slot after a product failure with zero unknown calls/incidents/
   pending intents, and stops closed on any infrastructure, unknown-cost,
   incident, pending-intent, teardown or capacity failure leaving remaining
   slots pending (no retry). R39 P3/P4/P5 passes require each run `completed`,
   verification and review successful, `public_checks_passed: true`, no open
   incident/pending intent/unknown call/reservation, and project public PRD
   contract satisfaction; the independent protected evaluator remains separate
   and signed. Release remains NO-GO pending the later C-only 15-slot
   qualification of the definitive candidate, >=135/150 signed independent
   evaluation, applicable security/recovery gates and separate owner release
   sign-off. A failure leaves R39 preserved and does not start A/B or resume
   historical runs.
8. **Historical preservation and R28 clarification:** R28 stays closed FAIL
   and preserved (DB `open`) and is never resumed or reused; R38/R37/R36/R35/
   R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/
   R16/R15/R12 remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `07ffa4deec7a2744aea59c3332bf6c70ce1736c7` |
| Freeze package docs commit | `8e932e4` |
| R39 P3-P5 protocol body SHA-256 | `53d7207e7af434a49532c6c60931a0ae3eb2ff9dd8a8aac2331ebd099f8d5960` |
| R39 P3-P5 protocol file SHA-256 | `d3ec701dd993f865497da015757411ad76e51ef36e84c2b68d9f43d168723105` |
| R39 P3-P5 freeze record SHA-256 | `877855fda6e9bb41e63131ff5883701c6a0097f20cd8b6cd498e3e364af84204` |
| R39 P3-P5 capacity plan SHA-256 | `7cda9102104cd7922e2737c15614dfd495ce1193ef5cf07513b954d3c2887c65` |
| R39 P3-P5 runner SHA-256 | `52537161ecf1c0a5133d4b9162eb5a2c143e979a1cd94e62f4add0b17eb7abbc` |
| R39 P3-P5 config renderer SHA-256 | `12f36606994566a191ff1dde6147d2f399e78eb80cb6aec090081843c21baa8f` |
| R39 P3-P5 package anti-drift test SHA-256 | `c6940bb01e08c8fbb5e4868c3e358308e5e82de1dd93dc0c857afd3c14eae9c3` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R39 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R39 P3-P5 run order SHA-256 | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R39 arm C configs manifest | `e44f832298dc70b405e2c126ccda66364c432784b0ed1d6821cc5fc4a6ecd472` |
| R39 arm C configs `manifest.sha256` | `bacad164b57bf0d1b09fdfb0d69ee9d082f3874be5ce09ec273f0366532621ca` |
| Host / guest / relay binaries | `4e80c5e5…83c1` / `1f67263f…de79` / `91d7bfd6…7c64` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r39` / `r39-s01-p3-r1-c`, `r39-s02-p4-r1-c`, `r39-s03-p5-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r39/20261222T110000Z` |
| R39 preparation evidence | `~/AIorchestrator/m5-freeze-r39-p3p5/20261222T110000Z/` |

This decision authorizes only the targeted three-slot P3–P5 C-only trial;
release remains NO-GO and the functional threshold still requires a later
separate C-only 15-slot qualification and owner release sign-off.
