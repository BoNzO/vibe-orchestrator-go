# M5 R32 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-21.
**No R32 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R31 is closed FAIL and preserved (DB `open`, never resumed); R30/R29/R28/R27/
R26/R25/R24/R23 are closed and preserved (R27 unrun after NO-GO); R22 remains
closed and preserved; R21 remains stopped before slot 1, untouched; R20/R19
remain failed/untouched; R18/R17/R16/R15/R12 and all historical evidence
remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R32 protocol body (digest line omitted) | `0a072f32746fe6ec85669cfa5d56f18395cd59f8ac3cb1f969248fcd034844d2` |
| M5 R32 protocol file (EN) | `1b921b64b72a32493cd7e0feda172d7eb50727873052f140b45c9d1d0e18bb68` |
| Measured code candidate commit | `9db54fe7a869f3bc31c3db7c00dc01a8c9befb32` (`9db54fe`; bounded one-time initial planner retry on contained read-only invalid event stream (I182); includes `17242bc`/`df292e3` guest REPLAN clean stop, planner consistency rules, reviewer REPLAN boundary; inherits `91438f9` per-model response ceiling/planner expected-files completeness, `42c4c2f` run-namespaced repair tasks/absent-protected-test semantics, `bd73548` mapped PRD constraints, `4a79228` canonical planner paths, `79720b4` task-increment reviewer scope, `94a347a` remote repair trigger, `afe239f` run-only public test paths/failure-focused excerpts; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 176 invariants) |
| R32 C-only run order `tests/benchmark/m5/run-order-r32-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R32 runner `scripts/m5/run-measured-r32.py` | `654a0ca29913df940559190bdca8f747c5247a12aafd4a89cf85dfaa91ecd37c` |
| R32 config renderer `scripts/m5/render_r32_configs.py` | `4205d242a2602ce1393224ac2c72ee2f80b253b5123e250eb599ab79ac2131f3` |
| R32 package anti-drift test `tests/m5_r32_package_test.go` | `b6cc04a987b9fbaa5bd77ec110afe393ee584df5e9da3c8b931df07ba8e6754f` |
| R31 result `docs/en/M5-R31-RESULT.md` | `e66b125c7f0ee808b341bcd0af9d3be0b00fca8d95cb23a7f7f90f844798d504` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R32 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R32.md` | `7d2cba2effe9e08225a1af4e8b71ff0733c574be518f35820da781d11191bbca` |
| R32 arm C configs manifest | `3db082a0da55646cc4d78d4999acba0925fde00b21dca408af3100ccae9ceff8` |
| R32 arm C configs `manifest.sha256` | `4ececff11a3cc27cc188439e985dec3204b900d0f88f6dfb94aacce6b24f9077` |
| P1 arm C config | `adc7cc37ca630a7a4ac98a57bf7a9ac90ac6b3caade4b29e5ed57edea38d7b7f` |
| P2 arm C config | `94d0392ddee38a8be6ec30d9de159847ce966ece81825af81ce838b65cc23d38` |
| P3 arm C config | `cafc69f72a12cdef7150347cdd07906654c2ef1a33bf95a2e20858e94504a4bd` |
| P4 arm C config | `9e83a201d02823b5eda0fd260c99eba0b721740d9e3331791fb8d045b702a9ae` |
| P5 arm C config | `3f12ef412c25338187a6942465865a4605488f403adfe249218384f3218362a2` |
| Host `vibe` | `0dbf56fee389029dc292c78a110ab55a589d98832b061fb1c14f10424b35c36e` |
| Guest controller `vibe-phaseb-linux-arm64` | `1a7fc34bda87e05efcb426040de6aa3a47acd2436793bd950a6d116eba116eda` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `167a7dc0ca64f30a07ee1baf27b7aed6a62cb677e82b1cae2ce7c94d46d4aa81` |
| Public controls output | `bc80a6fe7077be3ba5dbdb2df85fbdd01a6546f5722b45d73faf1d9f8eb99087` |

Evidence root: `~/AIorchestrator/m5-freeze-r32/20261221T170000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-9db54fe` and
`build-9db54fe`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r32`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `86232117248` bytes free, `80.31 GiB`, above the
80 GiB threshold after clearing regenerable caches). Local Podman machines are
only stopped default and exact stopped historical R12; R32 root/state.db do
not exist. R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved and
untouched.

## R32 changes relative to frozen R31

1. R31 P1 completed end-to-end for the third consecutive live slot (R29/R30/
   R31), with bounded remote repair and green run-scope manifest.
2. R31 P2 failed during initial planning: the read-only Claude planner hit its
   8192 output-token cap and returned a contained
   `read-only launcher: invalid event stream`, aborting the slot before any
   task or admission, with zero unknown calls/incidents/pending intents.
   `9db54fe` retries initial planning exactly once only on that contained
   read-only invalid-stream error, transitioning the run from created back to
   planning without persisting a partial plan or replaying a settled intent;
   two consecutive failures fail closed after two total attempts and other
   planner errors are not retried (I182).
3. R32 carries all R30/R31 fixes together for the next live P2 execution:
   guest REPLAN clean stop (I181), planner contradiction/consistency rules
   (I180), reviewer REPLAN boundary (I148), per-model 2 MiB token-priced
   response ceiling (I162), planner expected-files completeness/no cross-task
   stubs (I180), run-namespaced repair tasks/absent-protected-test semantics
   (I148/I177), mapped PRD constraints in developer prompts (I179), remote
   checks-failed repair trigger (I177), run-only public test paths (I177),
   failure-focused excerpts (I175), task-increment reviewer scope (I148).
4. R32 keeps `max_attempts=2`, 1.00 USD cost caps, token caps
   `max_input_tokens=16000000`/`max_output_tokens=393216`, 2-hour deadline,
   `r32-` run/VM naming.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r32` (new DB/root; R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r32-s<slot>-<project>-<repetition>-<arm>` (`r32-s01-p1-r1-c`, `r32-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r32.py`; root `~/AIorchestrator/m5-measured-r32/20261221T170000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r32-s<NN>`; preparation free space `80.31 GiB` |
| Configs / probe | `measured-configs-r32` manifest `3db082a0…eff8`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R32 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R32 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks both slots and is
recorded without retry. R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19
are not retried or reused. Release remains NO-GO.
