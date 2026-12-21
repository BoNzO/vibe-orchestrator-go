# M5 R37 P3-P5 targeted C-only quality and reliable completion protocol

Status: prospective R37 P3-P5 protocol prepared on 2026-12-21 after R36
exposed three environment/robustness gaps and candidate `b66f2c7` fixed them.
**No R37 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R36 is closed FAIL and preserved (DB `open`, never resumed); R35
P2-only is closed PASS and preserved (DB `open`); R34 was never run (owner
NO-GO) and remains untouched; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are
closed and preserved (R27 unrun after NO-GO; R29 DB `open` preserved, never
resumed); R22 remains closed and preserved; R21/R20/R19 remain
stopped/untouched; R18 and all historical evidence remain unchanged. Release
remains **NO-GO / withheld**.

## Purpose and scope

R37 repeats the three project slots **P3-R1-C, P4-R1-C, P5-R1-C** on fresh
fixtures and fresh per-slot VMs on code candidate `b66f2c7`, which fixes the
three R36 gaps while keeping task-scope repository checks for P3–P5:

1. **Verification sandbox for real repo suites (I184):** verifier `/tmp` is
   executable (networkless, read-only, privilege-dropped, nosuid/nodev) so
   repository e2e suites can build/execute helper binaries, and verifier
   container memory is 3072m with a 768m executable cache tmpfs so heavy
   pure-Go packages (modernc sqlite vet) do not cgroup-OOM; the R37 runner
   gives each transient VM 4096m memory.
2. **Bounded contained worker-failure rework (I185):** deterministic
   contained worker failures (for example exit 0 with terminal `length` when
   the model exhausts its 8192 output/reasoning budget) reconcile as a failed
   attempt and requeue the task for bounded rework while attempt budget
   remains, or block the task/run cleanly at exhaustion, instead of aborting
   the scheduler with an infrastructure error; developer prompt asks for
   concise reasoning and smaller edits.
3. **Task-scope repository checks for P3–P5 (I177) and inherited fixes:**
   each P3–P5 arm C config binds task-scope `go build ./...`, `go vet ./...`,
   `go test ./...` and keeps the project `pN-go-test` check at run scope;
   failed run-scope manifests create at most `MaxAttempts` durable repair
   tasks with the finding in the developer prompt (I177). Inherited fixes
   remain live-revalidated: contained read-only relay cleanup (I183), reverted
   over-constrained planner paragraph (I180), bounded one-time planner retry
   (I182), clean guest REPLAN stop (I181), reviewer REPLAN boundary (I148),
   per-model response ceiling (I162), run-namespaced repair tasks (I148/I177),
   mapped PRD constraints/feedback (I179), remote repair trigger (I177),
   run-only public test paths (I177), failure-focused excerpts (I175),
   task-increment reviewer scope (I148).
4. **Unchanged frozen protocol parameters:** campaign/per-run cost caps stay
   **1.00 USD**; token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216`; deadline **2 hours**; `max_attempts=2` remains
   frozen per `M5-RATIFICATION`; unknown cost fails closed.

P1 live results from R29/R30/R31/R32/R33, P2 from R35 and P3–P5 from R36 remain diagnostic
evidence only and are **not transferable** to the final 15-slot C-only
qualification of the definitive candidate. R37 is not a full campaign, not A/B
and not release acceptance.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r37`; root `~/AIorchestrator/m5-measured-r37/20261221T233000Z`; run IDs `r37-s01-p3-r1-c`, `r37-s02-p4-r1-c`, `r37-s03-p5-r1-c`; R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **3 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P3-R1-C`, slot 2 `P4-R1-C`, slot 3 `P5-R1-C`. No P1/P2 slot, no A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r37-p3p5-c.csv` SHA-256 `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` (immutable P3-R1-C, P4-R1-C, P5-R1-C order). |
| Code candidate | Commit `b66f2c78c2e214f48da08c8aaa51f1a821db4436` (`b66f2c7`): verifier `/tmp` exec and 3072m memory (I184); contained worker failures reconcile as failed attempts with bounded rework or clean block and concise-work prompt guidance (I185); includes R35-passing candidate `29f70a2` fixes (contained read-only relay cleanup I183, reverted over-constrained planner paragraph, bounded planner retry I182, clean guest REPLAN stop I181, reviewer REPLAN boundary I148, per-model response ceiling I162, run-namespaced repair tasks I148/I177, mapped PRD constraints I179, remote repair trigger I177, run-only public test paths I177, failure-focused excerpts I175, task-increment reviewer scope I148). Clean gate GREEN on commit, coverage `79.9%` (floor `79%`), 179 invariants. |
| Public controls | Existing P1/P2 public control tests are unchanged (`p1/m5_public_test.go.txt` `e6059cdd…87295`, `p2/m5_public_test.go.txt` `d9a6b213…a02a`); P3–P5 public PRD gap checks remain the recorded read-only baseline checks (P3 equal-timestamp content edit, P4 `config:upgrade`, P5 reservation route) and the independent protected evaluator remains sealed. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r37-p3p5` rendered from frozen R22 base with campaign `m5-measured-r37`, protocol `M5-R37`, persistent baseline root, actual relay hash `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6`; manifest `570e2f92bca8d1ad2e2958fb7c4fcd3d30be639ad62e190626da2332a9acd8b8`. P3/P4/P5 bind task-scope `go build ./...` + `go vet ./...` + `go test ./...` and run-scope project `pN-go-test`; keep `max_attempts=2`. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); per-request worst cases: DeepSeek `0.1081344 USD`, Claude `0.557056 USD`; per-model normalized response caps 2 MiB / 1 MiB. |
| Capacity | [M5-CAPACITY-PLAN-R37-P3P5](M5-CAPACITY-PLAN-R37-P3P5.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r37-s<NN>`. |

## Live pass criteria (all mandatory)

For each of P3 `r37-s01-p3-r1-c`, P4 `r37-s02-p4-r1-c`, P5
`r37-s03-p5-r1-c` in fresh domains/VMs:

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
remaining slots stay pending and are not retried. A failure leaves R37
preserved; no A/B or full campaign is started as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R37 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before slot 1. Any probe or preflight failure
blocks all slots and is recorded without retry. R36/R35/R34/R33/R32/R31/R30/R29/
R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-21 (local, no provider call): clean clone/build of
`b66f2c7` hashed; R37 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `b66f2c7` (coverage
`79.9%`, 179 invariants). No R37 campaign DB/root exists.

## Historical A/B declaration (frozen before any R37 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R37/debugging and **must not be numerically compared**
to a new R37/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R37 P3–P5 pass alone is not
release acceptance; the release remains **NO-GO**.
Protocol digest (SHA-256, digest line omitted): 292341ce1e88c64a93866607617ec768363b63d2dab8680defda68f7c21a44cc
