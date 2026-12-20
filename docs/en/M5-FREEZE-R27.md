# M5 R27 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-21.
**No R27 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R26/R25/R24/R23 are closed FAIL and preserved (DB `open`, never resumed); R22
remains closed and preserved; R21 remains stopped before slot 1, untouched;
R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all historical
evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R27 protocol body (digest line omitted) | `36e6733f86a9f2524c10f71734fb0ed1c71b6da203f4d5d7d03ebbdf69980913` |
| M5 R27 protocol file (EN) | `93483d94002cb4a708b99ed6aa3dfc00120395d5fd3707fe3e27b6ac0d1efa15` |
| Measured code candidate commit | `4a7922859afd4c35f11238733b359695147359a5` (`4a79228`; planner prompt requires canonical repository-relative file paths for `expected_files` (I178), inherits remote checks-failed repair trigger, task-increment reviewer scope/minor-not-blocking policy, run-only public test paths and failure-focused excerpts; clean gate GREEN on commit, coverage `79.8%`, floor `79%`, 172 invariants) |
| R27 C-only run order `tests/benchmark/m5/run-order-r27-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R27 runner `scripts/m5/run-measured-r27.py` | `8d1abe4bc98e61bc62b71b28fe0bc2cdf654a68e26cbd20e6d9355de70910094` |
| R27 config renderer `scripts/m5/render_r27_configs.py` | `6b4c279fbcd7253cacc3e02e1b0163ab9bcb0738adce84e981c90e226e5c39ee` |
| R27 package anti-drift test `tests/m5_r27_package_test.go` | `28e75405293bcbbb0d4db10bab8efb48f01aa3d7f225aa821e66053b2fab1a0c` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R27 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R27.md` | `8cca9ea9cfeac2a7f9d457c2dfda8dcd1c8d2a343f8e86f36d5d3c4b6d6985e6` |
| R27 arm C configs manifest | `787eb73191e8f15d5eed09b1b968be3332bf5aef19cc685e0e15fa5f65b22ae1` |
| R27 arm C configs `manifest.sha256` | `b60f9475293c06fe290cce871cf99d779a4b2c77e91566cd4141488ffdf9e2e9` |
| P1 arm C config | `52424c227f844e9612418b696c3340e4a888d2c1bc4e54c18d3ef488717ca906` |
| P2 arm C config | `be214f65238b746b6f5fe11e805160cafc34ced66124e0308ffa4c69151a4d85` |
| P3 arm C config | `8abf85ec0e5493d2714f9be77e9bb950655d91c9daf4b73351a83519e4e64b72` |
| P4 arm C config | `5d304cd637840e01d4fb08e582c85bd66d5f0a06067405209a986ff3b4f4bbe5` |
| P5 arm C config | `cce4d1211c8eb0a067d809954ab067787753991a642620d6b0274bb28d4877e6` |
| Host `vibe` | `bfc87c56c022eb04ae42c5cbe1a25417325f4d9b77d0fa5f5bfc12ddf18caf2c` |
| Guest controller `vibe-phaseb-linux-arm64` | `0b70d9feb12e379685cd7850084125dced4ce96ebe0e50bd3cb6b425be57d0a3` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `44391fa34663e2931e40e62052e48d796782ba579cd501e3c22d917c0d4b8452` |

Evidence root: `~/AIorchestrator/m5-freeze-r27/20261221T000000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-4a79228` and
`build-4a79228`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r27`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `86462582784` bytes free, `80.52 GiB`, above the
80 GiB threshold). Local Podman machines are only stopped default and exact
stopped historical R12; R27 root/state.db do not exist. R26/R25/R24/R23/R22
roots remain preserved and untouched.

## R26 root causes and R27 scope

1. Planner X emitted `expected_files` with the directory path `"schemas/"`;
   plan validation rejected it as non-canonical before any worker. `4a79228`
   makes `BuildPlannerPrompt` require exact repository-relative file paths
   with forward slashes, forbids directory paths/trailing slashes/globs/
   absolute paths/`.`/`..`/reserved metadata directories, and asks the planner
   to inspect the repository and name each generated artifact file explicitly.
   Pinned by `TestPlannerPromptRequiresCanonicalFilePathScope`,
   `TestPlanRunRejectsTrailingSlashExpectedFile` and I178 (172 invariants).
2. P2 task 2 attempt 2 developer fixed fractional-second storage with
   `RFC3339Nano`, but added a test asserting `ErrOverlap` between different
   stylists in different rooms; the P2 PRD explicitly allows that combination,
   so the task-scope `go test ./...` check was red and the gate blocked the
   task at attempt 2 of frozen `max_attempts_per_task=2`. This is a product
   agent defect, not a harness defect; no code or config change is made and
   `max_attempts=2` remains frozen per `M5-RATIFICATION`.
3. R27 keeps the corrected `r27-` run/VM naming, bounded remote repair,
   failure-focused excerpts, task-scope repository tests with run-only public
   test paths, reviewer task-increment scope/minor-not-blocking policy,
   1.00 USD cost caps and token caps `max_input_tokens=16000000`,
   `max_output_tokens=393216`, with anti-drift test
   (`tests/m5_r27_package_test.go`).

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r27` (new DB/root; R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r27-s<slot>-<project>-<repetition>-<arm>` (`r27-s01-p1-r1-c`, `r27-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r27.py`; root `~/AIorchestrator/m5-measured-r27/20261221T000000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r27-s<NN>`; preparation free space `80.52 GiB` |
| Configs / probe | `measured-configs-r27` manifest `787eb731…2ae1`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R27 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R27 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R26/R25/R24/R23/R22/R21/R20/R19 are not retried or
reused. Release remains NO-GO.
