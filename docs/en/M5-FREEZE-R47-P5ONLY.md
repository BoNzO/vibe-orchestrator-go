# M5 R47 P5-only freeze record (prospective targeted C-only P5 quality trial)

Status: prospective freeze package prepared on 2026-12-22 (UTC). **No R47
owner GO is recorded by this file and no measured slot or provider probe is
authorized until a new explicit owner GO references this package.** R46/R45
P5-only closed FAIL and preserved (never resumed/reused); R44 P3-only closed
PASS and preserved; R43 was never run (owner NO-GO, frozen only); R42/R41/R40/
R39/R38/R37/R36 closed FAIL and preserved (R38 carries 1 preserved unknown
call/incident/pending); R35 P2-only closed PASS and preserved; R34 was never
run (owner NO-GO); R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are closed and
preserved; R22 remains closed and preserved; R21 remains stopped before slot
1, untouched; R20/R19 remain failed/untouched; R18/R17/R16/R15/R12 and all
historical evidence remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R47 P5-only protocol body (digest line omitted) | `08ee884c66834aa1938d6981f9a379dc849742e9a8a7eee3a3d58914cd3c105d` |
| M5 R47 P5-only protocol file (EN) | `46d45a2f65686899a2a419f8b1ab7d4e389f3bc4d663b603c9eb9564a2ab578d` |
| Measured code candidate commit | `aa103e23ef6e86238dfb93b94caf20c5c3107ff0` (`aa103e2`; structural bounded staged plan construction I182/I190 with pretty-printed outline within read-tool line limits, bounded concise detail contract (description <=400, 1..6 criteria each <=160, total <=900) and role-rejection retry once with hermetic P5 saturating-case proof, strict plan-outline/plan-details contracts accepted by phaseb read-only planner verification, no partial plan persisted, normal complete-plan validation/owner approval; includes planner stale-test scope incl. `cmd/` I180, compact review JSON + bounded read-only reviewer retries I189, reviewer/supervisor compatibility rule I188, contained requeue after productive rework MaxAttempts+1 I185/I186, 300s M2 timeout/always-clean relay cleanup I187, verifier `/tmp` 256m exec + 3072m memory I184, and all prior fixes; clean gate GREEN on commit, coverage `79.9%`, floor `79%`, 184 invariants) |
| R47 P5-only run order `tests/benchmark/m5/run-order-r47-p5only-c.csv` | `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| R47 runner `scripts/m5/run-measured-r47-p5only.py` | `5819911dd0e20f3c7af78b4415f01525385a3a8b66c4dfea7cf7e90e187937ce` |
| R47 config renderer `scripts/m5/render_r47_p5only_configs.py` | `f87a184e1448a33b53d24b490320f9c1710ae14a2260a83904692229927637c0` |
| R47 package anti-drift test `tests/m5_r47_p5only_package_test.go` | `8c309cce3b095810f0e3e8094516bcf6dfe377765d95157d9cd0e169d032096b` |
| R46 P5-only result `docs/en/M5-R46-P5ONLY-RESULT.md` | `6d5744b87fece1b8015e37f5789511a844859e0b9d5f1346b14cb9b7b5dde880` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R47 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| Persistent baseline preflight `scripts/m5/baseline_preflight.py` | `d430fc96d8d7c823848e832cfbc271f42d76472cbaa44a170678e2c3f11fe9b4` |
| Arm C preflight validator `scripts/m5/arm_c_preflight.py` | `6e01df71e30c44b3ec567ba9b9fc1367199163b71393e944c41ebf2d7905233e` |
| Podman preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R47-P5ONLY.md` | `ad9a064dcd1e4df1f0fe21e211fb6313e45c5594d12e44ea81dea6f57cd99140` |
| R47 arm C configs manifest | `3f23fa23210c31d2e1403f79df303c1df6860ada0b77dd5b6b591c11add75677` |
| R47 arm C configs `manifest.sha256` | `645a16a6a66cef57447536be8139aa4f4bcb53009bccdfe8eebac368356fdd79` |
| P1 arm C config | `226e70107aefa715b4803eeb5c853d3d021433bec5e36452579c171b5a6e0eb2` |
| P2 arm C config | `082177efaf14f34385e2096b6fabb94e2c903f8087a2afe9a903fbb943223ee3` |
| P3 arm C config | `5c97de16137fbf2c510cbb3c89fba1f2e0b2d5f6f297bd422b2785d0129557cd` |
| P4 arm C config | `8c3bcc2b2c1dfa29238e937415234f6b9e2b3b6fff67762be0b8c0b04a4706d3` |
| P5 arm C config | `0d4b804393f64e50f3c31dc98444012dba37debac652ba69e9ae4bc768f8f96c` |
| Host `vibe` | `1c6c051a93e40448cc39d8ee35978c107351f4ed7c0eb799a901de4607039f1f` |
| Guest controller `vibe-phaseb-linux-arm64` | `0d808c4300297240ee3f365000d26e5ccfd1f6aa2630c8c3281f37c50f371326` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `6b3b8533d76cd997676b1cc481d003b91efdcbfa59cb72c2628e4f52493b5c47` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `dd74970558ece7e5e27c4a43875203a00066371f7e11a9c53890022217efe035` |
| Public controls output | `9395dade8ce474f4783556ffa1f2bfd4f79fa946a62f11acde8d765b25b5db26` |

Evidence root: `~/AIorchestrator/m5-freeze-r47-p5only/20261223T010000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-aa103e2` and
`build-aa103e2`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r47-p5only`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed host free space above the 80 GiB threshold after
clearing regenerable caches; live preflight must still pass). Local Podman
machines are only stopped default and exact stopped historical R12; R47
root/state.db do not exist. R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/
R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 roots remain preserved and
untouched.

## R47 scope relative to frozen R46

1. R46 P5-only reached a valid staged 4-task plan and approved tasks 1-2, but
   task 3 exhausted three developer attempts with contained finish-reason
   length (DeepSeek 8192 reasoning tokens, zero output) because staged detail
   output was overly verbose (~1-2 KB/task, 5-7 long criteria versus concise
   R37 ~440-740 bytes/task). Zero unknown/incidents/pending, VM torn down.
2. Candidate `aa103e2` enforces a bounded concise detail contract in schema,
   validation and prompt (description <=400 chars, 1..6 criteria each <=160
   chars, total <=900 chars; no PRD restating), carries underlying phaseb role
   rejection reason and retries a staged role-contract rejection at most once.
   Hermetic P5 test remains green within bounds and still asserts pretty
   outline line limits, exact requested IDs, 1 outline + 3 detail chunks and a
   complete valid five-task plan.
3. R47 runs only P5-R1-C on candidate `aa103e2`; no P1/P2/P3/P4 repeat, no A/B.
4. R47 keeps `max_attempts=2` productive attempts per task, 1.00 USD caps,
   token caps `16000000`/`393216`, 2-hour deadline, `r47-` run/VM naming,
   4096m VM memory, task-scope repository build/vet/test checks for P5 and
   run-scope `p5-go-test`.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r47` (new DB/root; R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run ID | `r47-s01-p5-r1-c` |
| Slots / order | 1 immutable C-only slot P5-R1-C; order file digest `d95be730…dedb85` |
| Runner / root | `scripts/m5/run-measured-r47-p5only.py`; root `~/AIorchestrator/m5-measured-r47/20261223T010000Z`; VM memory 4096m |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static arm C budget `100` requests per intent / `3.21 USD` unchanged; `max_attempts=2` productive; token caps `16000000`/`393216`; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB disk / 4 GiB memory; verifier 3072m with 256m exec `/tmp` and 768m exec cache; SQLite reserve >= 10 GiB; VM `vibe-m5r47-s01`; preparation free space above `80 GiB` after cache cleanup |
| Configs / probe | `measured-configs-r47-p5only` manifest `3f23fa23…75677`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R47 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/token-caps/capacity digests.
After GO, fresh R47 probe via `usd_probe_v3.py` for both models and live
capacity >= 80 GiB/Podman/config/baseline/order/cap/policy/binary/helper/
evaluator checks must pass before the slot; any failure blocks the slot and is
recorded without retry. R46/R45/R44/R43/R42/R41/R40/R39/R38/R37/R36/R35/R34/
R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19 are not retried or
reused. Release remains NO-GO.
