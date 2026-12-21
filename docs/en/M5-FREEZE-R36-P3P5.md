# M5 R36 P3-P5 freeze record (prospective targeted C-only P3–P5 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-21.
**No R36 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R35 P2-only is closed PASS and preserved (DB `open`); R34 was never run (owner
NO-GO) and remains untouched; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are
closed and preserved (R27 unrun after NO-GO); R22 remains closed and
preserved; R21 remains stopped before slot 1, untouched; R20/R19 remain
failed/untouched; R18/R17/R16/R15/R12 and all historical evidence remain
preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R36 P3-P5 protocol body (digest line omitted) | `6163319d351e9f83ad71b7d05de763e039931bec5f06fc7b32aff8b3395fd1c8` |
| M5 R36 P3-P5 protocol file (EN) | `a8afb767f7a0b72a62e6966b86e49bac7c3330854678fa5837afc97e9d489714` |
| Measured code candidate commit | `29f70a24b85999f5bbceea0dd27f294032523880` (`29f70a2`; unchanged R35-passing candidate: stops and removes the per-intent relay when a read-only launcher fails deterministically after its agent container is confirmed exited/inactive (I183); includes reverted over-constrained planner paragraph (I180), bounded planner retry (I182), clean guest REPLAN stop (I181), reviewer REPLAN boundary (I148), per-model response ceiling (I162), run-namespaced repair tasks/absent-protected-test semantics (I148/I177), mapped PRD constraints (I179), remote repair trigger (I177), run-only public test paths (I177), failure-focused excerpts (I175), task-increment reviewer scope (I148); clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 177 invariants) |
| R36 P3-P5 C-only run order `tests/benchmark/m5/run-order-r36-p3p5-c.csv` | `434f6c18d97734602da123eea36fde09d6b148737cc082cf32887d581a870d42` |
| R36 runner `scripts/m5/run-measured-r36-p3p5.py` | `35f61119d7ab5be1e2a4ddde13aeadd7b7a982ddb7ceb11a9e515e7d1b748362` |
| R36 config renderer `scripts/m5/render_r36_p3p5_configs.py` | `5aee3b1c6357052cbf9c5952ef7b300e82f66003656944ffb72e3f970aafd007` |
| R36 package anti-drift test `tests/m5_r36_p3p5_package_test.go` | `56d7f3af2d20b22b885376fba0ba99eea50ef8ce9619ec22f2dbdda8c024b99d` |
| R35 P2-only result `docs/en/M5-R35-P2ONLY-RESULT.md` | `7438053ad54acf6d85bfe5235143c6421e02a7dfcd0977524af14f3afba7373f` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R36 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R36-P3P5.md` | `17c9e7fe19a446c9d62ad21a0afe0ba7430867b873d778f28a071c907854c36e` |
| R36 arm C configs manifest | `a39254c03fb3c5244af827855043d1e5f1e32c84790a9d2dcdd090b904301a6d` |
| R36 arm C configs `manifest.sha256` | `58c66db7b68343cd7f9065238c0b9e31ce7dfb00f925003ff757fe51e5406699` |
| P1 arm C config | `88288c18aea3af6f9afdb5a8750c3a292514851507a90919ae9f0393601b7f93` |
| P2 arm C config | `de5e7f766885fb95dde7d1ac8a009c13e2a33b493cfbedb763e1a13c2cc0d5bc` |
| P3 arm C config | `bf89fbb260b230fe5c047c7f3033ee98e9d9c04799ae957ce1b72eae816d58cc` |
| P4 arm C config | `62ca99074368f0e11f333caf08fe160fd20c34a89adbb6ae16457f5e26f3b307` |
| P5 arm C config | `1aa7e003c9a27ceca7bcac7e1a0e8111c01775e450f2908b80f9caed453f5a4e` |
| Host `vibe` | `9e726760f1822e031ea9e39eabe043eb4f905c6318d6903130aa91e7b87ec9fb` |
| Guest controller `vibe-phaseb-linux-arm64` | `7f022bceeefce7573cd4f0ffb565ef3e6eab7391cd6504345ee5b3f61f1dd52c` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `c07354089c1497c54a325d3918d00514f40c5779fddfbe60f4afe9d18cdb22ea` |
| Public controls output | `65d23f139605a58a004bb6e3dd0adda37d8cd91d8362fc603936d506fcb9bec1` |

Evidence root: `~/AIorchestrator/m5-freeze-r36-p3p5/20261221T220000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-29f70a2` and
`build-29f70a2`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r36-p3p5`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R36
root/state.db do not exist. R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/
R23/R22 roots remain preserved and untouched.

## R36 P3-P5 changes relative to frozen R35 P2-only

1. R35 P2-only passed live: run `r35-s01-p2-r1-c` completed after bounded
   planner retry (first planner attempt contained invalid stream, second
   attempt valid and approved), two tasks plus one run-scope repair task
   approved, public P2 go-test green after repair, zero unknown/incidents/
   pending, cost 0.132595 USD. P2 remains diagnostic evidence only and is not
   transferable to the final 15-slot qualification.
2. R36 runs the remaining P3–P5 project slots on the same candidate `29f70a2`
   with fresh fixtures/VMs and new campaign identity. The R36 renderer adds
   task-scope repository `go build ./...`, `go vet ./...`, `go test ./...`
   checks to P3–P5 configs while keeping each project go-test check at run
   scope (I177), consistent with the P1/P2 task/run split.
3. R36 keeps `max_attempts=2`, 1.00 USD cost caps, token caps
   `16000000`/`393216`, 2-hour deadline, `r36-` run/VM naming.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r36` (new DB/root; R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r36-s01-p3-r1-c`, `r36-s02-p4-r1-c`, `r36-s03-p5-r1-c` |
| Slots / order | 3 immutable C-only slots P3-R1-C, P4-R1-C, P5-R1-C; order file digest `434f6c18…0d42` |
| Runner / root | `scripts/m5/run-measured-r36-p3p5.py`; root `~/AIorchestrator/m5-measured-r36/20261221T220000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r36-s<NN>`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r36-p3p5` manifest `a39254c0…1a6d`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R36 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R36 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before slot 1; any failure blocks all slots and is
recorded without retry. R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/
R21/R20/R19 are not retried or reused. Release remains NO-GO.
