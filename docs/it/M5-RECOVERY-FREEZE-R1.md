# M5 recovery freeze R1 (IT)

Status: frozen recovery execution record for namespace `m5-recovery-r1`,
prepared under the owner approval in [M5-OWNER-DECISION-R3](M5-OWNER-DECISION-R3.md)
and executed on 2026-12-17 against candidate commit
`63851a940b12e2bcd93ecf4235545afff360c83c`.

## Frozen digests

| Artifact | SHA-256 |
|---|---|
| Candidate commit | `63851a940b12e2bcd93ecf4235545afff360c83c` |
| Host `vibe` (`build-63851a9`) | `d7fc0d8c1d46be20ede2a15f71d712d3b3da10a795b621587a0084313a6e3478` |
| Guest controller `vibe-phaseb-linux-arm64` | `38b650de24a0000af57a57c8aaa1f1b51adbe818b8bdc3f852b919f8112890e5` |
| Relay `vibe-m2-relay` | `75f6e3e784c99867c44bc328dc89ba44eed8d0f8f5e1456f422e01c88648c74c` |
| Focused hermetic C-slot/remediation log | outside repo: `~/AIorchestrator/m5-remediation/20261217-r3-remediation/hermetic-c-slots.log`, `hermetic-remediation.log` |
| Build/digest record | outside repo: `~/AIorchestrator/m5-remediation/20261217-r3-remediation/build-63851a9-digests.txt` |
| Recovery live evidence root | `~/AIorchestrator/m5-recovery-r1/20261217T-live` |
| Dedicated budget | total `3.21 USD`, per case `1.00 USD`; actual spend `0.00 USD` |
| Fixture namespace | `m5-recovery-r1` (roots `recovery-m5r1`, `recovery-m5r2`, `recovery-m5r3`; M5-R4 separate `20261217T-R4`) |
| Rootless Podman connection (R2/R3 live) | `podman-machine-default`; pinned images `sha256:9e2522432255ffa17f11c6f414fa0ab896e7fcf4a4a99664d7c5ffb426aab3d8` and `sha256:4e274d34fd8019cce58bf0812eec34500f0a1bfa1dd175a56275614eb250e415` |
| Go toolchain | `go1.27.5` (`GOTOOLCHAIN=go1.27.5`) |

## Case commands (frozen)

- `M5-R1`: `vibe lifecycle --config <recovery-m5r1/fixture/phaseb.json> --plan`
  launched as a real child, SIGKILLed by watcher immediately after durable
  `execution.plan.material`; restart with `--plan` and `--run` on same DB.
- `M5-R2`: `VIBE_PODMAN_LIVE_CONNECTION=podman-machine-default VIBE_PODMAN_M2_IMAGE_ID=sha256:9e252... go test -count=1 -v ./internal/cli -run '^TestLiveCLIM2CrashAfterGatewayReserveContainment$'`.
- `M5-R3`: `VIBE_PODMAN_LIVE_CONNECTION=podman-machine-default VIBE_PODMAN_OFFLINE_IMAGE_ID=sha256:4e274... go test -count=1 -v ./internal/cli -run '^TestLiveCLIOfflineCrashRecovery$/(before.evidence|after.completion)$'`.
- `M5-R4`: already recorded live coordinator-deadline execution in
  `~/AIorchestrator/m5-recovery-r1/20261217T-R4/`.

## Controls

- No R3 or measured campaign slot/database is reopened; R3 stays closed.
- Recovery live evidence is outside the repo with per-case manifests and
  signed verdicts; no worker context receives credentials or evaluator data.
- Actual spend stayed below the owner cap at 0.00 USD; any real-provider use
  would have required hard-stop accounting and unknown-cost containment.
