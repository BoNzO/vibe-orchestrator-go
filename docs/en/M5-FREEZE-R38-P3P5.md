# M5 R38 P3-P5 freeze record (prospective targeted C-only P3–P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R38
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R37 is
closed FAIL and preserved (DB `open`, never resumed); R36 is closed FAIL and
preserved (DB `open`, never resumed); R35 P2-only is closed PASS and preserved
(DB `open`); R34 was never run (owner NO-GO) and remains untouched; R33/R32/
R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after
NO-GO); R22 remains closed and preserved; R21 remains stopped before slot 1,
untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all
historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R38 P3-P5 protocol body (digest line omitted) | `dbfb6463eedf80a3dba17cd11e685412a7d692ae28d0bb62972fc1866146d289` |
| M5 R38 P3-P5 protocol file (EN) | `1a54b64caefbd2b0ade341733e05605cfeb56f05d86f70acd771f93d9ef147b8` |
| Measured code candidate commit | `992a5cbe7635f176e73ae531f037950dae016d80` (`992a5cb`; verifier `/tmp` 256m exec tmpfs (I184); productive attempt budget excluding contained aborted attempts (I185/I186); includes R37-passing fixes: verifier `/tmp` exec + 3072m memory, contained worker bounded rework, task-scope P3–P5 checks I177, contained read-only relay cleanup I183, reverted planner prompt I180, bounded planner retry I182, clean guest REPLAN stop I181, reviewer REPLAN boundary I148, response ceiling I162, run-namespaced repair I177, PRD constraints I179, failure excerpts I175, task-increment review scope I148; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 180 invariants) |
| R38 P3-P5 C-only run order `tests/benchmark/m5/run-order-r38-p3p5-c.csv` | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R38 runner `scripts/m5/run-measured-r38-p3p5.py` | `59e375ef1421e04c06f8f2bf5724421e440c4c78099995a96aec91b9ce6003a7` |
| R38 config renderer `scripts/m5/render_r38_p3p5_configs.py` | `f85a79382087a90112dbb239659970b28033304f210a93af0a16a38b2186cf44` |
| R38 package anti-drift test `tests/m5_r38_p3p5_package_test.go` | `6070a66a4620ebe83fc19ebba4ea4ba7b66531c0c063ef3b018a9eacbd89b7e9` |
| R37 result `docs/en/M5-R37-P3P5-RESULT.md` | `cd3680de8de8bef6e1595b863f918c2b4a01d7eed363a9b74ecaf6af38bea7b8` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R38 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Public PRD checks record `docs/en/M5-PUBLIC-PRD-CHECKS.md` | `794a238063c5a60a4d01c841cfadd773530edd9d6dfcaa1db162c84ad64edea2` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R38-P3P5.md` | `10c4c6029052adf3b1a6a302c4ee496113dfd07b450f36fce3bd88766880ed0d` |
| R38 arm C configs manifest | `2dd58fc2da7298ee180aa241284ae62a8d5ffd2a86fc8690be64395830030796` |
| R38 arm C configs `manifest.sha256` | `d44b9fb0f66649eb8dbe2e86ff1bbbb5aaf83cda19f3c31337b47bd48ba8fa40` |
| P1 arm C config | `6e5b73553263866d4201a191957b637e3f3db9ced41b392ecdf8117e41b735dc` |
| P2 arm C config | `96736d84531c38e66133b95752bca49652303b058e221eb163785eb368cdd969` |
| P3 arm C config | `60583b5d8ed77f8164f145d63ecd9bd47f517167e88155adb00280661bd110b2` |
| P4 arm C config | `838e214421a45be16508b2e22767cb3bffe6b76e1f3f75806f1985fe2e9d84b5` |
| P5 arm C config | `abf03ab4c3cab087c29b55d74a94bed0115d18424177bbffd0e7f917316a88c0` |
| Host `vibe` | `e48b1ce63fe7f085f70d00b45bcdf78fb3f23a551865803679668a28a0380eac` |
| Guest controller `vibe-phaseb-linux-arm64` | `a2e23504b6f57f17229dd17e18e2427c432cdef48b1ddc32c38b3e1959767aca` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `64208fe7aced52f6383b9beab21b794f4549d3afe9bbf12f6232cfa88869afef` |
| Public controls output | `30e84ef2a7741f4205267b4ea8f0ec894906ba01d26275af425bf8af8b1a8f44` |

Evidence root: `~/AIorchestrator/m5-freeze-r38-p3p5/20261222T010000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-992a5cb` and
`build-992a5cb`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r38-p3p5`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R38
root/state.db do not exist. R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/
R25/R24/R23/R22 roots remain preserved and untouched.

## R38 changes relative to frozen R37

1. R37 P4 completed end-to-end (three tasks approved, one real gate rework,
   public p4-go-test green, manifest `9ed18f00…f005`, zero unknown/incidents).
2. R37 P3 failed because verifier `/tmp` 64m tmpfs cannot hold two ~40MB gote
   e2e helper binaries; `992a5cb` enlarges `/tmp` to 256m (I184).
3. R37 P5 task 4 attempt 1 hit DeepSeek 8192 reasoning cap and was contained
   as `unknown`; attempt 2 passed gates but reviewers correctly requested the
   missing balance-equation enforcement, and rework was blocked because the
   contained attempt consumed the productive budget. `992a5cb` makes task
   starts, reviewer rework and CountRunAttempts count only productive
   attempts (I186); total rows remain bounded by the contained requeue guard.
4. R38 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r38-` run/VM naming,
   4096m VM memory, task-scope repo build/vet/test checks for P3–P5.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r38` (new DB/root; R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r38-s01-p3-r1-c`, `r38-s02-p4-r1-c`, `r38-s03-p5-r1-c` |
| Slots / order | 3 immutable C-only slots P3-R1-C, P4-R1-C, P5-R1-C; order file digest `434f6c18…0d42` |
| Runner / root | `scripts/m5/run-measured-r38-p3p5.py`; root `~/AIorchestrator/m5-measured-r38/20261222T010000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VMs `vibe-m5r38-s<NN>`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r38-p3p5` manifest `2dd58fc2…0796`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R38 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R38 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks all slots and is
recorded without retry. R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/
R24/R23/R22/R21/R20/R19 are not retried or reused. Release remains NO-GO.
