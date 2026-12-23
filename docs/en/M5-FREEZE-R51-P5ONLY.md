# M5 R51 P5-only freeze record

Status: prospective freeze package prepared on 2026-12-23 (UTC), covered by
R49 standing owner authorization for all frozen iterations/slots through GO
LIVE. R50/R49/R48/R47/R46/R45 P5-only closed FAIL and preserved (never resumed/
reused); R44 P3-only closed PASS and preserved; R43 never run; R42/R41/R40/
R39/R38/R37/R36 closed FAIL; R35 P2-only closed PASS; R34 never run; R33/R32/
R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 closed/preserved; R21/R20/R19 stopped;
R18 and all historical evidence preserved. Release remains **NO-GO** until
signed C-only qualification >=135/150 and all release gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R51 P5-only protocol body | `56dd33fe5dd8b1954838c38d5864b38b6f29895c8eb9fac35cfd70b4072c48b0` |
| M5 R51 P5-only protocol file (EN) | `a4d497b754f7417b707f189ec084de5413a3c3bcb549f43b73862e2529e69d95` |
| Measured code candidate commit | `da0c835d1924477c1030606341c06d99b929180b` (`da0c835`; detail prompt forbids invented behavior/PRD scope drift and unrelated endpoint changes outside outline expected_files (I190); includes ADR 0049 gateway exact low reasoning allowlist + DeepSeek low variant config/argv (I191), tasks-only staged outline with canonical PRD requirements, pretty outline within read-tool line limits, bounded concise detail contract (desc <=400, 1..6 criteria each <=160, total <=900), up to two retries per staged stage on contained stream/role rejection, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 proof (I182/I190), and all prior fixes (planner stale-test scope incl. `cmd/` I180, reviewer compact JSON/retries I189, reviewer compatibility I188, contained requeue I185/I186, 300s M2 timeout/cleanup I187, verifier `/tmp` 256m/3072m I184, task-scope checks I177); clean gate GREEN on commit, coverage `80.0%`, floor `79%`, 185 invariants) |
| R51 P5-only run order `tests/benchmark/m5/run-order-r51-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R51 runner `scripts/m5/run-measured-r51-p5only.py` | `6d3bf0a7ed736feeede3f8a4d9a9bdeeb25636069baf3b83d9c0c64d356840b6` |
| R51 config renderer `scripts/m5/render_r51_p5only_configs.py` | `127d756f3d2310add0f74131ed1ac82d58ea6f63d635f166ec6b6b2151ac1a60` |
| R51 package anti-drift test `tests/m5_r51_p5only_package_test.go` | `947b91a7962351a32ff1dca24725794019c53a2d4dfcfa482c788d3351ffeb0f` |
| R50 P5-only result `docs/en/M5-R50-P5ONLY-RESULT.md` | `ad0ea2afceec9c59fa04dcf22063353791b3f0ad0c87aecdfd75401e36d76714` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R51 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R51-P5ONLY.md` | `4f3f8615ce68c0d45dfe825d588933a9ff719c7fbebebfd3f72f3f20de451ab9` |
| R51 arm C configs manifest | `c8ab859766c86a17c247c2c8ba20fef31776ad4098f3b5de0f5088923837ad76` |
| R51 arm C configs `manifest.sha256` | `9ccbf47d606fcdb2c4be3c086e1878d0378bf5f1f22b452885c76e8b63561bf2` |
| P1 arm C config | `04f58acaed87eaf103393104ed6f2044440b7681823d4b2896fb1b389ec88fc2` |
| P2 arm C config | `b8b9e253ecbd829021fb18772d975e1d2374e424533471250c1074391d2c8234` |
| P3 arm C config | `1ff74fec0d56d29bbffd9b304a6570d807339fcc553790e97ff3b8a41c100733` |
| P4 arm C config | `ca4305b4f1fc3117a066c8587d25fb0c4e9a99ba6b3f92c1fd831ec3c6c4ea74` |
| P5 arm C config | `8f5e02c30db4acda8460b44be3418e7aa17995ccab9146f4cd3dd5f72487b0c9` |
| Host `vibe` | `42fe1d461fb666cef0778ed7dd1f2978e4d0d984a6e27c23965730bb68a0bef8` |
| Guest controller `vibe-phaseb-linux-arm64` | `5444ca46a901d68819f1f7e6951aa74ee3f12f154a2edcbd7bcd4d0a56b235df` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `bcc1e1103cca9541d6d8ea7ff72e27ddc12f405b0bb87c55123827e774fffff8` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `1c6d4b7f4d30a7101211e82e75a1f8bf9b170e4ad4c5674bb3e9f302c4912075` |
| Public controls output | `b6b6799a2e3b60852960ded13dedf960da65c7f2f1832646bcaed1117de70cd5` |

Evidence root: `~/AIorchestrator/m5-freeze-r51-p5only/20261223T090000Z/`. Clean
clone/build: `clean-da0c835`, `build-da0c835`. Configs:
`measured-configs-r51-p5only`. Baselines unchanged at
`~/AIorchestrator/m5-baselines-20261220` (I170). Podman machines only stopped
default + stopped R12; R51 root/state.db do not exist. Historical roots remain
preserved.

## R51 scope relative to frozen R50

1. R50 validated DeepSeek low reasoning through ADR 0049 and tasks-only staged
   planner: 3/4 tasks approved (task 3 after one gate rework); task 4 failed
   because staged detail asked to add balance fields to existing stock read
   response outside expected_files/mocks scope; reviewer major on stockDTO
   semantics and rework attempt broke test types, blocking task 4.
2. Candidate `da0c835` adds detail prompt constraint: no invented behavior
   beyond PRD, description/criteria only achievable within outline
   expected_files, no required changes to existing unrelated endpoints/
   handlers/response shapes unless PRD explicitly requires; pinned in prompt
   test and I190. All low-reasoning/gateway/staged planner fixes retained.
3. R51 runs only P5-R1-C on candidate `da0c835`; no P1/P2/P3/P4 repeat, no A/B;
   caps 1.00 USD, max_attempts=2 productive, token caps 16000000/393216,
   2-hour deadline, `r51-` run/VM naming, 4096m VM, task-scope repo checks,
   run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r51` (new DB/root; all prior roots never reused) |
| Run ID | `r51-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r51-p5only.py`; root `~/AIorchestrator/m5-measured-r51/20261223T090000Z`; VM memory 4096m |
| Caps / deadline | 1.00 USD global/per-run; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; 2-hour deadline |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk/4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB; VM `vibe-m5r51-s01` |
| Configs / probe | `measured-configs-r51-p5only` manifest `c8ab8597…7ad76`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R51 probe v3 both models and live preflight still required before slot;
any failure blocks the slot. R50/R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/
R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/
R19 are not retried or reused. Release remains NO-GO until signed C-only
qualification >=135/150 and all release gates pass.
