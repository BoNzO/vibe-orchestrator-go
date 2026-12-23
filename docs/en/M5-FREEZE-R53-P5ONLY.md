# M5 R53 P5-only freeze record

Status: prospective freeze package prepared on 2026-12-23 (UTC), covered by
R49 standing owner authorization for all frozen iterations/slots through GO
LIVE. R52/R51/R50/R49/R48/R47/R46/R45 P5-only closed FAIL and preserved (never
resumed/reused); R44 P3-only closed PASS and preserved; R43 never run; R42/R41/
R40/R39/R38/R37/R36 closed FAIL; R35 P2-only closed PASS; R34 never run; R33/
R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 closed/preserved; R21/R20/R19
stopped; R18 and historical evidence preserved. Release remains **NO-GO** until
signed C-only qualification >=135/150 and all release gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R53 P5-only protocol body | `53d36a046b88104d029cc97e59a63666f64a0668b059e9c2d27fab7c09137e87` |
| M5 R53 P5-only protocol file (EN) | `0436aadb825f2a2748f101270bf4f9aea9832f9a8b16e0d6f693bc55392084ae` |
| Measured code candidate commit | `94fcd79f875a9ee5f97c73bbd5962de8e62eba94` (`94fcd79`; detail chunks accepted when covering every requested ID, extra well-formed details ignored and only requested IDs merged, missing requested IDs retried bounded (I190); staged detail prompt forbids invented behavior/PRD scope drift and unrelated endpoint changes outside expected_files (I190); ADR 0049 gateway exact low reasoning allowlist + DeepSeek low variant config/argv (I191); tasks-only staged outline with canonical PRD requirements, pretty outline within read-tool line limits, bounded concise detail contract (desc <=400, 1..6 criteria each <=160, total <=900), up to two retries per staged stage on contained stream/role rejection, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 proof (I182/I190), and all prior fixes; clean gate GREEN on commit, coverage `80.0%`, floor `79%`, 185 invariants) |
| R53 P5-only run order `tests/benchmark/m5/run-order-r53-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R53 runner `scripts/m5/run-measured-r53-p5only.py` | `c5806334682ea4393ac1d9132a752ecab0fee3cf46d1b59a33c96d7afe563379` |
| R53 config renderer `scripts/m5/render_r53_p5only_configs.py` | `78cabca2309714c02b8050a2a2c1f019aeaa3c0fc82979379c4a412ff9976640` |
| R53 package anti-drift test `tests/m5_r53_p5only_package_test.go` | `286fcc1261ad974e0c09d20d3ce76ad6546d4c243113ebbebbcbba795fa0fa16` |
| R52 P5-only result `docs/en/M5-R52-P5ONLY-RESULT.md` | `8d5715bff3ff8c74009a5980be76ff47f7f4d7dcff508ca5ebb0afc3123fde4e` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R53 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R53-P5ONLY.md` | `396022dafd15a44ce938602950595f39a9019a81f27949c94fd105c40e95ffe9` |
| R53 arm C configs manifest | `e13f0c7cdf5e682e2022c44beb883b5dc10df67a5d06bd8af6eda30d237eda6` |
| R53 arm C configs `manifest.sha256` | `b4cc494b80e376de25c698667ac16a63a405a3ef44890f0272235b53595d6b68` |
| P1 arm C config | `bf1b8fe34940f3e0598498f70b26583608ab15b918cf782fbd181cc64732ce42` |
| P2 arm C config | `8b8dbae6f71864f2bb1a2e8c20bf91a17db0a1223be48ed1ac5238f9fc65bed0` |
| P3 arm C config | `923d9eeb3c891eba7eb090689db9bbec86eef3b22ba288dd1d6123ddb2bca1a0` |
| P4 arm C config | `1329acec195337b61b89aba3b78db4e8575d81fbfae31f6df7d98426d7b439a2` |
| P5 arm C config | `afc7fb7c50903ca59665c19fc71b4476dc7769dc49fca0f27bc1e674bf374cd3` |
| Host `vibe` | `222644cad812f086d3f7a98d14ec0d99e489daf8fc2f0eba163900f75ac8c0dd` |
| Guest controller `vibe-phaseb-linux-arm64` | `0bd008d7977440ee299abb5f28d8d4a69ba9b2a69b1b5d081f4f1afbe9c396c6` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `bcc1e1103cca9541d6d8ea7ff72e27ddc12f405b0bb87c55123827e774fffff8` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `e3e797b8e9ef34bba61218fc41810f83148cfe92947bc16c5f6c1d5641e4245d` |
| Public controls output | `ebfe806829003aa1bc0c9c329526131e41b3123b6db15fd744d6b46e0b028fcd` |

Evidence root: `~/AIorchestrator/m5-freeze-r53-p5only/20261223T130000Z/`. Clean
clone/build: `clean-94fcd79`, `build-94fcd79`. Configs: `measured-configs-r53-p5only`. Baselines at
`~/AIorchestrator/m5-baselines-20261220` (I170). Podman machines only stopped
default + stopped R12; R53 root/state.db do not exist; historical roots
preserved.

## R53 scope relative to frozen R52

1. R52 failed in planning when the first detail chunk returned valid T1/T2/T3
   while T1/T2 were requested and exact-ID equality rejected it. Candidate
   `94fcd79` accepts chunks covering every requested ID, ignores extra
   well-formed details, merges only requested IDs and retries bounded when a
   requested ID is missing; new superset subtest and I190 pin it.
2. R53 runs only P5-R1-C on candidate `94fcd79`; no P1/P2/P3/P4 repeat, no A/B;
   caps 1.00 USD, max_attempts=2 productive, token caps 16000000/393216,
   2-hour deadline, `r53-` run/VM naming, 4096m VM, task-scope repo checks,
   run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r53` (new DB/root; all prior roots never reused) |
| Run ID | `r53-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r53-p5only.py`; root `~/AIorchestrator/m5-measured-r53/20261223T130000Z`; VM memory 4096m |
| Caps / deadline | 1.00 USD global/per-run; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; 2-hour deadline |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk/4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB; VM `vibe-m5r53-s01` |
| Configs / probe | `measured-configs-r53-p5only` manifest `e13f0c7c…da6e`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R53 probe v3 both models and live preflight still required before slot;
any failure blocks the slot. R52/R51/R50/R49/R48/R47/R46/R45/R44/R43/R42/R41/
R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/
R21/R20/R19 are not retried or reused. Release remains NO-GO until signed
C-only qualification >=135/150 and all release gates pass.
