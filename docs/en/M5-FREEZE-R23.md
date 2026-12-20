# M5 R23 freeze record (prospective targeted C-only P1/P2 quality trial)

Status: prospective freeze package prepared for owner review on 2026-12-20.
**No R23 owner GO is recorded by this file and no measured slot or provider
probe is authorized until a new explicit owner GO references this package.**
R22 remains closed and preserved (DB `open`, never resumed); R21 remains
stopped before slot 1 after its HTTP 400 prefixed-model probe, untouched (zero
slots, zero campaign spend, no state.db); R20/R19 remain failed/untouched;
R18/R17/R16/R15/R12 and all historical evidence remain preserved. Release
remains **NO-GO**.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R23 protocol body (digest line omitted) | `6114532e514dff9bd51d34dbf6aa87ce0869339eaf5bde3dccb045adccb813cc` |
| M5 R23 protocol file (EN) | `b47eabfb02222d4942ff61bda6e499c61f190eac7882afcc2076ca7d654b712f` |
| Measured code candidate commit | `e0c863ab1e35d23906a1d51e6984b2d64a4d27b3` (`e0c863a`; wires public PRD check findings into the hardened C cycle and adds the two-domain settlement/upstream-timeout hermetic proof; inherits `ff43147` I174 + public checks and `2b3a2fc` I172/I173; clean gate GREEN on commit, coverage `79.8%`, floor `79%`) |
| R23 C-only run order `tests/benchmark/m5/run-order-r23-c-only.csv` | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R23 runner `scripts/m5/run-measured-r23.py` | `611ea019f1602f98c633aefe56ddd48970f32129067d59e1528e21a43dd5ea95` |
| R23 config renderer `scripts/m5/render_r23_configs.py` | `9dfba6b2de31dc4f97823c0252d326da72657e2e50774650c5c8044b260d4c6b` |
| Public controls verifier `scripts/m5/verify_public_controls.py` | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client `scripts/m5/usd_probe_v3.py` | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| Frozen v1/v2 probe clients | `37caf4ca…91c3` / `53c4f3cb…136d` (unchanged) |
| R23 policy `scripts/m5/c_only_policy_v3.py` | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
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
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R23.md` | `7b08362f99b2a9b1e6d96473c5c82a3b5a27357641b7a2c5a13a0e34abca186a` |
| R23 arm C configs manifest | `ec55f2c3734a21b925ad41ddfe9c2d8f556cd300cc6c13432edc6d9a8c02427a` |
| R23 arm C configs `manifest.sha256` | `e03b8a51b840850124151970f7cfd352640905a4151ac9b8e5ece3769ea2bc60` |
| P1 arm C config | `36a9f7434f54f1c2d6f2bf0a10c989d6b4b1a4140b64dbff9e56459861687e41` |
| P2 arm C config | `c7cf2ec961e90bb4f84530c1ee82d1d66c7149b3fd0a8402bd087c227fc12cbe` |
| P3 arm C config | `506c50976d3931d1e3c66c7ae8ceebfdc71458a7a98caabf10eebe9c9dceeb68` |
| P4 arm C config | `2bbfe9cb18d83b4f5dde60137e8ffaa836c177b818519e71a0dde398202ae7a9` |
| P5 arm C config | `c95ca7d132c33771030017530db8322b4417e0307ef8c6243e7631a2511a5aca` |
| Host `vibe` | `2e31b4f75e30ea3e465720635683d77dee951f2005dcbd90bf612570c125ee3d` |
| Guest controller `vibe-phaseb-linux-arm64` | `d873e764c6d6e31571d9c579bd42694585affeda675d00696f5f20728a3a31df` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `eb56514bd90878fb5872672b725c9caf00ca69da2aff5f09e0bb732c8d1c6a53` |
| Protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Pinned OpenCode wrapper | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |
| `images/golang.tar` | `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56` |
| `images/opencode.tar` | `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1` |
| Clean status before/after build | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (empty) |
| Local no-provider preflight record | `5fc455c3e25cfec99818f24e824c325fbdaafc5ca170c750f53857dd57dca92a` |

Evidence root: `~/AIorchestrator/m5-freeze-r23/20261220T200000Z/`. Clean
clone/build inputs: `~/AIorchestrator/m5-runtime/clean-e0c863a` and
`build-e0c863a`. Configs: `~/AIorchestrator/m5-runtime/measured-configs-r23`.
Persistent baselines unchanged at `~/AIorchestrator/m5-baselines-20261220`
(I170; preparation observed `84755382272` bytes free, `78.93 GiB`, below the
80 GiB preflight threshold, so live preflight requires cleanup before slot 1).
Local Podman machines are only stopped default and exact stopped historical
R12; R23 root/state.db do not exist. R22 root/state.db remain preserved and
untouched; R21/R20/R19 roots remain untouched.

## Defects targeted and source correction

1. Public PRD tests are bound into the hardened C cycle: control candidates
   P1/P2 pass the public checks; trusted check output becomes a bounded,
   redacted finding on the manifest/gate result, is shown in reviewer gate
   evidence and the next developer rework prompt, forces rework/refusal on a
   failed task check, and blocks run completion on a failed run-scope check
   (`I175`, `TestHermeticPublicPRDCheckFeedsAgentAndBlocksRunCompletion`).
2. Two-domain reliability is proven hermetically: domain A settles, domain B's
   real gateway upstream times out before usage, the uncertain call stays
   unknown with reservation, no observed usage/result/completion is fabricated,
   and replay is refused (`I176`,
   `TestHermeticTwoDomainSettlementAndUpstreamTimeoutFailsClosed`). Terminal
   deadline recovery and active-worker attach quarantine remain pinned by
   `TestGatewayDeadlineAfterTerminalChatUsageIsAccounted`,
   `TestGatewayDeadlineBeforeTerminalUsageStaysUnknownNoReplay` and
   `TestOfflineLauncherAttachFailureWithActiveWorkerQuarantines`.

R23 P1/P2 configs bind the public test target in `protected_paths`, make the
go-test policy check cover task and run scope, and expose the public test
source in the developer message as visible requirements (never the sealed
protected rubric). The runner installs the frozen public test copies into
each slot fixture protected root and records `public_checks_passed` from the
durable passed task/run manifests.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r23` (new DB/root; R22/R21/R20/R19/R18/R17/R16/R15/R12 roots never reused) |
| Run IDs | `r23-s<slot>-<project>-<repetition>-<arm>` (`r23-s01-p1-r1-c`, `r23-s02-p2-r1-c`) |
| Slots / order | 2 immutable C-only slots P1-R1-C then P2-R1-C; new order file digest `46e18b31…f407` |
| Runner / root | `scripts/m5/run-measured-r23.py`; root `~/AIorchestrator/m5-measured-r23/20261220T200000Z` |
| Caps / deadline | `1.00 USD` global / `1.00 USD` per run; static budget `100` requests / `3.21 USD` unchanged; 2-hour deadline |
| Capacity | preflight >= 80 GiB; slot floor 48 GiB; retained <= 31 GiB; transient VM 20 GiB; SQLite reserve >= 10 GiB; VMs `vibe-m5r23-s<NN>`; preparation free space `78.93 GiB` so post-GO cleanup is mandatory before preflight passes |
| Configs / probe | `measured-configs-r23` manifest `ec55f2c3…2427a`; mandatory probe via `scripts/m5/usd_probe_v3.py`, one attempt per model, sanitized diagnostics saved for every outcome, no retry |
| Evaluator | Protected seal/signature unchanged (`7baffd04…a592`) |

## Approval status

**No R23 owner GO is recorded.** The owner must record a new explicit GO
against this exact protocol/freeze/candidate/binaries/helper/runner/renderer/
policy/probe/order/config/baseline/evaluator/capacity digests. After GO, fresh
R23 probe via `usd_probe_v3.py` for both models (sanitized success/failure
diagnostics kept) and live capacity >= 80 GiB/Podman/config/baseline/order/
cap/policy/binary/helper/evaluator checks must pass before slot 1; any failure
blocks both slots and is recorded without retry. R22/R21/R20/R19 are not
retried or reused. R23 is only a targeted C-only P1/P2 quality and reliable
completion trial; release remains NO-GO and the functional threshold
(>=135/150 on a separate 15-slot C-only qualification with signed independent
evaluation) must be demonstrated later.
