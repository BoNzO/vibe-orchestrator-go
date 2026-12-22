# M5 R46 P5-only freeze record (prospective targeted C-only P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R46
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R45 P5-only
closed FAIL and preserved (never resumed/reused); R44 P3-only closed PASS and
preserved; R43 was never run (owner NO-GO, frozen only); R42/R41/R40/R39/R38/
R37/R36 closed FAIL and preserved (R38 carries 1 preserved unknown call/
incident/pending); R35 P2-only closed PASS and preserved; R34 was never run
(owner NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and
preserved; R22 remains closed and preserved; R21 remains stopped before slot
1, untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all
historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R46 P5-only protocol body (digest line omitted) | `38390d0862e31af107895f7a1259689540845bcd3423909b5e25d78de57d6f52` |
| M5 R46 P5-only protocol file (EN) | `f1e88999c74bde266a7620c16579ffac292402c42d9e26973736c5f8f6a37c6d` |
| Measured code candidate commit | `332f7e7bb2721b725bc4a5aa918f33791c81364a` (`332f7e7`; structural bounded staged plan construction I182/I190 with pretty-printed outline artifact within read-tool line limits and hermetic P5 saturating-case proof, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval; includes planner stale-test scope incl. `cmd/` I180, compact review JSON + bounded read-only reviewer retries I189, reviewer/supervisor compatibility rule I188, contained requeue after productive rework MaxAttempts+1 I185/I186, 300s M2 timeout/always-clean relay cleanup I187, verifier `/tmp` 256m exec + 3072m memory I184, and all prior fixes; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 184 invariants) |
| R46 P5-only run order `tests/benchmark/m5/run-order-r46-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R46 runner `scripts/m5/run-measured-r46-p5only.py` | `4e2541f60740b88050d1002a7355e014696b6284d9606ee81ae62852eefd9a84` |
| R46 config renderer `scripts/m5/render_r46_p5only_configs.py` | `79b00dfc29b7794d29c2fcf794321e7cd9afc1af779283405285d31d506b5ed6` |
| R46 package anti-drift test `tests/m5_r46_p5only_package_test.go` | `d1d1e63b3a96a27d4c926d21c0da817237c428575327644464dbed54aac14db4` |
| R45 P5-only result `docs/en/M5-R45-P5ONLY-RESULT.md` | `1146692fe3c15df492ef7c188e06e7ba806b7abaf893927ccd3eb2e4e0c34064` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R46 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R46-P5ONLY.md` | `0217f2f1201fccf8a86061d87b8894522039ba5e7212a87f108401e403a0a1bb` |
| R46 arm C configs manifest | `f91703360fe7317777e1cd6d8ec7ebf6a203e0033fbf788ff823e04d785f6f10` |
| R46 arm C configs `manifest.sha256` | `6886479c501e48202b21e3e002a73ce897f7eebfde4a580c9071ee9c7efde512` |
| P1 arm C config | `0a3f580a448de61f486b0d72bed5b7bfc9f41f8278128b0cfef18db1e3aad4a1` |
| P2 arm C config | `f7a74cd3933f326150d966c77a94ec85997ff5bd901a444bc52a83739b836e6d` |
| P3 arm C config | `fe538ea87e80d521d3f9aef0235b1a44a9676086a8899d2d60eb7d7be8b2ebcf` |
| P4 arm C config | `9b1bc0c6a09ec3c83aac2573262f74a87f52b5967f86b5eef6cd7675c85a1634` |
| P5 arm C config | `da6c654c262b08e02c3080400394c8993dd50f1a2f54c7f74f5a7a30606cbc88` |
| Host `vibe` | `6d25b40bab37a9d7eb0ac4b225c4da7ad69712d3f9c0a5a9268e4d0a99344cee` |
| Guest controller `vibe-phaseb-linux-arm64` | `2b73757fae174e891d68133314f79e4dfd3a0fb851bf3f06bdcb6ce81d636278` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `298daac027c61f737157daa922e45362ba44abd404e15d0877ee87dfab43a5ee` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `4f22ff219048f127a2a52be677d765f3b33cd380d396847b949f80c5b979960b` |
| Public controls output | `47cb592d69c72942fd4246dddb6c0136a262f86ae27e1cd310d0c28bee0ce3ad` |

Evidence root: `~/AIorchestrator/m5-freeze-r46-p5only/20261222T230000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-332f7e7` and
`build-332f7e7`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r46-p5only`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R46
root/state.db do not exist. R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/
R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved and
untouched.

## R46 scope relative to frozen R45

1. R45 P5-only failed in planning after the complete-plan call hit 8192 and
   the outline retry succeeded: the outline artifact was compact single-line
   JSON and the read-only model's read/grep tools truncated the line before
   T2 metadata, so the detail stage returned prose and phaseb role verification
   rejected it fail-closed. Zero unknown/incidents/pending, VM torn down.
2. Candidate `332f7e7` writes the staged outline as indented pretty-printed
   JSON with trailing newline within read-tool line limits and states this in
   the detail prompt; the hermetic P5 test now asserts the actual outline
   artifact is multi-line with every line <=2000 characters on each detail
   call while proving one outline + three detail chunks assemble the complete
   valid five-task plan after the complete-plan request fails.
3. R46 runs only P5-R1-C on candidate `332f7e7`; no P1/P2/P3/P4 repeat, no A/B.
4. R46 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r46-` run/VM naming,
   4096m VM memory, task-scope repository build/vet/test checks for P5 and
   run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r46` (new DB/root; R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run ID | `r46-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order file digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r46-p5only.py`; root `~/AIorchestrator/m5-measured-r46/20261222T230000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static arm C budget `100` requests per intent / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VM `vibe-m5r46-s01`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r46-p5only` manifest `f9170336…f6f10`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R46 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R46 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before the slot; any failure blocks the slot and is
recorded without retry. R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/
R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or
reused. Release remains NO-GO.
