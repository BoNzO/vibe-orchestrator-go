# M5 R30 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-21.
**No R30 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R29 is closed FAIL and preserved (DB `open`, never resumed; slot 1 completed,
slot 2 failed with one unknown call/reservation, open incident and pending
intent); R28/R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after
NO-GO); R22 remains closed and preserved; R21 remains stopped before slot 1,
untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all
historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R30 protocol body (digest line omitted) | `8ac3318d6c8218f3806f240d6075353b6dcd9bbbd6c23d4fb0394415884fc851` |
| M5 R30 protocol file (EN) | `9bfd280b91080c3a3473c02127e903a6fd1b573d47bf4d5609e8761cc7ebafdb` |
| Measured code candidate commit | `91438f9a36a7a59158ddea9ddeb5bb8f7e3b8e2f` (`91438f9`; per-model explicit normalized response ceiling 2 MiB token-priced / 1 MiB character-priced (I162), planner expected-files completeness including interface implementations and no cross-task placeholder stubs (I180); inherits `42c4c2f` run-namespaced repair tasks and absent-protected-test semantics, `bd73548` mapped PRD constraints, `4a79228` canonical planner paths, `79720b4` task-increment reviewer scope, `94a347a` remote repair trigger, `afe239f` run-only public test paths and failure-focused excerpts; clean gate GREEN on commit, coverage `79.8%`, floor `79%`, 174 invariants) |
| R30 C-only run order `tests/benchmark/m5/run-order-r30-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R30 runner `scripts/m5/run-measured-r30.py` | `74f6f64268e06662d9b1f8920e1842fc2daba478de4a779b1f56f8065e61987a` |
| R30 config renderer `scripts/m5/render_r30_configs.py` | `ab1ea58d6c20a8f4ee88c9ed48c3f056785f23864a5f2ad4b3e7bedeffe73408` |
| R30 package anti-drift test `tests/m5_r30_package_test.go` | `e053e6ab3d175a4531c376f8e87d5f005b070fb5843200ccdfb842f51aad32e0` |
| R29 result `docs/en/M5-R29-RESULT.md` | `e62736ba72ae87ddb94f6817596b0fa0bd96dbaadcec23d797289842005fa114` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R30 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R30.md` | `4d94e88eb68160b0f92b18b75395551672c1bd0fc3b527532ee548967e2c66aa` |
| R30 arm C configs manifest | `3760df425e3aa304fd3b8574652003926b73cc808cea4bd7b3a041f4715fdbba` |
| R30 arm C configs `manifest.sha256` | `57da10ae2b928638d0dcc08b2bba7198c34aff5f5c009773867699cf2127dfd9` |
| P1 arm C config | `13fab930b86c3881f21ac021def63d03fd4b00cb010b0119da6beeddf91351b2` |
| P2 arm C config | `4f2d377ab6880ec373e633f30337a6eeb2d05ed770e35c2b51259564a3f2e2f7` |
| P3 arm C config | `cf4872218608be2d41a5748e621ee0fb5b7c3ae9f45b07a3873bd9db313c1303` |
| P4 arm C config | `a47d7e07cd8c562238021a5d72737d56003ab01e953e64cf28f837df2ca98e64` |
| P5 arm C config | `ba20b842484663c5964829914e9e200d36abb6a64792aca25061599e4674985b` |
| Host `vibe` | `cae08c6d14e5de808393556289d2b669f18ae9ed4654cfcef91dfa24cc73cf52` |
| Guest controller `vibe-phaseb-linux-arm64` | `58d9b7d97072bffd28428c86c49ff10d95c2b5646b781422a3fdcba9487f436e` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `202e50dcd43a86d4c503c4ca84758a94aa7d38de5efe2d4245dc3908655313e5` |
| Public controls output | `e6b18cf3c0dbfcfbd093fc3a3a05d6bd08b5c13ea38f5538943ce746d0aaa2b6` |

Evidence root: `~/AIorchestrator/m5-freeze-r30/20261221T130000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-91438f9` and
`build-91438f9`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r30`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `86226677760` bytes free, `80.30 GiB`, above the
80 GiB threshold after clearing regenerable caches). Local Podman machines
are only stopped default and exact stopped historical R12; R30 root/state.db
do not exist. R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved and
untouched.

## R30 changes relative to frozen R29

1. R29 P1 completed end-to-end (run-scope public check, bounded remote repair,
   repair developer fix and approvals, fresh run-scope manifest, delivery
   manifest), proving the P1 flow and all preceding fixes.
2. R29 P2 failed at task 3 attempt 2 when a DeepSeek developer stream reached
   1,048,755 bytes, 179 bytes over the 1 MiB normalized cap, producing a
   fail-closed unknown call/reservation and `launch_uncertain` incident.
   `91438f9` raises the prospective explicit normalized ceiling to 2 MiB for
   token-priced models while keeping 1 MiB for character-priced Claude Haiku
   5.5; token-priced worst-case reservations remain derived from
   `MaxOutputTokens` and unchanged, raw ceiling stays 64 MiB, and over-cap
   streams remain fail-closed unknown (I162).
3. P2 task 3 was also unable to remove placeholder `SQLiteStore.ListRooms/
   GetRoom` stubs left in `store.go` by earlier interface tasks because
   `store.go` was outside its expected-file scope. `91438f9` updates the
   Planner X prompt to require `expected_files` include every file needed for
   a green build/tests, including all interface implementations and existing
   declaration sites, and forbids leaving placeholder methods outside a later
   task's expected files (I180).
4. R30 keeps `max_attempts=2`, 1.00 USD cost caps, token caps
   `max_input_tokens=16000000`/`max_output_tokens=393216`, 2-hour deadline,
   `r30-` run/VM naming, bounded remote repair, failure-focused excerpts,
   task-scope repository tests with run-only public test paths, mapped PRD
   constraints in developer prompts and task-increment reviewer scope.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r30` (new DB/root; R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r30-s<slot>-<project>-<repetition>-<arm>` (`r30-s01-p1-r1-c`, `r30-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r30.py`; root `~/AIorchestrator/m5-measured-r30/20261221T130000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r30-s<NN>`; preparation free space `80.30 GiB` |
| Configs / probe | `measured-configs-r30` manifest `3760df42…fbba`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R30 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R30 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not
retried or reused. Release remains NO-GO.
