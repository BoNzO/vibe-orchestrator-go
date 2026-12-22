# M5 R44 P3-only freeze record (prospective targeted C-only P3 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R44
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R43 was
never run (owner NO-GO, frozen only); R42/R41/R40/R39/R38/R37/R36 closed FAIL
and preserved (R38 carries 1 preserved unknown call/incident/pending); R35
P2-only closed PASS and preserved; R34 was never run (owner NO-GO); R33/R32/
R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after
NO-GO); R22 remains closed and preserved; R21 remains stopped before slot 1,
untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all
historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R44 P3-only protocol body (digest line omitted) | `7929d275cd3fd26a11cb4ad3e52f9b23d4992dc4fdc6259fa6c778badbbc47ab` |
| M5 R44 P3-only protocol file (EN) | `0494c6042384c0940e0f49e75f51390e20cc7d59250a53346b76b61f230985df` |
| Measured code candidate commit | `2a6d932f665d805270506f83205909bf4ec49741` (`2a6d932`; unchanged R43 candidate: planner stale-test scope including `cmd/` + concise task-local criteria + compact prompt (I180), compact-output retry note on bounded planner retries up to two (I182), compact review JSON + bounded read-only reviewer retries (I189), reviewer compatibility rule (I188), contained requeue after productive rework MaxAttempts+1 (I185/I186), 300s M2 timeout/always-clean relay cleanup (I187), verifier `/tmp` 256m exec + 3072m memory (I184), and all prior fixes; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 183 invariants) |
| R44 P3-only run order `tests/benchmark/m5/run-order-r44-p3only-c.csv` | `458e8aa5d701071bfbcd48912c5814f316dd1549402d0931255cc1bd778fb2a4` |
| R44 runner `scripts/m5/run-measured-r44-p3only.py` | `cc6e400ce8e1a1c130d324144ed8b391e7c52174dbc16612826fa488c87e2404` |
| R44 config renderer `scripts/m5/render_r44_p3only_configs.py` | `c65b1236dd0241e4ac9877be3acf96a4ca388b961d64a7f38f936481d2c31284` |
| R44 package anti-drift test `tests/m5_r44_p3only_package_test.go` | `1cbc3c235c26c686b7c9a06df135e917b511f48baa25962522460efaeb9f5a5c` |
| R43 owner NO-GO decision `docs/en/M5-OWNER-DECISION-R43-P3P5.md` | `95e326b61d5d1ed6ee76cd20c8a27ea7c8b6bea94ee6385e9065ca44d171d80c` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R44 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R44-P3ONLY.md` | `2cc0ac9e3451c1c3739ed418e9600ff9501b2a64ab88bfb68140b5c047ee6b86` |
| R44 arm C configs manifest | `bbddabf006daa179996bede9e79ca9d4294a725e1f3233fb4ada9a571181520e` |
| R44 arm C configs `manifest.sha256` | `ef184f5ad6707e73ff5071f4c6ebf35fa17f1b7fba051bc9a8f8076fa241aecc` |
| P1 arm C config | `6d921503a75df50e4ffedb4fd9a16e51ea58fa116b45e21c8c1d7ed9eec1e460` |
| P2 arm C config | `fdfddf74d9518884e2b66db7723967d8621c04310806505afb13b01e5358c897` |
| P3 arm C config | `4ac174238720fa33eb3aa8d936634073f95b80478f7b785a103f732ad7f870d2` |
| P4 arm C config | `5838ae2e7ab6373e6d64d44f7c29bb1e2b1a963af4087a439a81425acb44e5a7` |
| P5 arm C config | `8ea6c0c98db0953c2a4262bab18de24d8f7fd725bef91d7261613a565d30229d` |
| Host `vibe` | `6350069e41002542b352db48948fce4eb1d5a853aad3c4ae3d6f92efa395742f` |
| Guest controller `vibe-phaseb-linux-arm64` | `a3bed401c65997611b9b7cf7783ec7c03bcf60b86e11e33d33c9d346012f619f` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `597a80444d87dc6aa474508df5e5e84e967a4fefdc5085f3d156e74f1ef72bf9` |
| Public controls output | `99fc31678d5623adf774dad3b64155530627e2c7d38da0ba78a41306b89934f7` |

Evidence root: `~/AIorchestrator/m5-freeze-r44-p3only/20261222T190000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-2a6d932` and
`build-2a6d932`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r44-p3only`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R44
root/state.db do not exist. R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/
R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved and untouched.

## R44 scope relative to frozen R43

1. Owner declined GO for R43 as frozen; R43 was never run. Per owner
   direction, P1/P2/P4 are not repeated in diagnostic trials; P4 already has
   three consecutive successes (R37, R40, R42) and returns only in the final
   C-only 15-slot qualification.
2. R44 runs only P3-R1-C on the unchanged candidate `2a6d932` to validate the
   planner stale-test-scope fix including `cmd/` without repeating P4/P5.
3. P5 requires a structural bounded plan construction change with hermetic
   proof on the P5 saturating case before a P5-only trial; that is a separate
   prospective package after R44.
4. R44 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r44-` run/VM naming,
   4096m VM memory, task-scope repo build/vet/test checks for P3.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r44` (new DB/root; R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run ID | `r44-s01-p3-r1-c` |
| Slots / order | 1 immutable C-only slot P3-R1-C; order file digest `458e8aa5…b2a4` |
| Runner / root | `scripts/m5/run-measured-r44-p3only.py`; root `~/AIorchestrator/m5-measured-r44/20261222T190000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VM `vibe-m5r44-s01`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r44-p3only` manifest `bbddabf0…520e`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R44 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R44 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before the slot; any failure blocks the slot and is
recorded without retry. R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/
R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused.
Release remains NO-GO.
