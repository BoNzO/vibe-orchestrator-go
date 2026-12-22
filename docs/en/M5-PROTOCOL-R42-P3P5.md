# M5 R42 P3-P5 targeted C-only quality and reliable completion protocol

Status: prospective R42 P3-P5 protocol prepared on 2026-12-22 (UTC) after R42
exposed stale-test planner scope and reviewer output-cap containment gaps and
candidate `dc7b8a1` fixed them. **No R42 owner GO is recorded by this body
alone; no measured slot or provider probe is authorized until a new explicit
owner GO references this exact package.** R42 is closed FAIL and preserved (DB
`open`, never resumed); R40/R39/R38/R37/R36 closed FAIL and preserved; R35
P2-only closed PASS and preserved; R34 was never run (owner NO-GO); R33/R32/
R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after
NO-GO; R29 DB `open` preserved, never resumed); R22 remains closed and
preserved; R21/R20/R19 remain stopped/untouched; R18 and all historical
evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R42 repeats the three project slots **P3-R1-C, P4-R1-C, P5-R1-C** on fresh
fixtures and fresh per-slot VMs on code candidate `dc7b8a1`, which fixes the
R42 planner and reviewer gaps while retaining all prior fixes:

1. **Stale existing tests in planner expected_files (I180):** planner prompt
   requires every task's expected_files to include every file needed for that
   task's own acceptance criteria, forbids criteria depending only on another
   task's files, requires existing test files whose assertions on changed
   output/counters become stale to be included, and asks for a compact plan.
2. **Compact review output and read-only reviewer retries (I189):** reviewer
   and supervisor prompts ask for compact JSON (concise rationale, only
   concrete findings, no repeating code/specs); reviewer/supervisor read-only
   runs retry the contained `read-only launcher: invalid event stream` failure
   up to two times (three total attempts) without consuming task attempts;
   three consecutive failures or other errors block cleanly.
3. **Inherited bounded planner retries (I182) and all prior fixes:**
   contained requeue after productive rework bounded to MaxAttempts+1 rows
   (I185/I186); 300s M2 timeout/always-clean relay cleanup (I187);
   reviewer/supervisor compatibility rule against breaking existing tests
   outside task files (I188); task-scope P3–P5 checks with project
   `pN-go-test` at run scope (I177); verifier `/tmp` 256m exec + 3072m memory
   and 4096m VM (I184); contained read-only relay cleanup (I183), reverted
   planner paragraph I180, response ceiling I162, run-namespaced repair I177,
   PRD constraints I179, failure excerpts I175, task-increment review scope
   I148.
4. **Unchanged frozen protocol parameters:** campaign/per-run cost caps stay
   **1.00 USD**; token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216`; deadline **2 hours**; `max_attempts=2` remains
   frozen per `M5-RATIFICATION` (two productive attempts per task; contained
   aborted rows do not consume the productive budget); unknown cost fails
   closed.

P1 live results from R29/R30/R31/R32/R33, P2 from R35 and P3–P5 from R36/R37/R38/R39/R42 remain diagnostic
evidence only and are **not transferable** to the final 15-slot C-only
qualification of the definitive candidate. R42 is not a full campaign, not A/B
and not release acceptance.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r42`; root `~/AIorchestrator/m5-measured-r42/20261222T150000Z`; run IDs `r42-s01-p3-r1-c`, `r42-s02-p4-r1-c`, `r42-s03-p5-r1-c`; R42/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **3 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P3-R1-C`, slot 2 `P4-R1-C`, slot 3 `P5-R1-C`. No P1/P2 slot, no A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r42-p3p5-c.csv` SHA-256 `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` (immutable P3-R1-C, P4-R1-C, P5-R1-C order). |
| Code candidate | Commit `dc7b8a139c5b5a20076f8671f81739e6a00a158b` (`dc7b8a1`): planner stale-test expected_files scope + task-local criteria + compact prompt (I180), bounded planner retries (I182), compact review JSON + bounded read-only reviewer retries up to two (I189), reviewer/supervisor compatibility rule (I188), contained requeue after productive rework MaxAttempts+1 (I185/I186), 300s M2 timeout/always-clean relay cleanup (I187), verifier `/tmp` 256m exec + 3072m memory (I184), and all prior fixes. Clean gate GREEN on commit, coverage `79.9%` (floor `79%`), 183 invariants. |
| Public controls | Existing P1/P2 public control tests are unchanged (`p1/m5_public_test.go.txt` `e6059cdd…87295`, `p2/m5_public_test.go.txt` `d9a6b213…a02a`); P3–P5 public PRD gap checks remain the recorded read-only baseline checks (P3 equal-timestamp content edit, P4 `config:upgrade`, P5 reservation route) and the independent protected evaluator remains sealed. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r42-p3p5` rendered from frozen R22 base with campaign `m5-measured-r42`, protocol `M5-R42`, persistent baseline root, actual relay hash `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64`; manifest `820a4582c823f231eb24c3c50243c3a9db62a3ea3252676ad977062457c47376`. P3/P4/P5 bind task-scope `go build ./...` + `go vet ./...` + `go test ./...` and run-scope project `pN-go-test`; keep `max_attempts=2`. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); per-request worst cases: DeepSeek `0.1081344 USD`, Claude `0.557056 USD`; per-model normalized response caps 2 MiB / 1 MiB. |
| Capacity | [M5-CAPACITY-PLAN-R42-P3P5](M5-CAPACITY-PLAN-R42-P3P5.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r42-s<NN>`. |

## Live pass criteria (all mandatory)

For each of P3 `r42-s01-p3-r1-c`, P4 `r42-s02-p4-r1-c`, P5
`r42-s03-p5-r1-c` in fresh domains/VMs:

- the run finishes **`completed`** (not merely failed with a candidate);
- final run-scope project `pN-go-test` check passes, recorded as
  `public_checks_passed: true` in the slot policy snapshot (no red or missing
  run manifest); repair findings are shown to the agent and completion is
  impossible while any run manifest is failed;
- verification and review conclude successfully (no blocked/rework failure);
- **no open execution/domain incident**, no `launch_uncertain`/`settlement_unverified`,
  no pending intent at end;
- **zero unknown calls**, no unresolved reservation, observed cost within the
  frozen caps;
- project public PRD contract satisfied (P3 equal-timestamp content edit
  detected via stored content hash and current search results returned; P4
  `config:upgrade` behavior; P5 reservation route behavior); the independent
  protected evaluator remains separate and signed.

The runner proceeds to the next fresh-domain slot after a product failure with
zero unknown calls/incidents/pending and stops closed on any infrastructure,
unknown-cost, incident, pending-intent, teardown or capacity failure; the
remaining slots stay pending and are not retried. A failure leaves R42
preserved; no A/B or full campaign is started as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R42 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before slot 1. Any probe or preflight failure
blocks all slots and is recorded without retry. R42/R36/R35/R34/R33/R32/R31/R30/R29/
R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-21 (local, no provider call): clean clone/build of
`dc7b8a1` hashed; R42 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `dc7b8a1` (coverage
`79.9%`, 182 invariants). No R42 campaign DB/root exists.

## Historical A/B declaration (frozen before any R42 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R42/debugging and **must not be numerically compared**
to a new R42/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R42 P3–P5 pass alone is not
release acceptance; the release remains **NO-GO**.
Protocol digest (SHA-256, digest line omitted): 2ce83872f13fa84d72a26392c44f3d8c5da9b8ecdf06d3b60b7289f6c7f577e4
