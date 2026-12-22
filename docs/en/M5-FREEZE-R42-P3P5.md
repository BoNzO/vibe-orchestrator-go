# M5 R42 P3-P5 freeze record (prospective targeted C-only P3–P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R42
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R41 is
closed FAIL and preserved (DB `open`, never resumed); R40/R39/R38/R37/R36
closed FAIL and preserved (R38 carries 1 preserved unknown call/incident/
pending); R35 P2-only closed PASS and preserved; R34 was never run (owner
NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved
(R27 unrun after NO-GO); R22 remains closed and preserved; R21 remains stopped
before slot 1, untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/R12
and all historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R42 P3-P5 protocol body (digest line omitted) | `2ce83872f13fa84d72a26392c44f3d8c5da9b8ecdf06d3b60b7289f6c7f577e4` |
| M5 R42 P3-P5 protocol file (EN) | `aa9c4e488118dbefed15bc832a3c3b90d40af12fde42c9bf39a5471bafa6c5f5` |
| Measured code candidate commit | `dc7b8a139c5b5a20076f8671f81739e6a00a158b` (`dc7b8a1`; planner stale-test expected_files scope + task-local criteria + compact prompt (I180), bounded planner retries up to two (I182), compact review JSON + bounded read-only reviewer retries up to two (I189), reviewer/supervisor compatibility rule (I188), contained requeue after productive rework MaxAttempts+1 (I185/I186), 300s M2 timeout/always-clean relay cleanup (I187), verifier `/tmp` 256m exec + 3072m memory (I184), and all prior fixes; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 183 invariants) |
| R42 P3-P5 C-only run order `tests/benchmark/m5/run-order-r42-p3p5-c.csv` | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R42 runner `scripts/m5/run-measured-r42-p3p5.py` | `3188406508686cbdf53dce9042d5e7ced2fcbf62c427f26c9916caa4207c2238` |
| R42 config renderer `scripts/m5/render_r42_p3p5_configs.py` | `f16910b3309fb20f4bef8e3f9c1bd975e6a0c55faa3a20390e3d6562f841391a` |
| R42 package anti-drift test `tests/m5_r42_p3p5_package_test.go` | `165ac5b21dc92e21571e75825fbeb224372d1d2e942d6c453e5e80b3e7f5d846` |
| R41 result `docs/en/M5-R41-P3P5-RESULT.md` | `87987dc8ea60420ef5af2a72cd6f3f625177366d406179200d3634bbcb5ab201` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R42 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R42-P3P5.md` | `b327d20413d60b26336f8fc502a5594a15d37804878731dbb6a7b83a1210c40a` |
| R42 arm C configs manifest | `820a4582c823f231eb24c3c50243c3a9db62a3ea3252676ad977062457c47376` |
| R42 arm C configs `manifest.sha256` | `9b96cb20afbda270b59fab710ffcf1d20852dd28754e340578d743ce7650ab69` |
| P1 arm C config | `2fa65c669c141d1e4ac4adb64b85070d03bd6ab097f90374d975746ad6be2a18` |
| P2 arm C config | `0b8a800047ea4883391cb687dff13b2a408288442799b9178fd7c1cb661e1a20` |
| P3 arm C config | `b0d82c9aed3ce2e228316eba76f4577c35e41ca3523d297831a54065b4188bf3` |
| P4 arm C config | `3c3d31b22ae93d6ada424700d7479461d4f0ab8e855655fabd7af3d254c953f3` |
| P5 arm C config | `9cd29383b9ea5d1cba250101dba09540591368c31e8ab67919395ed1ea741f36` |
| Host `vibe` | `1081cc6bb49a3aaab6bc8304a676d9a1adc0a8a316c4e87822d49306429eb22a` |
| Guest controller `vibe-phaseb-linux-arm64` | `54fff23a7fe52f9721bfc7dbb4d068f9b377e52e519b6c588c902fa9fd948402` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `cf12a8cd21e310131115670ae6b5f76e78f493f80443883164f46e23e6c59aa3` |
| Public controls output | `84043f05fbf320784451c30455b12aefd3aaf1d15f31511f956db5eeaecc7aef` |

Evidence root: `~/AIorchestrator/m5-freeze-r42-p3p5/20261222T150000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-dc7b8a1` and
`build-dc7b8a1`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r42-p3p5`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R42
root/state.db do not exist. R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/
R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved and untouched.

## R42 changes relative to frozen R41

1. R41 P3 task 1 changed reindex output but planner omitted existing
   `cmd/gote/main_test.go` (`TestBinaryE2E`) from expected_files; `dc7b8a1`
   explicitly requires expected_files to include existing test files whose
   assertions on changed output or counters become stale (I180).
2. R41 P4 reviewer hit the read-only 8192 output-token cap and blocked task 1
   after a valid in-scope REWORK; `dc7b8a1` asks reviewer/supervisor for
   compact JSON and retries read-only reviewer/supervisor runs on contained
   `invalid event stream` up to two times (three total) without consuming task
   attempts (I189).
3. R41 P5 planner hit 8192 tokens on all three attempts; R42 keeps compact
   plan guidance and bounded retries (I180/I182).
4. R42 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r42-` run/VM naming,
   4096m VM memory, task-scope repo build/vet/test checks for P3–P5.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r42` (new DB/root; R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r42-s01-p3-r1-c`, `r42-s02-p4-r1-c`, `r42-s03-p5-r1-c` |
| Slots / order | 3 immutable C-only slots P3-R1-C, P4-R1-C, P5-R1-C; order file digest `434f6c18…0d42` |
| Runner / root | `scripts/m5/run-measured-r42-p3p5.py`; root `~/AIorchestrator/m5-measured-r42/20261222T150000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VMs `vibe-m5r42-s<NN>`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r42-p3p5` manifest `820a4582…7376`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R42 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R42 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks all slots and is
recorded without retry. R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/
R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused. Release
remains NO-GO.
