# M5 R14 freeze record (prospective complete D65 A/B/C package)

Status: prospective freeze package prepared for owner review on 2026-12-19.
**No owner GO is recorded for R14 and no measured slot is authorized.** The
failed R13 preflight attempt remains closed with zero slots and zero campaign
DB ([M5-R13-PREFLIGHT-FAILED](M5-R13-PREFLIGHT-FAILED.md)). Release remains
**NO-GO / withheld** independently of this package; acceptance depends on
complete independent D65 results and separate owner sign-off. No provider call
is made during R14 preparation.

## Frozen identity digests

| Artifact | SHA-256 |
|---|---|
| M5 R14 protocol body (digest line omitted) | `60ee7122eed33f6fd3b0e87cde8b51257dcc98887cf04f6b44fe5c6c6c39f3bc` |
| M5 R14 protocol file (EN) | `cbe6b934e30cebfcaba0a82a1ff0e01963bbf83c689b0f558ed72647ead69ce4` |
| Measured code candidate commit | `8c4fde13386d9ba88138e5e599ab5354e3584f5c` (`8c4fde1`; adds tracked helper source and R14 preflight policy; clean gate GREEN, coverage 79.8%, floor 79%) |
| R14 arm C configs manifest | `1d21dca30d95586ec97769dbc24c569624272564e37317776b66b9e7dfb53134` |
| R14 arm C configs `manifest.sha256` | `26ae5c99b107c8ba4c60abba54cfdd381133233e875e2e7a6cd3a01285d58637` |
| P1 arm C config | `bd5ebb2a25d373aa4525c2dbec18f1745a3318279d9ae83054a3300f69065d36` |
| P2 arm C config | `f1f53f4437753c56ea3817fd6bfb9fce13f19ddbfa9a3a7d08c3a6c1d6cc29b3` |
| P3 arm C config | `5a735375fbb53324b593032988bddc0da0cee414ed94c36360d917363062dfc8` |
| P4 arm C config | `8cc38c8944faef6498e5d269d70d9876767d6c94cb739e0907e759ca92c6a393` |
| P5 arm C config | `ba73b5d61d9940691b8073f331e62266f2a27280185dace9a1c10d4499b801c7` |
| Run order `tests/benchmark/m5/run-order.csv` | `c5df1c8475cdb4e1bcca07a158dd6d1dea152463f9b60feda51524a3238bf800` |
| R14 runner `scripts/m5/run-measured-r14.py` | `64a039afbf7c4d445a7b78ba5e8bcc193cca1b029bcbf5bcfcab4cc6bdb7c3c0` |
| R14 preflight policy `scripts/m5/r14_preflight.py` | `d8e0a230fc992fca830b24dac91d5aefc81c2322d249a024ee836d0345b35657` |
| Capacity plan `docs/en/M5-CAPACITY-PLAN-R14.md` | `8fed25bd03cbb684c28f89e1cb1071cb01b50949e167712b3fe1144b0cb9c5b3` |
| Capacity guard `scripts/m5/disk_guard_d65.py` | `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37` |
| Helper source `cmd/m5-init-authority/main.go` | `4c515953c625374b0addad89cf002a07a122618d9d81e7e39d5da7d9d23a78c2` |
| Rebuilt protected helper `m5-init-authority` | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Arm B visible-check script | `31c74499aa3586f87db937784d43bd01ff05f2bfcc0d7dcc0efed1327ad9bca3` |
| Host `vibe` (built from clean `8c4fde1`) | `92bec7f955ed083af6d3f342fbd4cf4e46c391f2309bed7320d1e549cdc9bc6f` |
| Guest controller `vibe-phaseb-linux-arm64` | `5225deb1e4b02e57c9f0d2e56634f3c15edd262493c379c153e093c9c2831435` |
| Relay Linux ARM64 ELF `vibe-m2-relay` | `be031bd7db32c176fc7e8349a46fd36203d00babf53422cc7bf10c30970fe5fb` |
| Clean-candidate gate log | `4f4f93613564c15b44d3285fb8caf67e4195b27da75b57be20a858dc124fb846` |
| Clean-candidate `make check-live` log | `ecb94375ede23d71d970b6c51cf2c9b40e2771fb8b18d3dfd7ff62dc83908c5d` |
| Clean-candidate `make dist` log | `740ccfc745ebe7a5ab1545f849c029b600b1fdae067319d0700f760c88217f29` |
| Clean-candidate dist `SHA256SUMS.txt` | `46a5f45feb1f29292cbbb3b9daa1b5713bbbf4ade6806bdd07cb284967c16692` |
| Canary oracle result JSON | `fc935448273ea310f06507aba802ce72dd8ae16cba6e80598508bc55ad7d9dc4` |

Evidence root: `~/AIorchestrator/m5-freeze-r14/20261219T113615Z/`.
Clean clone/build inputs: `~/AIorchestrator/m5-runtime/clean-8c4fde1` and
`~/AIorchestrator/m5-runtime/build-8c4fde1`. Configs:
`~/AIorchestrator/m5-runtime/measured-configs-r14`.

## Helper, VM policy and R13 failure closure

- No exact copy of the retired R13 helper (`b1e72cf1…47cd`) was found in the
  read-only search; the obsolete `.old` binary (`b92f47d3…`) was not used under
  the old digest.
- R14 rebuilds the helper from tracked source `cmd/m5-init-authority/main.go`
  at candidate `8c4fde1`; the protected binary lives at
  `~/AIorchestrator/m5-freeze-inputs/m5-init-authority` with new digest
  `8b1bbf68…c1049`. The runner preflight verifies this exact digest and path;
  retention protection is recorded in
  [M5-RETENTION-REGISTER](M5-RETENTION-REGISTER.md).
- `scripts/m5/r14_preflight.py` allows only stopped
  `podman-machine-default` and the exact stopped historical R12 VM
  `vibe-m5r12-20261218T172000Z`; unknown machines, any running/starting
  machine, missing default machine, and active R12 VM processes are refused.
  R12 VM, disk, config, containers and evidence remain untouched (stopped).
- R13 attempt evidence under
  `~/AIorchestrator/m5-measured-r13/20261219T001222Z` is preserved as a failed
  preflight record: zero slots, zero campaign `state.db`, probe PASS only.

## Host, runtime, models and configs

OpenCode CLI `1.18.34` (wrapper SHA-256
`7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea`);
Podman `6.2.0`; Go `1.27.5`; developer/verifier image digests and tar digests
unchanged from R10–R13 freeze; models Y `opencode-go/deepseek-v4.1-flash`,
X/R `opencode-go/claude-haiku-5-5`, output cap 8192; provider-default
treatment for non-exposed settings. R14 arm C configs differ from R13 only by
`campaign_id` (`m5-measured-r14`); budgets unchanged (`10.70 USD` campaign,
`3.21 USD` per-run, `100` requests / `3.21 USD`, `max_attempts=2`,
`max_wall_seconds=43200`, active-v2, 12h deadline). A/B normalized stream cap
remains 2 MiB; C uses prospective 1 MiB normalized ceiling (I162), raw 64 MiB
overall. Evaluator seal was re-verified unchanged
(`7baffd04…a592`, signature `Good "m5-protected" signature for francesco`);
pinned P1–P5 baselines remain unchanged.

## Campaign controls

| Item | Frozen value |
|---|---|
| Campaign ID | `m5-measured-r14` (new DB/fixtures; R13/historical roots never reused) |
| Run IDs | `r14-s<slot>-<project>-r<repetition>-<arm>` |
| Slots / order | 45 immutable A/B/C slots; `run-order.csv` `c5df1c…` |
| Runner / stamp | `scripts/m5/run-measured-r14.py`; root `~/AIorchestrator/m5-measured-r14/20261219T113615Z` |
| Capacity | live preflight `>= 80 GiB`; slot floor `48 GiB`; retained `<= 31 GiB`; SQLite reserve `>= 10 GiB`; observed ~118 GiB free passes preparation check but must be re-checked live immediately before init/slot 1 |
| Podman policy | stopped default + exact stopped R12 only; no unknown/running machines; no active R12 processes; R14 per-slot VMs only |
| Helper | protected `~/AIorchestrator/m5-freeze-inputs/m5-init-authority` SHA-256 `8b1bbf68…c1049` |
| Configs | `~/AIorchestrator/m5-runtime/measured-configs-r14`, `manifest.sha256` verified |

## Approval status

**No R14 owner GO is recorded.** The owner must review this prospective package
and record a separate GO/NO-GO against its exact protocol/freeze/commit/helper/
runner/config digests. After any R14 GO: (1) run a fresh non-counted direct
provider USD probe for both models and require `list_cost` present/positive
under `go`/`go-plus` with `cost=0` recorded separately, and (2) run live
capacity + Podman policy preflight immediately before initialization/slot 1.
If either fails, no slot may start. Release remains NO-GO/withheld.
