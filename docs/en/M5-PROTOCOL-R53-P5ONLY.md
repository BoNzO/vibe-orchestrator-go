# M5 R53 P5-only targeted C-only quality and reliable completion protocol

Status: prospective R53 P5-only protocol prepared on 2026-12-23 (UTC) under
the R49 owner standing authorization for all frozen iterations/slots through
GO LIVE, after R52 P5-only failed planning on an extra detail ID and candidate
`94fcd79` accepts detail chunks covering requested IDs. R52/R51/R50/R49/R48/
R47/R46/R45 P5-only closed FAIL and preserved (never resumed/reused); R44
P3-only closed PASS and preserved; R43 was never run (owner NO-GO, frozen
only); R42/R41/R40/R39/R38/R37/R36 closed FAIL and preserved (R38 carries 1
preserved unknown call/incident/pending); R35 P2-only closed PASS and
preserved; R34 was never run (NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/
R24/R23 are closed and preserved; R22 remains closed and preserved; R21/R20/
R19 remain stopped/untouched; R18 and all historical evidence remain
unchanged. Release remains **NO-GO** until the signed C-only qualification
reaches >=135/150 and all release gates pass.

## Purpose and scope

R52 P5-only failed in planning when the first detail chunk returned a valid JSON with requested T1/T2 plus an extra T3 and the exact-ID check rejected it. Candidate `94fcd79` accepts detail chunks covering every requested ID, ignores extra well-formed details and retries bounded if a requested ID is missing; R53 runs only P5 on that candidate.

R53 runs **only P5-R1-C** on a fresh fixture and fresh VM on code candidate
`94fcd79`, to validate all structural fixes on the P5 case:

1. **Planner detail stays within PRD and expected_files (R50 root cause):**
   the staged detail prompt now forbids inventing behavior beyond the PRD,
   requires description/criteria to stay achievable within outline
   expected_files, and forbids requiring modifications to existing unrelated
   endpoints, handlers or response shapes unless the PRD explicitly requires
   it (I190). Hermetic prompt test pins this rule.
2. **Low reasoning variant and gateway allowlist (ADR 0049, I191):** real
   gateway admits only exact `reasoning_effort:"low"` and refuses all other
   reasoning controls/unknown fields with caps unchanged; OpenCode config +
   launcher argv pass low variant only for deepseek-v4.1-flash. R50 validated
   this live (tasks 1-3 approved).
3. **Tasks-only bounded outline + deterministic requirements (I182/I190):**
   complete-plan attempt; on contained stream failure reset to created and
   build from strict tasks-only pretty outline (max 12 tasks, lines within
   read-tool limits) + detail chunks of at most two tasks; canonical PRD
   requirements injected deterministically; no requirements/risks/open
   questions from model; no partial plan persisted; staged stage retries
   contained stream/role rejection at most twice; other errors not retried.
4. **Bounded concise detail contract:** description <=400 chars, 1..6 criteria
   each <=160 chars, total <=900 chars, no PRD restatement, no invented
   behavior or unrelated endpoint changes; keeps developer prompts bounded.
5. **Hermetic P5 proof:** `TestPlanRunP5SaturatingPlanFallsBackToBoundedStagedConstruction`
   on `94fcd79` replays actual P5 PRD + concise five-task plan after complete
   cap failure, assembles valid complete plan via 1 outline + 3 detail chunks,
   asserts canonical requirements, pretty outline limits, exact IDs, bounded
   details, no partial persistence; prompt test pins scope rule. Gate GREEN on
   `94fcd79`, coverage `80.0%` (floor `79%`), 185 invariants.
6. **Inherited fixes:** planner stale-test scope incl. `cmd/` I180; reviewer
   compact JSON + retries I189; reviewer compatibility I188; contained requeue
   I185/I186; 300s M2 timeout/cleanup I187; verifier `/tmp` 256m/3072m I184;
   task-scope P5 checks + run-scope `p5-go-test` I177; relay cleanup I183;
   response ceiling I162; run-namespaced repair I177; PRD constraints I179;
   failure excerpts I175; task-increment review scope I148.
7. **Unchanged protocol parameters:** caps **1.00 USD** campaign/per-run;
   tokens `16000000`/`393216`; deadline **2 hours**; `max_attempts=2`
   productive; unknown cost fails closed.

P1/P2/P3/P4 results remain diagnostic only and return only in the final
C-only 15-slot qualification on the definitive frozen candidate.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r53`; root `~/AIorchestrator/m5-measured-r53/20261223T130000Z`; run ID `r53-s01-p5-r1-c`; R50/R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **1 arm C slot** on fresh fixture and fresh VM: slot 1 `P5-R1-C` only. No P1/P2/P3/P4 slot; no A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r53-p5only-c.csv` SHA-256 `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85`. |
| Code candidate | Commit `94fcd79f875a9ee5f97c73bbd5962de8e62eba94` (`94fcd79`): detail chunks accepted when covering every requested ID (extra well-formed details ignored, missing IDs retried bounded) (I190); staged detail prompt forbids invented behavior/PRD scope drift and unrelated endpoint changes outside outline expected_files (I190); includes ADR 0049 gateway exact low reasoning allowlist + DeepSeek low variant config/argv (I191), tasks-only staged outline with canonical PRD requirements, pretty outline within read-tool line limits, bounded concise detail contract (desc <=400, 1..6 criteria each <=160, total <=900), up to two retries per staged stage on contained stream/role rejection, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 proof (I182/I190), and all prior fixes (planner stale-test scope incl. `cmd/` I180, reviewer compact JSON/retries I189, reviewer compatibility I188, contained requeue I185/I186, 300s M2 timeout/cleanup I187, verifier `/tmp` 256m/3072m I184, task-scope checks I177). Clean gate GREEN on commit, coverage `80.0%` (floor `79%`), 185 invariants. |
| Public controls | Existing public controls unchanged; P5 public PRD gap check remains stock-capacity reservation API; independent protected evaluator sealed. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r53-p5only` from frozen R22 base with campaign `m5-measured-r53`, protocol `M5-R53`, baseline root, relay hash `bcc1e1103cca9541d6d8ea7ff72e27ddc12f405b0bb87c55123827e774fffff8`; manifest `e13f0c7cdf5e682e2022c44beb883b5dc10df67a5d06bd8af6eda30d237eda6e`, manifest.sha256 `b4cc494b80e376de25c698667ac16a63a405a3ef44890f0272235b53595d6b68`. P5 binds task-scope `go build ./...` + `go vet ./...` + `go test ./...` and run-scope `p5-go-test`. |
| Caps / deadline | Campaign **1.00 USD**, per-run **1.00 USD**; static arm C budget `100` requests per intent / `3.21 USD`; token caps `16000000`/`393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; Y deepseek-v4.1-flash (low reasoning variant), X/R claude-haiku-5-5; per-request worst cases DeepSeek `0.1081344 USD`, Claude `0.557056 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R53-P5ONLY](M5-CAPACITY-PLAN-R53-P5ONLY.md): preflight >=80 GiB, floor >=48 GiB, retained <=31 GiB, transient VM 20 GiB disk / 4 GiB memory, verifier 3072m, SQLite reserve >=10 GiB, VM `vibe-m5r53-s01`. |

## Live pass criteria (all mandatory)

For P5 `r53-s01-p5-r1-c` in fresh domain/VM: run **`completed`**; final
run-scope `p5-go-test` passes (`public_checks_passed: true`); verification and
review successful; no open incident, no pending intent, no `launch_uncertain`/
`settlement_unverified`; zero unknown calls and observed cost within caps; P5
public PRD contract satisfied; independent protected evaluator separate and
signed. A pass freezes that diagnostic result; then one frozen candidate and
the C-only 15-slot qualification (P1–P5 ×3). A failure leaves R53 preserved
and does not start A/B or repeat P1/P2/P3/P4.

## Post-GO gates and preparation checks

Under the R49 standing owner authorization no additional owner question is
required: after this exact frozen package, run one fresh R53 non-counted probe
per model via `scripts/m5/usd_probe_v3.py` (sanitized diagnostics, no retry),
then live capacity >=80 GiB + Podman policy (only stopped default/R12) +
config/baseline/order/cap/policy/binary/helper/evaluator verification before
the slot. Any failure blocks the slot and is recorded without retry.
R50/R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/
R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-23 (local, no provider call): clean clone/build of
`94fcd79` hashed; R53 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `94fcd79` (coverage
`80.0%`, 185 invariants). No R53 campaign DB/root exists.

## Historical A/B declaration (frozen before any R53 run)

Historical A and B arms were measured on older candidates, baselines and
campaign identities; they are not rerun and must not be numerically compared
to R53/final candidate as matched paired trials. No new A/B campaign is planned
for debugging; qualification threshold comes from the independent signed
C-only 15-slot evaluation.

## Release boundary

Production GO requires the independent signed C result **>=135/150** criteria
on the frozen final candidate, all applicable security/recovery gates green,
and truthful recorded evidence; the R49 standing authorization covers all
iterations/slots through GO LIVE. R53 P5 pass alone is not release acceptance.
Protocol digest (SHA-256, digest line omitted): 53d36a046b88104d029cc97e59a63666f64a0668b059e9c2d27fab7c09137e87
