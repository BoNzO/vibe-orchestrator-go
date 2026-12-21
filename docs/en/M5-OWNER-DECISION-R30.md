# M5 R30 owner decision — GO for targeted C-only P1/P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-21 after the owner confirmed
explicit GO for the frozen R30 package (`91438f9` code candidate, `5d83970`
prospective freeze package) for only the two C-only P1/P2 slots, with the
same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`, and token
caps `max_input_tokens=16000000`, `max_output_tokens=393216`. **GO** only for
the targeted R30 C-only two-slot trial `m5-measured-r30`. Release remains
**NO-GO / withheld**; R29/R28/R27/R26/R25/R24/R23 are closed and preserved
(R29 DB `open` with P1 completed and P2 unresolved unknown/incident preserved,
never resumed; R27 unrun after NO-GO); R22 remains closed and preserved;
R21/R20/R19 remain stopped/failed untouched; R18/R17/R16/R15/R12 and all
historical evidence remain preserved; no historical probe/result is reused
and no A/B is authorized.

## Recorded owner decisions

1. **R30 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r30-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r30-s02-p2-r1-c`), campaign `m5-measured-r30`, on code candidate
   `91438f9a36a7a59158ddea9ddeb5bb8f7e3b8e2f` (`91438f9`). No A/B slot; no
   R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture,
   probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   remains frozen per `M5-RATIFICATION`; deadline **2 hours**; unknown/
   unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R30 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r30:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (preparation observed `86226677760` bytes free, `80.30 GiB`, with
   regenerable Go/staticcheck caches cleared), Podman policy only stopped
   default + exact stopped R12 with no active R12 processes, persistent
   baseline/config/order/cap/policy/binary/helper/evaluator verification. Any
   probe or live preflight failure blocks both slots and is recorded; R29/R28/
   R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Concrete changes being live-verified:** per-model explicit normalized
   response ceiling is 2 MiB for token-priced models (DeepSeek developer) and
   1 MiB for character-priced Claude Haiku 5.5, preserving 0.1081344 USD /
   0.557056 USD worst-case per-request reservations within the 1 USD bound,
   64 MiB raw ceiling and fail-closed over-cap unknown behavior (I162);
   Planner X prompt requires expected_files to include every file needed for
   green build/tests (all interface implementations and declaration sites) and
   forbids placeholder methods outside later task scope (I180).
5. **Gate split and repair:** task-scope verification runs repository
   `go build ./...`, `go vet ./...`, and repository `go test ./...` without
   the run-only public PRD acceptance file; run scope restores the public
   acceptance file and runs `go test ./...` including it. Failed run-scope
   manifests create at most `MaxAttempts` durable repair tasks over the union
   of plan-authorized expected files with the finding in the developer prompt;
   completion remains blocked until fresh run manifest green or repair budget
   exhausted (I177), including through the guest remote loop protocol via the
   typed `loop_checks_failed` class; repair task IDs are run-namespaced and
   absent run-only protected tests never justify BLOCKED/REWORK (I148/I177).
   Failure-focused excerpts remain bounded/redacted (I175). Developer prompts
   carry mapped PRD constraints and bounded review/gate feedback (I179).
6. **Task-increment review scope:** reviewer R and supervisor X judge only the
   listed task files against task acceptance criteria at their interfaces;
   unchanged callers and later-task wiring outside the task file list are out
   of scope, a concern requiring outside files is not blocking and must not
   choose REWORK, and REWORK is reserved for critical/major in-scope findings
   while minor notes never block APPROVE (I148).
7. **Success boundary:** R30 live pass requires both runs `completed`,
   verification and review successful, `public_checks_passed: true` for both
   slots, no open incident/pending intent/unknown call/reservation, and P1/P2
   public contract satisfaction; the independent protected evaluator remains
   separate and signed. Even a pass triggers only a separately authorized
   C-only 15-slot qualification (P1–P5 x3); release remains NO-GO pending
   >=135/150 signed independent C evaluation, applicable security/recovery
   gates and separate owner release sign-off. A failure leaves R30 preserved
   and does not start A/B or resume R29/R28/R27/R26/R25/R24/R23/R22.
8. **Historical preservation:** R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/
   R18/R17/R16/R15/R12 remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `91438f9a36a7a59158ddea9ddeb5bb8f7e3b8e2f` |
| Freeze package docs commit | `5d83970` |
| R30 protocol body SHA-256 | `8ac3318d6c8218f3806f240d6075353b6dcd9bbbd6c23d4fb0394415884fc851` |
| R30 protocol file SHA-256 | `9bfd280b91080c3a3473c02127e903a6fd1b573d47bf4d5609e8761cc7ebafdb` |
| R30 freeze record SHA-256 | `e730235581f7481be3d8718ac9d7c4a7f8218c19662d3ac6a779562b6112ee9e` |
| R30 capacity plan SHA-256 | `4d94e88eb68160b0f92b18b75395551672c1bd0fc3b527532ee548967e2c66aa` |
| R30 runner SHA-256 | `74f6f64268e06662d9b1f8920e1842fc2daba478de4a779b1f56f8065e61987a` |
| R30 config renderer SHA-256 | `ab1ea58d6c20a8f4ee88c9ed48c3f056785f23864a5f2ad4b3e7bedeffe73408` |
| R30 package anti-drift test SHA-256 | `e053e6ab3d175a4531c376f8e87d5f005b070fb5843200ccdfb842f51aad32e0` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R30 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R30 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R30 arm C configs manifest | `3760df425e3aa304fd3b8574652003926b73cc808cea4bd7b3a041f4715fdbba` |
| R30 arm C configs `manifest.sha256` | `57da10ae2b928638d0dcc08b2bba7198c34aff5f5c009773867699cf2127dfd9` |
| Host / guest / relay binaries | `cae08c6d…cf52` / `58d9b7d9…436e` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r30` / `r30-s01-p1-r1-c`, `r30-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r30/20261221T130000Z` |
| R30 preparation evidence | `~/AIorchestrator/m5-freeze-r30/20261221T130000Z/` |

This decision authorizes only the targeted two-slot P1/P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only qualification and owner release sign-off.
