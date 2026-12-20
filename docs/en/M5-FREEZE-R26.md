# M5 R26 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No R26 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R25/R24/R23 are closed FAIL and preserved (DB `open`, never resumed); R22
remains closed and preserved; R21 remains stopped before slot 1, untouched;
R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all historical
evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R26 protocol body (digest line omitted) | `e06f83d69a6cc98e7c3bfd0c145fc297531dc6657810674523c32f85df899cc4` |
| M5 R26 protocol file (EN) | `a627cbaf9f662486e500482c0e58e8ceaf7b074c17b0cc7dc90495cc12d4e9df` |
| Measured code candidate commit | `79720b48d1895a709fa80d4762fa62b0a37d7b50` (`79720b4`; preserves checks-failed over remote loop protocol for bounded repair, confines task reviews to the task increment and reserves REWORK for critical/major in-scope findings, inherits `afe239f` run-only public test paths and `4ea3628` failure-focused excerpts; clean gate GREEN on commit, coverage `79.8%`, floor `79%`) |
| R26 C-only run order `tests/benchmark/m5/run-order-r26-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R26 runner `scripts/m5/run-measured-r26.py` | `893bc8c6923239ec3714f2ada41b0fb3b6ee175469f7aee167ee3f9ff4003e88` |
| R26 config renderer `scripts/m5/render_r26_configs.py` | `724d0eaa2c1de118b2102c4546f9142f9730488ef67d9a5a6afa28c8a56673b3` |
| R26 package anti-drift test `tests/m5_r26_package_test.go` | `974b9473b8ebfd8c5a92f8af228fcbbd8508b8c14640551ee40772efa3362b0e` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R26 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R26.md` | `4df11028b1c1ec7fc8883f0e78d1293b5e13818105b8549a720cb0ba0a1f7861` |
| R26 arm C configs manifest | `5f17a3652a003a734697ac302e62cc7dcefb769497be4a07ed9f0aca2bafb96e` |
| R26 arm C configs `manifest.sha256` | `fcb1cc1b5cc72d141a31d9e2ce08998936210b4d4478bf51227f1541a84b346a` |
| P1 arm C config | `35be000904d7f6a4c4a844505902e8ae5632b20a5e73f760e672c3c1d6076eb5` |
| P2 arm C config | `65cbb16fed0db81a891fa58c5d865fae00a2ca44ad859c7a8db7a7bf3bdeafd6` |
| P3 arm C config | `98a1e1ae582538d98a50d167f9831fe939d4cef3e00f35d2cdb285aefb1b5309` |
| P4 arm C config | `9cbc316278037b8cabb00d93ff6c605fb128bf94164553ddaebbeadb5c4747fd` |
| P5 arm C config | `3dc4be282373d6534e9622e23cd155317673a362ab5c824acf3777d75600e9d2` |
| Host `vibe` | `bcd1ba08de03c9e0f8777d0cf0a917e5258505a8b5ad1181f8db4c3e3fc0d1df` |
| Guest controller `vibe-phaseb-linux-arm64` | `311e824544d7c6f18de3f163dc5045f93e0d14880e6276581f21d45dd4e5f259` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `9ff2dc68f7134e264fc683e3e3bc5e8e18fbd5848bc5bbe1da24db378dcd0bac` |

Evidence root: `~/AIorchestrator/m5-freeze-r26/20261220T230000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-79720b4` and
`build-79720b4`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r26`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `86716383232` bytes free, `80.76 GiB`, above the
80 GiB threshold). Local Podman machines are only stopped default and exact
stopped historical R12; R26 root/state.db do not exist. R25/R24/R23/R22 roots
remain preserved and untouched.

## R25 root causes corrected in R26

1. Remote `loop_verify_run` flattened `verification.ErrChecksFailed` to a
   generic authorization denial, so the P1 guest loop skipped bounded repair
   after the public run-scope test rejected the non-observable
   `DUPLICATE_INPUT` error message. `94a347a` adds the typed
   `loop_checks_failed` wire code and restores `ErrChecksFailed` at the guest
   boundary; the repair branch now runs through the remote journal.
2. P2 task 3 attempt 2 was sent back for REWORK because unchanged API handlers
   (task 4, outside task 3 `expected_files`) did not yet set `RoomID`; with
   `max_attempts_per_task=2` the task blocked before the API task ran.
   `c903178` and `79720b4` confine reviewer R and supervisor X to the task
   increment, treat later-task wiring outside the task file list as out of
   scope, forbid REWORK for out-of-scope-only concerns, and reserve REWORK for
   critical/major in-scope findings while minor notes never block APPROVE.
3. R26 keeps the corrected `r26-` run/VM naming, bounded repair,
   failure-focused excerpts, task-scope repository tests with run-only public
   test paths, 1.00 USD cost caps and token caps `max_input_tokens=16000000`,
   `max_output_tokens=393216`, with an anti-drift package test
   (`tests/m5_r26_package_test.go`).

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r26` (new DB/root; R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r26-s<slot>-<project>-<repetition>-<arm>` (`r26-s01-p1-r1-c`, `r26-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r26.py`; root `~/AIorchestrator/m5-measured-r26/20261220T230000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; token caps `max_input_tokens=16000000`, `max_output_tokens=393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r26-s<NN>`; preparation free space `80.76 GiB` |
| Configs / probe | `measured-configs-r26` manifest `5f17a365…fb96e`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R26 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R26 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R25/R24/R23/R22/R21/R20/R19 are not retried or reused.
Release remains NO-GO.
