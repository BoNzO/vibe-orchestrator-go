# M5 R67 final C-only 15-slot qualification protocol

Status: prospective final C-only 15-slot qualification protocol prepared on
2026-12-24 (UTC) under the R49 owner standing authorization for all frozen
iterations/slots through GO LIVE, after R66 targeted P2–P5 PASS on candidate
`532e647` (all four slots completed with run-scope public checks green, zero
unknown/incident/pending, 314 observed calls / 0.537839 USD, clean teardown).
This is the final qualification campaign on the definitive frozen candidate
`532e647`. All prior diagnostics/results remain preserved and only this fresh
15-slot campaign counts for the signed C-only evaluation. Release remains
**NO-GO** until this qualification reaches >=135/150 signed criteria and all
release gates pass.

## Purpose and scope

R67 runs **all 15 frozen C-only slots** (`tests/benchmark/m5/run-order-r67-qualification-c.csv`,
P1–P5 ×3, same order as the historical C qualification order) on fresh
per-slot fixtures and fresh per-slot VMs, on the definitive code candidate
`532e647`:

1. **Frozen code candidate:** `532e6473dfe7e7d9f427b2dba66701ef735ed8ff`
   (`532e647`, clean gate GREEN, coverage 80.0% floor 79%, 192 invariants)
   includes: I198 visible public PRD check retained in hardened offline
   developer prompts; I195 extended to require serializing multi-call
   read-check-write service critical sections with a mutex or single atomic
   repository operation plus a mock-only concurrent goroutine test (planner
   details must require the same criterion); inherits `b733400` service
   invariant prompt rules, I197 contained requeue productive budget, I196
   bounded complete-plan staged fallback, I194 gateway wall deadline +
   production HTTP/1.1, I193/I171 worker shell/doom-loop, I191 low reasoning
   variant/ADR 0049, I190/I182 staged planner, I189/I188 reviewer fixes,
   I185/I186 contained requeue, I187 300s M2 timeout/cleanup, I184 verifier
   resources, I177 task-scope repository checks + run-scope project go-test,
   and all prior fixes.
2. **Slots/order:** 15 immutable C-only slots in the frozen P1–P5 ×3 order
   (`tests/benchmark/m5/run-order-r67-qualification-c.csv`, SHA-256
   `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027`):
   P1-R1, P2-R1, P3-R1, P4-R1, P5-R1, P3-R2, P4-R2, P5-R2, P1-R2, P2-R2,
   P5-R3, P1-R3, P2-R3, P3-R3, P4-R3. No A/B slots; no historical fixture,
   probe, result or root reused.
3. **Caps/deadline:** campaign ceiling **10.70 USD**; per-run ceiling
   **1.00 USD**; static arm C config budget 100 requests per intent / 3.21 USD
   unchanged; token caps `max_input_tokens=16000000`,
   `max_output_tokens=393216`; `max_attempts=2` productive per task frozen per
   M5-RATIFICATION; campaign deadline **12 hours** (config max wall 43200s);
   unknown cost fails closed.
4. **Fresh per-slot domains:** each slot gets a fresh fixture root and fresh
   Podman machine `vibe-m5r67-s<NN>` (4096m memory), removed at slot end;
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
| Campaign identity | New `m5-measured-r67-qualification`; root `~/AIorchestrator/m5-measured-r67-qualification/20261224T124000Z`; run IDs `r67-s01-p1-r1-c` ... `r67-s15-p4-r3-c`; all prior IDs/roots/fixtures/probes/results never reused. |
| Scope | **15 arm C slots only** in order `tests/benchmark/m5/run-order-r67-qualification-c.csv` digest `3349f88b…1027`; no A/B. |
| Code candidate | `532e6473dfe7e7d9f427b2dba66701ef735ed8ff` (`532e647`, R66 targeted P2–P5 PASS candidate; coverage 80.0% floor 79%, 192 invariants, gate GREEN). |
| Public controls | Existing public controls unchanged (P1/P2 public tests bound, P3/P4/P5 PRD gap checks); independent protected evaluator sealed unchanged (`7baffd04…a592`). |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170). |
| Configs / relay | New `measured-configs-r67-qualification` rendered from frozen R22 base with campaign `m5-measured-r67-qualification`, protocol `M5-R67`, persistent baseline root, relay hash `987734fb36916ab1fd0a9205607b712f4b6d476f17bb6cc1f2415d7dafe786fa`; manifest `8cf4024ec995282ea660c2c07468fbe1b576556851a209fa66771c220237c084`, manifest.sha256 `c85635b46c9c98e5d2c1f2a1853927f259a74986d382d0e9225e8049e802390f`; all projects bind task-scope build/vet/test and run-scope project go-test. |
| Caps / deadline | Global **10.70 USD**, per-run **1.00 USD**; static arm C budget 100 req/intent / 3.21 USD; tokens 16000000/393216; `max_attempts=2` productive; deadline **12 hours**. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y deepseek-v4.1-flash (low reasoning variant), X/R claude-haiku-5-5; per-request worst cases DeepSeek `0.1081344 USD`, Claude `0.557056 USD`. |
| Capacity | preflight >=80 GiB, slot floor >=48 GiB, retained <=31 GiB, VM 20 GiB disk / 4 GiB memory, verifier 3072m + 256m `/tmp` + 768m cache, SQLite >=10 GiB, VMs `vibe-m5r67-s<NN>`. |

## Qualification pass criteria

All 15 slots recorded in the campaign DB with truthful accounting; no unknown
calls, no open incidents, no pending intents/unresolved reservations; observed
cost within frozen caps; every slot terminal and resources torn down; then the
independent signed protected evaluator grades all 15 C results against the
frozen 50-criterion rubric (10 criteria/slot, 150 total). Release GO LIVE
requires the signed C result **>=135/150** and all applicable security/
recovery gates green, with truthful recorded evidence. A shortfall leaves
release **NO-GO**; R67 is preserved and never resumed/reused.

## Post-GO gates and preparation checks

Under the R49 standing owner authorization no additional owner question is
required: after this exact frozen package, run one fresh R67 non-counted probe
per model via `scripts/m5/usd_probe_v3.py` (sanitized diagnostics, no retry),
then live capacity >=80 GiB + Podman policy (only stopped default/R12) +
config/baseline/order/cap/policy/binary/helper/evaluator verification before
slot 1. Any probe/preflight failure blocks the campaign and is recorded
without retry. All prior roots are never retried or reused.

Preparation on 2026-12-24 (local, no provider call): clean clone/build of
`532e647` hashed; R67 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `532e647` (coverage
`80.0%`, 192 invariants). No R67 campaign DB/root exists.

## Historical A/B declaration (frozen before R67 run)

Historical A and B arms were measured on older candidates/baselines/campaigns;
they are not rerun and must not be numerically compared to R67/final candidate
as matched paired trials. No new A/B campaign is planned; qualification
threshold comes only from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO requires the independent signed C result **>=135/150** criteria
on the frozen final candidate `532e647`, all applicable security/recovery gates
green, and truthful recorded evidence under the R49 standing authorization.
Prior diagnostic/targeted passes alone are not release acceptance.

Protocol digest (SHA-256, digest line omitted): 5c701e76f2f579a2f883b2db8bf56f4169fe8592072cd52c4b4eb6782fadcf8a
