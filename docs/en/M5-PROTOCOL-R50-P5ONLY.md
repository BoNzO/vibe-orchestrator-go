# M5 R50 P5-only targeted C-only quality and reliable completion protocol

Status: prospective R50 P5-only protocol prepared on 2026-12-23 (UTC) after
R49 P5-only was blocked because the real gateway strict allowlist rejected the
DeepSeek low reasoning variant before forwarding, and candidate `6dcdac8`
admitted only exact `reasoning_effort:"low"` under ADR 0049. **R49 owner GO
recorded standing authorization for all frozen iterations and all slots
through GO LIVE; this protocol is covered by that authorization and by its
own frozen package digests.** R49/R48/R47/R46/R45 P5-only closed FAIL and
preserved (never resumed/reused); R44 P3-only closed PASS and preserved; R43
was never run (owner NO-GO, frozen only); R42/R41/R40/R39/R38/R37/R36 closed
FAIL and preserved (R38 carries 1 preserved unknown call/incident/pending);
R35 P2-only closed PASS and preserved; R34 was never run (owner NO-GO);
R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved; R22
remains closed and preserved; R21/R20/R19 remain stopped/untouched; R18 and
all historical evidence remain unchanged. Release remains **NO-GO** until
the signed C-only qualification reaches >=135/150 and all release gates pass.

## Purpose and scope

R50 runs **only P5-R1-C** on a fresh fixture and fresh VM on code candidate
`6dcdac8`, to validate all structural fixes on the P5 case:

1. **Gateway bounded low reasoning allowlist (ADR 0049, I191):** the real
   gateway admits only the exact JSON string `reasoning_effort:"low"` while
   all other reasoning controls (`medium`, `high`, `LOW`, object, number,
   `reasoning`, `thinking`, `enable_thinking`) and unknown/multi-generation
   fields remain refused and `max_tokens`/output/cost caps are unchanged.
   OpenCode config declares the low variant only for `deepseek-v4.1-flash`
   and worker/read-only launcher argv passes `--variant low` only for that
   model. R49 confirmed OpenCode emits `reasoning_effort:"low"`; this run
   confirms the gateway now forwards it and the bounded turn reaches actions.
2. **Tasks-only bounded outline (I182/I190):** one complete-plan request; on
   contained `read-only launcher: invalid event stream` failure reset to
   created and build from one strict tasks-only outline stage (at most 12
   tasks; schema only schema_version + tasks metadata; pretty-printed within
   read-tool line limits) plus detail chunks of at most two tasks. Model emits
   no requirements/risks/open questions; canonical PRD requirements injected
   deterministically; assembled complete plan passes normal coverage/DAG/
   allowlist validation and owner approval; no partial plan persisted; each
   staged stage retries contained stream or phaseb role rejection at most
   twice (three attempts), other errors not retried.
3. **Bounded concise detail contract:** description <=400 chars, 1..6
   acceptance criteria each <=160 chars, total <=900 chars, no PRD restating
   (schema/validation/prompt); keeps developer prompts small enough for one
   bounded turn.
4. **Hermetic P5-case proof:** `TestPlanRunP5SaturatingPlanFallsBackToBoundedStagedConstruction`
   on clean commit `6dcdac8` replays actual P5 PRD and concise five-task P5
   plan data after complete-plan cap failure, assembles valid complete plan
   via one outline + three detail chunks, asserts canonical requirements,
   pretty outline line limits, exact requested IDs, bounded detail contract,
   no partial persistence. Full gate GREEN on `6dcdac8`, coverage `80.0%`
   (floor `79%`), 185 invariants.
5. **Inherited fixes live-revalidated on P5:** planner stale-test scope incl.
   `cmd/` (I180); compact review JSON + bounded reviewer/supervisor retries
   (I189); reviewer compatibility (I188); contained requeue MaxAttempts+1
   (I185/I186); 300s M2 timeout/always-clean relay cleanup (I187); verifier
   `/tmp` 256m exec + 3072m memory and 4096m VM (I184); task-scope repository
   build/vet/test checks with run-scope `p5-go-test` (I177); contained
   read-only relay cleanup (I183), response ceiling I162, run-namespaced
   repair I177, PRD constraints I179, failure excerpts I175, task-increment
   review scope I148.
6. **Unchanged protocol parameters:** campaign/per-run cost caps **1.00 USD**;
   token caps `max_input_tokens=16000000`, `max_output_tokens=393216`;
   deadline **2 hours**; `max_attempts=2` productive attempts per task;
   unknown cost fails closed.

P1/P2/P3/P4 results remain diagnostic only and return only in the final
C-only 15-slot qualification on the definitive frozen candidate.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r50`; root `~/AIorchestrator/m5-measured-r50/20261223T070000Z`; run ID `r50-s01-p5-r1-c`; R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **1 arm C slot** on fresh fixture and fresh VM: slot 1 `P5-R1-C` only. No P1/P2/P3/P4 slot; no A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r50-p5only-c.csv` SHA-256 `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` (single immutable P5-R1-C row). |
| Code candidate | Commit `6dcdac8efdd988646674bf6736987a78780f3c1a` (`6dcdac8`): ADR 0049 real gateway admits only exact `reasoning_effort:"low"` with all other reasoning controls/unknown fields refused and caps unchanged (I191); DeepSeek low reasoning variant in provider config + launcher argv for deepseek-v4.1-flash only; tasks-only staged outline with deterministic canonical PRD requirements, pretty-printed outline within read-tool line limits, bounded concise detail contract (description <=400, 1..6 criteria each <=160, total <=900), up to two retries per staged stage on contained stream/role-contract failure, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 proof (I182/I190); includes all prior fixes (planner stale-test scope incl. `cmd/` I180, compact review JSON + reviewer retries I189, reviewer compatibility I188, contained requeue I185/I186, 300s M2 timeout/cleanup I187, verifier `/tmp` 256m/3072m I184, task-scope checks I177). Clean gate GREEN on commit, coverage `80.0%` (floor `79%`), 185 invariants. |
| Public controls | Existing public controls unchanged; P5 public PRD gap check remains stock-capacity reservation API; independent protected evaluator sealed. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r50-p5only` rendered from frozen R22 base with campaign `m5-measured-r50`, protocol `M5-R50`, persistent baseline root, actual relay hash `bcc1e1103cca9541d6d8ea7ff72e27ddc12f405b0bb87c55123827e774fffff8`; manifest `af78b6b7c1c9b6a85409ba57bb5b14164d08c43bc2ebe941b2587d73399cbdf2`, manifest.sha256 `e073ae9263cd44e31e2a9ddcc33fea1ee2605e4d3cca16c8f9c818d0f18c85e6`. P5 binds task-scope `go build ./...` + `go vet ./...` + `go test ./...` and run-scope `p5-go-test`. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests per intent / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (low reasoning variant), X/R claude-haiku-5-5; per-request worst cases DeepSeek `0.1081344 USD`, Claude `0.557056 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R50-P5ONLY](M5-CAPACITY-PLAN-R50-P5ONLY.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB disk / 4 GiB memory, verifier 3072m, SQLite reserve >= 10 GiB, VM `vibe-m5r50-s01`. |

## Live pass criteria (all mandatory)

For P5 `r50-s01-p5-r1-c` in a fresh domain/VM:

- the run finishes **`completed`** (not merely failed with a candidate);
- final run-scope `p5-go-test` check passes, recorded as
  `public_checks_passed: true` in the slot policy snapshot; failed run manifest
  creates bounded durable repair tasks (I177);
- verification and review conclude successfully (no blocked/rework/REPLAN
  failure);
- **no open execution/domain incident**, no `launch_uncertain`/`settlement_unverified`,
  no pending intent at end;
- **zero unknown calls**, no unresolved reservation, observed cost within the
  frozen caps;
- P5 public PRD contract satisfied (POST reservations with atomic capacity,
  idempotency keys, release-once, concurrency single winner, restart
  persistence, balance equation with independent product occupancy, existing
  stock/product API preservation); independent protected evaluator separate
  and signed.

A pass freezes that diagnostic result; then one frozen candidate and the
C-only 15-slot qualification (P1–P5 ×3) with P1/P2/P3/P4 returning only there.
A failure leaves R50 preserved and does not start A/B or repeat P1/P2/P3/P4.

## Post-GO gates and preparation checks

Per the R49 owner standing authorization, no additional owner question is
required: after this exact frozen package, run one fresh R50 non-counted probe
per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic JSON for
each outcome; no retry); then live capacity >= 80 GiB + Podman policy (only
stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before the slot. Any probe or preflight
failure blocks the slot and is recorded without retry. R49/R48/R47/R46/R45/
R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/
R25/R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-23 (local, no provider call): clean clone/build of
`6dcdac8` hashed; R50 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `6dcdac8` (coverage
`80.0%`, 185 invariants). No R50 campaign DB/root exists.

## Historical A/B declaration (frozen before any R50 run)

Historical A and B arms were measured on older candidates, baselines and
campaign identities; they are not rerun and must not be numerically compared
to R50/final candidate as matched paired trials. No new A/B campaign is planned
for debugging; qualification threshold comes from the independent signed
C-only 15-slot evaluation.

## Release boundary

Production GO requires the independent signed C result **>=135/150** criteria
on the frozen final candidate, all applicable security/recovery gates green,
and truthful recorded evidence; the R49 standing authorization covers all
iterations/slots through GO LIVE. R50 P5 pass alone is not release acceptance.

Protocol digest (SHA-256, digest line omitted): 9c0df3d3c645996f23982ce07e74c20e43208be301462c03303c566928b7b885
