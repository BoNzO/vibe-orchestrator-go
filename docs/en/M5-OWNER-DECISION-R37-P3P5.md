# M5 R37 P3-P5 owner decision — GO for targeted C-only P3–P5 quality and reliable completion

Status: final owner decision recorded on 2026-12-21 (UTC) after the owner
confirmed explicit GO for the frozen R37 P3-P5 package (`b66f2c7` code
candidate, `c3c1234` freeze package) for only the three C-only P3–P5 slots,
with the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`,
and token caps `max_input_tokens=16000000`, `max_output_tokens=393216`. **GO**
only for the targeted R37 P3-P5 trial `m5-measured-r37` /
`r37-s01-p3-r1-c`, `r37-s02-p4-r1-c`, `r37-s03-p5-r1-c`. Release remains
**NO-GO / withheld**; R36 is closed FAIL and preserved (DB `open`, never
resumed); R35 P2-only is closed PASS and preserved (DB `open`); R34 was never
run (NO-GO) and remains unrun; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/
R22 are closed and preserved (R28/R27 etc. never resumed); R21/R20/R19 remain
stopped/failed untouched; R18/R17/R16/R15/R12 and all historical evidence
remain preserved; no historical probe/result is reused and no A/B is
authorized. P1/P2 and R36 live results remain diagnostic only and are not
transferable to the final C-only 15-slot qualification.

## Recorded owner decisions

1. **R37 P3-P5 GO:** authorize exactly three consecutive arm C slots on fresh
   fixtures and fresh per-slot VMs: slot 1 `P3-R1-C` (`r37-s01-p3-r1-c`),
   slot 2 `P4-R1-C` (`r37-s02-p4-r1-c`), slot 3 `P5-R1-C`
   (`r37-s03-p5-r1-c`), campaign `m5-measured-r37`, on code candidate
   `b66f2c78c2e214f48da08c8aaa51f1a821db4436` (`b66f2c7`). No P1/P2 slot; no
   A/B slot; no R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/
   R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   remains frozen per `M5-RATIFICATION`; deadline **2 hours**; unknown/
   unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R37 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r37:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks all
   slots and is recorded; R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/
   R23/R22/R21/R20/R19 are not retried.
4. **Concrete fixes being live-verified:** verifier `/tmp` executable in the
   networkless read-only privilege-dropped sandbox, verifier memory 3072m,
   R37 runner VM memory 4096m (I184); deterministic contained worker failures
   reconciled as aborted-with-evidence attempts with bounded rework or clean
   block and concise-work prompt guidance (I185); task-scope repository
   build/vet/test checks for P3–P5 with project go-test at run scope (I177);
   all prior R35-passing candidate fixes retained (contained read-only relay
   cleanup I183, reverted planner paragraph I180, bounded planner retry I182,
   clean guest REPLAN stop I181, reviewer REPLAN boundary I148, response
   ceiling I162, run-namespaced repair tasks I148/I177, mapped PRD constraints
   I179, remote repair trigger I177, run-only public test paths I177,
   failure-focused excerpts I175, task-increment reviewer scope I148).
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
   slots pending (no retry). R37 P3/P4/P5 passes require each run `completed`,
   verification and review successful, `public_checks_passed: true`, no open
   incident/pending intent/unknown call/reservation, and project public PRD
   contract satisfaction; the independent protected evaluator remains separate
   and signed. Release remains NO-GO pending the later C-only 15-slot
   qualification of the definitive candidate, >=135/150 signed independent
   evaluation, applicable security/recovery gates and separate owner release
   sign-off. A failure leaves R37 preserved and does not start A/B or resume
   historical runs.
8. **Historical preservation and R28 clarification:** the owner's later
   message "GO R28 P1/P2" was clarified to mean GO R37 P3–P5; R28 is closed
   FAIL and preserved (DB `open`) and is never resumed or reused. R36/R35/R34/
   R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/
   R15/R12 remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `b66f2c78c2e214f48da08c8aaa51f1a821db4436` |
| Freeze package docs commit | `c3c1234` |
| R37 P3-P5 protocol body SHA-256 | `292341ce1e88c64a93866607617ec768363b63d2dab8680defda68f7c21a44cc` |
| R37 P3-P5 protocol file SHA-256 | `33645a6f4fbb681189c073b7214809378a7a6557217177d3d24e08f96686cbfc` |
| R37 P3-P5 freeze record SHA-256 | `7c253cfe2b7457a33c6a5b8cb9ffae7bf3024daf0fe09e111d1ea29a9b08bd9a` |
| R37 P3-P5 capacity plan SHA-256 | `9b6df3c263fe28914a192ab2426162a7e63c9c2421ada7837632c2316a2cc5fe` |
| R37 P3-P5 runner SHA-256 | `843549d5cb5da59b9fc77892d2af5a6522bb925225911d9a75b1bee6f240f9e1` |
| R37 P3-P5 config renderer SHA-256 | `38d56a04d41522f60fd75000497b4c68824060a3a169657ab5268c1e633f7d63` |
| R37 P3-P5 package anti-drift test SHA-256 | `f91fb24b4c5508b13c7ff1ebca05f5ed28f2d25ce12a19b37f454c1e02f8644c` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R37 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R37 P3-P5 run order SHA-256 | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R37 arm C configs manifest | `570e2f92bca8d1ad2e2958fb7c4fcd3d30be639ad62e190626da2332a9acd8b8` |
| R37 arm C configs `manifest.sha256` | `4d44ad494c7007ff91dfb3d632bcf874fe6eacbec79f328f09d56988d4f3c76d` |
| Host / guest / relay binaries | `ab9a7838…d098` / `75efb860…4e5a` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r37` / `r37-s01-p3-r1-c`, `r37-s02-p4-r1-c`, `r37-s03-p5-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r37/20261221T233000Z` |
| R37 preparation evidence | `~/AIorchestrator/m5-freeze-r37-p3p5/20261221T233000Z/` |

This decision authorizes only the targeted three-slot P3–P5 C-only trial;
release remains NO-GO and the functional threshold still requires a later
separate C-only 15-slot qualification and owner release sign-off.
