# M5 R57 P5-only freeze record

Status: prospective freeze package prepared on 2026-12-23 (UTC), covered by
R49 standing owner authorization for all frozen iterations/slots through GO
LIVE. R56 final qualification stopped at slot 2 (FAIL and preserved); R55 P5
PASS diagnostic; R54/R53/R52/R51/R50/R49/R48/R47/R46/R45 P5-only closed FAIL
and preserved (never resumed/reused); R44 P3-only closed PASS and preserved;
R43 never run; R42/R41/R40/R39/R38/R37/R36 closed FAIL; R35 P2-only closed
PASS; R34 never run; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 closed/
preserved; R21/R20/R19 stopped; R18/historical evidence preserved. Release
remains **NO-GO** until signed C-only qualification >=135/150 and all release
gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R57 P5-only protocol body | `8a31aab0da43f39e29b6e84e4efddb338610f05b1de047c3ac08bc3b94d156d5` |
| M5 R57 P5-only protocol file (EN) | `671ada7583b51f5ca285755cacf74bfa87262f985222d254e0c17dd373f7011f` |
| Measured code candidate commit | `8c14a842afce370cba226ba988ab6d0f6ad3048f` (`8c14a84`; worker prompt/config shell-tool doom-loop fix (I171/I193); planner requires coherent implementation tasks including their own self-contained tests in expected_files and forbids standalone test-only tasks (I190); scoped action-first developer prompt (I192); focused sequential tasks with max 4 detail criteria and superset detail acceptance (I190); staged detail scope constraint; ADR 0049 gateway exact low reasoning allowlist + DeepSeek low variant config/argv (I191); tasks-only staged outline with canonical PRD requirements, pretty outline within read-tool line limits, bounded concise detail contract (desc <=400, 1..4 criteria each <=160, total <=900), up to two retries per staged stage on contained stream/role rejection, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 proof (I182/I190), and all prior fixes; clean gate GREEN on commit, coverage `80.0%`, floor `79%`, 187 invariants) |
| R57 P5-only run order `tests/benchmark/m5/run-order-r57-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R57 runner `scripts/m5/run-measured-r57-p5only.py` | `c63570c325c9ea67f6ee4d77de98b5de56109a330a6aa7bbcb53e941dbae18f9` |
| R57 config renderer `scripts/m5/render_r57_p5only_configs.py` | `4483a6239200c014fd6d13195237a0ef213a6bea39b8455917274126654d66a2` |
| R57 package anti-drift test `tests/m5_r57_p5only_package_test.go` | `02b10ca39f4da8f31955b20ea8b1309bd4c3794114bb02716a594215c4419337` |
| R56 qualification result `docs/en/M5-R56-QUALIFICATION-RESULT.md` | `7d9718f5eac121df7b63a2280652b088f5ef1f5c29393ec21670da2cb068800c` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R57 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R57-P5ONLY.md` | `776db615e6138862c90dd832842ef672233cc56688b488688116b44345ff233c` |
| Owner decision `docs/en/M5-OWNER-DECISION-R57-P5ONLY.md` | `0f9104852d068f2c6de96c3cf25423e5cd390bb9ae0afe7037227df9a3a03632` |
| R57 arm C configs manifest | `983d9aa4ba8ea6f87012cf0f81f79aa87b6884a6075de461922adeb816a278c6` |
| R57 arm C configs `manifest.sha256` | `cd1b0b2e1018b068fc6571969ac2af4877c3cf18f58025df083c7489edca3a55` |
| P1 arm C config | `986516b3747b5fc4c866f5e1a3255e12e9a44afcbda565e42bfd8bb70ca9889d` |
| P2 arm C config | `9d6abb527767bb1c93f8d0826f8342ba67dd354fef76f6a8cd2e3d114144ade6` |
| P3 arm C config | `462b2324100b2499b73cfba5ff582589a6568b379089dddf512ef9a789126d37` |
| P4 arm C config | `f5f6b0a812eb9a21a5ee30e2c82a05329b6da317043747ea73efdaf338f00d42` |
| P5 arm C config | `f1bbe861d8fefe581f904a5f7637cf151dc3ba477306c2ae8f90fac6d0cfeb36` |
| Host `vibe` | `860ada4c94f838587896477051b8aaeacbf42efd2eb4b68f03a6bdd32101f20f` |
| Guest controller `vibe-phaseb-linux-arm64` | `f44baf3b93bdcd31a5bb61eacbbccecbfe9757ec62067469dbf6cbcab610ad85` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `ac1bf78f8a54a1a33c263308f1098b09581d049268daf041cb63f00aeb4cdc67` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `0b4ad5f16ac6a0394c324d95aaa835313ccb3823588f92d78ee961be69f976df` |
| Public controls output | `8a5ebbf312ab8d7a66840aed7702f2d2463e038e6bc3ce83ca2c55ba9f426e6e` |

Evidence root: `~/AIorchestrator/m5-freeze-r57-p5only/20261223T220000Z/`. Clean
clone/build: `clean-8c14a84`, `build-8c14a84`. Configs:
`measured-configs-r57-p5only`. Baselines at `~/AIorchestrator/m5-baselines-20261220`
(I170). Podman only stopped default + stopped R12; R57 root/state.db absent;
historical roots preserved. Old regenerable clean clones/builds and caches
were cleared to restore host free space above 80 GiB.

## R57 scope relative to R56

R56 slot 2 failed when DeepSeek emitted two unavailable `bash` tool calls and
OpenCode doom_loop=deny fatally exited mid-stream, leaving unknown cost and an
incident. Candidate `8c14a84` fixes the prompt/config (I171/I193). R57 runs
only P5-R1-C on `8c14a84`; caps 1.00 USD, max_attempts=2 productive, tokens
16000000/393216, 2-hour deadline, `r57-` naming, 4096m VM, task-scope repo
checks, run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r57-p5only` (new DB/root; all prior roots never reused) |
| Run ID | `r57-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r57-p5only.py`; root `~/AIorchestrator/m5-measured-r57-p5only/20261223T220000Z`; VM memory 4096m |
| Caps / deadline | 1.00 USD global/per-run; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; 2-hour deadline |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk/4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB; VM `vibe-m5r57-s01` |
| Configs / probe | `measured-configs-r57-p5only` manifest `983d9aa4…78c6`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R57 probe v3 both models and live preflight still required before slot;
any failure blocks the slot. R56/R55/R54/R53/R52/R51/R50/R49/R48/R47/R46/R45/
R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/
R25/R24/R23/R22/R21/R20/R19 are not retried or reused. Release remains NO-GO
until signed C-only qualification >=135/150 and all release gates pass.
