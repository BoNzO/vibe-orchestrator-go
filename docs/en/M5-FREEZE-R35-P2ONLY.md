# M5 R35 P2-only freeze record (prospective targeted C-only P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-21.
**No R35 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R34 was never run (owner NO-GO); R33 is closed FAIL and preserved (DB `open`, never resumed); R32/R31/R30/R29/R28/
R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after NO-GO); R22
remains closed and preserved; R21 remains stopped before slot 1, untouched;
R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all historical
evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R35 P2-only protocol body (digest line omitted) | `0f4d2f26e1ca56311c84dbdc19c94d09b4276f2e6f964495d6e4ff71f8a5597a` |
| M5 R35 P2-only protocol file (EN) | `f897fc0094d996b231dc7a563cad824bae7dff78fa11cde6e9f269359080e38d` |
| Measured code candidate commit | `29f70a24b85999f5bbceea0dd27f294032523880` (`29f70a2`; stops and removes the per-intent relay when a read-only launcher fails deterministically after its agent container is confirmed exited/inactive, preventing a leftover `managed=relay` container from poisoning the next execution preflight inventory (I183); includes `0c8395e` reverted over-constrained planner paragraph, bounded planner retry (I182), clean guest REPLAN stop (I181), reviewer REPLAN boundary (I148), per-model response ceiling (I162), run-namespaced repair tasks/absent-protected-test semantics (I148/I177), mapped PRD constraints (I179), remote repair trigger (I177), run-only public test paths (I177), failure-focused excerpts (I175), task-increment reviewer scope (I148); clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 177 invariants) |
| R35 P2-only run order `tests/benchmark/m5/run-order-r35-p2only-c.csv` | `1b41e197874559f396aa46556fb143ecd0c018910d6e01d1e640348cb5c591e9` |
| R35 runner `scripts/m5/run-measured-r35-p2only.py` | `ba6c177027622c361d9b8a8162142b92596842de97c7ce2e270c4ed0c1efcd9b` |
| R35 config renderer `scripts/m5/render_r35_p2only_configs.py` | `914cecb8b5afd7f59b8eb4964f8c87577026789557c0d36f8b01dd8968e6c8ea` |
| R35 P2-only package anti-drift test `tests/m5_r35_p2only_package_test.go` | `b304267a708339966cfb3f0f0d658b4212740e9e27910b15936accf80427c5a9` |
| R33 result `docs/en/M5-R33-RESULT.md` | `49d4baa066d19d1de32529f91c3445e58fbb99ca8aeaa8e11d825dc143cf72b9` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R35 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R35-P2ONLY.md` | `ccf4a35e8268e93782e77192f37bc295c3d3b97dfe2f6b9536113824cb60e341` |
| R35 P2-only arm C configs manifest | `14fe9c59899764af1dfad134faf9cc7ec7b6ebbd0656fa53a67f61330e59accf` |
| R35 P2-only arm C configs `manifest.sha256` | `185a258ba9272eb9ef3aacf56a25b51e8bc25f2d941bc4284c17addbd997d3d7` |
| P1 arm C config | `07411e04fd083f0abe80bedce90bd7b75e41d94cd4a5957bb5859ae7817c0eb8` |
| P2 arm C config | `ae62820fb2536ee784c14584576464ba11fed77e1bdf7c457352fb125121207e` |
| P3 arm C config | `96d96b6f7a5d79a09474ca764d2c4504f1cd75ebc7f168855c165829f1ec50a9` |
| P4 arm C config | `934d781e6c0c69b4bfbd22d16924bcf72684621c5161587708b1c6b3e5a7211d` |
| P5 arm C config | `9990c5ca14aa4aff1d4c389984b27eb608c6171a19f8cc385ef4b5ffce4353fe` |
| Host `vibe` | `9e726760f1822e031ea9e39eabe043eb4f905c6318d6903130aa91e7b87ec9fb` |
| Guest controller `vibe-phaseb-linux-arm64` | `7f022bceeefce7573cd4f0ffb565ef3e6eab7391cd6504345ee5b3f61f1dd52c` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `7e8ae634a29a14d1efdcefd5c5570af952fbcd130328e740db8d6692b4a84321` |
| Public controls output | `1d55cae271aa8af81f6c643a525ac5b87cdfe351d3c95ec56933a4c035463939` |

Evidence root: `~/AIorchestrator/m5-freeze-r35-p2only/20261221T200000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-29f70a2` and
`build-29f70a2`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r35-p2only`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman machines are
only stopped default and exact stopped historical R12; R35 root/state.db do
not exist. R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved
and untouched.

## R35 P2-only changes relative to frozen R34

1. R33 P1 completed end-to-end for the fifth consecutive live slot (R29/R30/
   R31/R32/R33), with bounded remote repair and green run-scope manifest; P1
   results remain diagnostic only and are not transferable to the final
   qualification.
2. R33 P2 planned successfully on the bounded retry (first planner attempt
   contained invalid stream, second attempt valid and approved), then failed
   at execution preflight: the failed first attempt's relay container
   (`io.vibe.managed=relay`) was never stopped/removed and the dedicated
   domain inventory rejected it as `unknown container in dedicated domain`.
   `29f70a2` mirrors the worker launcher's containment: once the read-only
   agent container is confirmed exited/inactive, deterministic failure stops
   and removes the relay before returning (I183).
3. R34 was never run (owner NO-GO) and is not reused. R35 runs only P2-R1-C on
   a fresh VM, keeping `max_attempts=2`, 1.00 USD caps, token caps
   `16000000`/`393216`, 2-hour deadline, `r35-` run/VM naming.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r35` (new DB/root; R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run ID | `r35-s01-p2-r1-c` (single P2-only C slot) |
| Slots / order | 1 immutable C-only P2 slot P2-R1-C; order file digest `1b41e197…1e9` |
| Runner / root | `scripts/m5/run-measured-r35-p2only.py`; root `~/AIorchestrator/m5-measured-r35/20261221T200000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VM `vibe-m5r35-s01`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r35-p2only` manifest `14fe9c59…accf`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R35 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R35 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/
R19 are not retried or reused. Release remains NO-GO.
