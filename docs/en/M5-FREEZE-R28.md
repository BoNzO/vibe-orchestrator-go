# M5 R28 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-21.
**No R28 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R27 was frozen and closed **NO-GO by the owner and never run**; R26/R25/R24/
R23 are closed FAIL and preserved (DB `open`, never resumed); R22 remains
closed and preserved; R21 remains stopped before slot 1, untouched; R20/R19
remain failed/untouched; R18/R17/R16/R15/R12 and all historical evidence
remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R28 protocol body (digest line omitted) | `67185fc124a74166cfbcb69a4830641dd07a00befb0acfa64bca0dbe814eb2b7` |
| M5 R28 protocol file (EN) | `92baeb33e0d4a01c513365db9448ab0bae356a6488d89a9ae0366bb8c0f1a54d` |
| Measured code candidate commit | `bd7354882241e2488bc0ee1a5c9ce2bf661f3933` (`bd73548`; developer prompts carry mapped PRD requirement text/acceptance criteria plus bounded review/failed-gate feedback (I179), inherits `4a79228` canonical planner file-path prompt guidance (I178), `79720b4` task-increment reviewer scope/minor-not-blocking policy, `94a347a` remote checks-failed repair trigger, `afe239f` run-only public test paths and failure-focused excerpts; clean gate GREEN on commit, coverage `79.8%`, floor `79%`, 173 invariants) |
| R28 C-only run order `tests/benchmark/m5/run-order-r28-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R28 runner `scripts/m5/run-measured-r28.py` | `045219a4ac76731aca2a8ef4425f3edbbda55466828db3c1f4c7a8f374bdfcc0` |
| R28 config renderer `scripts/m5/render_r28_configs.py` | `a137c31799fb32d3ad26710a702fd406b9c1e88d3e9e874c6cfb1a741bd0be4a` |
| R28 package anti-drift test `tests/m5_r28_package_test.go` | `2fd214c34215823f25cce040b360b26320d9768a214989e7f037cca76916e834` |
| Updated R26 result `docs/en/M5-R26-RESULT.md` | `3db4455708393543b2bed566dc763199959cc60c225757f9c3bef34f26de7561` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R28 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Public PRD checks record `docs/en/M5-PUBLIC-PRD-CHECKS.md` | `794a238063c5a60a4d01c841cfadd773530edd9d6dfcaa1db162c84ad64edea2` |
| P1 public test `tests/benchmark/m5/public/p1/m5_public_test.go.txt` | `e6059cdd7b1dfb400f4735eeaf322f6fe784441b5877bc78c317f6e7af187295` |
| P2 public test `tests/benchmark/m5/public/p2/m5_public_test.go.txt` | `d9a6b213521b85ba0b97f9dea632bb5bd81b590f465f9dc13f8ddf20dea0a02a` |
| P1 control patch `tests/benchmark/m5/public/controls/p1.patch` | `2b9f484d684f12685a20dbc982b7da88101f673dca34344a96603bf42a22ec0b` |
| P2 control patch `tests/benchmark/m5/public/controls/p2.patch` | `f0962e71c676205c3b88585c2c889f463913a1c920334f0b55395a6688842354` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Arm C config renderer (R22 base) `scripts/m5/render_arm_c_configs.py` | `e6fdfc13b8962f53fb3f515fe310bbfd5732d5520ac86195108a35a4302ee8cf` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R28.md` | `317ed5963b4ccb0424868be22a71cb86e37c030ac679c0f6f6e2c9968a0a8b8d` |
| R28 arm C configs manifest | `3ea3a2fde249c108c333808b9631f743008b623fc5650bacf04e38e2e9dd6ed3` |
| R28 arm C configs `manifest.sha256` | `0799c252d32b6d5e735771485e46ac278fd8386f385c5badb0f88c112b8f0f5d` |
| P1 arm C config | `1fe8f1c007ecf38d139c5b15cfb0d4e9f0cbde2780413408066444e87a6e915b` |
| P2 arm C config | `34a19d3fa78be89b38208a623f74e65ab781022f71099975a2a820a1c0dc5e46` |
| P3 arm C config | `73f78b5d6811220e3bb2ae4d66798a5a119b8bdd445b29383e8792e2f6b01011` |
| P4 arm C config | `ee288907e6122848c339be42208d15ef0efa540b072fdde54a550ef77d03695e` |
| P5 arm C config | `639589a279ec93d0b840d7c99e797d0c7ce4a3db94dbbe344ef1ff2fc866354b` |
| Host `vibe` | `1295f35aef5e75375494b7ab7eda4d509a6358b00b92f5a7329fc0411d45439f` |
| Guest controller `vibe-phaseb-linux-arm64` | `09d45c9a979c42943aedf91b9098ee822aee794f4e67c5e5a63d33cbc6aa6e44` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `28fa2b27309d177d0e397df192483f2f6c80214947fc7b8071ef6f42dd3a3585` |
| Public controls output | `48835d3daccb6bb759faf25860cbf031a2b0c6cc9bf60cd809b365496ec4806b` |

Evidence root: `~/AIorchestrator/m5-freeze-r28/20261221T090000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-bd73548` and
`build-bd73548`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r28`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `86845104128` bytes free, `80.88 GiB`, above the
80 GiB threshold after clearing regenerable Go caches). Local Podman machines
are only stopped default and exact stopped historical R12; R28 root/state.db
do not exist. R27/R26/R25/R24/R23/R22 roots remain preserved and untouched.

## R28 changes relative to frozen R27

1. R26 P2 task 2 attempt 2 prompt audit confirmed: the review rework reason
   and findings arrived, the failed-gate feedback path exists for a next
   attempt after a red gate, but no failed test existed before attempt 2
   (attempt 1 gates were green) and `max_attempts=2` left no third attempt;
   the mapped PRD requirement text/acceptance criteria (including the
   different-stylist/different-room allowance) did **not** arrive.
   `bd73548` adds authoritative mapped PRD constraints to developer attempt
   prompts alongside existing bounded review/gate feedback, pinned by I179
   and the updated tests; R26 result records the correction.
2. Planner canonical file-path prompt guidance and I178 remain from
   `4a79228`; R28 can exercise both P1 path-scope compliance and P2 prompt
   constraint behavior under one live GO.
3. R28 keeps `max_attempts=2`, 1.00 USD cost caps, token caps
   `max_input_tokens=16000000`/`max_output_tokens=393216`, 2-hour deadline,
   `r28-` run/VM naming, bounded remote repair, failure-focused excerpts,
   task-scope repository tests with run-only public test paths and
   task-increment reviewer scope.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r28` (new DB/root; R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r28-s<slot>-<project>-<repetition>-<arm>` (`r28-s01-p1-r1-c`, `r28-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r28.py`; root `~/AIorchestrator/m5-measured-r28/20261221T090000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r28-s<NN>`; preparation free space `80.88 GiB` |
| Configs / probe | `measured-configs-r28` manifest `3ea3a2fd…6ed3`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R28 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R28 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or
reused. Release remains NO-GO.
