# M5 R25 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No R25 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R24 is closed FAIL and preserved (DB `open`, never resumed; slot 2 pending);
R23 remains closed FAIL and preserved; R22 remains closed and preserved; R21
remains stopped before slot 1, untouched; R20/R19 remain failed/untouched;
R18/R17/R16/R15/R12 and all historical evidence remain preserved. Release
remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R25 protocol body (digest line omitted) | `553a0a1cd8ea5bccdd41f86b820aa1f759ca2a17a540df2607656359bf41501b` |
| M5 R25 protocol file (EN) | `45c9729e61fce26c2aacb59346c58d989d779190ac71cda8c9e2b2d2701aa98f` |
| Measured code candidate commit | `afe239fe77ca27ab07af4c19eea6315410a71c16` (`afe239f`; run-only protected public test paths so task scope runs repository tests without public acceptance file; inherits `4ea3628` bounded repair and failure-focused excerpts; clean gate GREEN on commit, coverage `79.8%`, floor `79%`) |
| R25 C-only run order `tests/benchmark/m5/run-order-r25-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R25 runner `scripts/m5/run-measured-r25.py` | `29a3f02255908905dd6ed762b0a92b7ce1f5948e2ecb9095b9a065db975f2085` |
| R25 config renderer `scripts/m5/render_r25_configs.py` | `e24b1982532499cacbefe7f767c1a7ef4f15fef63593f00ffc57d07f7c1c0b9f` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R25 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R25.md` | `409cccad09911c548f133103d9ad35d7dbc860d9e988d9b1db1d8829e0aacdad` |
| R25 arm C configs manifest | `b874194bbbbe93b2410c0b745d3fd3a9c7394f986e5b36324af93a301117add9` |
| R25 arm C configs `manifest.sha256` | `b3dd23a1c7a27b23af9f33f46538105352653c079c83d8868bdf569ee0af46e8` |
| P1 arm C config | `9d671f8dcc75c7ea970845ec48a634f2237c01cfd36a0c99990d24683b1962fb` |
| P2 arm C config | `81ce6734bb435ddd11ad6d66b6ec50d4488d054bbd82a42aa9fe39b2e26ca1b6` |
| P3 arm C config | `0fc5297340293cfb9d32e70b027031666affe6c6f69554c3c299eebab658ec2d` |
| P4 arm C config | `65f5e25ad83bdf87246360161744d6d02c68304cdc388418ff53517dd23e433e` |
| P5 arm C config | `0d6c0e0adf970f734960a862d7a6fa88f0950dd21ecaef823446a5621186e160` |
| Host `vibe` | `23ffbc8f098b5365b0db934b06158dd9c5893c2aafec67e429318fb6adf60d5e` |
| Guest controller `vibe-phaseb-linux-arm64` | `d800298217fcd0d9f8a0e59441fb204e870aafb553b48d7ed64a38cff4e092cb` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `f1209f0769c16de1408575ecc4de0c1d0915073c891f6c715d7128ed602e1b7c` |

Evidence root: `~/AIorchestrator/m5-freeze-r25/20261220T220000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-afe239f` and
`build-afe239f`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r25`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `94484975616` bytes free, `88.0 GiB`, above the
80 GiB threshold). Local Podman machines are only stopped default and exact
stopped historical R12; R25 root/state.db do not exist. R24/R23/R22 roots
remain preserved and untouched.

## R24 root causes corrected / parameterized

1. Task reviewers lacked test-run evidence because task scope ran only build
   and vet. `afe239f` adds `run_only_protected_paths`: task-scope verification
   excludes the public PRD acceptance file and runs repository `go test ./...`
   plus build/vet; run scope restores the public acceptance file and runs the
   public test.
2. R24 exhausted `max_output_tokens=131072` (124182 used before reserve denial)
   after two tasks plus a re-review attempt. R25 keeps cost caps **1.00 USD**
   unchanged and raises prospective token headroom to `max_input_tokens=16000000`
   and `max_output_tokens=393216`.
3. R25 keeps the corrected `r25-` run/VM naming, bounded repair, failure-focused
   excerpts and anti-drift package test (`tests/m5_r25_package_test.go`).

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r25` (new DB/root; R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r25-s<slot>-<project>-<repetition>-<arm>` (`r25-s01-p1-r1-c`, `r25-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r25.py`; root `~/AIorchestrator/m5-measured-r25/20261220T220000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r25-s<NN>`; preparation free space `88.0 GiB` |
| Configs / probe | `measured-configs-r25` manifest `b874194b…7add9`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R25 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R25 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R24/R23/R22/R21/R20/R19 are not retried or reused.
Release remains NO-GO.
