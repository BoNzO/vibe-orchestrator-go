# M5 R24 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No R24 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R23 is closed FAIL and preserved (DB `open`, never resumed); R22 remains
closed and preserved; R21 remains stopped before slot 1, untouched; R20/R19
remain failed/untouched; R18/R17/R16/R15/R12 and all historical evidence
remain preserved. Release remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R24 protocol body (digest line omitted) | `42ecccc4063903398257169b11c0a0bce6b32b9ac5325920e0c65ba526a942ad` |
| M5 R24 protocol file (EN) | `2070e978fcec6f379833a2169b1e6aa3e572dab8494c4c2284d8eff51688ef83` |
| Measured code candidate commit | `4ea3628d0fa4cec00f2fee1ca10f92951cc83471` (`4ea3628`; task-local vs run-scope gate split, bounded run repair with union authorized scope and finding in prompt, failure-focused excerpts; clean gate GREEN on commit, coverage `79.8%`, floor `79%`) |
| R24 C-only run order `tests/benchmark/m5/run-order-r24-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R24 runner `scripts/m5/run-measured-r24.py` | `617c3ffc3289c6a12e7359332377efc71b3b0d734c64e06460e0d12a457b34b1` |
| R24 config renderer `scripts/m5/render_r24_configs.py` | `85dd76e12330c7cb314896c4479cbae3a5f8a105a2bb65d1fa85d87c0e0938be` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R24 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R24.md` | `7f0a761417eccc5d4d9679638c69a3f7e2be5d6e58994979a6c4a326b0de8349` |
| R24 arm C configs manifest | `f0696cda95e71894bb73fe8fc0df046762143e59352c3ddd4f96640676f6f9ee` |
| R24 arm C configs `manifest.sha256` | `6b50aae47b4bf17a46bccf7af9e0ba22f8fdac214cc3432010eb1c2ee410e99a` |
| P1 arm C config | `a90938aa33c37893a899579fd5fc6cb41dc083e95c35de81c838e01095487eee` |
| P2 arm C config | `22093495743299161deefe71965c2e712b0f01235fb2eb12dc01efe4405e95b9` |
| P3 arm C config | `903f237dd3b0bfb400ddccd1c17ab63c776f26f9c8125635bec54f54fbb504cc` |
| P4 arm C config | `5ab21b83b989bfbf913621bec14a204aaf093c32b0079b114bfb9a00a473324d` |
| P5 arm C config | `bc8fdfe9e3fab00fd3413eeb284c63791a2a5a8399583d1a02ee1a9989471bf7` |
| Host `vibe` | `c5e842ef5868dabaf0b010ff4b4b9895d008bb0f93f60fb95d82c0336d296c6b` |
| Guest controller `vibe-phaseb-linux-arm64` | `4e4e16479528d93ec92a010b624fce4f109c6e8302fd4957b642e3840fd1f766` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `70f399249dedcadc8ccba16cadae51d12e80fc386adc6503bd43edae8c1a9bf6` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `304074bfb60bd42a14b4978d8203018244b0d7a8032879c15ae31ec09e6db8b8` |

Evidence root: `~/AIorchestrator/m5-freeze-r24/20261220T210000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-4ea3628` and
`build-4ea3628`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r24`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `95000870912` bytes free, `88.48 GiB`, above the
80 GiB preflight threshold). Local Podman machines are only stopped default
and exact stopped historical R12; R24 root/state.db do not exist. R23/R22
roots/state.db remain preserved and untouched; R21/R20/R19 roots remain
untouched.

## R23 root cause corrected

R23 failed because the public PRD check was configured at task scope while the
planner split P1/P2 changes across tasks with disjoint `expected_files`; the
first task could never satisfy the public test owned by later tasks and
blocked the run before those tasks ran. `4ea3628` fixes this structurally:
task scope runs only `go build ./...` and `go vet ./...`; mandatory public
`go test ./...` runs on the integrated candidate at run scope. A failed
run-scope manifest creates at most `MaxAttempts` durable repair tasks over
the union of plan-authorized expected files, feeds the concrete redacted
finding into the developer prompt, and blocks completion until a fresh run
manifest is green or the repair budget is exhausted (`I177`). Output excerpts
are failure-focused (`I175`), and the R24 runner/package test forbids stale
`r22`/`r23` run/VM prefixes and verifies the task/run scope split.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r24` (new DB/root; R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r24-s<slot>-<project>-<repetition>-<arm>` (`r24-s01-p1-r1-c`, `r24-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r24.py`; root `~/AIorchestrator/m5-measured-r24/20261220T210000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r24-s<NN>`; preparation free space `88.48 GiB` |
| Configs / probe | `measured-configs-r24` manifest `f0696cda…f9ee`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics saved for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R24 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/capacity digests. After GO, fresh
R24 probe via `usd_probe_v3.py` for both models (sanitized success/failure
diagnostics kept) and live capacity >= 80 GiB/Podman/config/baseline/order/
cap/policy/binary/helper/evaluator checks must pass before slot 1; any failure
blocks both slots and is recorded without retry. R23/R22/R21/R20/R19 are not
retried or reused. R24 is only a targeted C-only P1/P2 quality and reliable
completion trial; release remains NO-GO and the functional threshold
(>=135/150 on a separate 15-slot C-only qualification with signed independent
evaluation) must be demonstrated later.
