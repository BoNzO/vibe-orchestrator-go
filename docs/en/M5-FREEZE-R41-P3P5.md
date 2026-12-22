# M5 R41 P3-P5 freeze record (prospective targeted C-only P3–P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R41
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R40 is
closed FAIL and preserved (DB `open`, never resumed); R39/R38/R37/R36 closed
FAIL and preserved (R38 carries 1 preserved unknown call/incident/pending);
R35 P2-only closed PASS and preserved; R34 was never run (owner NO-GO); R33/
R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved (R27 unrun
after NO-GO); R22 remains closed and preserved; R21 remains stopped before
slot 1, untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and
all historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R41 P3-P5 protocol body (digest line omitted) | `3afad222e7b419bcc779cceaf00c3c97554d400f510c22b603dba98044c1d61e` |
| M5 R41 P3-P5 protocol file (EN) | `990014c062d127d90c9398a1eec316db323ff7ecf86aa2a7db2be0aa1a6ae1e4` |
| Measured code candidate commit | `373ed75d9fbee9291a0dfae891ab56f8ff516083` (`373ed75`; planner task-local acceptance ownership + compact prompt (I180), bounded planner retries up to two (three total attempts, I182), reviewer/supervisor compatibility rule (I188), contained requeue after productive rework bounded MaxAttempts+1 (I185/I186), 300s M2 timeout/always-clean relay cleanup (I187), verifier `/tmp` 256m exec + 3072m memory (I184), and all prior fixes; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 182 invariants) |
| R41 P3-P5 C-only run order `tests/benchmark/m5/run-order-r41-p3p5-c.csv` | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R41 runner `scripts/m5/run-measured-r41-p3p5.py` | `e24bf455b657524ee9b06333195c2cae070431ca8724768467dd585b92dfd810` |
| R41 config renderer `scripts/m5/render_r41_p3p5_configs.py` | `778494d489f3c87a08a1b3b865606e3daa1608473b66e648990f7e27b29dd014` |
| R41 package anti-drift test `tests/m5_r41_p3p5_package_test.go` | `ffd7c3baf0bd329f456e94e5fea8115df1c28827cf05eb16746f21c24c2e8358` |
| R40 result `docs/en/M5-R40-P3P5-RESULT.md` | `01ec835b49fee4afefdc12bd5754b31e01d254bea3f52778c0bcb8b34fdf0fc5` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R41 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R41-P3P5.md` | `045e2673088734fc61cbd2074c0fcd9220bcb0dec0ed85202af60e3a21db3308` |
| R41 arm C configs manifest | `96cf5f2740a60512a2ee9e41d1a16d4624aa80789f6137fabb9f43ba427660d6` |
| R41 arm C configs `manifest.sha256` | `03482d04ad55fc9e5385ee0c754c01147a45afb8ce906634e7cbe7416fd7be03` |
| P1 arm C config | `53a98aa12ccb056bb275cf992b1d88cf16c874b9e0326d122971370afad67217` |
| P2 arm C config | `af7463cf77ebe8d9e9441e04e176b2f187a5e49f40042e85d0e63403b6bf528f` |
| P3 arm C config | `0d116a2b6e799a0ad53d258696562814403a7edbfb48a137291f3f0b176444e3` |
| P4 arm C config | `049e51454e9372e8ae39e794e44477e95eb0fa63f3e3927fe353b496ac1b54e5` |
| P5 arm C config | `d501e1621588fc9fdd9e4abee4d0aef2bda0856f63023f11b3dddff00722b99f` |
| Host `vibe` | `9fbe38d2b0e70b42fbd1185d1503ec0427b83f4d1e9393d749b304a2a58f9db6` |
| Guest controller `vibe-phaseb-linux-arm64` | `505b144cc4816a4589aa5883c649cc4dfe55560c188e94bbf678b1f158aaf5cc` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `09a52cffd20749d78d29c6bf9a16cfb7db42e8c59c6e8437c9686aadfb499912` |
| Public controls output | `4d4def686a01563c73b41f05fb318c7f301c02b548889e3937a0b0e8f4f26cff` |

Evidence root: `~/AIorchestrator/m5-freeze-r41-p3p5/20261222T130000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-373ed75` and
`build-373ed75`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r41-p3p5`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R41
root/state.db do not exist. R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/
R28/R27/R26/R25/R24/R23/R22 roots remain preserved and untouched.

## R41 changes relative to frozen R40

1. R40 P4 completed again end-to-end (three tasks, public `p4-go-test` green).
2. R40 P3 task 2 reviewers correctly requested REPLAN because task 1's rebuild
   made Updated always zero and task 2 did not own index files; `373ed75`
   requires each task's expected_files to include every file needed for its own
   acceptance criteria and forbids assigning criteria dependent only on other
   tasks' files, plus compact-plan prompt guidance (I180).
3. R40 P5 planner hit 8192 tokens on both attempts with stochastic verbose
   plans; `373ed75` increases bounded planner retries from one to two (three
   total attempts) and reinforces compact plan output (I182).
4. R41 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r41-` run/VM naming,
   4096m VM memory, task-scope repo build/vet/test checks for P3–P5.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r41` (new DB/root; R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r41-s01-p3-r1-c`, `r41-s02-p4-r1-c`, `r41-s03-p5-r1-c` |
| Slots / order | 3 immutable C-only slots P3-R1-C, P4-R1-C, P5-R1-C; order file digest `434f6c18…0d42` |
| Runner / root | `scripts/m5/run-measured-r41-p3p5.py`; root `~/AIorchestrator/m5-measured-r41/20261222T130000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VMs `vibe-m5r41-s<NN>`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r41-p3p5` manifest `96cf5f27…60d6`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R41 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R41 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks all slots and is
recorded without retry. R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/
R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused. Release remains
NO-GO.
