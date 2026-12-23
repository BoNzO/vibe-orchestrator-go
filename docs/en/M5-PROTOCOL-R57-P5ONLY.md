# M5 R57 P5-only targeted C-only quality and reliable completion protocol

Status: prospective R57 P5-only protocol prepared on 2026-12-23 (UTC) under
the R49 owner standing authorization for all frozen iterations/slots through
GO LIVE, after R56 final qualification stopped at slot 2: slot 1 P1 completed,
but slot 2 P2 failed when DeepSeek emitted two unavailable `bash` tool calls
and OpenCode `doom_loop=deny` exited fatally while the provider stream was
open, leaving one unknown call/incident/pending intent. Structural fix
`8c14a84` removes the misleading restricted-shell prompt, forbids shell tool
use/retries, and allows `doom_loop` so rejected calls stay normal tool errors.
R57 runs only P5 on that new candidate to revalidate the bounded chain before
any new final qualification.

R57 runs **only P5-R1-C** on a fresh fixture and fresh VM on code candidate
`8c14a84`, to validate all structural fixes on the P5 case:

1. **Worker shell-tool / doom-loop fix (R56 root cause, I171/I193):** prompt
   explicitly declares there is no shell or bash tool, forbids bash/command
   runners, limits tools to read/grep/glob/edit/write, forbids retrying an
   unavailable/rejected tool, and treats verification commands as context;
   worker config keeps bash/webfetch/task/skill/external_directory denied but
   sets `doom_loop: allow` so repeated invalid tool calls cannot abort a
   worker fatally mid-stream. Hermetic tests pin prompt and config.
2. **Planner detail stays within PRD and expected_files (R50 root cause):**
   staged detail prompt forbids inventing behavior beyond the PRD, requires
   description/criteria achievable within outline expected_files, and forbids
   requiring modifications to unrelated existing endpoints/handlers/response
   shapes unless the PRD requires it (I190).
3. **Low reasoning variant and gateway allowlist (ADR 0049, I191):** real
   gateway admits only exact `reasoning_effort:"low"` and refuses all other
   reasoning controls/unknown fields with caps unchanged; OpenCode config +
   launcher argv pass low variant only for deepseek-v4.1-flash.
4. **Tasks-only bounded outline + deterministic requirements (I182/I190):**
   complete-plan attempt; on contained stream failure reset to created and
   build from strict tasks-only pretty outline (max 12 tasks, lines within
   read-tool limits) + detail chunks of at most two tasks; canonical PRD
   requirements injected deterministically; no requirements/risks/open
   questions from model; no partial plan persisted; staged stage retries
   contained stream/role rejection at most twice; other errors not retried.
5. **Focused bounded tasks:** max 4 acceptance criteria per task, coherent
   implementation increments including their own self-contained tests in
   expected_files, no standalone test-only tasks (I190); detail superset
   accepted when all requested IDs present, missing IDs retried bounded.
6. **Scoped action-first developer prompt (I192/I193):** implementation
   limited to task description/criteria within expected_files, first edit
   prompt, no shell/bash tool and no retry of unavailable tools.
7. **Hermetic P5 proof:** `TestPlanRunP5SaturatingPlanFallsBackToBoundedStagedConstruction`
   on `8c14a84` replays actual P5 PRD + concise five-task plan after complete
   cap failure, assembles valid complete plan via 1 outline + 3 detail chunks,
   asserts canonical requirements, pretty outline limits, exact IDs, bounded
   details, no partial persistence. Gate GREEN on `8c14a84`, coverage `80.0%`
   (floor `79%`), 187 invariants.
8. **Inherited fixes:** planner stale-test scope incl. `cmd/` I180; reviewer
   compact JSON + retries I189; reviewer compatibility I188; contained requeue
   I185/I186; 300s M2 timeout/cleanup I187; verifier `/tmp` 256m/3072m I184;
   task-scope P5 checks + run-scope `p5-go-test` I177; relay cleanup I183;
   response ceiling I162; run-namespaced repair I177; PRD constraints I179;
   failure excerpts I175; task-increment review scope I148.
9. **Unchanged protocol parameters:** caps **1.00 USD** campaign/per-run;
   tokens `16000000`/`393216`; deadline **2 hours**; `max_attempts=2`
   productive; unknown cost fails closed.

P1/P2/P3/P4 results remain diagnostic only and return only in the final
C-only 15-slot qualification on the definitive frozen candidate.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r57-p5only`; root `~/AIorchestrator/m5-measured-r57-p5only/20261223T220000Z`; run ID `r57-s01-p5-r1-c`; R56/R55/R54/R53/R52/R51/R50/R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **1 arm C slot** on fresh fixture and fresh VM: slot 1 `P5-R1-C` only. No P1/P2/P3/P4 slot; no A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r57-p5only-c.csv` SHA-256 `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85`. |
| Code candidate | Commit `8c14a842afce370cba226ba988ab6d0f6ad3048f` (`8c14a84`): worker prompt/config shell-tool doom-loop fix (I171/I193); planner requires coherent implementation tasks including their own self-contained tests in expected_files and forbids standalone test-only tasks (I190); scoped action-first developer prompt (I192); focused sequential tasks with max 4 detail criteria and superset detail acceptance (I190); staged detail scope constraint; ADR 0049 gateway exact low reasoning allowlist + DeepSeek low variant config/argv (I191); tasks-only staged outline with canonical PRD requirements, pretty outline within read-tool line limits, bounded concise detail contract (desc <=400, 1..4 criteria each <=160, total <=900), up to two retries per staged stage on contained stream/role rejection, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 proof (I182/I190), and all prior fixes. Clean gate GREEN on commit, coverage `80.0%` (floor `79%`), 187 invariants. |
| Public controls | Existing public controls unchanged; P5 public PRD gap check remains stock-capacity reservation API; independent protected evaluator sealed. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r57-p5only` from frozen R22 base with campaign `m5-measured-r57-p5only`, protocol `M5-R57`, baseline root, relay hash `ac1bf78f8a54a1a33c263308f1098b09581d049268daf041cb63f00aeb4cdc67`; manifest `983d9aa4ba8ea6f87012cf0f81f79aa87b6884a6075de461922adeb816a278c6`, manifest.sha256 `cd1b0b2e1018b068fc6571969ac2af4877c3cf18f58025df083c7489edca3a55`. P5 binds task-scope `go build ./...` + `go vet ./...` + `go test ./...` and run-scope `p5-go-test`. |
| Caps / deadline | Campaign **1.00 USD**, per-run **1.00 USD**; static arm C budget `100` requests per intent / `3.21 USD`; token caps `16000000`/`393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y deepseek-v4.1-flash (low reasoning variant), X/R claude-haiku-5-5; per-request worst cases DeepSeek `0.1081344 USD`, Claude `0.557056 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R57-P5ONLY](M5-CAPACITY-PLAN-R57-P5ONLY.md): preflight >=80 GiB, floor >=48 GiB, retained <=31 GiB, transient VM 20 GiB disk / 4 GiB memory, verifier 3072m, SQLite reserve >=10 GiB, VM `vibe-m5r57-s01`. |

## Live pass criteria (all mandatory)

For P5 `r57-s01-p5-r1-c` in fresh domain/VM: run **`completed`**; final
run-scope `p5-go-test` passes (`public_checks_passed: true`); verification and
review successful; no open incident, no pending intent, no `launch_uncertain`/
`settlement_unverified`; zero unknown calls and observed cost within caps; P5
public PRD contract satisfied; independent protected evaluator separate and
signed. A pass freezes that diagnostic result; then one frozen candidate and
the C-only 15-slot qualification (P1–P5 ×3). A failure leaves R57 preserved
and does not start A/B or repeat P1/P2/P3/P4.

## Post-GO gates and preparation checks

Under the R49 standing owner authorization no additional owner question is
required: after this exact frozen package, run one fresh R57 non-counted probe
per model via `scripts/m5/usd_probe_v3.py` (sanitized diagnostics, no retry),
then live capacity >=80 GiB + Podman policy (only stopped default/R12) +
config/baseline/order/cap/policy/binary/helper/evaluator verification before
the slot. Any failure blocks the slot and is recorded without retry.
R56/R55/R54/R53/R52/R51/R50/R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/
R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19
are not retried or reused.

Preparation on 2026-12-23 (local, no provider call): clean clone/build of
`8c14a84` hashed; R57 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `8c14a84` (coverage
`80.0%`, 187 invariants). No R57 campaign DB/root exists.

## Historical A/B declaration (frozen before any R57 run)

Historical A and B arms were measured on older candidates, baselines and
campaign identities; they are not rerun and must not be numerically compared
to R57/final candidate as matched paired trials. No new A/B campaign is planned
for debugging; qualification threshold comes from the independent signed
C-only 15-slot evaluation.

## Release boundary

Production GO requires the independent signed C result **>=135/150** criteria
on the frozen final candidate, all release gates green, truthful recorded
evidence; the R49 standing authorization covers all iterations/slots through
GO LIVE. R57 P5 pass alone is not release acceptance.

Protocol digest (SHA-256, digest line omitted): 8a31aab0da43f39e29b6e84e4efddb338610f05b1de047c3ac08bc3b94d156d5
