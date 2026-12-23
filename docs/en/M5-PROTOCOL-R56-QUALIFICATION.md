# M5 R56 final C-only 15-slot qualification protocol

Status: prospective final C-only 15-slot qualification protocol prepared on
2026-12-23 (UTC) under the R49 owner standing authorization for all frozen
iterations/slots through GO LIVE, after R55 P5-only passed end-to-end on
candidate `20c31c2` (six tasks approved, run-scope p5-go-test green, zero
unknown/incidents/pending). This is the final qualification campaign on the
definitive frozen candidate `20c31c2`; all prior diagnostics remain preserved
and only this fresh 15-slot campaign counts for the signed C-only evaluation.
R55/R54/R53/R52/R51/R50/R49/R48/R47/R46/R45 P5-only runs are preserved
(R55 PASS diagnostic, others FAIL); R44 P3-only PASS diagnostic; R43 never
run; R42/R41/R40/R39/R38/R37/R36 closed FAIL; R35 P2-only PASS diagnostic;
R34 never run; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 closed;
R21/R20/R19 stopped; R18 and historical evidence preserved. Release remains
**NO-GO** until this qualification reaches >=135/150 signed criteria and all
release gates pass.

## Purpose and scope

R56 runs **all 15 frozen C-only slots** (`tests/benchmark/m5/run-order-r56-qualification-c.csv`,
same order as historical R7 C order, P1--P5 x3) on fresh per-slot fixtures and
fresh per-slot VMs, on the definitive code candidate `20c31c2`:

1. **Frozen code candidate:** `20c31c21230977556cca2c23a5fc52b963f6d0dc`
   (`20c31c2`, clean gate GREEN, coverage 80.0%, 186 invariants) includes:
   DeepSeek low reasoning variant + ADR 0049 gateway exact low allowlist
   (I191); tasks-only staged planner with canonical PRD requirements,
   pretty-printed outline within read-tool limits, focused tasks with max 4
   self-contained criteria, no standalone test-only tasks, detail superset
   acceptance and bounded retries (I190/I182); scoped action-first developer
   prompt (I192); compact review JSON + reviewer/supervisor retries (I189);
   reviewer compatibility (I188); contained requeue MaxAttempts+1 (I185/I186);
   300s M2 timeout/always-clean relay cleanup (I187); verifier /tmp 256m +
   3072m memory (I184); task-scope repo checks + run-scope project go-test
   (I177); all prior fixes.
2. **Slots/order:** 15 immutable C-only slots in the frozen P1-P5 x3 order
   (`run-order-r56-qualification-c.csv`, SHA-256
   `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027`):
   P1-R1, P2-R1, P3-R1, P4-R1, P5-R1, P3-R2, P4-R2, P5-R2, P1-R2, P2-R2,
   P5-R3, P1-R3, P2-R3, P3-R3, P4-R3. No A/B slots; no historical fixture,
   probe, result or root reused.
3. **Caps/deadline:** campaign ceiling **10.70 USD**; per-run ceiling
   **1.00 USD**; static arm C config budget 100 requests per intent / 3.21 USD
   unchanged; token caps `max_input_tokens=16000000`,
   `max_output_tokens=393216`; `max_attempts=2` productive per task frozen
   per M5-RATIFICATION; campaign deadline **12 hours** (config max wall
   43200s); unknown cost fails closed.
4. **Fresh per-slot domains:** each slot gets a fresh fixture root and fresh
   Podman machine `vibe-m5r56-s<NN>` (4096m memory), removed at slot end;
   historical R12 VM remains stopped/preserved; persistent baselines remain
   `~/AIorchestrator/m5-baselines-20261220` (I170).
5. **Policy:** any slot infrastructure/audit failure, unknown call, open
   incident, pending intent, capacity floor breach or teardown failure stops
   the campaign cleanly and preserves remaining slots pending (no blind
   resume/replay); completed or failed terminal slots continue to the next
   slot so all 15 run unless a stop condition triggers.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r56`; root `~/AIorchestrator/m5-measured-r56/20261223T190000Z`; run IDs `r56-s01-p1-r1-c` ... `r56-s15-p4-r3-c`; all prior IDs/roots/fixtures/probes/results never reused. |
| Scope | **15 arm C slots only** in order `tests/benchmark/m5/run-order-r56-qualification-c.csv` digest `3349f88b…1027`; no A/B. |
| Code candidate | `20c31c21230977556cca2c23a5fc52b963f6d0dc` (`20c31c2`, unchanged R55 candidate; coverage 80.0% floor 79%, 186 invariants, gate GREEN). |
| Public controls | Existing public controls unchanged (P1/P2 public tests bound, P3/P4/P5 PRD gap checks); independent protected evaluator sealed unchanged (`7baffd04…a592`). |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170). |
| Configs / relay | New `measured-configs-r56-qualification` rendered from frozen R22 base with campaign `m5-measured-r56`, protocol `M5-R56`, persistent baseline root, relay hash `ac1bf78f8a54a1a33c263308f1098b09581d049268daf041cb63f00aeb4cdc67`; manifest `0d7fcabba1bca1ee013132e5f3ac4036d4210f86accc4ace6b0e9cd59a515c54`, manifest.sha256 `80608d75f10f5a056d1e35cb7b1f11dbff71b51c4e914fe916582f72fbd9d24`; all projects bind task-scope build/vet/test and run-scope project go-test. |
| Caps / deadline | Global **10.70 USD**, per-run **1.00 USD**; static arm C budget 100 req/intent / 3.21 USD; tokens 16000000/393216; `max_attempts=2` productive; deadline **12 hours**. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y deepseek-v4.1-flash (low reasoning variant), X/R claude-haiku-5-5; per-request worst cases DeepSeek `0.1081344 USD`, Claude `0.557056 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R56-QUALIFICATION](M5-CAPACITY-PLAN-R56-QUALIFICATION.md): preflight >=80 GiB, slot floor >=48 GiB, retained <=31 GiB, VM 20 GiB disk / 4 GiB memory, verifier 3072m + 256m `/tmp` + 768m cache, SQLite >=10 GiB, VMs `vibe-m5r56-s<NN>`. |

## Qualification pass criteria

All 15 slots recorded in the campaign DB with truthful accounting; no unknown
calls, no open incidents, no pending intents/unresolved reservations; observed
cost within frozen caps; every slot terminal and resources torn down; then the
independent signed protected evaluator grades all 15 C results against the
frozen 50-criterion rubric (10 criteria/slot, 150 total). Release GO LIVE
requires the signed C result **>=135/150** and all applicable security/
recovery gates green, with truthful recorded evidence. A shortfall leaves
release **NO-GO**; R56 is preserved and never resumed/reused.

## Post-GO gates and preparation checks

Under the R49 standing owner authorization no additional owner question is
required: after this exact frozen package, run one fresh R56 non-counted probe
per model via `scripts/m5/usd_probe_v3.py` (sanitized diagnostics, no retry),
then live capacity >=80 GiB + Podman policy (only stopped default/R12) +
config/baseline/order/cap/policy/binary/helper/evaluator verification before
slot 1. Any probe/preflight failure blocks the campaign and is recorded
without retry. All prior roots are never retried or reused.

Preparation on 2026-12-23 (local, no provider call): clean clone/build of
`20c31c2` hashed; R56 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `20c31c2` (coverage
`80.0%`, 186 invariants). Host regenerable caches/old clean clones were
cleared to restore free space above 80 GiB. No R56 campaign DB/root exists.

## Historical A/B declaration (frozen before R56 run)

Historical A and B arms were measured on older candidates/baselines/campaigns;
they are not rerun and must not be numerically compared to R56/final candidate
as matched paired trials. No new A/B campaign is planned; qualification
threshold comes only from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO requires the independent signed C result **>=135/150** criteria
on the frozen final candidate `20c31c2`, all applicable security/recovery gates
green, and truthful recorded evidence under the R49 standing authorization.
R56 P5-only/previous diagnostic passes alone are not release acceptance.


Protocol digest (SHA-256, digest line omitted): c0b0d3d8d6fc5b29ed280594b0dff4d617c207a4e325fe4a0c482ec893e49b36
