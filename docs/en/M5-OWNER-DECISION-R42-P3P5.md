# M5 R42 P3-P5 owner decision — GO for targeted C-only P3–P5 quality and reliable completion

Status: final owner decision recorded on 2026-12-22 (UTC) after the owner
confirmed explicit GO for the frozen R42 P3-P5 package (`dc7b8a1` code
candidate, `5eb2e41` freeze package) for only the three C-only P3–P5 slots,
with the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`
productive attempts per task, and token caps `max_input_tokens=16000000`,
`max_output_tokens=393216`. **GO** only for the targeted R42 P3-P5 trial
`m5-measured-r42` / `r42-s01-p3-r1-c`, `r42-s02-p4-r1-c`, `r42-s03-p5-r1-c`.
Release remains **NO-GO / withheld**; R41 is closed FAIL and preserved (DB
`open`, never resumed); R40/R39/R38/R37/R36 closed FAIL and preserved; R35
P2-only closed PASS and preserved; R34 was never run (NO-GO); R33/R32/R31/
R30/R29/R28/R27/R26/R25/R24/R23/R22 are closed and preserved (R28/R27 etc.
never resumed); R21/R20/R19 remain stopped/failed untouched; R18/R17/R16/
R15/R12 and all historical evidence remain preserved; no historical probe/
result is reused and no A/B is authorized. All prior live results remain
diagnostic only and are not transferable to the final C-only 15-slot
qualification.

## Recorded owner decisions

1. **R42 P3-P5 GO:** authorize exactly three consecutive arm C slots on fresh
   fixtures and fresh per-slot VMs: slot 1 `P3-R1-C` (`r42-s01-p3-r1-c`),
   slot 2 `P4-R1-C` (`r42-s02-p4-r1-c`), slot 3 `P5-R1-C`
   (`r42-s03-p5-r1-c`), campaign `m5-measured-r42`, on code candidate
   `dc7b8a139c5b5a20076f8671f81739e6a00a158b` (`dc7b8a1`). No P1/P2 slot; no
   A/B slot; no R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/
   R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result
   or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   productive attempts per task remains frozen per `M5-RATIFICATION` (contained
   aborted `unknown` attempts stay in audit but do not consume productive
   budget); deadline **2 hours**; unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R42 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r42:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks all
   slots and is recorded; R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/
   R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete fixes being live-verified:** planner expected_files include
   existing test files whose assertions on changed output/counters become
   stale, task-local acceptance ownership and compact plan guidance (I180);
   bounded planner retries up to two (three total attempts, I182); reviewer/
   supervisor compact JSON and read-only reviewer/supervisor retries up to two
   on contained `invalid event stream` without consuming task attempts (I189);
   reviewer/supervisor compatibility rule against breaking existing tests
   outside task files (I188); contained requeue after productive rework bounded
   MaxAttempts+1 (I185/I186); 300s M2 timeout and always-clean relay cleanup
   (I187); verifier `/tmp` 256m exec + 3072m memory and 4096m VM (I184);
   task-scope P3–P5 checks I177; all prior fixes retained.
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
   slots pending (no retry). R42 P3/P4/P5 passes require each run `completed`,
   verification and review successful, `public_checks_passed: true`, no open
   incident/pending intent/unknown call/reservation, and project public PRD
   contract satisfaction; the independent protected evaluator remains separate
   and signed. Release remains NO-GO pending the later C-only 15-slot
   qualification of the definitive candidate, >=135/150 signed independent
   evaluation, applicable security/recovery gates and separate owner release
   sign-off. A failure leaves R42 preserved and does not start A/B or resume
   historical runs.
8. **Historical preservation and R28 clarification:** R28 stays closed FAIL
   and preserved (DB `open`) and is never resumed or reused; R41/R40/R39/R38/
   R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/
   R19/R18/R17/R16/R15/R12 remain untouched; R12 VM remains stopped and
   preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `dc7b8a139c5b5a20076f8671f81739e6a00a158b` |
| Freeze package docs commit | `5eb2e41` |
| R42 P3-P5 protocol body SHA-256 | `2ce83872f13fa84d72a26392c44f3d8c5da9b8ecdf06d3b60b7289f6c7f577e4` |
| R42 P3-P5 protocol file SHA-256 | `aa9c4e488118dbefed15bc832a3c3b90d40af12fde42c9bf39a5471bafa6c5f5` |
| R42 P3-P5 freeze record SHA-256 | `3fbc343b3aae95ac1e33d3c14fc5438d85b449d44f77816111722eea66d5ffdd` |
| R42 P3-P5 capacity plan SHA-256 | `b327d20413d60b26336f8fc502a5594a15d37804878731dbb6a7b83a1210c40a` |
| R42 P3-P5 runner SHA-256 | `3188406508686cbdf53dce9042d5e7ced2fcbf62c427f26c9916caa4207c2238` |
| R42 P3-P5 config renderer SHA-256 | `f16910b3309fb20f4bef8e3f9c1bd975e6a0c55faa3a20390e3d6562f841391a` |
| R42 P3-P5 package anti-drift test SHA-256 | `165ac5b21dc92e21571e75825fbeb224372d1d2e942d6c453e5e80b3e7f5d846` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R42 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R42 P3-P5 run order SHA-256 | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R42 arm C configs manifest | `820a4582c823f231eb24c3c50243c3a9db62a3ea3252676ad977062457c47376` |
| R42 arm C configs `manifest.sha256` | `9b96cb20afbda270b59fab710ffcf1d20852dd28754e340578d743ce7650ab69` |
| Host / guest / relay binaries | `1081cc6b…b22a` / `54fff23a…8402` / `91d7bfd6…7c64` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r42` / `r42-s01-p3-r1-c`, `r42-s02-p4-r1-c`, `r42-s03-p5-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r42/20261222T150000Z` |
| R42 preparation evidence | `~/AIorchestrator/m5-freeze-r42-p3p5/20261222T150000Z/` |

This decision authorizes only the targeted three-slot P3–P5 C-only trial;
release remains NO-GO and the functional threshold still requires a later
separate C-only 15-slot qualification and owner release sign-off.
