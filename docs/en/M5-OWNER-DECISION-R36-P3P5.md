# M5 R36 P3-P5 owner decision — GO for targeted C-only P3–P5 quality and reliable completion

Status: final owner decision recorded on 2026-12-21 after the owner confirmed
explicit GO for the frozen R36 P3-P5 package (`29f70a2` code candidate,
`72ad441` prospective freeze package) for only the three C-only P3–P5 slots,
with the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`,
and token caps `max_input_tokens=16000000`, `max_output_tokens=393216`. **GO**
only for the targeted R36 P3-P5 trial `m5-measured-r36` /
`r36-s01-p3-r1-c`, `r36-s02-p4-r1-c`, `r36-s03-p5-r1-c`. Release remains
**NO-GO / withheld**; R35 P2-only is closed PASS and preserved (DB `open`);
R34 was never run (NO-GO) and remains unrun; R33/R32/R31/R30/R29/R28/R27/R26/
R25/R24/R23/R22 are closed and preserved (DB `open`, never resumed; R27 unrun
after NO-GO); R21/R20/R19 remain stopped/failed untouched; R18/R17/R16/R15/R12
and all historical evidence remain preserved; no historical probe/result is
reused and no A/B is authorized. P1/P2 live results remain diagnostic only and
are not transferable to the final C-only 15-slot qualification.

## Recorded owner decisions

1. **R36 P3-P5 GO:** authorize exactly three consecutive arm C slots on fresh
   fixtures and fresh per-slot VMs: slot 1 `P3-R1-C` (`r36-s01-p3-r1-c`),
   slot 2 `P4-R1-C` (`r36-s02-p4-r1-c`), slot 3 `P5-R1-C`
   (`r36-s03-p5-r1-c`), campaign `m5-measured-r36`, on code candidate
   `29f70a24b85999f5bbceea0dd27f294032523880` (`29f70a2`). No P1/P2 slot; no
   A/B slot; no R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/
   R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   remains frozen per `M5-RATIFICATION`; deadline **2 hours**; unknown/
   unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R36 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r36:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks all
   slots and is recorded; R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/
   R22/R21/R20/R19 are not retried.
4. **Concrete changes being live-verified:** P3–P5 arm C configs add
   task-scope repository `go build ./...`, `go vet ./...`, `go test ./...`
   checks while keeping the project go-test check at run scope (I177), on the
   R35-passing candidate `29f70a2` with contained read-only relay cleanup
   (I183), reverted over-constrained planner paragraph (I180), bounded
   one-time planner retry (I182), clean guest REPLAN stop (I181), reviewer
   REPLAN boundary (I148), per-model 2 MiB token-priced / 1 MiB
   character-priced response ceiling (I162), run-namespaced repair
   tasks/absent-protected-test semantics (I148/I177), mapped PRD constraints
   and bounded review/gate feedback (I179), remote checks-failed repair trigger
   (I177), run-only public test paths (I177), failure-focused excerpts (I175),
   task-increment reviewer scope/minor notes (I148).
5. **Gate split and repair:** task-scope verification runs repository
   build/vet/test checks; run scope runs the project go-test check (restoring
   any run-only protected public tests for projects that have them). Failed
   run-scope manifests create at most `MaxAttempts` durable repair tasks over
   the union of plan-authorized expected files with the finding in the
   developer prompt; completion remains blocked until fresh run manifest green
   or repair budget exhausted (I177); repair task IDs are run-namespaced.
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
   slots pending (no retry). R36 P3/P4/P5 passes require each run `completed`,
   verification and review successful, `public_checks_passed: true`, no open
   incident/pending intent/unknown call/reservation, and project public PRD
   contract satisfaction; the independent protected evaluator remains separate
   and signed. Release remains NO-GO pending the later C-only 15-slot
   qualification of the definitive candidate (P1–P5 x3), >=135/150 signed
   independent evaluation, applicable security/recovery gates and separate
   owner release sign-off. A failure leaves R36 preserved and does not start
   A/B or resume historical runs.
8. **Historical preservation:** R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/
   R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 remain untouched; R12 VM
   remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `29f70a24b85999f5bbceea0dd27f294032523880` |
| Freeze package docs commit | `72ad441` |
| R36 P3-P5 protocol body SHA-256 | `6163319d351e9f83ad71b7d05de763e039931bec5f06fc7b32aff8b3395fd1c8` |
| R36 P3-P5 protocol file SHA-256 | `a8afb767f7a0b72a62e6966b86e49bac7c3330854678fa5837afc97e9d489714` |
| R36 P3-P5 freeze record SHA-256 | `aa5cbe39b0e42802a842f6929682912542640dfb2b766ca00e2cbb1a6315631d` |
| R36 P3-P5 capacity plan SHA-256 | `17c9e7fe19a446c9d62ad21a0afe0ba7430867b873d778f28a071c907854c36e` |
| R36 P3-P5 runner SHA-256 | `35f61119d7ab5be1e2a4ddde13aeadd7b7a982ddb7ceb11a9e515e7d1b748362` |
| R36 P3-P5 config renderer SHA-256 | `5aee3b1c6357052cbf9c5952ef7b300e82f66003656944ffb72e3f970aafd007` |
| R36 P3-P5 package anti-drift test SHA-256 | `56d7f3af2d20b22b885376fba0ba99eea50ef8ce9619ec22f2dbdda8c024b99d` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R36 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R36 P3-P5 run order SHA-256 | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R36 arm C configs manifest | `a39254c03fb3c5244af827855043d1e5f1e32c84790a9d2dcdd090b904301a6d` |
| R36 arm C configs `manifest.sha256` | `58c66db7b68343cd7f9065238c0b9e31ce7dfb00f925003ff757fe51e5406699` |
| Host / guest / relay binaries | `9e726760…c9fb` / `7f022bce…d52c` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r36` / `r36-s01-p3-r1-c`, `r36-s02-p4-r1-c`, `r36-s03-p5-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r36/20261221T220000Z` |
| R36 preparation evidence | `~/AIorchestrator/m5-freeze-r36-p3p5/20261221T220000Z/` |

This decision authorizes only the targeted three-slot P3–P5 C-only trial;
release remains NO-GO and the functional threshold still requires a later
separate C-only 15-slot qualification and owner release sign-off.
