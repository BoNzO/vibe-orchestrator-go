# M5 R33 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-21.
**No R33 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R32 is closed FAIL and preserved (DB `open`, never resumed); R31/R30/R29/R28/
R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after NO-GO); R22
remains closed and preserved; R21 remains stopped before slot 1, untouched;
R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all historical
evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R33 protocol body (digest line omitted) | `4b6d1dfed68c4cfd127f386daf56a9fabd821d5d9e45aac3f61d7799e176be4a` |
| M5 R33 protocol file (EN) | `497b368a9f6a7cbd450a70aad7845659c0622335f953acf4f8eb00a0949ee7e4` |
| Measured code candidate commit | `0c8395e59239ff91a85d4b14d951344687ed40dd` (`0c8395e`; reverts only the R31-added over-constrained planner consistency paragraph that caused deterministic 8192-token P2 planner failures; keeps canonical expected-files/completeness/no-cross-task-placeholder rules, reviewer REPLAN boundary (I148), clean guest REPLAN stop (I181), bounded planner retry (I182), per-model response ceiling (I162), run-namespaced repair tasks/absent-protected-test semantics (I148/I177), mapped PRD constraints (I179), remote repair trigger (I177), run-only public test paths (I177), failure-focused excerpts (I175), task-increment reviewer scope (I148); clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 176 invariants) |
| R33 C-only run order `tests/benchmark/m5/run-order-r33-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R33 runner `scripts/m5/run-measured-r33.py` | `a64299edec94a425dc7a2786980764785af49ea67ddf773df2b87b39d7564457` |
| R33 config renderer `scripts/m5/render_r33_configs.py` | `3df951a12922b9b5b9df8beacbea6eae0a0eed81d75d1c2883cf609398871b2c` |
| R33 package anti-drift test `tests/m5_r33_package_test.go` | `e43db2fff51128a520b4198a346e400ec386a24acb761b619fabce0232ec74e9` |
| R32 result `docs/en/M5-R32-RESULT.md` | `b73c587d5b7c260c1b652fc355ea201d4a73172bee4ed0ee503529f96b406ce5` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R33 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R33.md` | `f487d0711fc1c40d0eabd0d102297cd3d5f7d10192097356e4f0bd83624bcfab` |
| R33 arm C configs manifest | `6e6457d6ed1b7177bccc085473c992d1de379acfd166518f14e5b2c9ec9f772e` |
| R33 arm C configs `manifest.sha256` | `78e97a290396afb97677d85d241c794de9cbdd9f58ea49d2907882b27b420b25` |
| P1 arm C config | `88dd2761e63256c9fe6c19cc87ad4b1bdf5817435ad614adba0fbc52e2e9e673` |
| P2 arm C config | `7fab4977c629f3f20cb2b278e62f24150599c5cbc02d6f9828e4568805e4416b` |
| P3 arm C config | `fe319fac24fdff83f29a3dc97bb20179a877c58e9c83227564e4e9b63bb3397e` |
| P4 arm C config | `108b76e80dd40fe0bdc17fc46c6474b57d0f03075b1adf7ba3a64fba3c1999e6` |
| P5 arm C config | `28e3d64006e974cf2d3005002db2ff8ea8dbac39c7c41bd343e88c5b4f4349e1` |
| Host `vibe` | `0c6a3e2e585532338d09aa7972cae1717d018fd279d6f288a4afc46f5a7cdedf` |
| Guest controller `vibe-phaseb-linux-arm64` | `b282680b618cf86db83af2978e1d99f862c567a586b783b6a48ea912d0658300` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `95bac4e1973a193207cec8b6c6236565891de1167e71d92d06f248cdba84f416` |
| Public controls output | `54ad1d9ed9fac7ad8ec6acc14108c206a6fb37acb8439ef4a53d48d3d2d5180b` |

Evidence root: `~/AIorchestrator/m5-freeze-r33/20261221T180000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-0c8395e` and
`build-0c8395e`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r33`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `86545502208` bytes free, `80.6 GiB`, above the
80 GiB threshold after clearing regenerable caches). Local Podman machines are
only stopped default and exact stopped historical R12; R33 root/state.db do
not exist. R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved
and untouched.

## R33 changes relative to frozen R32

1. R32 P1 completed end-to-end for the fourth consecutive live slot (R29/R30/
   R31/R32), with bounded remote repair and green run-scope manifest.
2. R32 P2 failed during initial planning: both planner attempts hit 8192
   output tokens and returned the contained
   `read-only launcher: invalid event stream`. Root cause: the R31-added
   consistency paragraph over-constrained the planner prompt; R29/R30 P2
   planning with the shorter prompt succeeded. `0c8395e` removes that
   paragraph while keeping canonical expected-file scope, expected-files
   completeness/no cross-task placeholders, reviewer REPLAN boundary (I148),
   clean guest REPLAN stop (I181) and bounded planner retry (I182).
3. R33 keeps `max_attempts=2`, 1.00 USD cost caps, token caps
   `max_input_tokens=16000000`/`max_output_tokens=393216`, 2-hour deadline,
   `r33-` run/VM naming.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r33` (new DB/root; R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r33-s<slot>-<project>-<repetition>-<arm>` (`r33-s01-p1-r1-c`, `r33-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r33.py`; root `~/AIorchestrator/m5-measured-r33/20261221T180000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r33-s<NN>`; preparation free space `80.6 GiB` |
| Configs / probe | `measured-configs-r33` manifest `6e6457d6…772e`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R33 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R33 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/
R19 are not retried or reused. Release remains NO-GO.
