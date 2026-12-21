# M5 R37 P3-P5 freeze record (prospective targeted C-only P3–P5 quality trial)

Status: prospective freeze package prepared on 2026-12-21. **No R37 owner GO
is recorded by this file and no measured slot or provider probe is authorized
until a new explicit owner GO references this package.** R36 is closed FAIL and
preserved (DB `open`, never resumed); R35 P2-only is closed PASS and preserved
(DB `open`); R34 was never run (owner NO-GO) and remains untouched; R33/R32/
R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and preserved (R27 unrun after
NO-GO); R22 remains closed and preserved; R21 remains stopped before slot 1,
untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all
historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R37 P3-P5 protocol body (digest line omitted) | `292341ce1e88c64a93866607617ec768363b63d2dab8680defda68f7c21a44cc` |
| M5 R37 P3-P5 protocol file (EN) | `33645a6f4fbb681189c073b7214809378a7a6557217177d3d24e08f96686cbfc` |
| Measured code candidate commit | `b66f2c78c2e214f48da08c8aaa51f1a821db4436` (`b66f2c7`; verifier `/tmp` exec + 3072m memory (I184); contained worker failures reconcile as failed attempts with bounded rework or clean block + concise-work prompt guidance (I185); includes R35-passing `29f70a2` fixes: contained read-only relay cleanup I183, reverted over-constrained planner paragraph, bounded planner retry I182, clean guest REPLAN stop I181, reviewer REPLAN boundary I148, per-model response ceiling I162, run-namespaced repair tasks I148/I177, mapped PRD constraints I179, remote repair trigger I177, run-only public test paths I177, failure-focused excerpts I175, task-increment reviewer scope I148; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 179 invariants) |
| R37 P3-P5 C-only run order `tests/benchmark/m5/run-order-r37-p3p5-c.csv` | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R37 runner `scripts/m5/run-measured-r37-p3p5.py` | `843549d5cb5da59b9fc77892d2af5a6522bb925225911d9a75b1bee6f240f9e1` |
| R37 config renderer `scripts/m5/render_r37_p3p5_configs.py` | `38d56a04d41522f60fd75000497b4c68824060a3a169657ab5268c1e633f7d63` |
| R37 package anti-drift test `tests/m5_r37_p3p5_package_test.go` | `f91fb24b4c5508b13c7ff1ebca05f5ed28f2d25ce12a19b37f454c1e02f8644c` |
| R36 result `docs/en/M5-R36-P3P5-RESULT.md` | `e577348ff606010a59daac8796f145ed70814b6a30a12eb83a249c59cd2582d6` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R37 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Public PRD checks record `docs/en/M5-PUBLIC-PRD-CHECKS.md` | `794a238063c5a60a4d01c841cfadd773530edd9d6dfcaa1db162c84ad64edea2` |
| P1 public test `tests/benchmark/m5/public/p1/m5_public_test.go.txt` | `e6059cdd7b1dfb400f4735eeaf322f6fe784441b5877bc78c317f6e7af187295` |
| P2 public test `tests/benchmark/m5/public/p2/m5_public_test.go.txt` | `d9a6b213521b85ba0b97f9dea632bb5bd81b590f465f9dc13f8ddf20dea0a02a` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R37-P3P5.md` | `9b6df3c263fe28914a192ab2426162a7e63c9c2421ada7837632c2316a2cc5fe` |
| R37 arm C configs manifest | `570e2f92bca8d1ad2e2958fb7c4fcd3d30be639ad62e190626da2332a9acd8b8` |
| R37 arm C configs `manifest.sha256` | `4d44ad494c7007ff91dfb3d632bcf874fe6eacbec79f328f09d56988d4f3c76d` |
| P1 arm C config | `2a552b8874029641bfaf9ab78e434a561aef6899d11f20f861d72d98acb419ed` |
| P2 arm C config | `9e0d25264c140dc600fb4166f36ce9d0fbf61d614ff3d03f79c945e0ddf82e02` |
| P3 arm C config | `b869fec092d306ae7e5e56579394e7ba79288c3f5f256a05a351502173578954` |
| P4 arm C config | `3abd5884b72ba8e4c2ec30ea10878c7507fc73678a8e324c2734c13243e65081` |
| P5 arm C config | `30d20a11099a1b804b42b2c8cf832f3659957657ca65ea6ff0850c9c96de2281` |
| Host `vibe` | `ab9a7838992b7d358845674ae73cda41fdaacd9442a31fafbf36ea456b48d098` |
| Guest controller `vibe-phaseb-linux-arm64` | `75efb86048b328a8ea307ffadce0d24cec7c994676bbbf062945cf274ad24e5a` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `969d1298e3b05528fa2dd2014e71ee4c83489ad3306708a523de36ce00fef7c2` |
| Public controls output | `92df0046ff575268d0748303c56531d13e1f8a3f6ca773b70dfa0d8e53d92be5` |

Evidence root: `~/AIorchestrator/m5-freeze-r37-p3p5/20261221T233000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-b66f2c7` and
`build-b66f2c7`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r37-p3p5`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R37
root/state.db do not exist. R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/
R24/R23/R22 roots remain preserved and untouched.

## R37 changes relative to frozen R36

1. R36 P3 failed blocked because verifier `/tmp` was `noexec` (gote e2e builds
   and executes helpers in `/tmp`) and verifier memory/tmpfs caused P5 task 3
   retry vet `signal killed` (modernc sqlite OOM); `b66f2c7` makes `/tmp`
   executable in the networkless read-only privilege-dropped verifier, raises
   verifier memory to 3072m, and R37 runner VM memory to 4096m (I184).
2. R36 P4 planning retry succeeded and plan was approved, then DeepSeek's
   first developer turn spent all 8192 output tokens as reasoning
   (`reason=length`); the worker launcher contained the failure but
   `executeOfflineTask` returned it as a fatal scheduler error. `b66f2c7`
   reconciles deterministic contained worker failures as aborted-with-evidence
   and bounded rework/clean block with concise-work prompt guidance (I185).
3. R36 P5 task 3 attempt 1 showed task-scope build/vet/test catches a real
   increment compile mismatch; P5 attempt 2 was only the OOM above.
4. R37 keeps `max_attempts=2`, 1.00 USD caps, token caps
   `16000000`/`393216`, 2-hour deadline, `r37-` run/VM naming, task-scope
   repo build/vet/test checks for P3–P5.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r37` (new DB/root; R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r37-s01-p3-r1-c`, `r37-s02-p4-r1-c`, `r37-s03-p5-r1-c` |
| Slots / order | 3 immutable C-only slots P3-R1-C, P4-R1-C, P5-R1-C; order file digest `434f6c18…0d42` |
| Runner / root | `scripts/m5/run-measured-r37-p3p5.py`; root `~/AIorchestrator/m5-measured-r37/20261221T233000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; SQLite reserve >= 10 GiB; verifier 3072m; VMs `vibe-m5r37-s<NN>`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r37-p3p5` manifest `570e2f92…d8b8`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R37 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R37 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks all slots and is
recorded without retry. R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/
R22/R21/R20/R19 are not retried or reused. Release remains NO-GO.
