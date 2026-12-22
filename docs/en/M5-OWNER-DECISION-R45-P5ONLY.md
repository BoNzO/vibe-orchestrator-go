# M5 R45 P5-only owner decision — GO for targeted C-only P5 quality and reliable completion

Status: final owner decision recorded on 2026-12-22 (UTC) after the owner
confirmed explicit GO for the frozen R45 P5-only package (`cd0e72c` code
candidate, `c1372e7` freeze package) for only the single C-only P5 slot, with
the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`
productive attempts per task, and token caps `max_input_tokens=16000000`,
`max_output_tokens=393216`. **GO** only for the targeted R45 P5-only trial
`m5-measured-r45` / `r45-s01-p5-r1-c`. Release remains **NO-GO / withheld**;
R44 P3-only closed PASS and preserved; R43 was never run (owner NO-GO, frozen
only); R42/R41/R40/R39/R38/R37/R36 closed FAIL and preserved; R35 P2-only
closed PASS and preserved; R34 was never run (NO-GO); R33/R32/R31/R30/R29/
R28/R27/R26/R25/R24/R23/R22 are closed and preserved (R28/R27 etc. never
resumed); R21/R20/R19 remain stopped/failed untouched; R18/R17/R16/R15/R12
and all historical evidence remain preserved; no historical probe/result is
reused and no A/B is authorized. P1/P2/P3/P4 diagnostic results remain
diagnostic only and return only in the final C-only 15-slot qualification on
the same frozen commit.

## Recorded owner decisions

1. **R45 P5-only GO:** authorize exactly one arm C slot on a fresh fixture and
   fresh VM: slot 1 `P5-R1-C` (`r45-s01-p5-r1-c`), campaign `m5-measured-r45`,
   on code candidate `cd0e72c224a7c06b147ffa927d9f2f9b98214a5b` (`cd0e72c`).
   No P1/P2/P3/P4 slot; no A/B slot; no R44/R43/R42/R41/R40/R39/R38/R37/R36/
   R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/
   R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests
   per intent / `3.21 USD` and does not increase the effective cap; run token
   caps `max_input_tokens=16000000`, `max_output_tokens=393216`;
   `max_attempts=2` productive attempts per task remains frozen per
   `M5-RATIFICATION` (contained aborted `unknown` attempts stay in audit but
   do not consume productive budget); deadline **2 hours**; unknown/unverifiable
   cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R45 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r45:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks the slot
   and is recorded; R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/
   R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete fix being live-verified:** structural bounded staged plan
   construction after one contained complete-plan output-cap failure: reset
   to created then one outline stage (requirements + compact task metadata,
   max 12 tasks) and detail chunks of at most two tasks (description and
   acceptance criteria), strict plan-outline/plan-details contracts accepted
   by phaseb read-only planner verification, exact requested detail-ID match,
   merge into normal complete-plan coverage/DAG/allowlist validation and owner
   approval, no partial plan persisted, at most one retry per bounded stage
   on the same contained failure and no retry for other errors (I182 updated,
   I190 new); hermetic P5 saturating-case test proves the actual P5 five-task
   case succeeds via one outline + three detail chunks after the complete-plan
   request fails; inherited planner stale-test scope incl. `cmd/` (I180),
   compact review JSON + reviewer retries (I189), reviewer compatibility
   (I188), contained requeue (I185/I186), 300s M2 timeout/cleanup (I187),
   verifier `/tmp` 256m/3072m (I184), task-scope P5 checks I177, all prior
   fixes retained.
5. **Gate split and repair:** task-scope verification runs repository
   build/vet/test checks; run scope runs project `p5-go-test`. Failed run-scope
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
7. **Success boundary and final qualification:** R45 P5 pass requires the run
   `completed`, verification and review successful,
   `public_checks_passed: true`, no open incident/pending intent/unknown call/
   reservation, and P5 public PRD contract satisfaction; the independent
   protected evaluator remains separate and signed. Per owner short path, after
   P5-only result the next step is one frozen candidate and the C-only 15-slot
   qualification (P1–P5 ×3) with P1/P2/P3/P4 returning only there. Release
   remains NO-GO pending >=135/150 signed independent C evaluation, applicable
   security/recovery gates and separate owner release sign-off. A failure
   leaves R45 preserved and does not start A/B or repeat P1/P2/P3/P4.
8. **Historical preservation and R28 clarification:** R28 stays closed FAIL
   and preserved (DB `open`) and is never resumed or reused; R44/R43/R42/R41/
   R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/
   R22/R21/R20/R19/R18/R17/R16/R15/R12 remain untouched; R12 VM remains stopped
   and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `cd0e72c224a7c06b147ffa927d9f2f9b98214a5b` |
| Freeze package docs commit | `c1372e7` |
| R45 P5-only protocol body SHA-256 | `aecd450cb0dc0f4334e84a6590917dcf52c4b97a8c325daa7459adccc8a3d59c` |
| R45 P5-only protocol file SHA-256 | `55a8f0ac2c7a8212e40aa501a526287b9e256e8ac3fb13f4b7a4b8ffb136a1fe` |
| R45 P5-only freeze record SHA-256 | `f3d521bc938be565f446ece552538d5445b326dbaeb18ac3ecf92594829356bb` |
| R45 P5-only capacity plan SHA-256 | `15aa2d47e03dd2fbb12881e46cea1a9b27ddcb37fa3da9e3b4b8d0f0cf678008` |
| R45 P5-only runner SHA-256 | `5a56d84388af865be4c5b138249e8d8e18fe33094217a9952bc77825acbf7b5b` |
| R45 P5-only config renderer SHA-256 | `ca2c2995165db340d04c61187c825a6cfceea6abb2a140213277005d27f45398` |
| R45 P5-only package anti-drift test SHA-256 | `b79723582c29c036daf62d028cf78e95a144aa42a94bc4bfe567cb1d5d61a0ec` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R45 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R45 P5-only run order SHA-256 | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R45 arm C configs manifest | `e040fa9ee7ca836e5c6b37ad499886f15703c4f38bc0f92f5253b1ccaf911a4f` |
| R45 arm C configs `manifest.sha256` | `fbedb84f1c5192af241e67d6a6565d740c5e183ece6be21347228e4e6f404ae9` |
| Host / guest / relay binaries | `9d5118bc…433e` / `9be3d1d7…f8a` / `298daac0…a5ee` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run ID | `m5-measured-r45` / `r45-s01-p5-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r45/20261222T210000Z` |
| R45 preparation evidence | `~/AIorchestrator/m5-freeze-r45-p5only/20261222T210000Z/` |

This decision authorizes only the targeted single-slot P5 C-only trial;
release remains NO-GO and the functional threshold still requires the later
C-only 15-slot qualification and owner release sign-off.
