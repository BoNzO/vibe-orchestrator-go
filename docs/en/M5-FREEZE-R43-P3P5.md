# M5 R43 P3-P5 freeze record (prospective targeted C-only P3–P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R43
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R42 is
closed FAIL and preserved (DB `open`, never resumed); R41/R40/R39/R38/R37/R36
closed FAIL and preserved (R38 carries 1 preserved unknown call/incident/
pending); R35 P2-only closed PASS and preserved; R34 was never run (owner
NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved
(R27 unrun after NO-GO); R22 remains closed and preserved; R21 remains stopped
before slot 1, untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/R12
and all historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R43 P3-P5 protocol body (digest line omitted) | `e68ef2a8d7e16e9674181b05d68eb08597cb31cc60577bdd11772ff37bdef43b` |
| M5 R43 P3-P5 protocol file (EN) | `a24da243af19314b1d3bc2a1a71b0bc5ad8cbb4b064da5b1019bfbf8afc39334` |
| Measured code candidate commit | `2a6d932f665d805270506f83205909bf4ec49741` (`2a6d932`; planner stale-test scope including `cmd/` and concise task-local criteria (I180), compact-output note on bounded planner retries (I182), compact review JSON + bounded read-only reviewer retries (I189), reviewer compatibility rule (I188), contained requeue after productive rework MaxAttempts+1 (I185/I186), 300s M2 timeout/always-clean relay cleanup (I187), verifier `/tmp` 256m exec + 3072m memory (I184), and all prior fixes; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 183 invariants) |
| R43 P3-P5 C-only run order `tests/benchmark/m5/run-order-r43-p3p5-c.csv` | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R43 runner `scripts/m5/run-measured-r43-p3p5.py` | `bdb0fcdd4c067e33c17e3cef1f187dfa2616c1bce90c65a971e53eba2f29a4b5` |
| R43 config renderer `scripts/m5/render_r43_p3p5_configs.py` | `107a8bad489a049797edfc3aeb7f3ec447e2bca041f64e871c9998fcae53d7d6` |
| R43 package anti-drift test `tests/m5_r43_p3p5_package_test.go` | `0e2a5efe2744e36179362f6a248b75cff2a62f4e470fcde2f4ed3382a6eb8bfb` |
| R42 result `docs/en/M5-R42-P3P5-RESULT.md` | `dd75cf90b8f4a6b3a54ced118fcabc33645ccade640da8f1980d37bcf9337339` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R43 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R43-P3P5.md` | `590ca38a977bf239a6bf98395bb8dbdf7776de02b601b98d57372a5b3189451f` |
| R43 arm C configs manifest | `09119849d866395ffcfafc48f077f545d5766bb1b7ee59b7ac37009f2fe4d709` |
| R43 arm C configs `manifest.sha256` | `8e45a1cbf933b901ec21183fb3f7a664ffb1b86df5c28e12e39882b9efc21897` |
| P1 arm C config | `5450589f3fd656ac37d0461bcb21824307fb9aa9f4a0df6a7e2a8793eaa4d15e` |
| P2 arm C config | `098a8b792a6d6fe889fac0ae66b303a7678e60ad4e742443b38b3bd784061ebe` |
| P3 arm C config | `f8fbf4f56b4a26e2d54cf026377e9cd80f7ffe43547bf068a3805b13a9fbc974` |
| P4 arm C config | `09e7241e806b0ec556c8d39aef8e80c2fb3db263323ced311788bf41649377c3` |
| P5 arm C config | `b814a14472e63c9c7d0bace99c3fc8e351eaf201e06a99da236a7e1381e73c6e` |
| Host `vibe` | `6350069e41002542b352db48948fce4eb1d5a853aad3c4ae3d6f92efa395742f` |
| Guest controller `vibe-phaseb-linux-arm64` | `a3bed401c65997611b9b7cf7783ec7c03bcf60b86e11e33d33c9d346012f619f` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `dd82310ec1bb28e832ab8a1560b77b0539bd9deb8eb0ded761d57abac00ee5e8` |
| Public controls output | `0b794d29aaf53156ceb2a0a22e42dcd29e1d4bc61fbc1672187fa69afcb00dcb` |

Evidence root: `~/AIorchestrator/m5-freeze-r43-p3p5/20261222T170000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-2a6d932` and
`build-2a6d932`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r43-p3p5`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R43
root/state.db do not exist. R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/
R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved and untouched.

## R43 changes relative to frozen R42

1. R42 P4 completed end-to-end third consecutive P3–P5 trial; reviewer retry
   and compact JSON worked.
2. R42 P3 task 2 still hit existing `cmd/gote TestBinaryE2E` because planner
   omitted `cmd/gote/main_test.go`; `2a6d932` explicitly includes stale
   existing tests also under `cmd/` and concisely states task-local file
   ownership (I180).
3. R42 P5 planner hit 8192 tokens on all three attempts; `2a6d932` adds an
   explicit compact-output retry note on planner retries (fewest tasks, short
   descriptions/criteria, only necessary expected_files) while keeping retries
   bounded to two (three total attempts, I182).
4. R43 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r43-` run/VM naming,
   4096m VM memory, task-scope repo build/vet/test checks for P3–P5.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r43` (new DB/root; R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r43-s01-p3-r1-c`, `r43-s02-p4-r1-c`, `r43-s03-p5-r1-c` |
| Slots / order | 3 immutable C-only slots P3-R1-C, P4-R1-C, P5-R1-C; order file digest `434f6c18…0d42` |
| Runner / root | `scripts/m5/run-measured-r43-p3p5.py`; root `~/AIorchestrator/m5-measured-r43/20261222T170000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VMs `vibe-m5r43-s<NN>`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r43-p3p5` manifest `09119849…d709`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R43 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R43 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks all slots and is
recorded without retry. R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/
R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused. Release
remains NO-GO.
