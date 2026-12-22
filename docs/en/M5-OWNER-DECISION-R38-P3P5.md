# M5 R38 P3-P5 owner decision — GO for targeted C-only P3–P5 quality and reliable completion

Status: final owner decision recorded on 2026-12-22 (UTC) after the owner
confirmed explicit GO for the frozen R38 P3-P5 package (`992a5cb` code
candidate, `473baee` freeze package) for only the three C-only P3–P5 slots,
with the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`
productive attempts per task, and token caps `max_input_tokens=16000000`,
`max_output_tokens=393216`. **GO** only for the targeted R38 P3-P5 trial
`m5-measured-r38` / `r38-s01-p3-r1-c`, `r38-s02-p4-r1-c`, `r38-s03-p5-r1-c`.
Release remains **NO-GO / withheld**; R37 is closed FAIL and preserved (DB
`open`, never resumed); R36 is closed FAIL and preserved; R35 P2-only is
closed PASS and preserved; R34 was never run (NO-GO); R33/R32/R31/R30/R29/
R28/R27/R26/R25/R24/R23/R22 are closed and preserved (R28/R27 etc. never
resumed); R21/R20/R19 remain stopped/failed untouched; R18/R17/R16/R15/R12
and all historical evidence remain preserved; no historical probe/result is
reused and no A/B is authorized. R37 P4 completed result and all prior live
results remain diagnostic only and are not transferable to the final C-only
15-slot qualification.

## Recorded owner decisions

1. **R38 P3-P5 GO:** authorize exactly three consecutive arm C slots on fresh
   fixtures and fresh per-slot VMs: slot 1 `P3-R1-C` (`r38-s01-p3-r1-c`),
   slot 2 `P4-R1-C` (`r38-s02-p4-r1-c`), slot 3 `P5-R1-C`
   (`r38-s03-p5-r1-c`), campaign `m5-measured-r38`, on code candidate
   `992a5cbe7635f176e73ae531f037950dae016d80` (`992a5cb`). No P1/P2 slot; no
   A/B slot; no R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/
   R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   productive attempts per task remains frozen per `M5-RATIFICATION` (contained
   aborted `unknown` attempts stay in audit but do not consume productive
   budget); deadline **2 hours**; unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R38 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r38:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks all
   slots and is recorded; R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/
   R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete fixes being live-verified:** verifier `/tmp` 256m executable
   tmpfs in the networkless read-only privilege-dropped container plus 3072m
   verifier memory and 4096m VM memory (I184); productive attempt budget
   excluding contained aborted attempts in task starts, reviewer rework and
   run-level attempt counting (I185/I186); task-scope repository
   build/vet/test checks for P3–P5 with project go-test at run scope (I177);
   all prior R37-passing fixes retained (contained worker bounded rework,
   verifier exec/3072m, contained read-only relay cleanup I183, reverted
   planner paragraph I180, bounded planner retry I182, clean guest REPLAN
   stop I181, reviewer REPLAN boundary I148, response ceiling I162,
   run-namespaced repair tasks I148/I177, mapped PRD constraints I179, remote
   repair trigger I177, run-only public test paths I177, failure-focused
   excerpts I175, task-increment reviewer scope I148).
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
   slots pending (no retry). R38 P3/P4/P5 passes require each run `completed`,
   verification and review successful, `public_checks_passed: true`, no open
   incident/pending intent/unknown call/reservation, and project public PRD
   contract satisfaction; the independent protected evaluator remains separate
   and signed. Release remains NO-GO pending the later C-only 15-slot
   qualification of the definitive candidate, >=135/150 signed independent
   evaluation, applicable security/recovery gates and separate owner release
   sign-off. A failure leaves R38 preserved and does not start A/B or resume
   historical runs.
8. **Historical preservation and R28 clarification:** R28 stays closed FAIL
   and preserved (DB `open`) and is never resumed or reused; R37/R36/R35/R34/
   R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/
   R15/R12 remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `992a5cbe7635f176e73ae531f037950dae016d80` |
| Freeze package docs commit | `473baee` |
| R38 P3-P5 protocol body SHA-256 | `dbfb6463eedf80a3dba17cd11e685412a7d692ae28d0bb62972fc1866146d289` |
| R38 P3-P5 protocol file SHA-256 | `1a54b64caefbd2b0ade341733e05605cfeb56f05d86f70acd771f93d9ef147b8` |
| R38 P3-P5 freeze record SHA-256 | `138aa19552d932b251bd86e9d3652b8b3a9fc319860a7349ba8de2b92f3ef4fb` |
| R38 P3-P5 capacity plan SHA-256 | `10c4c6029052adf3b1a6a302c4ee496113dfd07b450f36fce3bd88766880ed0d` |
| R38 P3-P5 runner SHA-256 | `59e375ef1421e04c06f8f2bf5724421e440c4c78099995a96aec91b9ce6003a7` |
| R38 P3-P5 config renderer SHA-256 | `f85a79382087a90112dbb239659970b28033304f210a93af0a16a38b2186cf44` |
| R38 P3-P5 package anti-drift test SHA-256 | `6070a66a4620ebe83fc19ebba4ea4ba7b66531c0c063ef3b018a9eacbd89b7e9` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R38 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R38 P3-P5 run order SHA-256 | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R38 arm C configs manifest | `2dd58fc2da7298ee180aa241284ae62a8d5ffd2a86fc8690be64395830030796` |
| R38 arm C configs `manifest.sha256` | `d44b9fb0f66649eb8dbe2e86ff1bbbb5aaf83cda19f3c31337b47bd48ba8fa40` |
| Host / guest / relay binaries | `e48b1ce6…0eac` / `a2e23504…7aca` / `91d7bfd6…7c64` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r38` / `r38-s01-p3-r1-c`, `r38-s02-p4-r1-c`, `r38-s03-p5-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r38/20261222T010000Z` |
| R38 preparation evidence | `~/AIorchestrator/m5-freeze-r38-p3p5/20261222T010000Z/` |

This decision authorizes only the targeted three-slot P3–P5 C-only trial;
release remains NO-GO and the functional threshold still requires a later
separate C-only 15-slot qualification and owner release sign-off.
