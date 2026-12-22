# M5 R44 P3-only owner decision — GO for targeted C-only P3 quality and reliable completion

Status: final owner decision recorded on 2026-12-22 (UTC) after the owner
confirmed explicit GO for the frozen R44 P3-only package (`2a6d932` code
candidate, `9414961` freeze package) for only the single C-only P3 slot, with
the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`
productive attempts per task, and token caps `max_input_tokens=16000000`,
`max_output_tokens=393216`. **GO** only for the targeted R44 P3-only trial
`m5-measured-r44` / `r44-s01-p3-r1-c`. Release remains **NO-GO / withheld**;
R43 was never run (owner NO-GO, frozen only); R42/R41/R40/R39/R38/R37/R36
closed FAIL and preserved; R35 P2-only closed PASS and preserved; R34 was
never run (NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 are closed
and preserved (R28/R27 etc. never resumed); R21/R20/R19 remain stopped/failed
untouched; R18/R17/R16/R15/R12 and all historical evidence remain preserved;
no historical probe/result is reused and no A/B is authorized. P1/P2/P4
diagnostic results remain diagnostic only and return only in the final C-only
15-slot qualification on the same frozen commit.

## Recorded owner decisions

1. **R44 P3-only GO:** authorize exactly one arm C slot on a fresh fixture and
   fresh VM: slot 1 `P3-R1-C` (`r44-s01-p3-r1-c`), campaign `m5-measured-r44`,
   on code candidate `2a6d932f665d805270506f83205909bf4ec49741` (`2a6d932`,
   unchanged from unrun R43). No P1/P2/P4/P5 slot; no A/B slot; no R43/R42/
   R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/
   R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root
   reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   productive attempts per task remains frozen per `M5-RATIFICATION` (contained
   aborted `unknown` attempts stay in audit but do not consume productive
   budget); deadline **2 hours**; unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R44 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r44:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks the slot
   and is recorded; R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/
   R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete fix being live-verified:** planner stale-test scope including
   `cmd/` (existing test files whose assertions on changed output/counters
   become stale must be in expected_files) with concise task-local acceptance
   file ownership and compact plan guidance (I180); compact-output retry note
   on bounded planner retries up to two (I182); reviewer compact JSON and
   bounded read-only reviewer/supervisor retries (I189); reviewer compatibility
   rule (I188); contained requeue after productive rework (I185/I186); 300s M2
   timeout and always-clean relay cleanup (I187); verifier `/tmp` 256m exec +
   3072m memory and 4096m VM (I184); task-scope P3 checks I177; all prior
   fixes retained.
5. **Gate split and repair:** task-scope verification runs repository
   build/vet/test checks; run scope runs project `p3-go-test`. Failed run-scope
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
7. **Success boundary and P5 follow-up:** R44 P3 pass requires the run
   `completed`, verification and review successful,
   `public_checks_passed: true`, no open incident/pending intent/unknown call/
   reservation, and P3 public PRD contract satisfaction; the independent
   protected evaluator remains separate and signed. Per owner direction, P5
   requires a structural bounded planner plan-construction change with
   hermetic proof on the P5 saturating case before any P5-only trial; then one
   frozen candidate and the C-only 15-slot qualification (P1–P5 x3) with
   P1/P2/P4 returning only there. Release remains NO-GO pending >=135/150
   signed independent C evaluation, applicable security/recovery gates and
   separate owner release sign-off. A failure leaves R44 preserved and does
   not start A/B or repeat P1/P2/P4/P5.
8. **Historical preservation and R28 clarification:** R28 stays closed FAIL
   and preserved (DB `open`) and is never resumed or reused; R43/R42/R41/R40/
   R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/
   R21/R20/R19/R18/R17/R16/R15/R12 remain untouched; R12 VM remains stopped
   and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `2a6d932f665d805270506f83205909bf4ec49741` |
| Freeze package docs commit | `9414961` |
| R44 P3-only protocol body SHA-256 | `7929d275cd3fd26a11cb4ad3e52f9b23d4992dc4fdc6259fa6c778badbbc47ab` |
| R44 P3-only protocol file SHA-256 | `0494c6042384c0940e0f49e75f51390e20cc7d59250a53346b76b61f230985df` |
| R44 P3-only freeze record SHA-256 | `e0188c0a4f7ff16c32e4517d68aeec21b19aa82f18f0c03f7ad19fcf1a636a2b` |
| R44 P3-only capacity plan SHA-256 | `2cc0ac9e3451c1c3739ed418e9600ff9501b2a64ab88bfb68140b5c047ee6b86` |
| R44 P3-only runner SHA-256 | `cc6e400ce8e1a1c130d324144ed8b391e7c52174dbc16612826fa488c87e2404` |
| R44 P3-only config renderer SHA-256 | `c65b1236dd0241e4ac9877be3acf96a4ca388b961d64a7f38f936481d2c31284` |
| R44 P3-only package anti-drift test SHA-256 | `1cbc3c235c26c686b7c9a06df135e917b511f48baa25962522460efaeb9f5a5c` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R44 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R44 P3-only run order SHA-256 | `458e8aa5d701071bfbcd48912c5814f316dd1549402d0931255cc1bd778fb2a4` |
| R44 arm C configs manifest | `bbddabf006daa179996bede9e79ca9d4294a725e1f3233fb4ada9a571181520e` |
| R44 arm C configs `manifest.sha256` | `ef184f5ad6707e73ff5071f4c6ebf35fa17f1b7fba051bc9a8f8076fa241aecc` |
| Host / guest / relay binaries | `6350069e…742f` / `a3bed401…619f` / `91d7bfd6…7c64` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run ID | `m5-measured-r44` / `r44-s01-p3-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r44/20261222T190000Z` |
| R44 preparation evidence | `~/AIorchestrator/m5-freeze-r44-p3only/20261222T190000Z/` |

This decision authorizes only the targeted single-slot P3 C-only trial;
release remains NO-GO and the functional threshold still requires the later
C-only 15-slot qualification and owner release sign-off.
