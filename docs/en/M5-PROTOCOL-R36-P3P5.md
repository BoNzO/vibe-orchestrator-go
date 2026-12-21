# M5 R36 P3-P5 targeted C-only quality and reliable completion protocol

Status: prospective R36 P3-P5 protocol prepared on 2026-12-21 after R35 P2-only
passed live and per owner direction to proceed with P3–P5 under new frozen
packages and explicit owner GO. **No R36 owner GO is recorded by this body
alone; no measured slot or provider probe is authorized until a new explicit
owner GO references this exact package.** R35 is closed PASS and preserved
(DB `open`); R34 was never run (owner NO-GO) and remains untouched; R33/R32/
R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after
NO-GO; R29 DB `open` preserved, never resumed); R22 remains closed and
preserved; R21/R20/R19 remain stopped/untouched; R18 and all historical
evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R36 runs the three remaining project slots **P3-R1-C, P4-R1-C, P5-R1-C** on
fresh fixtures and fresh per-slot VMs on the R35-passing code candidate
`29f70a2` (unchanged binaries/config base), adding task-scope repository
build/vet/test checks to the P3–P5 arm C configs while keeping the project
go-test check at run scope:

1. **Task-scope repository checks for P3–P5 (I177):** each P3–P5 arm C config
   binds task-scope `go build ./...`, `go vet ./...`, `go test ./...` (without
   any run-only public protected test) and keeps the project `pN-go-test`
   check at run scope; the final run manifest gates completion. Failed
   run-scope manifests create at most `MaxAttempts` durable repair tasks over
   plan-authorized expected files with the finding in the developer prompt
   (I177).
2. **Inherited R35-passing candidate fixes live-revalidated together:** the
   contained read-only relay cleanup on deterministic post-termination failure
   (I183) that fixed R33, reverted over-constrained planner paragraph (I180),
   bounded one-time planner retry (I182), clean guest REPLAN stop (I181),
   reviewer REPLAN boundary (I148), per-model 2 MiB token-priced / 1 MiB
   character-priced response ceiling (I162), run-namespaced repair tasks and
   absent-protected-test reviewer semantics (I148/I177), mapped PRD
   constraints plus bounded review/failed-gate feedback (I179), remote
   checks-failed repair trigger (I177), run-only public test paths (I177),
   failure-focused excerpts (I175), task-increment reviewer scope with
   minor-not-blocking policy (I148).
3. **Unchanged frozen protocol parameters:** campaign/per-run cost caps stay
   **1.00 USD**; token caps stay `max_input_tokens=16000000`,
   `max_output_tokens=393216`; deadline **2 hours**; `max_attempts=2` remains
   frozen per `M5-RATIFICATION`; unknown cost fails closed.

P1 live results from R29/R30/R31/R32/R33 and P2 from R35 remain diagnostic
evidence only and are **not transferable** to the final 15-slot C-only
qualification of the definitive candidate. R36 is not a full campaign, not A/B
and not release acceptance.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r36`; root `~/AIorchestrator/m5-measured-r36/20261221T220000Z`; run IDs `r36-s01-p3-r1-c`, `r36-s02-p4-r1-c`, `r36-s03-p5-r1-c`; R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **3 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P3-R1-C`, slot 2 `P4-R1-C`, slot 3 `P5-R1-C`. No P1/P2 slot, no A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r36-p3p5-c.csv` SHA-256 `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` (immutable P3-R1-C, P4-R1-C, P5-R1-C order). |
| Code candidate | Commit `29f70a24b85999f5bbceea0dd27f294032523880` (`29f70a2`): unchanged from R35-passing candidate; stops and removes the per-intent relay when a read-only launcher fails deterministically after its agent container is confirmed exited/inactive (I183); includes reverted over-constrained planner paragraph, bounded one-time planner retry (I182), clean guest REPLAN stop (I181), reviewer REPLAN boundary (I148), per-model response ceiling (I162), run-namespaced repair tasks/absent-protected-test semantics (I148/I177), mapped PRD constraints (I179), remote repair trigger (I177), run-only public test paths (I177), failure-focused excerpts (I175), task-increment reviewer scope (I148). Clean gate GREEN on commit, coverage `79.9%` (floor `79%`), 177 invariants. |
| Public controls | Existing P1/P2 public control tests are unchanged (`p1/m5_public_test.go.txt` `e6059cdd…87295`, `p2/m5_public_test.go.txt` `d9a6b213…a02a`); P3–P5 public PRD gap checks remain the recorded read-only baseline checks (P3 equal-timestamp content edit, P4 `config:upgrade`, P5 reservation route) and the independent protected evaluator remains sealed. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r36-p3p5` rendered from frozen R22 base with campaign `m5-measured-r36`, protocol `M5-R36`, persistent baseline root, actual relay hash `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6`; manifest `a39254c03fb3c5244af827855043d1e5f1e32c84790a9d2dcdd090b904301a6d`. P3/P4/P5 bind task-scope `go build ./...` + `go vet ./...` + `go test ./...` and run-scope project `pN-go-test`; keep `max_attempts=2`. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); per-request worst cases: DeepSeek `0.1081344 USD`, Claude `0.557056 USD`; per-model normalized response caps 2 MiB / 1 MiB. |
| Capacity | [M5-CAPACITY-PLAN-R36-P3P5](M5-CAPACITY-PLAN-R36-P3P5.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r36-s<NN>`. |

## Live pass criteria (all mandatory)

For each of P3 `r36-s01-p3-r1-c`, P4 `r36-s02-p4-r1-c`, P5
`r36-s03-p5-r1-c` in fresh domains/VMs:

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
remaining slots stay pending and are not retried. A failure leaves R36
preserved; no A/B or full campaign is started as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R36 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before slot 1. Any probe or preflight failure
blocks all slots and is recorded without retry. R35/R34/R33/R32/R31/R30/R29/
R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused.

Preparation on 2026-12-21 (local, no provider call): clean clone/build of
`29f70a2` hashed; R36 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `29f70a2` (coverage
`79.9%`, 177 invariants). No R36 campaign DB/root exists.

## Historical A/B declaration (frozen before any R36 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R36/debugging and **must not be numerically compared**
to a new R36/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R36 P3–P5 pass alone is not
release acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): 6163319d351e9f83ad71b7d05de763e039931bec5f06fc7b32aff8b3395fd1c8
