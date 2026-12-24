# M5 R69 final C-only 15-slot qualification protocol

Status: prospective final C-only 15-slot qualification protocol prepared on
2026-12-24 (UTC) under the R49 owner standing authorization for all frozen
iterations/slots through GO LIVE. R69 ran four qualification slots then stopped:
P1 and P3 completed, P2 failed after a split store-validation task broke
existing API handler fixtures, and P4 failed after an upstream connection reset
left one unknown call/incident/pending. R69 is preserved untouched. R69 repeats
the full final 15-slot C-only qualification on corrected candidate `dc22e46`
with prompt rules preserving legacy callers in earlier store validation tasks
(I195 extended). All prior roots are preserved; only this fresh 15-slot campaign
counts for the signed C-only evaluation. Release remains **NO-GO** until this
qualification reaches >=135/150 signed criteria and all release gates pass.

## Purpose and scope

R69 runs **all 15 frozen C-only slots** (`tests/benchmark/m5/run-order-r69-qualification-c.csv`,
P1–P5 ×3, same order as the historical C qualification order) on fresh
per-slot fixtures and fresh per-slot VMs, on the definitive code candidate
`dc22e46`:

1. **Frozen code candidate:** `dc22e461b300146057fd765798e78afc0ce3c6e7`
   (`dc22e46`, clean gate GREEN, coverage 80.0% floor 79%, 192 invariants)
   includes: I198 visible public PRD check retained in hardened offline
   developer prompts; I195 extended to require serializing multi-call
   read-check-write service critical sections with a mutex or single atomic
   repository operation plus a mock-only concurrent goroutine test, exact
   observable diagnostic/flag/JSON literals in actual returned error text or
   output with real-router assertions, and existing helpers called with declared
   parameter meanings and resolved t.TempDir file paths (never a source name
   where a path is required) and preserving legacy inputs used by existing callers/tests outside a store task's expected_files until the later caller-update task (planner details must require the same criteria); inherits `b733400` service
   invariant prompt rules, I197 contained requeue productive budget, I196
   bounded complete-plan staged fallback, I194 gateway wall deadline +
   production HTTP/1.1, I193/I171 worker shell/doom-loop, I191 low reasoning
   variant/ADR 0049, I190/I182 staged planner, I189/I188 reviewer fixes,
   I185/I186 contained requeue, I187 300s M2 timeout/cleanup, I184 verifier
   resources, I177 task-scope repository checks + run-scope project go-test,
   and all prior fixes.
2. **Slots/order:** 15 immutable C-only slots in the frozen P1–P5 ×3 order
   (`tests/benchmark/m5/run-order-r69-qualification-c.csv`, SHA-256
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
   Podman machine `vibe-m5r69-s<NN>` (4096m memory), removed at slot end;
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
| Campaign identity | New `m5-measured-r69-qualification`; root `~/AIorchestrator/m5-measured-r69-qualification/20261224T222000Z`; run IDs `r69-s01-p1-r1-c` ... `r69-s15-p4-r3-c`; all prior IDs/roots/fixtures/probes/results never reused. |
| Scope | **15 arm C slots only** in order `tests/benchmark/m5/run-order-r69-qualification-c.csv` digest `3349f88b…1027`; no A/B. |
| Code candidate | `dc22e461b300146057fd765798e78afc0ce3c6e7` (`dc22e46`, R69 final candidate after R68 P2 compatibility prompt-fix; coverage 80.0% floor 79%, 192 invariants, gate GREEN). |
| Public controls | Existing public controls unchanged (P1/P2 public tests bound, P3/P4/P5 PRD gap checks); independent protected evaluator sealed unchanged (`7baffd04…a592`). |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170). |
| Configs / relay | New `measured-configs-r69-qualification` rendered from frozen R22 base with campaign `m5-measured-r69-qualification`, protocol `M5-R69`, persistent baseline root, relay hash `506c7baae6698bb59202b4aa16b1776b90289fc3e1ae927e66530e488bd10db1`; manifest `e66b8a47c8047100be5377ee07e22f6ab6c162750eee19d832b7adb10b7c3372`, manifest.sha256 `a4266b00822d0ed52c2d8bae0c74ae27c78144e17c48ea2cf477bdcd2f255165`; all projects bind task-scope build/vet/test and run-scope project go-test. |
| Caps / deadline | Global **10.70 USD**, per-run **1.00 USD**; static arm C budget 100 req/intent / 3.21 USD; tokens 16000000/393216; `max_attempts=2` productive; deadline **12 hours**. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y deepseek-v4.1-flash (low reasoning variant), X/R claude-haiku-5-5; per-request worst cases DeepSeek `0.1081344 USD`, Claude `0.557056 USD`. |
| Capacity | preflight >=80 GiB, slot floor >=48 GiB, retained <=31 GiB, VM 20 GiB disk / 4 GiB memory, verifier 3072m + 256m `/tmp` + 768m cache, SQLite >=10 GiB, VMs `vibe-m5r69-s<NN>`. |

## Qualification pass criteria

All 15 slots recorded in the campaign DB with truthful accounting; no unknown
calls, no open incidents, no pending intents/unresolved reservations; observed
cost within frozen caps; every slot terminal and resources torn down; then the
independent signed protected evaluator grades all 15 C results against the
frozen 50-criterion rubric (10 criteria/slot, 150 total). Release GO LIVE
requires the signed C result **>=135/150** and all applicable security/
recovery gates green, with truthful recorded evidence. A shortfall leaves
release **NO-GO**; R69 is preserved and never resumed/reused.

## Post-GO gates and preparation checks

Under the R49 standing owner authorization no additional owner question is
required: after this exact frozen package, run one fresh R69 non-counted probe
per model via `scripts/m5/usd_probe_v3.py` (sanitized diagnostics, no retry),
then live capacity >=80 GiB + Podman policy (only stopped default/R12) +
config/baseline/order/cap/policy/binary/helper/evaluator verification before
slot 1. Any probe/preflight failure blocks the campaign and is recorded
without retry. All prior roots are never retried or reused.

Preparation on 2026-12-24 (local, no provider call): clean clone/build of
`dc22e46` hashed; R69 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `dc22e46` (coverage
`80.0%`, 192 invariants). No R69 campaign DB/root exists.

## Historical A/B declaration (frozen before R69 run)

Historical A and B arms were measured on older candidates/baselines/campaigns;
they are not rerun and must not be numerically compared to R69/final candidate
as matched paired trials. No new A/B campaign is planned; qualification
threshold comes only from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO requires the independent signed C result **>=135/150** criteria
on the frozen final candidate `dc22e46`, all applicable security/recovery gates
green, and truthful recorded evidence under the R49 standing authorization.
Prior diagnostic/targeted passes alone are not release acceptance.

Protocol digest (SHA-256, digest line omitted): 225b1803f628ee2a5877756c378eb0372baf70918e078dccdc026ffd7677ce1a
