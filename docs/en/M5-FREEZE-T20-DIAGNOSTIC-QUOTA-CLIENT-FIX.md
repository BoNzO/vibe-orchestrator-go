# M5 T20 diagnostic freeze — quota client fix (prospective package)

Date: 2026-12-27. Status: **PREPARED/FROZEN offline; new explicit owner GO
required before any probe/live execution.** This is a new prospective package
identity; the previous freeze `M5-FREEZE-T20-DIAGNOSTIC.md` and the blocked
attempt `M5-T20-PREFLIGHT-FAILED-QUOTA-CLIENT.md` are preserved unchanged.

| Item | Pin |
|---|---|
| Candidate product commit | `eca7fbbec72b638974c0f60c4083697702679e21` (`eca7fbb`, full 40-hex) |
| Packaging head in package manifest | `eca7fbbec72b638974c0f60c4083697702679e21` (`eca7fbb`); this freeze/evidence documentation commit follows candidate |
| Campaign ID | `m5-t20-diagnostic` |
| Protocol version | `M5-T20-DIAGNOSTIC` |
| Protocol SHA-256 | `d5612759c42f64a9a7f9c2799768a8fab77ccc806637bcdb085ade8f1d123fcc` |
| Run order SHA-256 | `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81` |
| Policy SHA-256 | `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016` (effective policy unchanged) |
| Package manifest SHA-256 | `5d2ed80d6d7bc7442cae4ba1be7e3dc5e3d9f7a64216549fdba56674fe68c1ba` |
| Rendered configs manifest SHA-256 | `3032a4c654ece14985295874b8463ad5cc1693ad28594475a6afcc97f1fa1fa4` |
| Rendered configs manifest.sha256 SHA-256 | `942fa414358c5495280730acc88e58b0c1d78bb221666d67e8c40aa178bda062` |
| Recipe manifest SHA-256 | `729174de293761a1d7e384629ee568909a191029102e50041263d570b2a7e741` |
| Host binary `vibe` | SHA-256 `87020a48d61184f7489c7021e20a0ac65855a5f5b044785fb67daab96af81ab1` (Mach-O arm64, go1.27.5) |
| Quota probe helper `m5-quota-probe` | SHA-256 `85f88e01089397fffd3afd090965f5fd653ded074467c624351cc6e645b9fd85` (Mach-O arm64, go1.27.5) |
| Guest controller `vibe-phaseb-linux-arm64` | SHA-256 `e319bcbb6997843f624075f7904f1b1ac006f458d74f3d0f529fda94c0f12c39` (ELF ARM64, go1.27.5) |
| Relay `vibe-m2-relay` / relay_hash | SHA-256 `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47` (ELF ARM64, go1.27.5; configs render relay_hash matching) |
| Persistent inputs | opencode `7b63b34f...`, helper `8b1bbf68...`, images `f045696c...` / `67afa984...`, protected seal `7baffd04...` (unchanged) |
| Baselines | persistent P1–P5 root `~/AIorchestrator/m5-baselines-20261220`, validated unchanged |
| Caps/deadline | 5.00 USD global / 1.00 USD per-run / 5 hours |
| Max attempts / tokens | max_attempts 2; token caps and prompts/recipes unchanged |
| Quota policy | mandatory, TTL 900s, min-free 10% |
| Replica policy | ADR 0050 max 1/slot, 2/campaign, automatic off, shared global budget |
| Capacity plan | unchanged hardlink-aware 2/24/16/10/12/2 GiB |
| Package location | `~/AIorchestrator/m5-t20-package` (new prospective version; no live DB/root); sanitized copy `tests/benchmark/m5/t20-package.json` |

## Executable module digests (frozen)

| Module | SHA-256 |
|---|---|
| capacity | `b882ed21d8c840e5d222174354d1d64f65527ceda80945642f8affce099bdce2` |
| evaluator | `79803699e13d5ab16c19d8192456120e642b202c515ba492876cae0ff8f6410c` |
| isolation | `f547606a462a5c5861acc1de9fde5533748eb2d5c07c4477ee6fc363f0c00751` |
| policy | `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016` |
| preflight | `47b459eeedfa5f32e0e435a36d67aca2855e4d89f39596a67ddbc5a4c8557df9` |
| protocol | `d5612759c42f64a9a7f9c2799768a8fab77ccc806637bcdb085ade8f1d123fcc` |
| renderer | `43d0cc0100443033b145355a0bcecb82e7d33c5711572c3f45372d20372f23ef` |
| runner | `57d1675ee7075568eb00df895f29b67f80581ac39bc40b6d1136695c69f38568` |

## Quota-client correction pins

- Shared read-only client: `internal/gateway/quota_client.go`
  (`gateway.NewUsageClient`, `UsageClient` exposing only `ProbeUsage` and
  `Close`, production URL `https://opencode.ai/inference/go`, GET `/v1/usage`).
- Shared credential loader: `internal/gateway/provider_key.go` and platform
  ownership helpers; CLI and Phase B delegate to it.
- Productive quota paths fixed: `cmd/m5-quota-probe/main.go` and
  `internal/phaseb/phaseb.go` (`newProviderQuotaGateway` now returns the
  read-only `*gateway.UsageClient`); `gateway.New` production+nil transport
  remains rejected by regression test.
- No new GO is recorded by this freeze; a new explicit owner GO must bind the
  new manifest/protocol/runner digests above.
