# M5 R40 P3-P5 owner decision — GO for targeted C-only P3–P5 quality and reliable completion

Status: final owner decision recorded on 2026-12-22 (UTC) after the owner
confirmed explicit GO for the frozen R40 P3-P5 package (`db24a68` code
candidate, `d1b67b0` freeze package) for only the three C-only P3–P5 slots,
with the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`
productive attempts per task, and token caps `max_input_tokens=16000000`,
`max_output_tokens=393216`. **GO** only for the targeted R40 P3-P5 trial
`m5-measured-r40` / `r40-s01-p3-r1-c`, `r40-s02-p4-r1-c`, `r40-s03-p5-r1-c`.
Release remains **NO-GO / withheld**; R39 is closed FAIL and preserved (DB
`open`, never resumed); R38 is closed FAIL and preserved (DB `open`; 1 unknown
call/incident/pending intent preserved fail-closed); R37/R36 closed FAIL and
preserved; R35 P2-only closed PASS and preserved; R34 was never run (NO-GO);
R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 are closed and preserved
(R28/R27 etc. never resumed); R21/R20/R19 remain stopped/failed untouched;
R18/R17/R16/R15/R12 and all historical evidence remain preserved; no
historical probe/result is reused and no A/B is authorized. All prior live
results remain diagnostic only and are not transferable to the final C-only
15-slot qualification.

## Recorded owner decisions

1. **R40 P3-P5 GO:** authorize exactly three consecutive arm C slots on fresh
   fixtures and fresh per-slot VMs: slot 1 `P3-R1-C` (`r40-s01-p3-r1-c`),
   slot 2 `P4-R1-C` (`r40-s02-p4-r1-c`), slot 3 `P5-R1-C`
   (`r40-s03-p5-r1-c`), campaign `m5-measured-r40`, on code candidate
   `db24a688c1f313b06013affff4a1b5d5e894d074` (`db24a68`). No P1/P2 slot; no
   A/B slot; no R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/
   R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root
   reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   productive attempts per task remains frozen per `M5-RATIFICATION` (contained
   aborted `unknown` attempts stay in audit but do not consume productive
   budget); deadline **2 hours**; unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R40 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r40:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks all
   slots and is recorded; R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/
   R26/R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete fixes being live-verified:** compact planner prompt without the
   over-constraining expected-files sentence that caused R39 P5 deterministic
   8192-token planning failures, while keeping canonical expected-files/
   completeness/no-cross-task-placeholder rules, bounded planner retry and
   clean guest REPLAN; reviewer/supervisor compatibility rule forbidding
   blocking REWORK whose fix would break existing tests outside task files
   (I188); contained aborted execution requeues for replacement while
   `MaxAttempts > 1 && N <= MaxAttempts` bounded to `MaxAttempts+1` total rows
   even after productive attempts, with matching requeued/blocked sentinel and
   productive-only attempt budget (I185/I186); 300s M2 request timeout and
   always-clean relay cleanup returning joined revoke error fail-closed (I187);
   verifier `/tmp` 256m exec + 3072m memory and 4096m VM (I184); all prior
   fixes retained.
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
   slots pending (no retry). R40 P3/P4/P5 passes require each run `completed`,
   verification and review successful, `public_checks_passed: true`, no open
   incident/pending intent/unknown call/reservation, and project public PRD
   contract satisfaction; the independent protected evaluator remains separate
   and signed. Release remains NO-GO pending the later C-only 15-slot
   qualification of the definitive candidate, >=135/150 signed independent
   evaluation, applicable security/recovery gates and separate owner release
   sign-off. A failure leaves R40 preserved and does not start A/B or resume
   historical runs.
8. **Historical preservation and R28 clarification:** R28 stays closed FAIL
   and preserved (DB `open`) and is never resumed or reused; R39/R38/R37/R36/
   R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/
   R17/R16/R15/R12 remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `db24a688c1f313b06013affff4a1b5d5e894d074` |
| Freeze package docs commit | `d1b67b0` |
| R40 P3-P5 protocol body SHA-256 | `2253bb38873694489781abacab90c1ff260da2e2aad9519e597055c8d463d28f` |
| R40 P3-P5 protocol file SHA-256 | `b0c44684fa93cdd21defd973754725235d32bc8343568182f479e4633a0fdedd` |
| R40 P3-P5 freeze record SHA-256 | `e86bf87c41f214d9a740d10b671a5bb7e5271472b510e5208c0cb93c6e7bdbbe` |
| R40 P3-P5 capacity plan SHA-256 | `11ea93ececc698e2530b57e98fb7c4c88f61931b7bd49366e6d03edd959f2ab7` |
| R40 P3-P5 runner SHA-256 | `075ec2dbc8b08951b34f704c1b105447dd6ee61a33c7c78c0025218a637c7558` |
| R40 P3-P5 config renderer SHA-256 | `5b9fa0e25d9b905758c8f59068ce7e632ea440b435ff9a002c7a843c23f76d5f` |
| R40 P3-P5 package anti-drift test SHA-256 | `922941840051461fa02dc9f8c50df02b5d5abf72acbc9ac595cca140dc4fc108` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R40 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R40 P3-P5 run order SHA-256 | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R40 arm C configs manifest | `6e0299f372cc950764d2be5cd85305812e59f4dc5d5794d29b5ce2b4eff4cc80` |
| R40 arm C configs `manifest.sha256` | `2e2575fb5bbd7d7efa284ba0bba0292b84e5b2951dda4da5cf9e98a3dab7928e` |
| Host / guest / relay binaries | `c7ed40d4…94f6` / `3ecb6985…e6b9` / `91d7bfd6…7c64` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r40` / `r40-s01-p3-r1-c`, `r40-s02-p4-r1-c`, `r40-s03-p5-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r40/20261222T120000Z` |
| R40 preparation evidence | `~/AIorchestrator/m5-freeze-r40-p3p5/20261222T120000Z/` |

This decision authorizes only the targeted three-slot P3–P5 C-only trial;
release remains NO-GO and the functional threshold still requires a later
separate C-only 15-slot qualification and owner release sign-off.
