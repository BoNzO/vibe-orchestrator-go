# M5 R49 P5-only freeze record (prospective targeted C-only P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R49
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R48/R47/
R46/R45 P5-only closed FAIL and preserved (never resumed/reused); R44 P3-only
closed PASS and preserved; R43 was never run (owner NO-GO, frozen only);
R42/R41/R40/R39/R38/R37/R36 closed FAIL and preserved (R38 carries 1 preserved
unknown call/incident/pending); R35 P2-only closed PASS and preserved; R34 was
never run (owner NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are
closed and preserved; R22 remains closed and preserved; R21 remains stopped
before slot 1, untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/
R12 and all historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R49 P5-only protocol body (digest line omitted) | `3d70f7f69877d34ab6cf820dfe3f03c2f7c835511b8d81d241eee13aae59e21b` |
| M5 R49 P5-only protocol file (EN) | `bc932a0d4eba2415423095300695c8de8f44caf89307f0c6c869a3dcec1dce14` |
| Measured code candidate commit | `3265d2843b4c805aefb1921bf1c2bf86b309bbff` (`3265d28`; DeepSeek low reasoning variant in generated OpenCode provider config and launcher argv only for deepseek-v4.1-flash (I191); tasks-only staged outline contract with deterministic canonical PRD requirements, pretty-printed outline within read-tool line limits, bounded concise detail contract (description <=400, 1..6 criteria each <=160, total <=900), up to two retries (three attempts) per staged stage on contained stream/role-contract failure, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 saturating-case proof (I182/I190); includes all prior candidate fixes: planner stale-test scope incl. `cmd/` I180, compact review JSON + bounded read-only reviewer retries I189, reviewer/supervisor compatibility rule I188, contained requeue after productive rework MaxAttempts+1 I185/I186, 300s M2 timeout/always-clean relay cleanup I187, verifier `/tmp` 256m exec + 3072m memory I184, and all prior fixes; clean gate GREEN on commit, coverage `80.0%`, floor `79%`, 185 invariants) |
| R49 P5-only run order `tests/benchmark/m5/run-order-r49-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R49 runner `scripts/m5/run-measured-r49-p5only.py` | `30f648158f47f549bcf1c8f8113e2edb55f2c2ddb762c0057faeb15fa51bf441` |
| R49 config renderer `scripts/m5/render_r49_p5only_configs.py` | `ee9a98477d33509a884556263a79a40a885ee8d50e5de898e81bc35660086031` |
| R49 package anti-drift test `tests/m5_r49_p5only_package_test.go` | `3e4e27f8f37cb166fb5ec3cd633473426965059180c74dcce0ce817f8e140cf5` |
| R48 P5-only result `docs/en/M5-R48-P5ONLY-RESULT.md` | `2786fc00ddb1f847feed81ecb338400296a52d6e807e3d281c14498f5e677a79` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R49 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R49-P5ONLY.md` | `9ae456ca60c61cac8e582def4faf05e370992e890594e05c6d97d510cdbf19bf` |
| R49 arm C configs manifest | `d4c90f3fe23acea60ce4eca94c1f1f9ffcfbfe6ce5ae3c99477cc2cf9afc95bf` |
| R49 arm C configs `manifest.sha256` | `d5e7525d4a126f2da0038f8fac02261b06a0693822eb670e2cc877c8ae961193` |
| P1 arm C config | `178f4d741bccafff5ac8809637f4561bb8de06425f33d3dd8fe363b3f9a178fa` |
| P2 arm C config | `c78327fd83b2ae4ee47cf2370f1e9402ade0bb173ac1a8ee9342fd4f39ef349a` |
| P3 arm C config | `37daeca553768990067130d9e79bd33a94f977fa09110ea2241f96468f099449` |
| P4 arm C config | `06990d206c11384247770b7df0fef2ef87ee4e282040d2f19a05bcdda25fab9b` |
| P5 arm C config | `ceaa88a54733608fa6c339318217e0b4ecb5accea28d87d5e084dd88f6d4954c` |
| Host `vibe` | `025215ead19f0f11dcd3fe0c723242766a5032fd8145c59d8389c6e600593e58` |
| Guest controller `vibe-phaseb-linux-arm64` | `fb869f4338494e859797d9f8cccb58d69a671ace4f4d984e78dde916aaf2c58a` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `3f585017e6c1fea4be333d5f72fa8feef5aedcccd6ff8bef347e941b5544e132` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `57ed2db4ef0c28831a7e4e5c2b591c5ab141dc3cd12facd68e3bbea41859079c` |
| Public controls output | `25f87b4390a6952c75f7f5d840243d0a1336349b07382df1c3a2ed04d753f360` |

Evidence root: `~/AIorchestrator/m5-freeze-r49-p5only/20261223T050000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-3265d28` and
`build-3265d28`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r49-p5only`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R49
root/state.db do not exist. R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/
R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain
preserved and untouched.

## R49 scope relative to frozen R48

1. R48 P5-only tasks-only staged planning worked live: outline retry succeeded
   (2733 tokens), two concise detail chunks assembled a valid 4-task plan,
   task 1 approved first attempt; task 2 exhausted three developer attempts
   with contained `finish reason length` (DeepSeek 8192 reasoning tokens,
   zero output) before any action. Zero unknown/incidents/pending, VM torn
   down.
2. Candidate `3265d28` pins low reasoning variant for DeepSeek only in the
   generated OpenCode provider config (`variants.low.reasoningEffort=low`) and
   appends `--variant low` in worker/read-only launcher argv only for that
   model; local OpenCode probe confirmed request body `reasoning_effort:low`;
   config/argv tests pin it (I191). All staged planner fixes remain: tasks-only
   outline with canonical PRD requirements, pretty outline line limits,
   bounded concise detail contract, up to two retries per staged stage on
   contained stream/role rejection, hermetic P5 proof.
3. R49 runs only P5-R1-C on candidate `3265d28`; no P1/P2/P3/P4 repeat, no A/B.
4. R49 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r49-` run/VM naming,
   4096m VM memory, task-scope repository build/vet/test checks for P5 and
   run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r49` (new DB/root; R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run ID | `r49-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order file digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r49-p5only.py`; root `~/AIorchestrator/m5-measured-r49/20261223T050000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static arm C budget `100` requests per intent / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VM `vibe-m5r49-s01`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r49-p5only` manifest `d4c90f3f…95bf`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R49 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R49 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before the slot; any failure blocks the slot and is
recorded without retry. R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/
R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not
retried or reused. Release remains NO-GO.
