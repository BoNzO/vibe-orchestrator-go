# M5 R44 P3-only targeted C-only quality and reliable completion protocol

Status: prospective R44 P3-only protocol prepared on 2026-12-22 (UTC) after the
owner declined GO for R43 and directed: do not repeat P1/P2/P4 in diagnostic
trials; proceed P3-only; then a structural bounded planner change with hermetic
proof on the P5 saturating case before P5-only; then freeze one candidate and
run the C-only 15-slot qualification with P1/P2/P4 returning there. **No R44
owner GO is recorded by this body alone; no measured slot or provider probe is
authorized until a new explicit owner GO references this exact package.** R43
was never run (owner NO-GO, frozen only); R42/R41/R40/R39/R38/R37/R36 closed
FAIL and preserved (R38 carries 1 preserved unknown call/incident/pending);
R35 P2-only closed PASS and preserved; R34 was never run (owner NO-GO); R33/
R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved (R27 unrun
after NO-GO; R29 DB `open` preserved, never resumed); R22 remains closed and
preserved; R21/R20/R19 remain stopped/untouched; R18 and all historical
evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R44 runs **only P3-R1-C** on a fresh fixture and fresh VM on code candidate
`2a6d932` (unchanged binaries/config base from frozen R43), to validate the
planner stale-test-scope fix on P3 without repeating P1/P2/P4:

1. **Stale existing tests including cmd/ in expected_files (I180):** planner
   prompt requires existing test files (also under `cmd/`) whose assertions on
   changed output/counters become stale to be included in expected_files, with
   concise task-local acceptance file ownership and compact plan guidance;
   canonical paths, interface implementations and no-cross-task placeholders
   remain enforced; bounded planner retries up to two carry a compact-output
   note (I182).
2. **Inherited fixes live-revalidated:** compact review JSON + bounded
   read-only reviewer/supervisor retries up to two (I189); reviewer/supervisor
   compatibility rule against breaking existing tests outside task files
   (I188); contained requeue after productive rework bounded MaxAttempts+1
   (I185/I186); 300s M2 timeout/always-clean relay cleanup (I187); verifier
   `/tmp` 256m exec + 3072m memory and 4096m VM (I184); task-scope repository
   build/vet/test checks with project `p3-go-test` at run scope (I177);
   contained read-only relay cleanup (I183), response ceiling I162,
   run-namespaced repair I177, PRD constraints I179, failure excerpts I175,
   task-increment review scope I148.
3. **Unchanged frozen protocol parameters:** campaign/per-run cost caps stay
   **1.00 USD**; token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216`; deadline **2 hours**; `max_attempts=2` productive
   attempts per task remains frozen per `M5-RATIFICATION` (contained aborted
   rows do not consume productive budget); unknown cost fails closed.

P1/P2/P4 results remain diagnostic only and return in the final C-only 15-slot
qualification on the definitive frozen candidate. P5 will be handled by a
separate structural bounded-planner package with hermetic proof before any P5
live trial.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r44`; root `~/AIorchestrator/m5-measured-r44/20261222T190000Z`; run ID `r44-s01-p3-r1-c`; R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **1 arm C slot** on fresh fixture and fresh VM: slot 1 `P3-R1-C` only. No P1/P2/P4/P5 slot; no A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r44-p3only-c.csv` SHA-256 `458e8aa5d701071bfbcd48912c5814f316dd1549402d0931255cc1bd778fb2a4` (single immutable P3-R1-C row). |
| Code candidate | Commit `2a6d932f665d805270506f83205909bf4ec49741` (`2a6d932`): unchanged R43 candidate; planner stale-test scope including `cmd/` + concise task-local criteria + compact prompt (I180), compact-output retry note on bounded planner retries up to two (I182), compact review JSON + bounded read-only reviewer retries (I189), reviewer/supervisor compatibility rule (I188), contained requeue after productive rework MaxAttempts+1 (I185/I186), 300s M2 timeout/always-clean relay cleanup (I187), verifier `/tmp` 256m exec + 3072m memory (I184), and all prior fixes. Clean gate GREEN on commit, coverage `79.9%` (floor `79%`), 183 invariants. |
| Public controls | Existing public controls unchanged; P3 public PRD gap check remains equal-timestamp content edit / reindex output; independent protected evaluator sealed. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r44-p3only` rendered from frozen R22 base with campaign `m5-measured-r44`, protocol `M5-R44`, persistent baseline root, actual relay hash `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64` (full hash `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64`; see freeze digest table); manifest `bbddabf006daa179996bede9e79ca9d4294a725e1f3233fb4ada9a571181520e`. P3 binds task-scope `go build ./...` + `go vet ./...` + `go test ./...` and run-scope `p3-go-test`. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash, X/R claude-haiku-5-5; per-request worst cases DeepSeek `0.1081344 USD`, Claude `0.557056 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R44-P3ONLY](M5-CAPACITY-PLAN-R44-P3ONLY.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB disk / 4 GiB memory, verifier 3072m, SQLite reserve >= 10 GiB, VM `vibe-m5r44-s01`. |

## Live pass criteria (all mandatory)

For P3 `r44-s01-p3-r1-c` in a fresh domain/VM:

- the run finishes **`completed`** (not merely failed with a candidate);
- final run-scope `p3-go-test` check passes, recorded as
  `public_checks_passed: true` in the slot policy snapshot; failed run manifest
  creates bounded durable repair tasks (I177);
- verification and review conclude successfully (no blocked/rework/REPLAN
  failure);
- **no open execution/domain incident**, no `launch_uncertain`/`settlement_unverified`,
  no pending intent at end;
- **zero unknown calls**, no unresolved reservation, observed cost within the
  frozen caps;
- P3 public PRD contract satisfied (equal-timestamp content edit detected via
  stored content hash and current search results returned; reindex updated
  counts reported); independent protected evaluator separate and signed.

A pass freezes that diagnostic result; P5 structural planner change with
hermetic proof and P5-only trial follow separately. A failure leaves R44
preserved and does not start A/B or repeat P1/P2/P4.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R44 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic JSON
for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before the slot. Any probe or preflight
failure blocks the slot and is recorded without retry. R43/R42/R41/R40/R39/
R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/
R19 are not retried or reused.

Preparation on 2026-12-22 (local, no provider call): clean clone/build of
`2a6d932` hashed; R44 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `2a6d932` (coverage
`79.9%`, 183 invariants). No R44 campaign DB/root exists.

## Historical A/B declaration (frozen before any R44 run)

Historical A and B arms were measured on older candidates, baselines and
campaign identities; they are not rerun and must not be numerically compared
to R44/final candidate as matched paired trials. No new A/B campaign is planned
for debugging; qualification threshold comes from the independent signed
C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R44 P3 pass alone is not release
acceptance; the release remains **NO-GO**.
Protocol digest (SHA-256, digest line omitted): 7929d275cd3fd26a11cb4ad3e52f9b23d4992dc4fdc6259fa6c778badbbc47ab
