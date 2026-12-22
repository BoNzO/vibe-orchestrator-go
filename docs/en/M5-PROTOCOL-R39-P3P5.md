# M5 R39 P3-P5 targeted C-only quality and reliable completion protocol

Status: prospective R39 P3-P5 protocol prepared on 2026-12-21/22 (UTC) after
R39 exposed two remaining environment/budget gaps and candidate `07ffa4d`
fixed them. **No R39 owner GO is recorded by this body alone; no measured slot
or provider probe is authorized until a new explicit owner GO references this
exact package.** R39 is closed FAIL and preserved (DB `open`, never resumed);
R36 is closed FAIL and preserved (DB `open`, never resumed); R35 P2-only is
closed PASS and preserved (DB `open`); R34 was never run (owner NO-GO) and
remains untouched; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and
preserved (R27 unrun after NO-GO; R29 DB `open` preserved, never resumed);
R22 remains closed and preserved; R21/R20/R19 remain stopped/untouched; R18
and all historical evidence remain unchanged. Release remains **NO-GO /
withheld**.

## Purpose and scope

R39 repeats the three project slots **P3-R1-C, P4-R1-C, P5-R1-C** on fresh
fixtures and fresh per-slot VMs on code candidate `07ffa4d`, which fixes the
two R39 gaps while keeping task-scope repository checks for P3–P5:

1. **M2 gateway request timeout and fail-closed cleanup (I187):** real-provider
   per-request timeout cap is 300s (was 90s) so slow reasoning/stream
   responses finish observed instead of producing uncertain upstream timeout
   outcomes; contained cleanup always stops and removes the per-intent relay
   even when grant revocation reports upstream uncertainty, returning the
   joined revoke error fail-closed so recovery inventory is not poisoned.
2. **Test-compatible plan and review scope (I188):** planner prompt requires
   expected_files to include existing test files whose assertions on changed
   CLI or JSON output fields/counters become stale; reviewer and supervisor
   prompts forbid blocking REWORK whose fix would break existing tests outside
   the task files list, directing out-of-scope treatment or REPLAN/SPLIT only
   when the plan itself is wrong.
3. **Task-scope repository checks for P3–P5 (I177) and inherited fixes:**
   each P3–P5 arm C config binds task-scope `go build ./...`, `go vet ./...`,
   `go test ./...` and keeps the project `pN-go-test` check at run scope;
   failed run-scope manifests create at most `MaxAttempts` durable repair
   tasks with the finding in the developer prompt (I177). Inherited fixes
   remain live-revalidated: verifier `/tmp` 256m exec, 3072m verifier and
   4096m VM memory (I184), productive attempt budget excluding contained
   aborted attempts (I186), contained worker bounded rework (I185), contained
   read-only relay cleanup (I183), reverted over-constrained planner paragraph
   (I180), bounded planner retry (I182), clean guest REPLAN stop (I181),
   reviewer REPLAN boundary (I148), response ceiling (I162), run-namespaced
   repair (I177), PRD constraints (I179), failure excerpts (I175),
   task-increment review scope (I148).
4. **Unchanged frozen protocol parameters:** campaign/per-run cost caps stay
   **1.00 USD**; token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216`; deadline **2 hours**; `max_attempts=2` remains
   frozen per `M5-RATIFICATION` (two productive attempts per task; contained
   aborted rows do not consume the productive budget); unknown cost fails
   closed.

P1 live results from R29/R30/R31/R32/R33, P2 from R35 and P3–P5 from R36/R39 remain diagnostic
evidence only and are **not transferable** to the final 15-slot C-only
qualification of the definitive candidate. R39 is not a full campaign, not A/B
and not release acceptance.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r39`; root `~/AIorchestrator/m5-measured-r39/20261222T110000Z`; run IDs `r39-s01-p3-r1-c`, `r39-s02-p4-r1-c`, `r39-s03-p5-r1-c`; R39/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **3 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P3-R1-C`, slot 2 `P4-R1-C`, slot 3 `P5-R1-C`. No P1/P2 slot, no A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r39-p3p5-c.csv` SHA-256 `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` (immutable P3-R1-C, P4-R1-C, P5-R1-C order). |
| Code candidate | Commit `07ffa4deec7a2744aea59c3332bf6c70ce1736c7` (`07ffa4d`): 300s real-provider request timeout and always-clean contained relay cleanup returning joined revoke error (I187); planner expected-files stale-test inclusion and reviewer/supervisor no-blocking-REWORK-beyond-compatible-tests (I188); includes all R39-passing candidate fixes (verifier `/tmp` 256m exec + 3072m memory I184, productive attempt budget I186, contained worker bounded rework I185, task-scope P3–P5 checks I177, contained read-only relay cleanup I183, reverted planner prompt I180, bounded planner retry I182, clean guest REPLAN stop I181, reviewer REPLAN boundary I148, response ceiling I162, run-namespaced repair I177, PRD constraints I179, failure excerpts I175, task-increment review scope I148). Clean gate GREEN on commit, coverage `79.9%` (floor `79%`), 182 invariants. |
| Public controls | Existing P1/P2 public control tests are unchanged (`p1/m5_public_test.go.txt` `e6059cdd…87295`, `p2/m5_public_test.go.txt` `d9a6b213…a02a`); P3–P5 public PRD gap checks remain the recorded read-only baseline checks (P3 equal-timestamp content edit, P4 `config:upgrade`, P5 reservation route) and the independent protected evaluator remains sealed. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r39-p3p5` rendered from frozen R22 base with campaign `m5-measured-r39`, protocol `M5-R39`, persistent baseline root, actual relay hash `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64`; manifest `e44f832298dc70b405e2c126ccda66364c432784b0ed1d6821cc5fc4a6ecd472`. P3/P4/P5 bind task-scope `go build ./...` + `go vet ./...` + `go test ./...` and run-scope project `pN-go-test`; keep `max_attempts=2`. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); per-request worst cases: DeepSeek `0.1081344 USD`, Claude `0.557056 USD`; per-model normalized response caps 2 MiB / 1 MiB. |
| Capacity | [M5-CAPACITY-PLAN-R39-P3P5](M5-CAPACITY-PLAN-R39-P3P5.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r39-s<NN>`. |

## Live pass criteria (all mandatory)

For each of P3 `r39-s01-p3-r1-c`, P4 `r39-s02-p4-r1-c`, P5
`r39-s03-p5-r1-c` in fresh domains/VMs:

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
remaining slots stay pending and are not retried. A failure leaves R39
preserved; no A/B or full campaign is started as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R39 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before slot 1. Any probe or preflight failure
blocks all slots and is recorded without retry. R39/R36/R35/R34/R33/R32/R31/R30/R29/
R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-21 (local, no provider call): clean clone/build of
`07ffa4d` hashed; R39 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `07ffa4d` (coverage
`79.9%`, 182 invariants). No R39 campaign DB/root exists.

## Historical A/B declaration (frozen before any R39 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R39/debugging and **must not be numerically compared**
to a new R39/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R39 P3–P5 pass alone is not
release acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): 53d7207e7af434a49532c6c60931a0ae3eb2ff9dd8a8aac2331ebd099f8d5960
