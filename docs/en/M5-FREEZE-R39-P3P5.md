# M5 R39 P3-P5 freeze record (prospective targeted C-only P3–P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R39
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R38 is
closed FAIL and preserved (DB `open`, never resumed; 1 unknown call/incident/
pending intent preserved fail-closed); R37/R36 closed FAIL and preserved; R35
P2-only closed PASS and preserved; R34 was never run (owner NO-GO); R33/R32/
R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after
NO-GO); R22 remains closed and preserved; R21 remains stopped before slot 1,
untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all
historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R39 P3-P5 protocol body (digest line omitted) | `53d7207e7af434a49532c6c60931a0ae3eb2ff9dd8a8aac2331ebd099f8d5960` |
| M5 R39 P3-P5 protocol file (EN) | `d3ec701dd993f865497da015757411ad76e51ef36e84c2b68d9f43d168723105` |
| Measured code candidate commit | `07ffa4deec7a2744aea59c3332bf6c70ce1736c7` (`07ffa4d`; 300s real-provider request timeout and always-clean relay stop/remove in contained cleanup returning joined revoke error fail-closed (I187); planner expected-files stale-test inclusion and reviewer/supervisor no-blocking-REWORK-beyond-compatible-existing-tests (I188); includes all R38-passing fixes: verifier `/tmp` 256m exec + 3072m memory, productive attempt budget I186, contained worker bounded rework I185, task-scope P3–P5 checks I177, contained read-only relay cleanup I183, reverted planner prompt I180, bounded planner retry I182, clean guest REPLAN stop I181, reviewer REPLAN boundary I148, response ceiling I162, run-namespaced repair I177, PRD constraints I179, failure excerpts I175, task-increment review scope I148; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 182 invariants) |
| R39 P3-P5 C-only run order `tests/benchmark/m5/run-order-r39-p3p5-c.csv` | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R39 runner `scripts/m5/run-measured-r39-p3p5.py` | `52537161ecf1c0a5133d4b9162eb5a2c143e979a1cd94e62f4add0b17eb7abbc` |
| R39 config renderer `scripts/m5/render_r39_p3p5_configs.py` | `12f36606994566a191ff1dde6147d2f399e78eb80cb6aec090081843c21baa8f` |
| R39 package anti-drift test `tests/m5_r39_p3p5_package_test.go` | `c6940bb01e08c8fbb5e4868c3e358308e5e82de1dd93dc0c857afd3c14eae9c3` |
| R38 result `docs/en/M5-R38-P3P5-RESULT.md` | `4819771ca78b3b5e6e97fc052d36f4f938228fdb0803a9149d4f15c76fc9298b` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R39 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R39-P3P5.md` | `7cda9102104cd7922e2737c15614dfd495ce1193ef5cf07513b954d3c2887c65` |
| R39 arm C configs manifest | `e44f832298dc70b405e2c126ccda66364c432784b0ed1d6821cc5fc4a6ecd472` |
| R39 arm C configs `manifest.sha256` | `bacad164b57bf0d1b09fdfb0d69ee9d082f3874be5ce09ec273f0366532621ca` |
| P1 arm C config | `943764bed57c86bf647686d283a17df270fd6a0f0f11e2ec11664c95718ecccf` |
| P2 arm C config | `df2afb28adc6568b5d5ceab90987ee52912c955d2c8c5215b62b588bf1586837` |
| P3 arm C config | `a2ec6ef04430108b7c534f47a3d47390b2e541bb8815b77ce327b1d58ccaa9c2` |
| P4 arm C config | `3c32fb0331ac87d93f9cfaeebe8b273db59e88e823b33596d328f3bfffc173d4` |
| P5 arm C config | `c3ae8045091ef2fc8db08e4f64bbb14f9f7a8e2d043c94f756aeb261b3b4f7dc` |
| Host `vibe` | `4e80c5e50af786ad31eacfabbd9b8d483b9a2354117a137a64c9159f979583c1` |
| Guest controller `vibe-phaseb-linux-arm64` | `1f67263f6b931af1d7ccccba919aceeef17ba19139e31a899d68951e5ee8de79` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `5f97402d4b0ee4520dad1109c3ba0298d9d321d00545a187cfe7d82bffa80a89` |
| Public controls output | `b6df0ad52298575f0f1ce73a97435ca07921a55c8372ee032bc7ad1c324371fe` |

Evidence root: `~/AIorchestrator/m5-freeze-r39-p3p5/20261222T110000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-07ffa4d` and
`build-07ffa4d`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r39-p3p5`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R39
root/state.db do not exist. R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/
R26/R25/R24/R23/R22 roots remain preserved and untouched.

## R39 changes relative to frozen R38

1. R38 P3 reached task 2; task 1 and task 2 attempt 1 passed task gates and
   gote e2e now passed (256m `/tmp` fixed ENOSPC). Task 2 reviewers requested
   deleting a counter heuristic whose fix broke existing `cmd/gote TestBinaryE2E`
   outside task files; `07ffa4d` requires planner expected_files to include
   existing tests whose assertions on changed CLI or JSON output become stale
   and forbids reviewer/supervisor blocking REWORK incompatible with existing
   tests outside task files (I188).
2. R38 P4 planning retry succeeded and plan was approved, then M2 gateway
   stream timeout at 90s during a slow DeepSeek response produced unknown
   cost/incident; revoke uncertainty skipped relay cleanup leaving an unknown
   container and the runner stopped closed with P5 pending. `07ffa4d` raises
   real-provider request timeout cap to 300s and always stops/removes relay in
   contained cleanup while returning joined revoke error fail-closed (I187).
3. R39 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r39-` run/VM naming,
   4096m VM memory, task-scope repo build/vet/test checks for P3–P5.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r39` (new DB/root; R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r39-s01-p3-r1-c`, `r39-s02-p4-r1-c`, `r39-s03-p5-r1-c` |
| Slots / order | 3 immutable C-only slots P3-R1-C, P4-R1-C, P5-R1-C; order file digest `434f6c18…0d42` |
| Runner / root | `scripts/m5/run-measured-r39-p3p5.py`; root `~/AIorchestrator/m5-measured-r39/20261222T110000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VMs `vibe-m5r39-s<NN>`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r39-p3p5` manifest `e44f8322…d472`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R39 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R39 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks all slots and is
recorded without retry. R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/
R25/R24/R23/R22/R21/R20/R19 are not retried or reused. Release remains NO-GO.
