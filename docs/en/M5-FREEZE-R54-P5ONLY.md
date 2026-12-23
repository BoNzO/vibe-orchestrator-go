# M5 R54 P5-only freeze record

Status: prospective freeze package prepared on 2026-12-23 (UTC), covered by
R49 standing owner authorization for all frozen iterations/slots through GO
LIVE. R53/R52/R51/R50/R49/R48/R47/R46/R45 P5-only closed FAIL and preserved
(never resumed/reused); R44 P3-only closed PASS and preserved; R43 never run;
R42/R41/R40/R39/R38/R37/R36 closed FAIL; R35 P2-only closed PASS; R34 never
run; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 closed/preserved; R21/
R20/R19 stopped; R18 and historical evidence preserved. Release remains
**NO-GO** until signed C-only qualification >=135/150 and all release gates
pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R54 P5-only protocol body | `13e91eccd5b413133b7df892792bbd1c77de1a5a8811acdc2ae9527831dba2cc` |
| M5 R54 P5-only protocol file (EN) | `915079420957e27b7404a2230d0e73d475516025e84fa6a208837b6523e2b159` |
| Measured code candidate commit | `767469498bdb93203d90e5fdedbe332b8f4d3054` (`7674694`; scoped action-first developer prompt limiting implementation to task description/acceptance within expected files (I192); focused sequential planner tasks with max 4 detail criteria, detail chunks covering requested IDs (extra ignored, missing retried bounded), staged detail scope constraint staying within PRD/expected_files/unrelated endpoints (I190); ADR 0049 gateway exact low reasoning allowlist + DeepSeek low variant config/argv (I191); tasks-only staged outline with canonical PRD requirements, pretty outline within read-tool line limits, bounded concise detail contract (desc <=400, 1..4 criteria each <=160, total <=900), up to two retries per staged stage on contained stream/role rejection, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 proof (I182/I190), and all prior fixes; clean gate GREEN on commit, coverage `80.0%`, floor `79%`, 186 invariants) |
| R54 P5-only run order `tests/benchmark/m5/run-order-r54-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R54 runner `scripts/m5/run-measured-r54-p5only.py` | `d97dd005e3827797dfbe48446181f25ce7f38eec37a757fcd5648bb4da534ad5` |
| R54 config renderer `scripts/m5/render_r54_p5only_configs.py` | `397ea5dc8f8ee84bb756bb04dadece3edf1a320489eca130bffbbc7390cf3893` |
| R54 package anti-drift test `tests/m5_r54_p5only_package_test.go` | `c6b8b386694e8a9341c495bf116bdc79eebe32a18c4e16dfe6806ac885a9f74a` |
| R53 P5-only result `docs/en/M5-R53-P5ONLY-RESULT.md` | `a2e26294364d9d2a04da1a28c2ab17dba69e3dd3dc37915f41a56846c8899844` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R54 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R54-P5ONLY.md` | `dc9c1baeab8bd900b0ae01ad6a4dba0242054a68491d844e54687cddd5c88811` |
| R54 arm C configs manifest | `053251f271393aaea5fec255918eaa15e6a549667ba6c595d7acc28436a08187` |
| R54 arm C configs `manifest.sha256` | `f65e6908a96a1adacf03085fc2981e494f7fc2fbbda3dfaf5362460a3199b3b2` |
| P1 arm C config | `5ea07696f7bf69f4fe7d92b509f98fb7807c4fbf8fb4f16b0c494f6ac3d17fc0` |
| P2 arm C config | `ffe0fae16c1a5ed27c36bce88e4e18028e5b46a48ee1803641da8ac996862cab` |
| P3 arm C config | `e1b6f12a94609106376962ab4797b18a7fb67aa18ba051417b6f5b498afef335` |
| P4 arm C config | `837f0003807f4099bd946ea26c585f11537b7d6f15d807cafa90fceeb3b89ebd` |
| P5 arm C config | `ae22ca735ef3888a6b44e9d02c6fae0e722eb1f162524510bf9131b538717cc8` |
| Host `vibe` | `7cc01a6b7f9bd2c0fd44282747fc783ccc0bb5bd2055c660a10eb8cc4165554d` |
| Guest controller `vibe-phaseb-linux-arm64` | `d56c394a23dd1cfb1a0733b7310aaf4b0703cad749de75fd969d4a812438770a` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `ac1bf78f8a54a1a33c263308f1098b09581d049268daf041cb63f00aeb4cdc67` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `49ae6f5c21855dcf6ee0ac33a5df36ff590f05965247c521adc155a4e8b7bda9` |
| Public controls output | `9107435530e97d75741110b4cd99d1ebdebeed17594e427884f6753f7671ac5d` |

Evidence root: `~/AIorchestrator/m5-freeze-r54-p5only/20261223T150000Z/`. Clean
clone/build: `clean-7674694`, `build-7674694`. Configs:
`measured-configs-r54-p5only`. Baselines at `~/AIorchestrator/m5-baselines-20261220`
(I170). Podman machines only stopped default + stopped R12; R54 root/state.db
do not exist; historical roots preserved.

## R54 scope relative to frozen R53

1. R53 P5 reached 2 approved tasks but task 3 hit contained developer
   reasoning length 8192 on all three attempts with zero edits despite low
   variant. Candidate `7674694` scopes developer prompt to only the task
   description/acceptance within expected files with action-first note (I192),
   prefers focused sequential planner tasks and caps detail criteria at 4
   (I190); superset detail acceptance retained. R54 runs only P5-R1-C on
   `7674694`; no P1/P2/P3/P4 repeat, no A/B; caps 1.00 USD, max_attempts=2
   productive, tokens 16000000/393216, 2-hour deadline, `r54-` naming, 4096m
   VM, task-scope repo checks, run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r54` (new DB/root; all prior roots never reused) |
| Run ID | `r54-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r54-p5only.py`; root `~/AIorchestrator/m5-measured-r54/20261223T150000Z`; VM memory 4096m |
| Caps / deadline | 1.00 USD global/per-run; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; 2-hour deadline |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk/4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB; VM `vibe-m5r54-s01` |
| Configs / probe | `measured-configs-r54-p5only` manifest `053251f2…8187`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R54 probe v3 both models and live preflight still required before slot;
any failure blocks the slot. R53/R52/R51/R50/R49/R48/R47/R46/R45/R44/R43/R42/
R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/
R22/R21/R20/R19 are not retried or reused. Release remains NO-GO until signed
C-only qualification >=135/150 and all release gates pass.
