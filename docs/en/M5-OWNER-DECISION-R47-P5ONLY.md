# M5 R47 P5-only owner decision — GO for targeted C-only P5 quality and reliable completion

Status: final owner decision recorded on 2026-12-22 (UTC) after the owner
confirmed explicit GO for the frozen R47 P5-only package (`aa103e2` code
candidate, `2a83f42` freeze package) for only the single C-only P5 slot, with
the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`
productive attempts per task, and token caps `max_input_tokens=16000000`,
`max_output_tokens=393216`. **GO** only for the targeted R47 P5-only trial
`m5-measured-r47` / `r47-s01-p5-r1-c`. Release remains **NO-GO / withheld**;
R46/R45 P5-only closed FAIL and preserved (never resumed/reused); R44 P3-only
closed PASS and preserved; R43 was never run (owner NO-GO, frozen only);
R42/R41/R40/R39/R38/R37/R36 closed FAIL and preserved; R35 P2-only closed
PASS and preserved; R34 was never run (NO-GO); R33/R32/R31/R30/R29/R28/R27/
R26/R25/R24/R23/R22 are closed and preserved; R21/R20/R19 remain stopped/
failed untouched; R18/R17/R16/R15/R12 and all historical evidence remain
preserved; no historical probe/result is reused and no A/B is authorized.
P1/P2/P3/P4 diagnostic results remain diagnostic only and return only in the
final C-only 15-slot qualification on the same frozen commit.

## Recorded owner decisions

1. **R47 P5-only GO:** authorize exactly one arm C slot on a fresh fixture and
   fresh VM: slot 1 `P5-R1-C` (`r47-s01-p5-r1-c`), campaign `m5-measured-r47`,
   on code candidate `aa103e23ef6e86238dfb93b94caf20c5c3107ff0` (`aa103e2`).
   No P1/P2/P3/P4 slot; no A/B slot; no R46/R45/R44/R43/R42/R41/R40/R39/R38/
   R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/
   R19/R18/R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests
   per intent / `3.21 USD` and does not increase the effective cap; run token
   caps `max_input_tokens=16000000`, `max_output_tokens=393216`;
   `max_attempts=2` productive attempts per task remains frozen per
   `M5-RATIFICATION` (contained aborted `unknown` attempts stay in audit but
   do not consume productive budget); deadline **2 hours**; unknown/unverifiable
   cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R47 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r47:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks the slot
   and is recorded; R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/
   R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete fix being live-verified:** structural bounded staged plan
   construction after one contained complete-plan output-cap failure: reset
   to created then one strict pretty-printed outline stage (requirements +
   compact task metadata, max 12 tasks, lines within read-tool limits) and
   detail chunks of at most two tasks (description and acceptance criteria),
   strict plan-outline/plan-details contracts accepted by phaseb read-only
   planner verification, exact requested detail-ID match, merge into normal
   complete-plan coverage/DAG/allowlist validation and owner approval, no
   partial plan persisted, at most one retry per bounded stage on the same
   contained stream failure or a phaseb role-contract rejection, other errors
   not retried (I182 updated, I190 new). R46 exposed that verbose staged task
   details (~1-2 KB/task, 5-7 long criteria) made DeepSeek spend 8192
   reasoning tokens with zero output on task 3 three times; candidate
   `aa103e2` enforces bounded concise detail contract (description <=400
   chars, 1..6 criteria each <=160 chars, total <=900 chars; no PRD
   restatement) in schema/validation/prompt, phaseb reports underlying role
   rejection reason, and the hermetic P5 test remains green within bounds
   with pretty outline line-limit and exact-ID assertions. Inherited fixes
   retained: planner stale-test scope incl. `cmd/` (I180), compact review JSON
   + reviewer retries (I189), reviewer compatibility (I188), contained
   requeue (I185/I186), 300s M2 timeout/cleanup (I187), verifier `/tmp`
   256m/3072m (I184), task-scope P5 checks I177.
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
7. **Success boundary and final qualification:** R47 P5 pass requires the run
   `completed`, verification and review successful,
   `public_checks_passed: true`, no open incident/pending intent/unknown call/
   reservation, and P5 public PRD contract satisfaction; the independent
   protected evaluator remains separate and signed. Per owner short path, after
   P5-only result the next step is one frozen candidate and the C-only 15-slot
   qualification (P1–P5 ×3) with P1/P2/P3/P4 returning only there. Release
   remains NO-GO pending >=135/150 signed independent C evaluation, applicable
   security/recovery gates and separate owner release sign-off. A failure
   leaves R47 preserved and does not start A/B or repeat P1/P2/P3/P4.
8. **Historical preservation and R28 clarification:** R28 stays closed FAIL
   and preserved (DB `open`) and is never resumed or reused; R46/R45/R44/R43/
   R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/
   R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 remain untouched; R12 VM remains
   stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `aa103e23ef6e86238dfb93b94caf20c5c3107ff0` |
| Freeze package docs commit | `2a83f42` |
| R47 P5-only protocol body SHA-256 | `08ee884c66834aa1938d6981f9a379dc849742e9a8a7eee3a3d58914cd3c105d` |
| R47 P5-only protocol file SHA-256 | `46d45a2f65686899a2a419f8b1ab7d4e389f3bc4d663b603c9eb9564a2ab578d` |
| R47 P5-only freeze record SHA-256 | `7aadd22bf5d95f67ce36f94a2c1fe0f57740916fabdc8561b47775409e9ac931` |
| R47 P5-only capacity plan SHA-256 | `ad9a064dcd1e4df1f0fe21e211fb6313e45c5594d12e44ea81dea6f57cd99140` |
| R47 P5-only runner SHA-256 | `5819911dd0e20f3c7af78b4415f01525385a3a8b66c4dfea7cf7e90e187937ce` |
| R47 P5-only config renderer SHA-256 | `f87a184e1448a33b53d24b490320f9c1710ae14a2260a83904692229927637c0` |
| R47 P5-only package anti-drift test SHA-256 | `8c309cce3b095810f0e3e8094516bcf6dfe377765d95157d9cd0e169d032096b` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R47 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R47 P5-only run order SHA-256 | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R47 arm C configs manifest | `3f23fa23210c31d2e1403f79df303c1df6860ada0b77dd5b6b591c11add75677` |
| R47 arm C configs `manifest.sha256` | `645a16a6a66cef57447536be8139aa4f4bcb53009bccdfe8eebac368356fdd79` |
| Host / guest / relay binaries | `1c6c051a…f1f` / `0d808c43…1326` / `6b3b8533…5c47` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run ID | `m5-measured-r47` / `r47-s01-p5-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r47/20261223T010000Z` |
| R47 preparation evidence | `~/AIorchestrator/m5-freeze-r47-p5only/20261223T010000Z/` |

This decision authorizes only the targeted single-slot P5 C-only trial;
release remains NO-GO and the functional threshold still requires the later
C-only 15-slot qualification and owner release sign-off.
