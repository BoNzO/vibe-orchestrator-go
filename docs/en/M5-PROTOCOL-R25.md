# M5 R25 targeted C-only P1/P2 quality and reliable completion protocol

Status: prospective R25 protocol prepared for owner review on 2026-12-20.
**No R25 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R24 is closed FAIL and preserved (DB `open`, never resumed; slot 2
remaining pending); R23 remains closed FAIL and preserved; R22 remains closed
and preserved; R21/R20/R19 remain stopped/untouched; R18 and all historical
evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R25 repeats the targeted two-slot C-only P1/P2 trial after the two R24
findings were fixed/parameterized in code candidate `afe239f`:

1. **Task-local tests with run-only public acceptance file (I177):**
   policy can mark protected files `run_only_protected_paths`; task-scope
   verification restores repository files/tests but excludes the public PRD
   acceptance file, so `go build ./...`, `go vet ./...`, and the repository's
   own `go test ./...` provide real test evidence to reviewers without the R23
   task-scope deadlock. Run scope restores the public acceptance file and runs
   `go test ./...` including it.
2. **Bounded final repair (I177):** a failed run-scope manifest creates at most
   `MaxAttempts` durable repair tasks over the union of plan-authorized
   expected files, shows the concrete redacted failure finding in the
   developer prompt, and keeps completion unreachable until a fresh run-scope
   manifest is green; exhaustion blocks without `run.completed` or delivery
   manifest.
3. **Failure-focused excerpts (I175):** trusted check output excerpts prefer
   failure lines over early successful package noise, staying bounded and
   redacted.
4. **Prospective token-cap headroom:** R24 exhausted its inherited
   `max_output_tokens=131072` after two approved tasks plus a re-review attempt
   (observed 124182 output tokens before gateway reserve denial). R25 keeps the
   **1.00 USD** campaign/per-run cost cap unchanged and raises only prospective
   token headroom to `max_input_tokens=16000000` and
   `max_output_tokens=393216`, requiring a new owner GO for this package.

R25 is not a full functional campaign, not A/B and not release acceptance.
Even if R25 passes, the functional threshold requires a later separate C-only
15-slot qualification and owner release sign-off.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r25`; root `~/AIorchestrator/m5-measured-r25/20261220T220000Z`; run IDs `r25-s01-p1-r1-c`, `r25-s02-p2-r1-c`; R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r25-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407`. |
| Code candidate | Commit `afe239fe77ca27ab07af4c19eea6315410a71c16` (`afe239f`): run-only protected public test paths so task scope runs repository tests without public acceptance file; inherits `4ea3628` bounded repair and failure-focused excerpts. Clean gate GREEN on commit, coverage `79.8%` (floor `79%`). |
| Public controls | P1/P2 control patches under `tests/benchmark/m5/public/controls/`; public tests `p1/m5_public_test.go.txt` SHA-256 `e6059cdd…87295`, `p2/m5_public_test.go.txt` SHA-256 `d9a6b213…a02a`. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r25` rendered from frozen R22 base with campaign `m5-measured-r25`, protocol `M5-R25`, persistent baseline root, actual relay hash `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6`; manifest `b874194bbbbe93b2410c0b745d3fd3a9c7394f986e5b36324af93a301117add9`. P1/P2 bind public test target in `protected_paths` and `run_only_protected_paths`, run `go test ./...` at run scope only, run `go build ./...` + `go vet ./...` + repository `go test ./...` at task scope, and expose the public test source in the message. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; run token caps `max_input_tokens=16000000`, `max_output_tokens=393216` (prospective headroom; cost cap still 1.00 USD); deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); pinned reservations `0.557056` / `0.1081344 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R25](M5-CAPACITY-PLAN-R25.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r25-s<NN>`. |

## Live pass criteria (all mandatory)

For both P1 `r25-s01-p1-r1-c` and P2 `r25-s02-p2-r1-c` in fresh domains/VMs:

- both runs finish **`completed`** (not merely failed with a candidate);
- mandatory public PRD checks are green at run scope, recorded as
  `public_checks_passed: true` in each slot policy snapshot (no red or missing
  public run manifest); repair findings are shown to the agent and completion
  is impossible while any run manifest is failed;
- verification and review conclude successfully (no blocked/rework failure);
- **no open execution/domain incident**, no `launch_uncertain`/`settlement_unverified`,
  no pending intent at end;
- **zero unknown calls**, no unresolved reservation, observed cost within the
  frozen caps;
- P1/P2 public PRD contracts satisfied, including P1 observable
  `DUPLICATE_INPUT` and P2 second-cancel refusal plus room/stylist/idempotency
  behavior; the independent protected evaluator remains separate and signed.

A pass freezes that candidate, then a separate 15-slot C-only qualification
campaign (P1–P5 × three repetitions) with independent signed evaluation may be
prepared under a new owner GO. A failure leaves R25 preserved and does not
start A/B or another full campaign as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator, token caps and capacity plan: run exactly one fresh R25 non-counted
probe per model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic
JSON for each outcome; no retry); then live capacity >= 80 GiB + Podman policy
(only stopped default/R12) + config/baseline/order/cap/policy/binary/helper/
evaluator verification must pass before slot 1. Any probe or preflight failure
blocks both slots and is recorded without retry. R24/R23/R22/R21/R20/R19 are
not retried or reused.

Preparation on 2026-12-20 (local, no provider call): clean clone/build of
`afe239f` hashed; R25 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `afe239f` (coverage
`79.8%`). No R25 campaign DB/root exists.

## Historical A/B declaration (frozen before any R25 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R25/debugging and **must not be numerically compared**
to a new R25/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R25 pass alone is not release
acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): 553a0a1cd8ea5bccdd41f86b820aa1f759ca2a17a540df2607656359bf41501b
