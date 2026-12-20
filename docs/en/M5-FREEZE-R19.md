# M5 R19 freeze record (prospective targeted C-only settlement verification)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No R19 owner GO is recorded and no measured slot, provider probe or live
call is authorized by this file.** R18 remains a closed targeted trial with
its signed verdicts, DB, logs and evidence unchanged; R17/R16/R15/R12 remain
preserved. R19 uses new IDs/root/fixtures and requires a fresh probe after a
new owner GO. Release remains **NO-GO / withheld**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R19 protocol body (digest line omitted) | `5a7851c5e8d0bbb6d8e138af140bda2250f6c9c474ff1cede80ed378f5ff5d9d` |
| M5 R19 protocol file (EN) | `9d5b3194db3ae5babe016e50fcb6328e4219b4e91d6fcc8bef10cdacfd48731e` |
| Measured code candidate commit | `2b3a2fc53e6f148ab3ccfec87bec1b72721401a4` (`2b3a2fc`; I172 authorized-root cross-domain historical verification + explicit `outputFor` errors + host `VerifyHistorical`, I173 policy v3 recorded-admission I169 verdict; clean gate GREEN on commit, coverage `79.8%`, floor `79%`) |
| R19 C-only run order `tests/benchmark/m5/run-order-r19-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R19 runner `scripts/m5/run-measured-r19.py` | `a0fbaf2398744bd87f689c59bf998ff329400ab123fd8707c3c4c1a07ced5804` |
| R19 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R18 settlement regression/analysis `docs/en/M5-R18-CRITERIA-ANALYSIS.md` | `617bcb94c31e50d21ef33d6f8afcb96568fa11ff739ecb2234c911e050be5371` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C config renderer `scripts/m5/render_arm_c_configs.py` | `e6fdfc13b8962f53fb3f515fe310bbfd5732d5520ac86195108a35a4302ee8cf` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R19.md` | `7e49e664e9c75642c4695d836448c839af2d4107fd0a9afe27fd49655d31545c` |
| R19 arm C configs manifest | `41c6c56df888eb8d42726aca1de61ac336a6e27ef1c6f11957642167027d24c8` |
| R19 arm C configs `manifest.sha256` | `eca99f7760253272fc1b6dee5d59774dd19c8762632fa0b2a1644cc0d0b4a346` |
| P1 arm C config | `4bc56283606eff82305a52703ca04ec6e1a9aea5ebfaf40d8bd8b708d241791b` |
| P2 arm C config | `7c77e3e77ded1d75bd16c078d551c69e2db8048e131f7961da84e30d4defc17c` |
| P3 arm C config | `b1d8ee1acaee5e7164cd27b87e00df3ab669e021e6dc8f8c436df0125e48ff1b` |
| P4 arm C config | `cd3e125ab5b344acc53f4ab0c6ef0252107d19f5641d3babfde3034512896bdb` |
| P5 arm C config | `4bae6293dfe638aca6a32c4ddf05667aa61140067932a730d906bd105958cbe6` |
| Host `vibe` | `ef079efbb6d68e21636af03a7f13c03ab6f8ac4d9e8a531a9b412e997fe0038b` |
| Guest controller `vibe-phaseb-linux-arm64` | `34cbd634308dfb867978f6040653ce4a0cda329c4b323e67977f04246d82fb5b` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `c5d3929ba2304de652ae46c860def61ed2542b88700606299a0a140bc203e44c` |

Evidence root: `~/AIorchestrator/m5-freeze-r19/20261220T160000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-2b3a2fc` and
`build-2b3a2fc`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r19`.
Persistent baselines remain unchanged at
`~/AIorchestrator/m5-baselines-20261220` (I170; validated by the runner
preflight). R18/R17/R16/R15/R12 evidence remain unchanged.

## Defect targeted and source correction

R18 slot 2 failed after lifecycle admission because guest discovery required
historical domain A's physical stage while verifying a durable historical
result (`outputFor` error was ignored and surfaced as `result not bound to
candidate and output effects`). Commit `2b3a2fc` adds I172: per-run authorized
root resolution (`AuthorizedRoot`), host physical `VerifyHistorical`, explicit
`outputFor` errors, mandatory result/candidate/output bindings, and hermetic
cross-domain regression plus tamper tests. Policy v3 (I173) removes the broad
`discovery:` marker and bases I169 on recorded `admission_passed`. R18's
signed verdicts are unchanged: P1 5/10 (five failures from one product
diagnostic-code defect), P2 4/10 (six failures downstream of the incomplete
run tasks); see [M5-R18-CRITERIA-ANALYSIS](M5-R18-CRITERIA-ANALYSIS.md).
R19 is only a targeted settlement/admission verification, not a functional
release score.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r19` (new DB/root; R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r19-s<slot>-<project>-<repetition>-<arm>` (`r19-s01-p1-r1-c`, `r19-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots: P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r19.py`; root `~/AIorchestrator/m5-measured-r19/20261220T160000Z` |
| Campaign / per-run caps | `1.00 USD` global / `1.00 USD` per run; model reservations `0.557056` Haiku / `0.1081344` DeepSeek validated <= caps |
| Deadline | `2 hours` (short targeted trial) |
| Static arm C budget | `100` requests / `3.21 USD` config unchanged; campaign guard enforces effective `1.00 USD` caps; `max_attempts=2`, `max_wall_seconds=43200`, active-v2, C 1 MiB ceiling (I162), raw 64 MiB |
| Capacity | live preflight >= `80 GiB`; slot floor `48 GiB`; retained <= `31 GiB`; one transient `20 GiB` VM at a time; SQLite reserve >= `10 GiB` |
| Podman policy | stopped default + exact stopped R12 only; no unknown/running machines; no active R12 processes; per-slot VMs `vibe-m5r19-s<NN>` |
| Baselines | persistent `~/AIorchestrator/m5-baselines-20261220`; exact commits/trees/files/clean status; no `/private/tmp` |
| Configs | `measured-configs-r19`; campaign `m5-measured-r19`, protocol `M5-R19`, persistent `baseline_root`, relay `be031bd7…5fb`; config preflight PASS |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`); signed results go to protected store |

## Approval status and current capacity warning

**No R19 owner GO is recorded.** The owner must review this prospective
package and record a new explicit GO/NO-GO against this exact protocol/freeze/
candidate/binaries/helper/runner/policy/order/config/baseline/evaluator
digests. R18's prior GO and probe cannot be reused. A fresh R19 non-counted
provider USD probe for both models and live capacity + Podman + config/
baseline/order/cap/preflight checks must pass immediately before slot 1; any
failure blocks both slots. The original local preflight record observed free
space `85850529792` bytes (about `79.96 GiB`), just below the frozen
`85899345920`-byte (80 GiB) live minimum; after removing 192 leftover
`/private/tmp/vibe-check.*` gate temp directories (~2.7 GiB) the live free
space is about `83.55 GiB`, above the threshold. The post-GO live capacity
check remains mandatory. R19 authorizes at most two C-only slots and no A/B
measurement; release remains NO-GO, and the functional threshold remains to be
demonstrated later.
