# M5 R49 P5-only targeted C-only quality and reliable completion protocol

Status: prospective R49 P5-only protocol prepared on 2026-12-22 (UTC) after
R48 P5-only reached a valid staged plan and approved task 1 but exhausted the
developer budget on task 2 because DeepSeek spent 8192 reasoning tokens before
any action, and candidate `3265d28` pins the low reasoning variant for that
model. **No R49 owner GO is recorded by this body alone; no measured slot or
provider probe is authorized until a new explicit owner GO references this
exact package.** R48/R47/R46/R45 P5-only closed FAIL and preserved (never
resumed/reused); R44 P3-only closed PASS and preserved; R43 was never run
(owner NO-GO, frozen only); R42/R41/R40/R39/R38/R37/R36 closed FAIL and
preserved (R38 carries 1 preserved unknown call/incident/pending); R35 P2-only
closed PASS and preserved; R34 was never run (owner NO-GO); R33/R32/R31/R30/
R29/R28/R27/R26/R25/R24/R23 are closed and preserved; R22 remains closed and
preserved; R21/R20/R19 remain stopped/untouched; R18 and all historical
evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R49 runs **only P5-R1-C** on a fresh fixture and fresh VM on code candidate
`3265d28`, to validate the structural bounded planner fixes and the DeepSeek
low reasoning variant on the P5 case:

1. **Tasks-only bounded outline (I182/I190):** initial planning tries one
   complete-plan request. On the contained `read-only launcher: invalid event
   stream` failure (typically the 8192-token response cap), it resets the
   unfinished run to created and builds the plan from one strict tasks-only
   outline stage (at most 12 tasks; schema requires only schema_version and
   tasks with id/title/depends_on/requirement_ids/expected_files/verification;
   pretty-printed JSON within read-tool line limits) plus detail chunks of at
   most two tasks each (descriptions and acceptance criteria). The model is
   explicitly forbidden from emitting requirements, risks or open questions;
   canonical PRD requirements are injected deterministically from the
   readiness snapshot, risks/open questions are empty, and the assembled
   complete plan passes normal coverage/DAG/allowlist validation and the same
   owner plan approval. Each bounded stage retries the contained stream
   failure or a phaseb role-contract rejection at most twice (three attempts);
   other errors are not retried; no partial plan reaches storage.
2. **Bounded concise task details (R46 root cause):** the detail contract
   enforces description <=400 characters, 1..6 acceptance criteria, each
   criterion <=160 characters, and description plus all criteria <=900
   characters in schema, validation and prompt (no restating the PRD). Phaseb
   role-contract rejection carries the underlying decode reason. This keeps
   assembled task prompts small enough for one bounded developer turn.
3. **DeepSeek low reasoning variant (R48 root cause, I191):** the generated
   OpenCode provider config declares `variants.low.reasoningEffort=low` for
   `deepseek-v4.1-flash` and both worker and read-only launcher argv append
   `--variant low` only for that model, so the hidden reasoning phase cannot
   consume the whole 8192-token response budget before the first tool action;
   other models keep their default variant. Hermetic config/argv tests pin
   the variant and a local OpenCode capture confirmed the request body carries
   `reasoning_effort: "low"`.
4. **Hermetic P5-case proof before live trial:** on clean commit `3265d28` the
   test `TestPlanRunP5SaturatingPlanFallsBackToBoundedStagedConstruction`
   replays the actual P5 PRD and concise five-task P5 plan data while the
   complete-plan request fails with the contained read-only stream failure;
   the bounded path succeeds via one outline call and three two-task detail
   chunks, yielding one complete valid five-task plan awaiting owner approval
   with no partial plan persisted, asserting canonical PRD requirements are
   injected, pretty outline line limits, exact requested detail IDs and
   bounded concise detail contract. Full gate GREEN on `3265d28`, coverage
   `80.0%` (floor `79%`), 185 invariants.
5. **Inherited fixes live-revalidated on P5:** planner stale-test scope
   including `cmd/` and concise task-local criteria (I180); compact review
   JSON + bounded read-only reviewer/supervisor retries up to two (I189);
   reviewer/supervisor compatibility rule (I188); contained requeue after
   productive rework MaxAttempts+1 (I185/I186); 300s M2 timeout/always-clean
   relay cleanup (I187); verifier `/tmp` 256m exec + 3072m memory and 4096m VM
   (I184); task-scope repository build/vet/test checks with project
   `p5-go-test` at run scope (I177); contained read-only relay cleanup (I183),
   response ceiling I162, run-namespaced repair I177, PRD constraints I179,
   failure excerpts I175, task-increment review scope I148.
6. **Unchanged frozen protocol parameters:** campaign/per-run cost caps stay
   **1.00 USD**; token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216`; deadline **2 hours**; `max_attempts=2`
   productive attempts per task remains frozen per `M5-RATIFICATION`
   (contained aborted rows do not consume productive budget); unknown cost
   fails closed.

P1/P2/P3/P4 results remain diagnostic only and return only in the final
C-only 15-slot qualification on the definitive frozen candidate.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r49`; root `~/AIorchestrator/m5-measured-r49/20261223T050000Z`; run ID `r49-s01-p5-r1-c`; R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **1 arm C slot** on fresh fixture and fresh VM: slot 1 `P5-R1-C` only. No P1/P2/P3/P4 slot; no A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r49-p5only-c.csv` SHA-256 `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` (single immutable P5-R1-C row). |
| Code candidate | Commit `3265d2843b4c805aefb1921bf1c2bf86b309bbff` (`3265d28`): DeepSeek low reasoning variant in provider config and launcher argv only for deepseek-v4.1-flash (I191); tasks-only staged outline with deterministic canonical PRD requirements, pretty-printed outline within read-tool line limits, bounded concise detail contract (description <=400, 1..6 criteria each <=160, total <=900), up to two retries (three attempts) per staged stage on contained stream/role-contract failure, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 saturating-case proof (I182/I190); includes all prior candidate fixes (planner stale-test scope incl. `cmd/` I180, compact review JSON + reviewer retries I189, reviewer compatibility I188, contained requeue I185/I186, 300s M2 timeout/cleanup I187, verifier `/tmp` 256m/3072m I184, task-scope checks I177, prior fixes). Clean gate GREEN on commit, coverage `80.0%` (floor `79%`), 185 invariants. |
| Public controls | Existing public controls unchanged; P5 public PRD gap check remains stock-capacity reservation API; independent protected evaluator sealed. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r49-p5only` rendered from frozen R22 base with campaign `m5-measured-r49`, protocol `M5-R49`, persistent baseline root, actual relay hash `3f585017e6c1fea4be333d5f72fa8feef5aedcccd6ff8bef347e941b5544e132`; manifest `d4c90f3fe23acea60ce4eca94c1f1f9ffcfbfe6ce5ae3c99477cc2cf9afc95bf`, manifest.sha256 `d5e7525d4a126f2da0038f8fac02261b06a0693822eb670e2cc877c8ae961193`. P5 binds task-scope `go build ./...` + `go vet ./...` + `go test ./...` and run-scope `p5-go-test`. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests per intent / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (low reasoning variant), X/R claude-haiku-5-5; per-request worst cases DeepSeek `0.1081344 USD`, Claude `0.557056 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R49-P5ONLY](M5-CAPACITY-PLAN-R49-P5ONLY.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB disk / 4 GiB memory, verifier 3072m, SQLite reserve >= 10 GiB, VM `vibe-m5r49-s01`. |

## Live pass criteria (all mandatory)

For P5 `r49-s01-p5-r1-c` in a fresh domain/VM:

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
A failure leaves R49 preserved and does not start A/B or repeat P1/P2/P3/P4.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R49 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic JSON
for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before the slot. Any probe or preflight
failure blocks the slot and is recorded without retry. R48/R47/R46/R45/R44/
R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/
R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-22 (local, no provider call): clean clone/build of
`3265d28` hashed; R49 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `3265d28` (coverage
`80.0%`, 185 invariants). No R49 campaign DB/root exists.

## Historical A/B declaration (frozen before any R49 run)

Historical A and B arms were measured on older candidates, baselines and
campaign identities; they are not rerun and must not be numerically compared
to R49/final candidate as matched paired trials. No new A/B campaign is planned
for debugging; qualification threshold comes from the independent signed
C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R49 P5 pass alone is not release
acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): 3d70f7f69877d34ab6cf820dfe3f03c2f7c835511b8d81d241eee13aae59e21b
