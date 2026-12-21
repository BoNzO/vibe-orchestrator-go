# M5 R31 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-21.
**No R31 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R30 is closed FAIL and preserved (DB `open`, never resumed); R29/R28/R27/R26/
R25/R24/R23 are closed and preserved (R27 unrun after NO-GO); R22 remains
closed and preserved; R21 remains stopped before slot 1, untouched; R20/R19
remain failed/untouched; R18/R17/R16/R15/R12 and all historical evidence
remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R31 protocol body (digest line omitted) | `f0a283f1a9af0e2bc27f935975fc112854645728bb43cf3c1be51cafdea10d64` |
| M5 R31 protocol file (EN) | `0f2f75e04366baf3777b35c3a5e3b5ec08eae726fd8b4db333af17e511431652` |
| Measured code candidate commit | `17242bcbd2839641b2f91bab2a183587f0166646` (`17242bc`; guest REPLAN stops blocked without local replan error (I181), planner resolves contradictions/open questions into consistent acceptance criteria/compatibility rules (I180), reviewer reserves REPLAN for unsatisfiable plans and requests REWORK for in-scope compatible fixes (I148); includes `df292e3`; inherits `91438f9` per-model response ceiling/planner expected-files completeness, `42c4c2f` run-namespaced repair tasks and absent-protected-test semantics, `bd73548` mapped PRD constraints, `4a79228` canonical planner paths, `79720b4` task-increment reviewer scope, `94a347a` remote repair trigger, `afe239f` run-only public test paths and failure-focused excerpts; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 175 invariants) |
| R31 C-only run order `tests/benchmark/m5/run-order-r31-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R31 runner `scripts/m5/run-measured-r31.py` | `680ce6a12cd9ae706e0d77f00b0a0eb678934d843bf95b0f29a62cc377dfb279` |
| R31 config renderer `scripts/m5/render_r31_configs.py` | `ae1f2bcfe7a06e893701d55757ba8bf503f3fca9b4f470bfc817716cac8ba861` |
| R31 package anti-drift test `tests/m5_r31_package_test.go` | `b982a8ab922a700f25bc46127fb0a14b759e28ae6fb9f74419c014e4400da9ef` |
| R30 result `docs/en/M5-R30-RESULT.md` | `52e9f710880293876feadb25a41876c2bf90d710012014af5f176639e0984b71` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R31 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Public PRD checks record `docs/en/M5-PUBLIC-PRD-CHECKS.md` | `794a238063c5a60a4d01c841cfadd773530edd9d6dfcaa1db162c84ad64edea2` |
| P1 public test `tests/benchmark/m5/public/p1/m5_public_test.go.txt` | `e6059cdd7b1dfb400f4735eeaf322f6fe784441b5877bc78c317f6e7af187295` |
| P2 public test `tests/benchmark/m5/public/p2/m5_public_test.go.txt` | `d9a6b213521b85ba0b97f9dea632bb5bd81b590f465f9dc13f8ddf20dea0a02a` |
| P1 control patch `tests/benchmark/m5/public/controls/p1.patch` | `2b9f484d684f12685a20dbc982b7da88101f673dca34344a96603bf42a22ec0b` |
| P2 control patch `tests/benchmark/m5/public/controls/p2.patch` | `f0962e71c676205c3b88585c2c889f463913a1c920334f0b55395a6688842354` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Arm C config renderer (R22 base) `scripts/m5/render_arm_c_configs.py` | `e6fdfc13b8962f53fb3f515fe310bbfd5732d5520ac86195108a35a4302ee8cf` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R31.md` | `5fed409264698ee61415bc115475a800ad29c4f37f740adec79c5ccdb750bca4` |
| R31 arm C configs manifest | `589b111da4e76e3cf952efa57f18326f79804faab8e28d1b9f38ff2438f818a5` |
| R31 arm C configs `manifest.sha256` | `4d1f3d6227277d8249e94c0f40fe38691013a067c0a3ba52545b3775f5a8dd3a` |
| P1 arm C config | `e7db28a6e3798f72f617083bb7fac9bb41a6e3fe9378c1d1dd4b58b53e439238` |
| P2 arm C config | `b35103c9f855eb90fd8da04181690ba107e1866c5208db502f68659b3c80127f` |
| P3 arm C config | `2234e5ff899fe5578108092cf3bd8dbd87792af4df368739cb53c83cbbb9c8a8` |
| P4 arm C config | `14255603f11d6008cf461d905660c5b167bc1b10b9f7b7f186999bdd14f854a1` |
| P5 arm C config | `48efe756a2d6cf340d207afea9571674ed1d81a1ec782bd806f040467ae78868` |
| Host `vibe` | `7f668f88cd5b02391666575d6b9acf7f2f660fd9ea6e4fad7659323eff4ab2e2` |
| Guest controller `vibe-phaseb-linux-arm64` | `213554b081a2fe97fa60dc0410ee6c0878ccdbe5dbc2616d8f3014d3a2910fbe` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `4bbc87196271122445dccd8b6923848f3dda68a7561024d493644be75eefc6ee` |
| Public controls output | `87547ed3977f681f80839a2926dd654a7a958ee09ded6bea79ecc26001eafe6a` |

Evidence root: `~/AIorchestrator/m5-freeze-r31/20261221T150000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-17242bc` and
`build-17242bc`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r31`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `86991749120` bytes free, `81.02 GiB`, above the
80 GiB threshold after clearing regenerable caches). Local Podman machines are
only stopped default and exact stopped historical R12; R31 root/state.db do
not exist. R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved and
untouched.

## R31 changes relative to frozen R30

1. R30 P1 completed end-to-end again; P2 task 1 and task 2 approved on first
   attempt with the per-model 2 MiB token ceiling and planner expected-files
   completeness fixes, with zero unknown calls/incidents/pending intents.
2. R30 P2 task 3 reached green gates but reviewers returned REPLAN for an
   ambiguous missing-vs-empty `room_id` plan; the guest loop then called local
   `replanStep` without local db/runner/schema and failed with
   `orchestrator: empty schema reference` after the run was blocked.
   `df292e3` makes a guest REPLAN stop blocked with replan-requested reason
   and no infrastructure error (I181); planner prompt now resolves
   contradictions/open questions into concrete internally consistent
   acceptance criteria and exact compatibility distinctions (I180);
   `17242bc` reserves REPLAN for plans unsatisfiable in task scope and asks
   reviewer/supervisor for REWORK with concrete in-scope fix when compatible
   implementation exists (I148).
3. R31 keeps `max_attempts=2`, 1.00 USD cost caps, token caps
   `max_input_tokens=16000000`/`max_output_tokens=393216`, 2-hour deadline,
   `r31-` run/VM naming, bounded remote repair, failure-focused excerpts,
   task-scope repository tests with run-only public test paths, mapped PRD
   constraints in developer prompts and task-increment reviewer scope.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r31` (new DB/root; R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r31-s<slot>-<project>-<repetition>-<arm>` (`r31-s01-p1-r1-c`, `r31-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r31.py`; root `~/AIorchestrator/m5-measured-r31/20261221T150000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r31-s<NN>`; preparation free space `81.02 GiB` |
| Configs / probe | `measured-configs-r31` manifest `589b111d…818a5`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R31 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R31 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are
not retried or reused. Release remains NO-GO.
