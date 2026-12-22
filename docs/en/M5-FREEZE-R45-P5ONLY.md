# M5 R45 P5-only freeze record (prospective targeted C-only P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R45
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R44 P3-only
closed PASS and preserved; R43 was never run (owner NO-GO, frozen only);
R42/R41/R40/R39/R38/R37/R36 closed FAIL and preserved (R38 carries 1 preserved
unknown call/incident/pending); R35 P2-only closed PASS and preserved; R34 was
never run (owner NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are
closed and preserved (R27 unrun after NO-GO); R22 remains closed and
preserved; R21 remains stopped before slot 1, untouched; R20/R19 remain
failed/untouched; R18/R17/R16/R15/R12 and all historical evidence remain
preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R45 P5-only protocol body (digest line omitted) | `aecd450cb0dc0f4334e84a6590917dcf52c4b97a8c325daa7459adccc8a3d59c` |
| M5 R45 P5-only protocol file (EN) | `55a8f0ac2c7a8212e40aa501a526287b9e256e8ac3fb13f4b7a4b8ffb136a1fe` |
| Measured code candidate commit | `cd0e72c224a7c06b147ffa927d9f2f9b98214a5b` (`cd0e72c`; structural bounded staged plan construction I182/I190 with hermetic P5 saturating-case proof, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval; includes planner stale-test scope incl. `cmd/` I180, compact review JSON + bounded read-only reviewer retries I189, reviewer/supervisor compatibility rule I188, contained requeue after productive rework MaxAttempts+1 I185/I186, 300s M2 timeout/always-clean relay cleanup I187, verifier `/tmp` 256m exec + 3072m memory I184, and all prior fixes; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 184 invariants) |
| R45 P5-only run order `tests/benchmark/m5/run-order-r45-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R45 runner `scripts/m5/run-measured-r45-p5only.py` | `5a56d84388af865be4c5b138249e8d8e18fe33094217a9952bc77825acbf7b5b` |
| R45 config renderer `scripts/m5/render_r45_p5only_configs.py` | `ca2c2995165db340d04c61187c825a6cfceea6abb2a140213277005d27f45398` |
| R45 package anti-drift test `tests/m5_r45_p5only_package_test.go` | `b79723582c29c036daf62d028cf78e95a144aa42a94bc4bfe567cb1d5d61a0ec` |
| R44 P3-only result `docs/en/M5-R44-P3ONLY-RESULT.md` | `9386c322f1c8131fdefec6b99d9e2511eb655ab3e44e5edfe691656b757577dd` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R45 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R45-P5ONLY.md` | `15aa2d47e03dd2fbb12881e46cea1a9b27ddcb37fa3da9e3b4b8d0f0cf678008` |
| R45 arm C configs manifest | `e040fa9ee7ca836e5c6b37ad499886f15703c4f38bc0f92f5253b1ccaf911a4f` |
| R45 arm C configs `manifest.sha256` | `fbedb84f1c5192af241e67d6a6565d740c5e183ece6be21347228e4e6f404ae9` |
| P1 arm C config | `03dade43303c6fd4a16b36d73c4463fe6e9e1477df8fe7d0b02da1592675f806` |
| P2 arm C config | `25ce1db9e785d00ee13dcac853fdf44db2e8d2245b9b11aab7d3cad4f6bada9e` |
| P3 arm C config | `3ba9e7e561daf0e779c35c7c60bad7133f1dd53ef74b74e73f98adc050ec3892` |
| P4 arm C config | `eef9a121ce762dd3815d7943f781c2dda41ae78943115f520d876883aa3e3fb6` |
| P5 arm C config | `aa128ef1c662c265f26525f80e73e72002f0cfbde0fcd8480ff48a956ddccc30` |
| Host `vibe` | `9d5118bc8335e5ee4f9d396df068d82348008e2890a67ac464f4449cf7f5433e` |
| Guest controller `vibe-phaseb-linux-arm64` | `9be3d1d7c53367064b6e1153770850c3482fe7617a8b19032bf4c3b6930d8f8a` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `298daac027c61f737157daa922e45362ba44abd404e15d0877ee87dfab43a5ee` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `9f7adee149a4f60c30cf038b3a7cea8507b4bb96ad4b7e8016b4513fbcaa8fbb` |
| Public controls output | `dffc72d36cf9b4cad6c88aaf6b2bb360d56206898b040c7b3ef34d734ff5ded6` |

Evidence root: `~/AIorchestrator/m5-freeze-r45-p5only/20261222T210000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-cd0e72c` and
`build-cd0e72c`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r45-p5only`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R45
root/state.db do not exist. R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/
R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved and
untouched.

## R45 scope relative to frozen R44

1. R44 P3-only passed end-to-end (`r44-s01-p3-r1-c`, both tasks approved first
   attempt, run-scope `p3-go-test` green, zero unknown/incidents/pending).
2. Owner directed the short path: P5 structural bounded planner fix with
   hermetic P5-case proof before a P5-only trial; candidate `cd0e72c` delivers
   the outline + bounded 2-task detail chunks fallback with strict contracts
   and normal complete-plan approval (I182/I190). The hermetic P5 test proves
   the actual P5 five-task case succeeds via one outline + three detail chunks
   after the complete-plan request fails with the contained stream failure.
3. R45 runs only P5-R1-C on candidate `cd0e72c`; no P1/P2/P3/P4 repeat, no A/B.
4. R45 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r45-` run/VM naming,
   4096m VM memory, task-scope repository build/vet/test checks for P5 and
   run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r45` (new DB/root; R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run ID | `r45-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order file digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r45-p5only.py`; root `~/AIorchestrator/m5-measured-r45/20261222T210000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static arm C budget `100` requests per intent / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VM `vibe-m5r45-s01`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r45-p5only` manifest `e040fa9e…11a4f`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R45 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R45 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before the slot; any failure blocks the slot and is
recorded without retry. R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/
R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or reused.
Release remains NO-GO.
