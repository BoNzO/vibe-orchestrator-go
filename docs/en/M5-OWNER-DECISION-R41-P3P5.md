# M5 R41 P3-P5 owner decision — GO for targeted C-only P3–P5 quality and reliable completion

Status: final owner decision recorded on 2026-12-22 (UTC) after the owner
confirmed explicit GO for the frozen R41 P3-P5 package (`373ed75` code
candidate, `e697c4f` freeze package) for only the three C-only P3–P5 slots,
with the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`
productive attempts per task, and token caps `max_input_tokens=16000000`,
`max_output_tokens=393216`. **GO** only for the targeted R41 P3-P5 trial
`m5-measured-r41` / `r41-s01-p3-r1-c`, `r41-s02-p4-r1-c`, `r41-s03-p5-r1-c`.
Release remains **NO-GO / withheld**; R40 is closed FAIL and preserved (DB
`open`, never resumed); R39/R38/R37/R36 closed FAIL and preserved; R35 P2-only
closed PASS and preserved; R34 was never run (NO-GO); R33/R32/R31/R30/R29/R28/
R27/R26/R25/R24/R23/R22 are closed and preserved (R28/R27 etc. never
resumed); R21/R20/R19 remain stopped/failed untouched; R18/R17/R16/R15/R12 and
all historical evidence remain preserved; no historical probe/result is reused
and no A/B is authorized. All prior live results remain diagnostic only and
are not transferable to the final C-only 15-slot qualification.

## Recorded owner decisions

1. **R41 P3-P5 GO:** authorize exactly three consecutive arm C slots on fresh
   fixtures and fresh per-slot VMs: slot 1 `P3-R1-C` (`r41-s01-p3-r1-c`),
   slot 2 `P4-R1-C` (`r41-s02-p4-r1-c`), slot 3 `P5-R1-C`
   (`r41-s03-p5-r1-c`), campaign `m5-measured-r41`, on code candidate
   `373ed75d9fbee9291a0dfae891ab56f8ff516083` (`373ed75`). No P1/P2 slot; no
   A/B slot; no R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/
   R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or
   root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   productive attempts per task remains frozen per `M5-RATIFICATION` (contained
   aborted `unknown` attempts stay in audit but do not consume productive
   budget); deadline **2 hours**; unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R41 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r41:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks all
   slots and is recorded; R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/
   R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete fixes being live-verified:** planner task-local acceptance file
   ownership (every file needed for that task's own acceptance criteria;
   no criteria depending only on another task's files) and compact plan prompt
   (I180); bounded planner retries up to two (three total attempts, I182);
   reviewer/supervisor compatibility rule forbidding blocking REWORK that
   breaks existing tests outside task files (I188); contained requeue after
   productive rework bounded to MaxAttempts+1 rows (I185/I186); 300s M2
   request timeout and always-clean relay cleanup returning joined revoke
   error fail-closed (I187); verifier `/tmp` 256m exec + 3072m memory and
   4096m VM (I184); task-scope P3–P5 checks I177; all prior fixes retained.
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
   slots pending (no retry). R41 P3/P4/P5 passes require each run `completed`,
   verification and review successful, `public_checks_passed: true`, no open
   incident/pending intent/unknown call/reservation, and project public PRD
   contract satisfaction; the independent protected evaluator remains separate
   and signed. Release remains NO-GO pending the later C-only 15-slot
   qualification of the definitive candidate, >=135/150 signed independent
   evaluation, applicable security/recovery gates and separate owner release
   sign-off. A failure leaves R41 preserved and does not start A/B or resume
   historical runs.
8. **Historical preservation and R28 clarification:** R28 stays closed FAIL
   and preserved (DB `open`) and is never resumed or reused; R40/R39/R38/R37/
   R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/
   R18/R17/R16/R15/R12 remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `373ed75d9fbee9291a0dfae891ab56f8ff516083` |
| Freeze package docs commit | `e697c4f` |
| R41 P3-P5 protocol body SHA-256 | `3afad222e7b419bcc779cceaf00c3c97554d400f510c22b603dba98044c1d61e` |
| R41 P3-P5 protocol file SHA-256 | `990014c062d127d90c9398a1eec316db323ff7ecf86aa2a7db2be0aa1a6ae1e4` |
| R41 P3-P5 freeze record SHA-256 | `5a95f618daddea9881cc1e057b394ec25db9c2d1ae6626f1ea7611f05529d724` |
| R41 P3-P5 capacity plan SHA-256 | `045e2673088734fc61cbd2074c0fcd9220bcb0dec0ed85202af60e3a21db3308` |
| R41 P3-P5 runner SHA-256 | `e24bf455b657524ee9b06333195c2cae070431ca8724768467dd585b92dfd810` |
| R41 P3-P5 config renderer SHA-256 | `778494d489f3c87a08a1b3b865606e3daa1608473b66e648990f7e27b29dd014` |
| R41 P3-P5 package anti-drift test SHA-256 | `ffd7c3baf0bd329f456e94e5fea8115df1c28827cf05eb16746f21c24c2e8358` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R41 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R41 P3-P5 run order SHA-256 | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R41 arm C configs manifest | `96cf5f2740a60512a2ee9e41d1a16d4624aa80789f6137fabb9f43ba427660d6` |
| R41 arm C configs `manifest.sha256` | `03482d04ad55fc9e5385ee0c754c01147a45afb8ce906634e7cbe7416fd7be03` |
| Host / guest / relay binaries | `9fbe38d2…fdb6` / `505b144c…f5cc` / `91d7bfd6…7c64` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r41` / `r41-s01-p3-r1-c`, `r41-s02-p4-r1-c`, `r41-s03-p5-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r41/20261222T130000Z` |
| R41 preparation evidence | `~/AIorchestrator/m5-freeze-r41-p3p5/20261222T130000Z/` |

This decision authorizes only the targeted three-slot P3–P5 C-only trial;
release remains NO-GO and the functional threshold still requires a later
separate C-only 15-slot qualification and owner release sign-off.
