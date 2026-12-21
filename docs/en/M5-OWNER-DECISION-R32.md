# M5 R32 owner decision — GO for targeted C-only P1/P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-21 after the owner confirmed
explicit GO for the frozen R32 package (`9db54fe` code candidate, `76593a2`
prospective freeze package) for only the two C-only P1/P2 slots, with the
same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`, and token
caps `max_input_tokens=16000000`, `max_output_tokens=393216`. **GO** only for
the targeted R32 C-only two-slot trial `m5-measured-r32`. Release remains
**NO-GO / withheld**; R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and
preserved (DB `open`, never resumed; R27 unrun after NO-GO); R22 remains
closed and preserved; R21/R20/R19 remain stopped/failed untouched; R18/R17/
R16/R15/R12 and all historical evidence remain preserved; no historical
probe/result is reused and no A/B is authorized.

## Recorded owner decisions

1. **R32 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r32-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r32-s02-p2-r1-c`), campaign `m5-measured-r32`, on code candidate
   `9db54fe7a869f3bc31c3db7c00dc01a8c9befb32` (`9db54fe`). No A/B slot; no
   R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12
   fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   remains frozen per `M5-RATIFICATION`; deadline **2 hours**; unknown/
   unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R32 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r32:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (preparation observed `86232117248` bytes free, `80.31 GiB`, after
   clearing regenerable Go/staticcheck/browser caches), Podman policy only
   stopped default + exact stopped R12 with no active R12 processes,
   persistent baseline/config/order/cap/policy/binary/helper/evaluator
   verification. Any probe or live preflight failure blocks both slots and is
   recorded; R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not
   retried.
4. **Concrete changes being live-verified:** initial planning retries exactly
   once only on contained `read-only launcher: invalid event stream`,
   returning run created to planning without partial plan or intent replay and
   failing closed after two consecutive failures (I182); all R30/R31 fixes
   remain live-revalidated together: guest REPLAN clean stop (I181), planner
   contradiction/consistency rules (I180), reviewer REPLAN boundary (I148),
   per-model 2 MiB token-priced / 1 MiB character-priced response ceiling
   (I162), planner expected-files completeness/no cross-task stubs (I180),
   run-namespaced repair tasks/absent-protected-test semantics (I148/I177),
   mapped PRD constraints and bounded review/gate feedback (I179), remote
   checks-failed repair trigger (I177), run-only public test paths (I177),
   failure-focused excerpts (I175), task-increment reviewer scope/minor notes
   (I148).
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
7. **Success boundary:** R32 live pass requires both runs `completed`,
   verification and review successful, `public_checks_passed: true` for both
   slots, no open incident/pending intent/unknown call/reservation, and P1/P2
   public contract satisfaction; the independent protected evaluator remains
   separate and signed. Even a pass triggers only a separately authorized
   C-only 15-slot qualification (P1–P5 x3); release remains NO-GO pending
   >=135/150 signed independent C evaluation, applicable security/recovery
   gates and separate owner release sign-off. A failure leaves R32 preserved
   and does not start A/B or resume R31/R30/R29/R28/R27/R26/R25/R24/R23/R22.
8. **Historical preservation:** R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/
   R20/R19/R18/R17/R16/R15/R12 remain untouched; R12 VM remains stopped and
   preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `9db54fe7a869f3bc31c3db7c00dc01a8c9befb32` |
| Freeze package docs commit | `76593a2` |
| R32 protocol body SHA-256 | `0a072f32746fe6ec85669cfa5d56f18395cd59f8ac3cb1f969248fcd034844d2` |
| R32 protocol file SHA-256 | `1b921b64b72a32493cd7e0feda172d7eb50727873052f140b45c9d1d0e18bb68` |
| R32 freeze record SHA-256 | `a03ee9533ce8a61d846c247ce4e6fed11527ec5b3db91f7ce634f562f2721dd0` |
| R32 capacity plan SHA-256 | `7d2cba2effe9e08225a1af4e8b71ff0733c574be518f35820da781d11191bbca` |
| R32 runner SHA-256 | `654a0ca29913df940559190bdca8f747c5247a12aafd4a89cf85dfaa91ecd37c` |
| R32 config renderer SHA-256 | `4205d242a2602ce1393224ac2c72ee2f80b253b5123e250eb599ab79ac2131f3` |
| R32 package anti-drift test SHA-256 | `b6cc04a987b9fbaa5bd77ec110afe393ee584df5e9da3c8b931df07ba8e6754f` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R32 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R32 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R32 arm C configs manifest | `3db082a0da55646cc4d78d4999acba0925fde00b21dca408af3100ccae9ceff8` |
| R32 arm C configs `manifest.sha256` | `4ececff11a3cc27cc188439e985dec3204b900d0f88f6dfb94aacce6b24f9077` |
| Host / guest / relay binaries | `0dbf56fe…c36e` / `1a7fc34b…6eda` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r32` / `r32-s01-p1-r1-c`, `r32-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r32/20261221T170000Z` |
| R32 preparation evidence | `~/AIorchestrator/m5-freeze-r32/20261221T170000Z/` |

This decision authorizes only the targeted two-slot P1/P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only qualification and owner release sign-off.
