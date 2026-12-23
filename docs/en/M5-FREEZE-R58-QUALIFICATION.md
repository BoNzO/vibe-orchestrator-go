# M5 R58 final C-only 15-slot qualification freeze record

Status: prospective final qualification freeze prepared on 2026-12-23 (UTC)
under R49 standing owner authorization through GO LIVE, after R57 P5-only PASS
on candidate `8c14a84`. R57/R56/R55/R54/R53/R52/R51/R50/R49/R48/R47/R46/R45
P5/qualification runs preserved (R57 P5 PASS; R56 stopped slot2 FAIL; R55 P5
PASS; earlier failures preserved); R44 P3-only PASS diagnostic; R43 never run;
R42/R41/R40/R39/R38/R37/R36 closed FAIL; R35 P2-only PASS diagnostic; R34
never run; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 closed; R21/R20/R19
stopped; R18 and historical evidence preserved. Release remains **NO-GO**
until this qualification reaches >=135/150 signed criteria and all release
gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R58 qualification protocol body | `7c75a795b22f19e3462dee42dc9e392384ad318c2f39cbb996b0c99754ee571d` |
| M5 R58 qualification protocol file (EN) | `4ad0f95a4f795ac114a22fd04c99d8a3bbdf9628a18b282d709769ff0c216a99` |
| Measured final code candidate commit | `8c14a842afce370cba226ba988ab6d0f6ad3048f` (`8c14a84`, unchanged R57 candidate; gate GREEN, coverage `80.0%` floor `79%`, 187 invariants; includes worker shell-tool prompt/doom-loop fix I171/I193, DeepSeek low reasoning variant + ADR 0049 gateway exact low allowlist I191, tasks-only staged outline/canonical PRD requirements/pretty outline/focused 4-criteria tasks with self-contained tests/no test-only tasks/detail superset/retries I182/I190, scoped action-first developer prompt I192, reviewer compact JSON/retries I189, reviewer compatibility I188, contained requeue I185/I186, 300s M2 timeout/cleanup I187, verifier /tmp 256m + 3072m I184, task-scope repo checks + run-scope project go-test I177, all prior fixes) |
| R58 qualification order `tests/benchmark/m5/run-order-r58-qualification-c.csv` | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| R58 runner `scripts/m5/run-measured-r58-qualification.py` | `e46ec00859f3c19933f204ab4fdbdfb05b1d88a868705cf96cc3b9fcc0594f00` |
| R58 config renderer `scripts/m5/render_r58_qualification_configs.py` | `51664eec9248c505edd878032713f8a492de32d3dbffb09c8e52263fcfa8eaa3` |
| R58 package anti-drift test `tests/m5_r58_qualification_package_test.go` | `5e918b5293e554660107308059bc08130c6cbf4613ac4e51a337f0f57f82bc3d` |
| R57 P5-only result `docs/en/M5-R57-P5ONLY-RESULT.md` | `750a5c7b6ab1bad755114483c2167eb14617aab848dc23fe45171f251eada073` |
| R56 qualification result `docs/en/M5-R56-QUALIFICATION-RESULT.md` | `7d9718f5eac121df7b63a2280652b088f5ef1f5c29393ec21670da2cb068800c` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R58 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R58-QUALIFICATION.md` | `b9600ceff352cdd1458d727c58406d3d0d6f11039615f152ac9cd4cf6a12d18d` |
| Owner decision `docs/en/M5-OWNER-DECISION-R58-QUALIFICATION.md` | `277137b2a726c61464291d244e912c22386ef869046e74236bd9d6f76077fc21` |
| R58 arm C configs manifest | `fe4032a2afc369de69f4b7a95f40b7688803bef2e20d9788587af63235b0123a` |
| R58 arm C configs `manifest.sha256` | `f572172c6974bb5ab231b8e6f9f90672bf53c12851d055b125dad87623c6f2c9` |
| P1 arm C config | `352b19709cfad56bc3038a6c87920ab40b36e8ef9eb33ec9fa6ead4d59654c2d` |
| P2 arm C config | `f760250e7097eab42700a828c3c8b201b127120a0e7e4fa779e9e85158eaa9ff` |
| P3 arm C config | `050a85510a10f3ab00e1f33afcb5dc907ee3329389eda58f61ae0018951a5210` |
| P4 arm C config | `c19ef3e404e47df970a1d8b229e93ddd69294d518606eef03af24335c47d1b56` |
| P5 arm C config | `116da8fa5dabf67f5f8701900299948bbd4858f59f13eca586024b1be53250d1` |
| Host `vibe` | `860ada4c94f838587896477051b8aaeacbf42efd2eb4b68f03a6bdd32101f20f` |
| Guest controller `vibe-phaseb-linux-arm64` | `f44baf3b93bdcd31a5bb61eacbbccecbfe9757ec62067469dbf6cbcab610ad85` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `ac1bf78f8a54a1a33c263308f1098b09581d049268daf041cb63f00aeb4cdc67` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `0f1d80cddedb49a256eed881f239e9262c14e8d66c79a91b203f65cc68079df4` |
| Public controls output | `9c16b56ca3dd581d2a6a6f5228a9d5e2529486c77962cd381d59fa9219f1d2c1` |

Evidence root: `~/AIorchestrator/m5-freeze-r58-qualification/20261223T230000Z/`.
Clean clone/build: `clean-8c14a84`, `build-8c14a84`. Configs:
`measured-configs-r58-qualification`. Baselines:
`~/AIorchestrator/m5-baselines-20261220` (I170). Podman only stopped default
+ stopped R12; R58 root/state.db absent; historical roots/evidence preserved.
Regenerable go caches/cache-only model artifacts were cleared to restore free
space above 80 GiB.

## R58 scope relative to R56/R57

R56 stopped at slot 2 before the worker shell/doom-loop fix; R57 P5-only
passed end-to-end on `8c14a84`. R58 runs all 15 final C-only qualification slots
P1–P5 ×3 on the same candidate `8c14a84`; global cap 10.70 USD, per-run 1.00
USD, max_attempts=2 productive, tokens 16000000/393216, 12-hour deadline,
fresh VMs `vibe-m5r58-s<NN>`, task-scope repo checks, run-scope project
go-test.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r58-qualification` (new DB/root; all prior roots never reused) |
| Run IDs | `r58-s01-p1-r1-c` ... `r58-s15-p4-r3-c` (frozen 15 C-only order) |
| Slots / order | 15 immutable C-only slots P1–P5 ×3; order digest `3349f88b…1027` |
| Runner / root | `scripts/m5/run-measured-r58-qualification.py`; root `~/AIorchestrator/m5-measured-r58-qualification/20261223T230000Z`; VM memory 4096m; fresh VM per slot `vibe-m5r58-s<NN>` |
| Caps / deadline | Global **10.70 USD**, per-run **1.00 USD**; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline **12 hours** |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk / 4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB |
| Configs / probe | `measured-configs-r58-qualification` manifest `fe4032a2…0123a`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R58 probe v3 both models and live preflight required before slot 1; any
failure blocks campaign. Prior roots never retried/reused. Release NO-GO until
signed C-only qualification reaches >=135/150 and all release gates pass.
