# M5 R24 targeted C-only P1/P2 quality and reliable completion protocol

Status: prospective R24 protocol prepared for owner review on 2026-12-20.
**No R24 owner GO is recorded by this body alone; no measured slot or provider
probe is authorized until a new explicit owner GO references this exact
package.** R23 is closed FAIL and preserved (DB `open`, never resumed); R22
remains closed and preserved; R21/R20/R19 remain stopped/untouched; R18 and
all historical evidence remain unchanged. Release remains **NO-GO / withheld**.

## Purpose and scope

R24 repeats the targeted two-slot C-only P1/P2 trial after the R23 structural
deadlock was fixed in code candidate `4ea3628`:

1. **Gate split (I177):** task-scope verification runs only task-local
   `go build ./...` and `go vet ./...`; mandatory public PRD tests
   (`go test ./...`) run on the integrated candidate at run scope, so a task
   that intentionally owns a narrow subset of files is not blocked by tests
   belonging to later tasks.
2. **Bounded final repair (I177):** a failed run-scope manifest creates at
   most `MaxAttempts` durable repair tasks over the union of plan-authorized
   expected files, shows the concrete redacted failure finding in the
   developer prompt, and keeps completion unreachable until a fresh run-scope
   manifest is green; exhaustion blocks without `run.completed` or delivery
   manifest.
3. **Failure-focused excerpts (I175):** trusted check output excerpts prefer
   failure lines over early successful package noise, staying bounded and
   redacted.
4. **Package anti-drift:** runner/name/config preflight and a Go package test
   verify `r24-` run IDs, `vibe-m5r24-` VMs, no stale `r22`/`r23` names,
   public-check run scope, task build/vet scope, and frozen digests.

R24 is not a full functional campaign, not A/B and not release acceptance.
Even if R24 passes, the functional threshold requires a later separate C-only
15-slot qualification and owner release sign-off.

## Frozen package

| Field | Frozen value |
|---|---|
| Campaign identity | New `m5-measured-r24`; root `~/AIorchestrator/m5-measured-r24/20261220T210000Z`; run IDs `r24-s01-p1-r1-c`, `r24-s02-p2-r1-c`; R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 IDs/roots/fixtures/probes/results never reused. |
| Scope | Exactly **2 consecutive arm C slots** on fresh fixtures and fresh per-slot VMs: slot 1 `P1-R1-C`, slot 2 `P2-R1-C`. No A/B slot. |
| Run order | `tests/benchmark/m5/run-order-r24-c-only.csv` SHA-256 `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407`. |
| Code candidate | Commit `4ea3628d0fa4cec00f2fee1ca10f92951cc83471` (`4ea3628`): run-scope public checks with bounded repair and failure-focused excerpts; inherits `e0c863a` public-cycle wiring and `ff43147` I174. Clean gate GREEN on commit, coverage `79.8%` (floor `79%`). |
| Public controls | P1/P2 control patches under `tests/benchmark/m5/public/controls/`; public tests `p1/m5_public_test.go.txt` SHA-256 `e6059cdd…87295`, `p2/m5_public_test.go.txt` SHA-256 `d9a6b213…a02a`. |
| Policy / probe | Policy v3 `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93`; probe v3 `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28`. |
| Persistent baselines | `~/AIorchestrator/m5-baselines-20261220` (I170; `/private/tmp` refused). |
| Configs / relay | New `measured-configs-r24` rendered from frozen R22 base with campaign `m5-measured-r24`, protocol `M5-R24`, persistent baseline root, actual relay hash `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6`; manifest `f0696cda95e71894bb73fe8fc0df046762143e59352c3ddd4f96640676f6f9ee`. P1/P2 bind their public test target in `protected_paths`, run `go test ./...` at run scope only, run `go build ./...` + `go vet ./...` at task scope, and expose the public test source in the message. |
| Caps / deadline | Campaign ceiling **1.00 USD**, per-run ceiling **1.00 USD**; static arm C budget `100` requests / `3.21 USD` unchanged; deadline **2 hours**; unknown cost fails closed. |
| Models / CLI | Frozen OpenCode `1.18.34`, Podman `6.2.0`, Go `1.27.5`; canonical Y deepseek-v4.1-flash (API `deepseek-v4.1-flash`), X/R claude-haiku-5-5 (API `claude-haiku-5-5`); pinned reservations `0.557056` / `0.1081344 USD`. |
| Capacity | [M5-CAPACITY-PLAN-R24](M5-CAPACITY-PLAN-R24.md): preflight >= 80 GiB, floor >= 48 GiB, retained <= 31 GiB, transient VM 20 GiB, SQLite reserve >= 10 GiB, VMs `vibe-m5r24-s<NN>`. |

## Live pass criteria (all mandatory)

For both P1 `r24-s01-p1-r1-c` and P2 `r24-s02-p2-r1-c` in fresh domains/VMs:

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
prepared under a new owner GO. A failure leaves R24 preserved and does not
start A/B or another full campaign as a debugger.

## Post-GO gates and preparation checks

After a new explicit owner GO referencing this protocol body digest, freeze,
candidate commit, binaries, helper, configs, order, policy, probe v3,
evaluator and capacity plan: run exactly one fresh R24 non-counted probe per
model through `scripts/m5/usd_probe_v3.py` (sanitized diagnostic JSON for each
outcome; no retry); then live capacity >= 80 GiB + Podman policy (only stopped
default/R12) + config/baseline/order/cap/policy/binary/helper/evaluator
verification must pass before slot 1. Any probe or preflight failure blocks
both slots and is recorded without retry. R23/R22/R21/R20/R19 are not retried
or reused.

Preparation on 2026-12-20 (local, no provider call): clean clone/build of
`4ea3628` hashed; R24 configs rendered/preflight PASS; runner local digest
preflight PASS; public controls PASS; full gate GREEN on `4ea3628` (coverage
`79.8%`). No R24 campaign DB/root exists.

## Historical A/B declaration (frozen before any R24 run)

Historical A and B arms (R6 and later historical campaigns) were measured on
older code candidates, baselines/settings snapshots and campaign identities.
They are **not rerun** for R24/debugging and **must not be numerically compared**
to a new R24/final candidate as if they were matched paired trials. Historical
A/B data may be referenced only as immutable historical context. No new A/B
campaign is planned for debugging; the qualification threshold is computed
from the independent signed C-only 15-slot evaluation.

## Release boundary

Production GO still requires the independent signed C result **>=135/150**
criteria on the frozen final candidate, all applicable security/recovery gates
green, and a separate owner release sign-off. R24 pass alone is not release
acceptance; the release remains **NO-GO**.

Protocol digest (SHA-256, digest line omitted): 42ecccc4063903398257169b11c0a0bce6b32b9ac5325920e0c65ba526a942ad
