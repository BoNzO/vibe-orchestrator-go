# M5 R40 P3-P5 freeze record (prospective targeted C-only P3–P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R40
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R39 is
closed FAIL and preserved (DB `open`, never resumed); R38 is closed FAIL and
preserved (DB `open`, never resumed; 1 unknown call/incident/pending intent
preserved fail-closed); R37/R36 closed FAIL and preserved; R35 P2-only closed
PASS and preserved; R34 was never run (owner NO-GO); R33/R32/R31/R30/R29/R28/
R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after NO-GO); R22
remains closed and preserved; R21 remains stopped before slot 1, untouched;
R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all historical
evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R40 P3-P5 protocol body (digest line omitted) | `2253bb38873694489781abacab90c1ff260da2e2aad9519e597055c8d463d28f` |
| M5 R40 P3-P5 protocol file (EN) | `b0c44684fa93cdd21defd973754725235d32bc8343568182f479e4633a0fdedd` |
| Measured code candidate commit | `db24a688c1f313b06013affff4a1b5d5e894d074` (`db24a68`; compact planner prompt without over-constraining expected-files sentence, reviewer/supervisor compatibility rule (I188), contained requeue after productive rework bounded to MaxAttempts+1 rows (I185/I186), 300s M2 request timeout and always-clean relay cleanup (I187), verifier `/tmp` 256m exec + 3072m memory (I184), productive attempt budget (I186), contained worker bounded rework (I185), task-scope P3–P5 checks (I177), contained read-only relay cleanup (I183), reverted planner paragraph I180, bounded planner retry I182, clean guest REPLAN stop I181, reviewer REPLAN boundary I148, response ceiling I162, run-namespaced repair I177, PRD constraints I179, failure excerpts I175, task-increment review scope I148; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 182 invariants) |
| R40 P3-P5 C-only run order `tests/benchmark/m5/run-order-r40-p3p5-c.csv` | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R40 runner `scripts/m5/run-measured-r40-p3p5.py` | `075ec2dbc8b08951b34f704c1b105447dd6ee61a33c7c78c0025218a637c7558` |
| R40 config renderer `scripts/m5/render_r40_p3p5_configs.py` | `5b9fa0e25d9b905758c8f59068ce7e632ea440b435ff9a002c7a843c23f76d5f` |
| R40 package anti-drift test `tests/m5_r40_p3p5_package_test.go` | `922941840051461fa02dc9f8c50df02b5d5abf72acbc9ac595cca140dc4fc108` |
| R39 result `docs/en/M5-R39-P3P5-RESULT.md` | `767d7cf09432b3ad9d0b60ae2572ccb5d2fa0df6cdc2878f1a43a76ac265820c` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R40 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R40-P3P5.md` | `11ea93ececc698e2530b57e98fb7c4c88f61931b7bd49366e6d03edd959f2ab7` |
| R40 arm C configs manifest | `6e0299f372cc950764d2be5cd85305812e59f4dc5d5794d29b5ce2b4eff4cc80` |
| R40 arm C configs `manifest.sha256` | `2e2575fb5bbd7d7efa284ba0bba0292b84e5b2951dda4da5cf9e98a3dab7928e` |
| P1 arm C config | `af000ede7d9f8ff4778b639cf532eb7fdff62d549f79a43aa22d1763ec6a89ef` |
| P2 arm C config | `2e37897110a985a475ae4cf2f93ad5cca51a41e324e50ad48e83e3bb6d5db3c9` |
| P3 arm C config | `21860a7cd568b62ecba2f74ce8eb285d48149d1b0d77e9b3c8d7bba8cd3aab10c` |
| P4 arm C config | `cabde1467baccbdfe16a2db28f3f0bb42568cbe4406d02539413555a2e27aff8` |
| P5 arm C config | `5efc86407e581cdc01f53eaf2a5d4de973ca6a07fafd6e8cb168bb83d98bb7e1` |
| Host `vibe` | `c7ed40d417c8472cd5a34fad4cb5c19e5e99b535ef136c30c35540ff233894f6` |
| Guest controller `vibe-phaseb-linux-arm64` | `3ecb69852fc596876a0f18ebc3c3183980259ec19516834a80e2ae272bb3e6b9` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `91d7bfd658520ce0b0767f2010bcb418aed3405ca3daed6989841e6eef5b7c64` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `b1d36a85743ffbb23083a1543c48e832147aa4a12227934d7a38212ff785e90c` |
| Public controls output | `747b68b9aa7212911b199502cc05137374a68c40850f809afae1a8d68183096e` |

Evidence root: `~/AIorchestrator/m5-freeze-r40-p3p5/20261222T120000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-db24a68` and
`build-db24a68`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r40-p3p5`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R40
root/state.db do not exist. R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/
R27/R26/R25/R24/R23/R22 roots remain preserved and untouched.

## R40 changes relative to frozen R39

1. R39 P5 planner hit 8192 output tokens on both attempts after the R39-added
   expected-files sentence; `db24a68` removes that planner sentence while
   keeping canonical expected-files/no-cross-task-placeholder rules and the
   reviewer/supervisor compatibility rule against breaking existing tests
   outside task files (I188).
2. R39 P4 task1 attempt2 was contained after one productive attempt and
   blocked because contained requeue used N<MaxAttempts; `db24a68` requeues
   while MaxAttempts>1 && N<=MaxAttempts bounded to MaxAttempts+1 rows, with
   matching requeued/blocked sentinel in executeOfflineTask (I185/I186).
3. R39 P3 failed before planning at the provider usage preflight refusal
   (`ProbeUsage` not Ready; zero calls/unknown/incident) — transient external
   usage-meter refusal, preserved fail-closed.
4. R40 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r40-` run/VM naming,
   4096m VM memory, task-scope repo build/vet/test checks for P3–P5.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r40` (new DB/root; R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r40-s01-p3-r1-c`, `r40-s02-p4-r1-c`, `r40-s03-p5-r1-c` |
| Slots / order | 3 immutable C-only slots P3-R1-C, P4-R1-C, P5-R1-C; order file digest `434f6c18…0d42` |
| Runner / root | `scripts/m5/run-measured-r40-p3p5.py`; root `~/AIorchestrator/m5-measured-r40/20261222T120000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VMs `vibe-m5r40-s<NN>`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r40-p3p5` manifest `6e0299f3…cc80`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R40 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R40 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks all slots and is
recorded without retry. R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/
R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused. Release remains
NO-GO.
