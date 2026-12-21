# M5 R29 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-21.
**No R29 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R28 is closed FAIL and preserved (DB `open`, never resumed); R27 was frozen and
closed **NO-GO by the owner and never run**; R26/R25/R24/R23 are closed FAIL
and preserved (DB `open`, never resumed); R22 remains closed and preserved;
R21 remains stopped before slot 1, untouched; R20/R19 remain failed/untouched;
R18/R17/R16/R15/R12 and all historical evidence remain preserved. Release
remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R29 protocol body (digest line omitted) | `3534fa3af3ae4381b6b92e4a5647343332fea5675afac8b5587d87a5a34f327f` |
| M5 R29 protocol file (EN) | `ddf16caa0e786afc1c70d8c4780efb318d88b70ad616dc031d42ba5433921200` |
| Measured code candidate commit | `42c4c2f1d2a6c7e3778fb56e9fface45f4484124` (`42c4c2f`; run-namespaced repair task IDs, repair task descriptions and reviewer/supervisor prompts allow intentionally-absent run-only protected tests without BLOCKED/REWORK; inherits `bd73548` mapped PRD constraints in developer prompts (I179), `4a79228` canonical planner file paths (I178), `79720b4` task-increment reviewer scope, `94a347a` remote checks-failed repair trigger, `afe239f` run-only public test paths and failure-focused excerpts; clean gate GREEN on commit, coverage `79.8%`, floor `79%`, 173 invariants) |
| R29 C-only run order `tests/benchmark/m5/run-order-r29-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R29 runner `scripts/m5/run-measured-r29.py` | `d85cf27ea3e79c69c4d2d32abd67ad891dc5453fffc408707eaa39ee04af312d` |
| R29 config renderer `scripts/m5/render_r29_configs.py` | `14f8f1ec65fd17a4cdba694e36c7eb579e4d13ea6024cc305ea6e14ac638b5ce` |
| R29 package anti-drift test `tests/m5_r29_package_test.go` | `a70f47897f0ec34739a94ec16e10611f7354e641fb5216b85e9fa51784e6fcc4` |
| R28 result `docs/en/M5-R28-RESULT.md` | `da6776792038fd2562beee163620e4cac9960e6150ddd00939600a09b46487ac` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R29 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R29.md` | `15a9c9983c46cb985113724b461bc45d0fec1d9b20404a049448f80b8de5a118` |
| R29 arm C configs manifest | `6a45870071dba9125cc9da90dfcc077f937fe4a1f3a253ff648cdd1c5a61808d` |
| R29 arm C configs `manifest.sha256` | `dc14ed9140401a3abb419af6650d18fe19f885aab185b11e7bbf2e880642ef80` |
| P1 arm C config | `b9ba4a2b1e1fef1c896a962ed03535558971f168bd79a559bdf6e146721959f6` |
| P2 arm C config | `e585028c936604dc626e8a13e5c2b0eedb9bb58e814888b3fccdbf5d0296cb66` |
| P3 arm C config | `1dedb84f70d1e7b4b973d7cd570a866697b5cc4a3b5533daf9b74dcb7437e8d8` |
| P4 arm C config | `e377f2f42d2b254a62f0e539d6b8b39ebee6f287850e041b048c87f728a132d5` |
| P5 arm C config | `ab0c199461ebfb330fac2f3a4e24f9c73eb3592a8c2635a16be037b7b17c8e4c` |
| Host `vibe` | `40b95f06e54e66bed64358a9b05b4b8476dafbde29879082bf5cd5be78d7e6d2` |
| Guest controller `vibe-phaseb-linux-arm64` | `1d1057e979fde211c794cf68698833be14329f70fb6351246e8ab46271944053` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `970b508198548bf9facd7e7150196890606d067f75c665d836c3682dbe6b382b` |
| Public controls output | `d51034ddb31969bad58d42ae9c204d366f93310aa62ed5f419a5af6721695e97` |

Evidence root: `~/AIorchestrator/m5-freeze-r29/20261221T110000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-42c4c2f` and
`build-42c4c2f`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r29`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `86772297728` bytes free, `80.81 GiB`, above the
80 GiB threshold). Local Podman machines are only stopped default and exact
stopped historical R12; R29 root/state.db do not exist. R28/R27/R26/R25/R24/
R23/R22 roots remain preserved and untouched.

## R29 changes relative to frozen R28

1. R28 P1 repair task passed gates and repaired `DUPLICATE_INPUT` visibility,
   but reviewer R and supervisor X returned BLOCKED because the failing
   run-only protected public test file (`m5_public_test.go`) is intentionally
   absent from the task snapshot. `42c4c2f` updates repair task descriptions
   and both reviewer prompts so absent run-only protected tests never justify
   BLOCKED or REWORK solely because a finding names them; reviewers judge the
   authorized files and the host re-runs the trusted run-scope check after
   approval.
2. R28 P2 all four tasks approved on attempt 1, then run-scope verification
   failed on second-cancel refusal and repair failed before task creation with
   `UNIQUE constraint failed: tasks.id` because both slots in the shared
   campaign DB used `run-repair-1`. `42c4c2f` namespaces repair task IDs by
   run (`run-repair-<runID>-<n>`), pinned by
   `TestRepairTaskIDsAreNamespacedPerRun`.
3. R29 keeps `max_attempts=2`, 1.00 USD cost caps, token caps
   `max_input_tokens=16000000`/`max_output_tokens=393216`, 2-hour deadline,
   `r29-` run/VM naming, bounded remote repair, failure-focused excerpts,
   task-scope repository tests with run-only public test paths, mapped PRD
   constraints in developer prompts and task-increment reviewer scope.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r29` (new DB/root; R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r29-s<slot>-<project>-<repetition>-<arm>` (`r29-s01-p1-r1-c`, `r29-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r29.py`; root `~/AIorchestrator/m5-measured-r29/20261221T110000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r29-s<NN>`; preparation free space `80.81 GiB` |
| Configs / probe | `measured-configs-r29` manifest `6a458700…808d`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R29 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R29 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not
retried or reused. Release remains NO-GO.
