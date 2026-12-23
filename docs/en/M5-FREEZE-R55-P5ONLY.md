# M5 R55 P5-only freeze record

Status: prospective freeze package prepared on 2026-12-23 (UTC), covered by
R49 standing owner authorization for all frozen iterations/slots through GO
LIVE. R54/R53/R52/R51/R50/R49/R48/R47/R46/R45 P5-only closed FAIL and preserved
(never resumed/reused); R44 P3-only closed PASS and preserved; R43 never run;
R42/R41/R40/R39/R38/R37/R36 closed FAIL; R35 P2-only closed PASS; R34 never
run; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 closed/preserved; R21/
R20/R19 stopped; R18/historical evidence preserved. Release remains **NO-GO**
until signed C-only qualification >=135/150 and all release gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R55 P5-only protocol body | `5b0720a22555c9b3c74edb81db05de9a3741f8ca75e78725063ad394eb61463c` |
| M5 R55 P5-only protocol file (EN) | `154813d60fb596c8316f6a8b1942c87a68884b502ad9dd8006e94ac3d45435bb` |
| Measured code candidate commit | `20c31c21230977556cca2c23a5fc52b963f6d0dc` (`20c31c2`; planner requires coherent implementation tasks including their own self-contained tests in expected_files and forbids standalone test-only tasks (I190); scoped action-first developer prompt limiting implementation to task description/acceptance within expected files (I192); focused sequential tasks with max 4 detail criteria and superset detail acceptance (I190); staged detail scope constraint; ADR 0049 gateway exact low reasoning allowlist + DeepSeek low variant config/argv (I191); tasks-only staged outline with canonical PRD requirements, pretty outline within read-tool line limits, bounded concise detail contract (desc <=400, 1..4 criteria each <=160, total <=900), up to two retries per staged stage on contained stream/role rejection, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 proof (I182/I190), and all prior fixes; clean gate GREEN on commit, coverage `80.0%`, floor `79%`, 186 invariants) |
| R55 P5-only run order `tests/benchmark/m5/run-order-r55-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R55 runner `scripts/m5/run-measured-r55-p5only.py` | `8fac392a0babbc743093a24d48a8f8389c987c6ad2883839f6ef32c059d2f244` |
| R55 config renderer `scripts/m5/render_r55_p5only_configs.py` | `4d7a12a2b3734ba66b9ba1673bdd440c3513a8845353a4f847b7efcbc14f4d06` |
| R55 package anti-drift test `tests/m5_r55_p5only_package_test.go` | `19f8b0a1cf865fe56a1826f480742088e3ada65935708ba5c58bb72a005c2b34` |
| R54 P5-only result `docs/en/M5-R54-P5ONLY-RESULT.md` | `e6f38c68016d4bba0c3f2fb123dbdd342f04b90a5ae47055cdf48048c7c63d76` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R55 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R55-P5ONLY.md` | `57fb1daa4196dd35d6148212d05b9d0f5f73dbe2889111734a73d857fa86a87c` |
| R55 arm C configs manifest | `69fad67485678f5942faeb54783abcb6c6f9df4999c87128f5e572e81dbaa782` |
| R55 arm C configs `manifest.sha256` | `2787896f83757a9c22bbd203bfba84a9ec167facb21febbfb2fb2929af4fcaf6` |
| P1 arm C config | `800f63e6348feea313c1e26fbae4d5bbdd951b36c03d9b9238e585f8d8b4dec2` |
| P2 arm C config | `a1bd09e92b7b1e1734c23d8211da0b14c2ebe524687f6779383f992f121770cc` |
| P3 arm C config | `0533f5b55a77d58c54fea4ba66faaf474fd746df3eb39dd5a1c10395d39db686` |
| P4 arm C config | `f92823f953d7bcced4f608961856dc82bceda1533f541eb8d9cf05a0518598ca` |
| P5 arm C config | `2afda7fa922e13b9814d184285122dd1fe72367fbc6bae363e0838590e103010` |
| Host `vibe` | `0550d231729b00d7ca2fa0992b2db006cca4b68a05d3088f708d7697a632103c` |
| Guest controller `vibe-phaseb-linux-arm64` | `5ed05ddaf5e8a5c3fb68862b558aa6dfac8d6ccf7bf508aa8b39caf56ebc538e` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `ac1bf78f8a54a1a33c263308f1098b09581d049268daf041cb63f00aeb4cdc67` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `aefa5b2b4a174164bfcbd105344e8d164b3cf0919793c43be3faf67b4dc5ab45` |
| Public controls output | `4ce89846966994ce24128ea115749719695858c6d6ddcb8af1559454f506c02a` |

Evidence root: `~/AIorchestrator/m5-freeze-r55-p5only/20261223T170000Z/`. Clean
clone/build: `clean-20c31c2`, `build-20c31c2`. Configs:
`measured-configs-r55-p5only`. Baselines at `~/AIorchestrator/m5-baselines-20261220`
(I170). Podman only stopped default + stopped R12; R55 root/state.db absent;
historical roots preserved. Old regenerable clean clones/builds and caches were
cleared to restore host free space above 80 GiB.

## R55 scope relative to frozen R54

1. R54 P5 reached tasks 1-3 approved but task 4 was a standalone test-only task
   whose test assumed stock_reservations existed without creating schema; both
   attempts failed no such table. Candidate `20c31c2` requires coherent
   implementation tasks including self-contained tests in expected_files and
   forbids standalone test-only tasks (I190). R55 runs only P5-R1-C on
   `20c31c2`; caps 1.00 USD, max_attempts=2 productive, tokens 16000000/393216,
   2-hour deadline, `r55-` naming, 4096m VM, task-scope repo checks, run-scope
   `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r55` (new DB/root; all prior roots never reused) |
| Run ID | `r55-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r55-p5only.py`; root `~/AIorchestrator/m5-measured-r55/20261223T170000Z`; VM memory 4096m |
| Caps / deadline | 1.00 USD global/per-run; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; 2-hour deadline |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk/4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB; VM `vibe-m5r55-s01` |
| Configs / probe | `measured-configs-r55-p5only` manifest `69fad674…aa782`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R55 probe v3 both models and live preflight still required before slot;
any failure blocks the slot. R54/R53/R52/R51/R50/R49/R48/R47/R46/R45/R44/R43/
R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/
R23/R22/R21/R20/R19 are not retried or reused. Release remains NO-GO until
signed C-only qualification >=135/150 and all release gates pass.
