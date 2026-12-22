# M5 R50 P5-only freeze record (prospective targeted C-only P5 quality trial)

Status: prospective freeze package prepared on 2026-12-23 (UTC), covered by
the R49 owner standing authorization for all frozen iterations/slots through
GO LIVE. R49/R48/R47/R46/R45 P5-only closed FAIL and preserved (never resumed/
reused); R44 P3-only closed PASS and preserved; R43 was never run (owner
NO-GO, frozen only); R42/R41/R40/R39/R38/R37/R36 closed FAIL and preserved
(R38 carries 1 preserved unknown call/incident/pending); R35 P2-only closed
PASS and preserved; R34 was never run (owner NO-GO); R33/R32/R31/R30/R29/R28/
R27/R26/R25/R24/R23 are closed and preserved; R22 remains closed and
preserved; R21 remains stopped before slot 1, untouched; R20/R19 remain
failed/untouched; R18/R17/R16/R15/R12 and all historical evidence remain
preserved. Release remains **NO-GO** until the signed C-only qualification
reaches >=135/150 and all release gates pass.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R50 P5-only protocol body (digest line omitted) | `9c0df3d3c645996f23982ce07e74c20e43208be301462c03303c566928b7b885` |
| M5 R50 P5-only protocol file (EN) | `d02e48d56d07c70d3b1cb5388b66e10f71e55b4b073ac7dbc8abf4734a89b237` |
| Measured code candidate commit | `6dcdac8efdd988646674bf6736987a78780f3c1a` (`6dcdac8`; ADR 0049 real gateway admits only exact `reasoning_effort:"low"` and refuses all other reasoning controls/unknown fields with max_tokens/cost caps unchanged (I191); DeepSeek low reasoning variant in provider config + launcher argv for deepseek-v4.1-flash only; tasks-only staged outline with deterministic canonical PRD requirements, pretty-printed outline within read-tool line limits, bounded concise detail contract (description <=400, 1..6 criteria each <=160, total <=900), up to two retries per staged stage on contained stream/role-contract failure, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 proof (I182/I190); includes all prior candidate fixes: planner stale-test scope incl. `cmd/` I180, compact review JSON + bounded read-only reviewer retries I189, reviewer/supervisor compatibility rule I188, contained requeue after productive rework MaxAttempts+1 I185/I186, 300s M2 timeout/always-clean relay cleanup I187, verifier `/tmp` 256m exec + 3072m memory I184, and all prior fixes; clean gate GREEN on commit, coverage `80.0%`, floor `79%`, 185 invariants) |
| R50 P5-only run order `tests/benchmark/m5/run-order-r50-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R50 runner `scripts/m5/run-measured-r50-p5only.py` | `897eb73e45782620f97d80c9f78c1c98cea097b480e39719d9e92679f4764b1f` |
| R50 config renderer `scripts/m5/render_r50_p5only_configs.py` | `f444978c046f943bc5d81b1eea9ba0885dd9e248099e5492052cfb3f2bd688a8` |
| R50 package anti-drift test `tests/m5_r50_p5only_package_test.go` | `a1a409f0dac96391f0df897ccafd7c9ba7c25d0b7b416731087b939e1030f0bd` |
| R49 P5-only result `docs/en/M5-R49-P5ONLY-RESULT.md` | `55b221b01f325f883d5e336cdb418e1d179f2db3fe3fdcba481c43a531f3d716` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R50 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R50-P5ONLY.md` | `0b47708b2d07d98013a3b2404f1af87b8ee1f6784da60f8c0d6bf21b840140a1` |
| R50 arm C configs manifest | `af78b6b7c1c9b6a85409ba57bb5b14164d08c43bc2ebe941b2587d73399cbdf2` |
| R50 arm C configs `manifest.sha256` | `e073ae9263cd44e31e2a9ddcc33fea1ee2605e4d3cca16c8f9c818d0f18c85e6` |
| P1 arm C config | `63ba779b6a79be4cfb813df398fe4aad98ee75d2dde39627263da0a9a586842d` |
| P2 arm C config | `9994281c8c6b34f82dcf4e9af873b658a28a27fe6ae063aac4dd75c02ec4fc63` |
| P3 arm C config | `86671d5000dc6c663a76a390b7104ee001cb404fe747817575773aff4e0aa5e2` |
| P4 arm C config | `9561d311d166ffa547941b1f8bcddb43eb24e5c9f6ae6fbb39d925bff5031741` |
| P5 arm C config | `e05a75953af7bd4634cd5be61c4bc9cb3198257aa671a746c519489835f6bcfd` |
| Host `vibe` | `dba3a51c4c2e4d723dd9cdef8393de3e703621c6a973daa2c7f645051c6aa9a8` |
| Guest controller `vibe-phaseb-linux-arm64` | `ab0c2d7763858baf0360ccb0511ee84e863724a22e2f03888a786002ce522342` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `bcc1e1103cca9541d6d8ea7ff72e27ddc12f405b0bb87c55123827e774fffff8` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `6d0b3b7bb56bbabf8b4765251a1909b8790355b87979982b6f068570fcdd2e3b` |
| Public controls output | `e938ebdd7c5cc4782ab5387bb191c75814ef11a3d9dffa628e173b3bf86122a4` |

Evidence root: `~/AIorchestrator/m5-freeze-r50-p5only/20261223T070000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-6dcdac8` and
`build-6dcdac8`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r50-p5only`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above 80 GiB). Local Podman
machines are only stopped default and exact stopped historical R12; R50
root/state.db do not exist. R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/
R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain
preserved and untouched.

## R50 scope relative to frozen R49

1. R49 P5-only staged planning succeeded (outline retry 2888 tokens, two
   concise detail chunks, valid 4-task plan), but task 1 was blocked because
   the real gateway strict allowlist rejected the DeepSeek
   `reasoning_effort:"low"` body before forwarding (`invalid request` / 403
   deny); zero unknown/incidents/pending, VM torn down.
2. Candidate `6dcdac8` implements ADR 0049: real gateway admits only exact
   string `reasoning_effort:"low"` and refuses all other reasoning controls/
   unknown fields, max_tokens/cost caps unchanged; pinned by
   `TestStrictAllowlistAllowsOnlyLowReasoningEffort` and I191. DeepSeek low
   variant config/argv remains only for deepseek-v4.1-flash.
3. R50 runs only P5-R1-C on candidate `6dcdac8`; no P1/P2/P3/P4 repeat, no A/B.
4. R50 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r50-` run/VM naming,
   4096m VM memory, task-scope repository build/vet/test checks for P5 and
   run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r50` (new DB/root; R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run ID | `r50-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order file digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r50-p5only.py`; root `~/AIorchestrator/m5-measured-r50/20261223T070000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static arm C budget `100` requests per intent / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VM `vibe-m5r50-s01` |
| Configs / probe | `measured-configs-r50-p5only` manifest `af78b6b7…df2`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**Covered by R49 standing owner authorization** (commit `e0df724`): all frozen
iterations and slots through GO LIVE are authorized; this exact frozen package
still requires the mandatory fresh R50 probe v3 both models and live preflight
before the slot. Any probe/preflight failure blocks the slot and is recorded.
R49/R48/R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/
R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused.
Release remains NO-GO until signed C-only qualification >=135/150 and all
release gates pass.
