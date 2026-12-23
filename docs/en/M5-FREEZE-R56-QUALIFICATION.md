# M5 R56 final C-only 15-slot qualification freeze record

Status: prospective final qualification freeze prepared on 2026-12-23 (UTC)
under R49 standing owner authorization through GO LIVE, after R55 P5-only PASS
on candidate `20c31c2`. R55/R54/R53/R52/R51/R50/R49/R48/R47/R46/R45 P5-only
runs preserved (R55 PASS diagnostic, others FAIL); R44 P3-only PASS
diagnostic; R43 never run; R42/R41/R40/R39/R38/R37/R36 closed FAIL; R35
P2-only PASS diagnostic; R34 never run; R33/R32/R31/R30/R29/R28/R27/R26/R25/
R24/R23/R22 closed; R21/R20/R19 stopped; R18 and historical evidence preserved.
Release remains **NO-GO** until this qualification reaches >=135/150 signed
criteria and all release gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R56 protocol body | `c0b0d3d8d6fc5b29ed280594b0dff4d617c207a4e325fe4a0c482ec893e49b36` |
| M5 R56 protocol file (EN) | `119ed1b48e14db947b632e174614df8c26f247467269a1f28042eb47c3983ebb` |
| Measured final code candidate commit | `20c31c21230977556cca2c23a5fc52b963f6d0dc` (`20c31c2`, unchanged R55 candidate; gate GREEN, coverage `80.0%` floor `79%`, 186 invariants; includes DeepSeek low reasoning variant + ADR 0049 gateway exact low allowlist I191, tasks-only staged outline/canonical PRD requirements/pretty outline/focused 4-criteria tasks with self-contained tests/no test-only tasks/detail superset/retries I182/I190, scoped action-first developer prompt I192, reviewer compact JSON/retries I189, reviewer compatibility I188, contained requeue I185/I186, 300s M2 timeout/cleanup I187, verifier /tmp 256m + 3072m I184, task-scope repo checks + run-scope project go-test I177, all prior fixes) |
| R56 qualification order `tests/benchmark/m5/run-order-r56-qualification-c.csv` | `3349f88b977d0e8562d35306b7c2922a6efd9fa1bca9c1159e5753f656ff1027` |
| R56 runner `scripts/m5/run-measured-r56-qualification.py` | `2ee7ca67204368a54d76e18256773c60de01a161a42bf2fbf4b44557b1f2f9ab` |
| R56 config renderer `scripts/m5/render_r56_qualification_configs.py` | `f5b0b0d402334d254c5a0bfbb19077ded7485d9258b91ff8674c10e31efd5960` |
| R56 package anti-drift test `tests/m5_r56_qualification_package_test.go` | `809fbc559b705e4c9caa784749c64400819684d4bc72f4c002f4fd548fefc50e` |
| R55 P5-only result `docs/en/M5-R55-P5ONLY-RESULT.md` | `02a7c207873a1f288d451b4a782d0b44ba923d9d1afa03751ec831f5be93425f` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R56 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R56-QUALIFICATION.md` | `f230f2823a342a7652619590ad1e5d5a29114459892ddd6077aea101717ab143` |
| R56 arm C configs manifest | `0d7fcabba1bca1ee013132e5f3ac4036d4210f86accc4ace6b0e9cd59a515c54` |
| R56 arm C configs `manifest.sha256` | `80608d75f10f5a056d1e35cb57b1f11dbff71b51c4e914fe916582f72fbd9d24` |
| P1 arm C config | `ac894e4d18b69fb6dd2fcdfc34ae4beb7ef8fbbf917e789f4bf46f357f1886ff` |
| P2 arm C config | `5e98f704e2a0470891d819945f86bdd2f46265ab1cc5b5a97eab859dc7bff488` |
| P3 arm C config | `670ab7a7a36a2b7bc7e2ce270124e25d2ed5cbd4c6b1c44202a3e084e784912c` |
| P4 arm C config | `56b427fc17945ac20b6ec1a21d035dd56de95941ef6d536970ff96194dfb29e8` |
| P5 arm C config | `75494788a3a03fa24c29b546d56efe90d389b8b12dde1662330e8941b183b242` |
| Host `vibe` | `0550d231729b00d7ca2fa0992b2db006cca4b68a05d3088f708d7697a632103c` |
| Guest controller `vibe-phaseb-linux-arm64` | `5ed05ddaf5e8a5c3fb68862b558aa6dfac8d6ccf7bf508aa8b39caf56ebc538e` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `ac1bf78f8a54a1a33c263308f1098b09581d049268daf041cb63f00aeb4cdc67` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `dd928fc9c73d199fffdee1d566c35cf89ff8286df4bdba88281bf1551ab0a0f1` |
| Public controls output | `e40223744949a9e767676cec0cb310ac10843ec7ed1e121786c8d1e0b3650b5c` |

Evidence root: `~/AIorchestrator/m5-freeze-r56-qualification/20261223T190000Z/`.
Clean clone/build: `clean-20c31c2`, `build-20c31c2`. Configs:
`measured-configs-r56-qualification`. Baselines:
`~/AIorchestrator/m5-baselines-20261220` (I170). Podman only stopped default
+ stopped R12; R56 root/state.db absent; historical roots/evidence preserved.
Regenerable caches and old clean clones/builds cleared to restore free space
above 80 GiB.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r56` (new DB/root; all prior roots never reused) |
| Run IDs | `r56-s01-p1-r1-c` ... `r56-s15-p4-r3-c` (frozen 15 C-only order) |
| Slots / order | 15 immutable C-only slots P1–P5 ×3; order digest `3349f88b…1027` |
| Runner / root | `scripts/m5/run-measured-r56-qualification.py`; root `~/AIorchestrator/m5-measured-r56/20261223T190000Z`; VM memory 4096m; fresh VM per slot `vibe-m5r56-s<NN>` |
| Caps / deadline | Global **10.70 USD**, per-run **1.00 USD**; static arm C budget 100 req/intent / 3.21 USD; max_attempts=2 productive; tokens 16000000/393216; deadline **12 hours** |
| Capacity | preflight >=80 GiB; slot floor 48 GiB; retained <=31 GiB; VM 20 GiB disk / 4 GiB memory; verifier 3072m + 256m `/tmp` + 768m cache; SQLite >=10 GiB |
| Configs / probe | `measured-configs-r56-qualification` manifest `0d7fcabb…15c54`; mandatory probe v3 both models, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

Covered by R49 standing owner authorization (commit `e0df724`). Mandatory
fresh R56 probe v3 both models and live preflight required before slot 1; any
failure blocks campaign. Prior roots never retried/reused. Release NO-GO until
signed C-only qualification reaches >=135/150 and all release gates pass.
