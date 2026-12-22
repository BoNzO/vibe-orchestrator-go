# M5 R48 P5-only freeze record (prospective targeted C-only P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R48
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R47/R46/
R45 P5-only closed FAIL and preserved (never resumed/reused); R44 P3-only
closed PASS and preserved; R43 was never run (owner NO-GO, frozen only);
R42/R41/R40/R39/R38/R37/R36 closed FAIL and preserved (R38 carries 1 preserved
unknown call/incident/pending); R35 P2-only closed PASS and preserved; R34 was
never run (owner NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are
closed and preserved; R22 remains closed and preserved; R21 remains stopped
before slot 1, untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/
R12 and all historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R48 P5-only protocol body (digest line omitted) | `2f68e05187f790d31a8fb9cf101bb0e091e88c1a25d8328f274ec3dc26486eba` |
| M5 R48 P5-only protocol file (EN) | `dcbe61d633b38142998f16505e4d9729cca1606ff46fb7adeba6da320dac5a15` |
| Measured code candidate commit | `bb77fc828d3a6e721c4371a4f342e80a41a6a121` (`bb77fc8`; tasks-only staged outline contract with canonical PRD requirements injected deterministically, pretty-printed outline within read-tool line limits, bounded concise detail contract (description <=400, 1..6 criteria each <=160, total <=900), up to two retries (three attempts) per staged stage on contained stream/role-contract failure, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval with hermetic P5 saturating-case proof (I182/I190); includes all prior candidate fixes: planner stale-test scope incl. `cmd/` I180, compact review JSON + bounded read-only reviewer retries I189, reviewer/supervisor compatibility rule I188, contained requeue after productive rework MaxAttempts+1 I185/I186, 300s M2 timeout/always-clean relay cleanup I187, verifier `/tmp` 256m exec + 3072m memory I184, and all prior fixes; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 184 invariants) |
| R48 P5-only run order `tests/benchmark/m5/run-order-r48-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R48 runner `scripts/m5/run-measured-r48-p5only.py` | `17ec4493ef84f3d2a3cb6906c1f8f1883831e2ff437adbbaf2ed3c2f48f4b3af` |
| R48 config renderer `scripts/m5/render_r48_p5only_configs.py` | `9fc9b65dbf928f90c66ac225866a1f7c3cce54a346b92a8efbf947344779ef97` |
| R48 package anti-drift test `tests/m5_r48_p5only_package_test.go` | `628b7f6d22e8130686abdf1f7be0c4d98f45b376e189776c471cdbadfd12e426` |
| R47 P5-only result `docs/en/M5-R47-P5ONLY-RESULT.md` | `fffcf3738a5c6f3d2b90df7baaf9bac09f434bca5c35fd17119da8908c3c309f` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R48 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R48-P5ONLY.md` | `5f1f2bd3878ec84fc0cb7530954a551080f9ad4b2b5f0e43f38bc87cccddb9ab` |
| R48 arm C configs manifest | `6fcf28d61e96d739235c8a99510e0f5076f60ab0e2188e3ed4c783d0907333e5` |
| R48 arm C configs `manifest.sha256` | `8b50e1084c4433f74f556b85428b9ce4d49e6d6d899a2fdc3a419c1de7cea07d` |
| P1 arm C config | `461f274641f7aed80c4d72cfb1e9feaabfdfd1875cc63f132d36da5365ad333e` |
| P2 arm C config | `eded15b44840ab3d5a4c738387ae1a8454baef2ded65c2ba94d6bba9b365f42f` |
| P3 arm C config | `4e35399eac3570c75032cab3a1650ecf72c01dbfdd6cbdda2fc7e6aeb6c59f63` |
| P4 arm C config | `f99233bb08016088f0d502f9aedd0b5e71b4067c69cf5f7af921ece2a229c6d6` |
| P5 arm C config | `def0cb1422de51f7a1ec4ce4a8542eec363c5776e93cace148c2d1da727d03a9` |
| Host `vibe` | `c73695bc638c4b24e9758982eef3bfa7770d2ce66e92c1c5776518f9c7dba3cd` |
| Guest controller `vibe-phaseb-linux-arm64` | `d820080c4e068f1169d6da44de086a704388f95648aee34a839dab4c9cd247c1` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `3f585017e6c1fea4be333d5f72fa8feef5aedcccd6ff8bef347e941b5544e132` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `0846437bd82aa70cc8cbc6c2baecb27e4c4b38aa844ce77640b0d178c9b6036a` |
| Public controls output | `341e6546056a6bfa340be5d77ea1e222cdca5bc1fe9a2eaf5be78068dfb29980` |

Evidence root: `~/AIorchestrator/m5-freeze-r48-p5only/20261223T030000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-bb77fc8` and
`build-bb77fc8`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r48-p5only`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R48
root/state.db do not exist. R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/
R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved
and untouched.

## R48 scope relative to frozen R47

1. R47 P5-only full plan hit 8192 and reset as expected, but the outline
   stage still asked the model to emit requirements/risks/open questions and
   hit 8192 on both bounded attempts (20 observed calls, 0 unknown/incidents/
   pending, 0.046651 USD, VM torn down); planning failed before persistence.
2. Candidate `bb77fc8` makes the outline contract tasks-only (schema requires
   only schema_version + tasks metadata), injects canonical PRD requirements
   deterministically, sets risks/open questions empty, keeps pretty-print
   read-tool line limits, bounded concise detail contract, and allows up to
   two retries (three attempts) per staged stage on contained stream or
   phaseb role-contract failure. Hermetic P5 test updated to tasks-only outline
   and asserts canonical requirement injection plus bounds/pretty/IDs.
3. R48 runs only P5-R1-C on candidate `bb77fc8`; no P1/P2/P3/P4 repeat, no A/B.
4. R48 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r48-` run/VM naming,
   4096m VM memory, task-scope repository build/vet/test checks for P5 and
   run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r48` (new DB/root; R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run ID | `r48-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order file digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r48-p5only.py`; root `~/AIorchestrator/m5-measured-r48/20261223T030000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static arm C budget `100` requests per intent / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VM `vibe-m5r48-s01`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r48-p5only` manifest `6fcf28d6…333e5`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R48 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R48 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before the slot; any failure blocks the slot and is
recorded without retry. R47/R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/
R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not
retried or reused. Release remains NO-GO.
