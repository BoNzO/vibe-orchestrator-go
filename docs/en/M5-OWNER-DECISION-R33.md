# M5 R33 owner decision — GO for targeted C-only P1/P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-21 after the owner confirmed
explicit GO for the frozen R33 package (`0c8395e` code candidate, `9dddfa0`
prospective freeze package) for only the two C-only P1/P2 slots, with the
same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`, and token
caps `max_input_tokens=16000000`, `max_output_tokens=393216`. **GO** only for
the targeted R33 C-only two-slot trial `m5-measured-r33`. Release remains
**NO-GO / withheld**; R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and
preserved (DB `open`, never resumed; R27 unrun after NO-GO); R22 remains
closed and preserved; R21/R20/R19 remain stopped/failed untouched; R18/R17/
R16/R15/R12 and all historical evidence remain preserved; no historical
probe/result is reused and no A/B is authorized.

## Recorded owner decisions

1. **R33 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r33-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r33-s02-p2-r1-c`), campaign `m5-measured-r33`, on code candidate
   `0c8395e59239ff91a85d4b14d951344687ed40dd` (`0c8395e`). No A/B slot; no
   R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12
   fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   remains frozen per `M5-RATIFICATION`; deadline **2 hours**; unknown/
   unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R33 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r33:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (preparation observed `86545502208` bytes free, `80.6 GiB`, after
   clearing regenerable caches), Podman policy only stopped default + exact
   stopped R12 with no active R12 processes, persistent baseline/config/
   order/cap/policy/binary/helper/evaluator verification. Any probe or live
   preflight failure blocks both slots and is recorded; R32/R31/R30/R29/R28/
   R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete changes being live-verified:** removal of only the R31-added
   over-constrained planner consistency paragraph that made both R32 P2
   planner attempts deterministically hit 8192 output tokens (I180), while
   keeping canonical expected-file scope, expected-files completeness/no
   cross-task placeholders, reviewer REPLAN boundary (I148), clean guest
   REPLAN stop (I181) and bounded planner retry (I182). Inherited fixes remain
   live-revalidated together: per-model 2 MiB token-priced / 1 MiB
   character-priced response ceiling (I162), run-namespaced repair
   tasks/absent-protected-test semantics (I148/I177), mapped PRD constraints
   and bounded review/gate feedback (I179), remote checks-failed repair trigger
   (I177), run-only public test paths (I177), failure-focused excerpts (I175),
   task-increment reviewer scope/minor notes (I148).
5. **Gate split and repair:** task-scope verification runs repository
   `go build ./...`, `go vet ./...`, and repository `go test ./...` without
   the run-only public PRD acceptance file; run scope restores the public
   acceptance file and runs `go test ./...` including it. Failed run-scope
   manifests create at most `MaxAttempts` durable repair tasks over the union
   of plan-authorized expected files with the finding in the developer prompt;
   completion remains blocked until fresh run manifest green or repair budget
   exhausted (I177); repair task IDs are run-namespaced.
6. **Task-increment review scope:** reviewer R and supervisor X judge only the
   listed task files against task acceptance criteria at their interfaces;
   unchanged callers and later-task wiring outside the task file list are out
   of scope, a concern requiring outside files is not blocking and must not
   choose REWORK, and REWORK is reserved for critical/major in-scope findings
   while minor notes never block APPROVE (I148).
7. **Success boundary:** R33 live pass requires both runs `completed`,
   verification and review successful, `public_checks_passed: true` for both
   slots, no open incident/pending intent/unknown call/reservation, and P1/P2
   public contract satisfaction; the independent protected evaluator remains
   separate and signed. Even a pass triggers only a separately authorized
   C-only 15-slot qualification (P1–P5 x3); release remains NO-GO pending
   >=135/150 signed independent C evaluation, applicable security/recovery
   gates and separate owner release sign-off. A failure leaves R33 preserved
   and does not start A/B or resume R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22.
8. **Historical preservation:** R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/
   R21/R20/R19/R18/R17/R16/R15/R12 remain untouched; R12 VM remains stopped
   and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `0c8395e59239ff91a85d4b14d951344687ed40dd` |
| Freeze package docs commit | `9dddfa0` |
| R33 protocol body SHA-256 | `4b6d1dfed68c4cfd127f386daf56a9fabd821d5d9e45aac3f61d7799e176be4a` |
| R33 protocol file SHA-256 | `497b368a9f6a7cbd450a70aad7845659c0622335f953acf4f8eb00a0949ee7e4` |
| R33 freeze record SHA-256 | `6f5905b9ccce4c9184fa26c99cd65e08790a2c21f1bd7110807a836fb1553091` |
| R33 capacity plan SHA-256 | `f487d0711fc1c40d0eabd0d102297cd3d5f7d10192097356e4f0bd83624bcfab` |
| R33 runner SHA-256 | `a64299edec94a425dc7a2786980764785af49ea67ddf773df2b87b39d7564457` |
| R33 config renderer SHA-256 | `3df951a12922b9b5b9df8beacbea6eae0a0eed81d75d1c2883cf609398871b2c` |
| R33 package anti-drift test SHA-256 | `e43db2fff51128a520b4198a346e400ec386a24acb761b619fabce0232ec74e9` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R33 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R33 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R33 arm C configs manifest | `6e6457d6ed1b7177bccc085473c992d1de379acfd166518f14e5b2c9ec9f772e` |
| R33 arm C configs `manifest.sha256` | `78e97a290396afb97677d85d241c794de9cbdd9f58ea49d2907882b27b420b25` |
| Host / guest / relay binaries | `0c6a3e2e…dedf` / `b282680b…8300` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r33` / `r33-s01-p1-r1-c`, `r33-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r33/20261221T180000Z` |
| R33 preparation evidence | `~/AIorchestrator/m5-freeze-r33/20261221T180000Z/` |

This decision authorizes only the targeted two-slot P1/P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only qualification and owner release sign-off.
