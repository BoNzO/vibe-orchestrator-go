# M5 R34 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-21.
**No R34 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R33 is closed FAIL and preserved (DB `open`, never resumed); R32/R31/R30/R29/R28/
R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after NO-GO); R22
remains closed and preserved; R21 remains stopped before slot 1, untouched;
R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all historical
evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R34 protocol body (digest line omitted) | `ca6577a3029bfbfeebfa0034131e8aec80a85208536597b3f4e3dc233d09ed34` |
| M5 R34 protocol file (EN) | `4638f7852201226b9a6446951e00031fdd0b3ce8d54839c00b2b222a174c53ef` |
| Measured code candidate commit | `29f70a24b85999f5bbceea0dd27f294032523880` (`29f70a2`; stops and removes the per-intent relay when a read-only launcher fails deterministically after its agent container is confirmed exited/inactive, preventing a leftover `managed=relay` container from poisoning the next execution preflight inventory (I183); includes `0c8395e` reverted over-constrained planner paragraph, bounded planner retry (I182), clean guest REPLAN stop (I181), reviewer REPLAN boundary (I148), per-model response ceiling (I162), run-namespaced repair tasks/absent-protected-test semantics (I148/I177), mapped PRD constraints (I179), remote repair trigger (I177), run-only public test paths (I177), failure-focused excerpts (I175), task-increment reviewer scope (I148); clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 177 invariants) |
| R34 C-only run order `tests/benchmark/m5/run-order-r34-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R34 runner `scripts/m5/run-measured-r34.py` | `9eb45b5e247314ece9fb03e9a3ecddfec70f8c7efa95bfcd8fc375afff1f2723` |
| R34 config renderer `scripts/m5/render_r34_configs.py` | `06d4509ae889437ae54525196028af3ac1519eb5a561fba2ab171388a296a6cc` |
| R34 package anti-drift test `tests/m5_r34_package_test.go` | `2fe2fff7fe0932b54ea811577d46915e8bd53c7931ebe3e126eecf1e08eb0a3d` |
| R32 result `docs/en/M5-R33-RESULT.md` | `49d4baa066d19d1de32529f91c3445e58fbb99ca8aeaa8e11d825dc143cf72b9` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R34 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R34.md` | `5522cd392ca53baf526ede1f55a54a020f838c93b3d978ff31f1e536bb1dcce4` |
| R34 arm C configs manifest | `cf91349bd626bdf8b880e169d4c9f408af249fd1fdb4505518bc286db84ac53a` |
| R34 arm C configs `manifest.sha256` | `1013973d0dba2df0f189361c1a398eadaf9b9ebc7a682eaadda7470406889f14` |
| P1 arm C config | `efe3983fb88ebec9b10103244c4e53f9a43cfa8c0bfa69879d35f40dd989f760` |
| P2 arm C config | `e2b84902bc857cdb1b03aa95683781d8f63ee5c20a748c1ab0a9fed798807ff9` |
| P3 arm C config | `aad978b89e05b9eaa4e0ef446b9dc883d9c4fea4344527270da48c0d07163b27` |
| P4 arm C config | `ecc4a2ce7af3a37a768cc1c8949dd9f7794719200b22276e8b4cc6e0fc41079b` |
| P5 arm C config | `26c7e45baa62a26becafcd364738decff227551ee6db780274cd36020b261729` |
| Host `vibe` | `9e726760f1822e031ea9e39eabe043eb4f905c6318d6903130aa91e7b87ec9fb` |
| Guest controller `vibe-phaseb-linux-arm64` | `7f022bceeefce7573cd4f0ffb565ef3e6eab7391cd6504345ee5b3f61f1dd52c` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `da212a286c67c8f7cdbd0aa826e5b18a9663b87ea7b668c278a72e7472d3284d` |
| Public controls output | `29af82b737d77aadb480d48cc2dee7569588646268716da516e133f759939188` |

Evidence root: `~/AIorchestrator/m5-freeze-r34/20261221T190000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-29f70a2` and
`build-29f70a2`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r34`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman machines are
only stopped default and exact stopped historical R12; R34 root/state.db do
not exist. R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved
and untouched.

## R34 changes relative to frozen R33

1. R33 P1 completed end-to-end for the fifth consecutive live slot (R29/R30/
   R31/R32/R33), with bounded remote repair and green run-scope manifest.
2. R33 P2 planned successfully on the bounded retry (first planner attempt
   contained invalid stream, second attempt valid and approved), then failed
   at execution preflight: the failed first attempt's relay container
   (`io.vibe.managed=relay`) was never stopped/removed and the dedicated
   domain inventory rejected it as `unknown container in dedicated domain`.
   `29f70a2` mirrors the worker launcher's containment: once the read-only
   agent container is confirmed exited/inactive, deterministic failure stops
   and removes the relay before returning (I183).
3. R34 keeps `max_attempts=2`, 1.00 USD cost caps, token caps
   `max_input_tokens=16000000`/`max_output_tokens=393216`, 2-hour deadline,
   `r34-` run/VM naming.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r34` (new DB/root; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r34-s<slot>-<project>-<repetition>-<arm>` (`r34-s01-p1-r1-c`, `r34-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r34.py`; root `~/AIorchestrator/m5-measured-r34/20261221T190000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r34-s<NN>`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r34` manifest `cf91349b…c53a`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R34 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R34 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/
R19 are not retried or reused. Release remains NO-GO.
