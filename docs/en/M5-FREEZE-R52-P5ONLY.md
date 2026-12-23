# M5 R52 P5-only freeze record

Status: prospective freeze package prepared on 2026-12-23 (UTC), covered by
R49 standing owner authorization for all frozen iterations/slots through GO
LIVE. R51/R50/R49/R48/R47/R46/R45 P5-only closed FAIL and preserved (never
resumed/reused); R44 P3-only closed PASS and preserved; R43 never run; R42/
R41/R40/R39/R38/R37/R36 closed FAIL; R35 P2-only closed PASS; R34 never run;
R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 closed/preserved; R21/R20/R19
stopped; R18 and historical evidence preserved. Release remains **NO-GO** until
signed C-only qualification >=135/150 and all release gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R52 P5-only protocol body | `7d676c12adfd258bfa7fce49839ff5c20daab43a92358e089aa87cc838de1b3e` |
| M5 R52 P5-only protocol file (EN) | `c9578d989d80a11f733c708e681d141076e4ab260f3333f84f9485b62dd55e4c` |
| Measured code candidate commit | `da0c835d1924477c1030606341c06d99b929180b` (`da0c835`; unchanged R51 candidate: detail prompt scope constraint staying within PRD/expected_files/unrelated endpoints (I190); ADR 0049 gateway exact low reasoning allowlist + DeepSeek low variant config/argv (I191); tasks-only staged outline with canonical PRD requirements, pretty outline within read-tool line limits, bounded concise detail contract (desc <=400, 1..6 criteria each <=160, total <=900), up to two retries per staged stage on contained stream/role rejection, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 proof (I182/I190), and all prior fixes; clean gate GREEN, coverage `80.0%`, floor `79%`, 185 invariants) |
| R52 P5-only run order `tests/benchmark/m5/run-order-r52-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R52 runner `scripts/m5/run-measured-r52-p5only.py` | `5450f36fa4a63f4ecf0b3e70832ce926bbae45ac217e4ab8a5cbae9b85990184` |
| R52 config renderer `scripts/m5/render_r52_p5only_configs.py` | `4464c5fe22ed7f7da1f6ec923db250113f74ac9f73a2feeee1ba3653189aadbc` |
| R52 package anti-drift test `tests/m5_r52_p5only_package_test.go` | `47ef3bcac7661ddd6c05a113f448f6153d3cb834234a7e26d8e811a49601199b` |
| R51 P5-only result `docs/en/M5-R51-P5ONLY-RESULT.md` | `92a488ad2002df5e9cf9e0d74dca3f2b88767985632f2af2f0077c30d6956079` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R52 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R52-P5ONLY.md` | `b50ea170890876b034a131e8d325181dac01e56d58fb491bfd861bee70dd041d` |
| R52 arm C configs manifest | `a264b24bb1e0f8ae11a6f91ccec02b40fba054ad5825fecc57b048d83cdb2890` |
| R52 arm C configs `manifest.sha256` | `41154c49eac5fec309c6a855f020de8beb3532259463d9fa410111fdb31ea966` |
| P1 arm C config | `765a8b0c086ebe4c141e0c6e8f686ddeff80f9839ecb1b3c15c4ca9b0d85e09a` |
| P2 arm C config | `45c6974d7b61ce9ccec7d8675b673f37f55988a34de5ed110a64f2284aab5dad` |
| P3 arm C config | `231e5b8d8cf6a71e1e6fbdd28761b43a46b0ba1e7dd9f797825c441ecb0c6931` |
| P4 arm C config | `9d05c1512b6caa385a1da9488aa05e25bb4eecb0af10c8d61bfbe038f32016ea` |
| P5 arm C config | `79eebf824cebf4590e17aebc2c10c97f5a5351b7d60fc1004fb2115adcaac0bc` |
| Host `vibe` | `42fe1d461fb666cef0778ed7dd1f2978e4d0d984a6e27c23965730bb68a0bef8` |
| Guest controller `vibe-phaseb-linux-arm64` | `5444ca46a901d68819f1f7e6951aa74ee3f12f154a2edcbd7bcd4d0a56b235df` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `bcc1e1103cca9541d6d8ea7ff72e27ddc12f405b0bb87c55123827e774fffff8` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `68217591bb63bc404b53d91781089edf3a918b3d821bbbfb71a748edfe9dd92d` |
| Public controls output | `8723c0216c9a457e491559b55b519507c6ed99b275989301679aa66865e50ab9` |

Evidence root: `~/AIorchestrator/m5-freeze-r52-p5only/20261223T110000Z/`. Clean
clone/build: `clean-da0c835`, `build-da0c835` (unchanged candidate). Configs:
`measured-configs-r52-p5only`. Baselines at `~/AIorchestrator/m5-baselines-20261220`
(I170). Podman machines only stopped default + stopped R12; R52 root/state.db
do not exist. Historical roots remain preserved.

## R52 scope relative to frozen R51

1. R51 validated low reasoning + staged planner (tasks 1-2 approved; task 3
   had one contained unknown attempt then reviewer REWORK on release/idempotency
   and a gate failure on replay-after-release within two productive attempts).
   That is a model implementation mistake within frozen budget, no missing
   protocol feature; R52 runs a fresh slot on unchanged candidate `da0c835`.
2. R52 keeps caps 1.00 USD, max_attempts=2 productive, token caps
   16000000/393216, 2-hour deadline, `r52-` run/VM naming, 4096m VM,
   task-scope repo checks, run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r52` (new DB/root; all prior roots never reused) |
| Run ID | `r52-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r52-p5only.py`; root `~/AIorchestrator/m5-measured-r52/20261223T110000Z`; VM memory 4096m |
| Caps / deadline | 1.00 USD global/per-run; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; 2-hour deadline |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk/4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB; VM `vibe-m5r52-s01` |
| Configs / probe | `measured-configs-r52-p5only` manifest `a264b24b…b2890`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R52 probe v3 both models and live preflight still required before slot;
any failure blocks the slot. R51/R50/R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/
R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/
R20/R19 are not retried or reused. Release remains NO-GO until signed C-only
qualification >=135/150 and all release gates pass.
