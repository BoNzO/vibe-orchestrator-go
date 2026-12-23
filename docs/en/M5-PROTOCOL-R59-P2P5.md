# M5 R59 targeted C-only P2-P5 quality and reliable completion protocol

Status: prospective R59 targeted C-only P2-P5 protocol prepared on 2026-12-23
(UTC) under the R49 owner standing authorization for all frozen iterations and
slots through GO LIVE, after R58 final qualification stopped at slot 6 (FAIL
and preserved; 9 slots pending, 1 unknown call, 1 open incident, 1 pending
intent) and after hermetic diagnosis/evaluation of R58 slots 1-6 (diagnostic
only, never a final score). R58 P1 completed but slots 2-5 failed functionally
and slot 6 hit a stalled upstream stream during host sleep; R59 revalidates
P2-P5 on the corrected candidate before any final 15-slot qualification.

## Purpose and scope

R59 runs **exactly four consecutive arm C slots** on fresh fixtures and fresh
per-slot VMs on candidate `a0a5449`:

1. P2-R1-C (`r59-s01-p2-r1-c`)
2. P3-R1-C (`r59-s02-p3-r1-c`)
3. P4-R1-C (`r59-s03-p4-r1-c`)
4. P5-R1-C (`r59-s04-p5-r1-c`)

P1 is not part of R59; its R58 diagnostic result is not transferable and P1
returns in the final 15-slot qualification on the definitive commit.

## Corrected candidate and R58 fixes

Candidate `a0a544943aaba0fe33778bf0613e73315e415c70` (`a0a5449`) carries the
R58 structural fixes on top of the R57 P5 candidate:

1. **Gateway wall-clock per-request deadline (I194, commit `542e626`):**
   hermetic HTTP/1.1 and HTTP/2 stalled-stream tests reproduce a partial body
   that never reaches terminal/usage while the wall clock jumps (host sleep
   pauses monotonic timers). A wall-clock watchdog covers the full request
   including streamed body reads, closing/cancelling at the authorized wall
   deadline; missing terminal/usage remains unknown with gateway request
   expected, campaign reservation unknown, authorization uncertain and replay
   refused. A terminal stream already received is still accounted. Attach
   containment is verified separately by existing launcher containment tests
   (confirmed terminated non-zero worker preserves diagnostics without
   quarantine; active uncertain worker still quarantines).
2. **Planner/developer task-scope and CLI rules (I195, commit `a0a5449`):**
   every planner task must keep the full repository build/tests green using
   only its own expected_files, include all existing callers and stale tests
   (including cmd/*/main_test.go and end-to-end tests), preserve legacy
   behavior until the updating task, inspect the real CLI router and global
   flag parser, never reuse a flag consumed before command dispatch (e.g.
   global --config), include router/entry files and test through the real
   router. Developer prompts require updates/deletes/releases to target
   exactly one record by primary identifier, never OR-match primary key with
   another column, close each test resource exactly once, and preserve
   existing caller/CLI behavior unless the task explicitly changes it.
   R58 blockers addressed: P2 store contract breaking existing API tests, P3
   stale CLI JSON/output assertions and reindex-report semantics, P4 global
   --config interception of config:upgrade, P5 reservation release predicate
   and double-closed migration test DB.
3. **Inherited fixes:** worker shell-tool prompt/doom-loop fix (I171/I193);
   DeepSeek low reasoning variant + ADR 0049 gateway exact low allowlist
   (I191); tasks-only staged planner with canonical PRD requirements,
   pretty outline within read-tool limits, focused tasks with max 4
   self-contained criteria, no standalone test-only tasks, detail superset
   and bounded retries (I182/I190); scoped action-first developer prompt
   (I192); compact reviewer JSON/retries (I189); reviewer compatibility
   (I188); contained requeue (I185/I186); 300s M2 timeout/cleanup (I187);
   verifier /tmp 256m + 3072m memory (I184); task-scope repo checks +
   run-scope project go-test (I177); all prior fixes. Gate GREEN on
   `a0a5449`, coverage 80.0% (floor 79%), 189 invariants.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r59-p2p5`; root `~/AIorchestrator/m5-measured-r59-p2p5/20261223T120000Z`; run IDs `r59-s01-p2-r1-c` .. `r59-s04-p5-r1-c`; all prior IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **4 targeted arm C slots** on fresh fixtures/VMs: P2-R1-C, P3-R1-C, P4-R1-C, P5-R1-C. No P1, no A/B. |
| Run order | `tests/benchmark/m5/run-order-r59-p2p5-c.csv` SHA-256 `5ab0ad8016a6d332fc7475fc5eda1bcffc1e0046f4b407ada8396eef70dd8bcb`. |
| Code candidate | Commit `a0a544943aaba0fe33778bf0613e73315e415c70` (`a0a5449`): gateway wall-clock deadline (I194), planner/developer R58 blocker rules (I195), plus inherited worker/planner/reviewer/verifier fixes; gate GREEN 80.0%, 189 invariants. |
| Public controls | Existing public controls unchanged (P1/P2 public tests bound, P3/P4/P5 PRD gap checks); independent protected evaluator sealed unchanged (`7baffd04…a592`). |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170). |
| Configs / relay | New `measured-configs-r59-p2p5` from frozen R22 base with campaign `m5-measured-r59-p2p5`, protocol `M5-R59`, persistent baseline root, relay hash `20bf4331fa2b865cfb9fb997117956256ecfbf611dfb87ec099e8ab3bc2c164b`; manifest `95b2ed89429b829ca77cf9a00d2739d82c8d13b132981488d321f68dd1f1cec4`, manifest.sha256 `143b7dba746e8959b4cb675add74492aea9d741dfc4e54229859dfb4c0e3056b`; all projects bind task-scope build/vet/test and run-scope project go-test. |
| Caps / deadline | Campaign **1.00 USD**, per-run **1.00 USD**; static arm C budget 100 req/intent / 3.21 USD; tokens `16000000`/`393216`; `max_attempts=2` productive; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y deepseek-v4.1-flash (low reasoning variant), X/R claude-haiku-5-5; per-request worst cases DeepSeek `0.1081344 USD`, Claude `0.557056 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R59-P2P5](M5-CAPACITY-PLAN-R59-P2P5.md): preflight >=80 GiB, slot floor >=48 GiB, retained <=31 GiB, VM 20 GiB disk / 4 GiB memory, verifier 3072m + 256m `/tmp` + 768m cache, SQLite >=10 GiB, VMs `vibe-m5r59-s<NN>`. |

## Targeted pass criteria (all mandatory)

All four slots must reach run **`completed`**, final run-scope project
`pN-go-test` passed (`public_checks_passed: true`), verification/review
successful, zero unknown calls, zero open incidents, zero pending intents,
zero unresolved reservations, observed cost within the 1.00 USD campaign and
per-run caps, clean teardown, and P2-P5 public PRD contracts satisfied. Any
product failure leaves R59 preserved; it is not a pass and no final 15-slot
campaign is frozen until a subsequent targeted pass; infrastructure/unknown/
incident/pending stops campaign closed and leaves remaining slots pending.
R58 diagnostic counts are never used as a score.

## Post-GO gates and preparation checks

Under R49 standing owner authorization no additional owner question is
required: after this exact frozen package, run one fresh R59 non-counted probe
per model via `scripts/m5/usd_probe_v3.py` (sanitized diagnostics, no retry),
then live capacity >=80 GiB + Podman policy (only stopped default/R12) +
config/baseline/order/cap/policy/binary/helper/evaluator verification before
slot 1. Any probe/preflight failure blocks the campaign and is recorded
without retry. All prior roots are never retried or reused.

Preparation on 2026-12-23 (local, no provider call): clean clone/build of
`a0a5449` hashed; R59 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `a0a5449` (coverage
`80.0%`, 189 invariants). Host regenerable caches/cache-only model artifacts
and old clean clones were cleared to restore free space above 80 GiB before
the campaign. No R59 campaign DB/root exists.

## Release boundary

R59 targeted P2-P5 pass is necessary but not sufficient for release. After a
positive R59, a separate final 15-slot C-only qualification package on this
same commit `a0a5449` is frozen/executed and independently evaluated/signed:
GO LIVE requires **>=135/150** signed criteria and all applicable release
gates green with truthful evidence; any shortfall keeps release **NO-GO**.

## Historical A/B declaration

Historical A and B arms were measured on older candidates/baselines/campaigns;
they are not rerun and must not be compared numerically to R59/final candidate
as matched paired trials. No new A/B campaign is planned.

Protocol digest (SHA-256, digest line omitted): 2da1527e6d3365e8ff3adb04bbdd51f4137d930e253524af702d044277d4e072
