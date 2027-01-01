# M5 R13 pre-GO review: measured code commit, later docs commits and live capacity preflight

Date: 2026-12-19. Status: review record only; **no owner GO is recorded** and
release remains **NO-GO / withheld**. No provider call, campaign start, cache
cleanup or VM action is part of this review.

## Commit distinction

The frozen **measured code candidate** is
`7df7bb198e14decc65810e33b3888c5d623b2d5f` (`7df7bb1`), the commit from which
the frozen host, guest-controller and relay binaries were built and on which
the clean-candidate `make check`, mock-provider `make check-live`, `make dist`
and canary-oracle evidence were recorded.

The later commits are documentation/retention records and are not the measured
code candidate:

| Commit | Role | Code/binaries changed? |
|---|---|---|
| `7df7bb1` | Frozen code candidate (D46/D53–D64 acceptance controls I163–I168, canary oracle, I161–I162) | yes — this is the measured candidate |
| `0d7f7af` | Records clean-candidate gates and D46/D53–D64 acceptance evidence | no |
| `c7c66f3` | Prepares prospective R13 protocol/freeze/capacity/runner documentation package | no |
| `6077840` | Registers compact historical retention policy | no |
| `c5b2f84` | Records executed Group 1 retention cleanup/removal | no |

Thus `c7c66f3` is the **freeze-package documentation commit**, not the
measured code commit. The frozen protocol/freeze/runner files still reference
`7df7bb1`, and `~/AIorchestrator/m5-runtime/clean-7df7bb1` and
`build-7df7bb1` remain the verified clean clone and clean-built binaries.
Retention commits `6077840` and `c5b2f84` did not change code, binaries,
configs, evaluator, baselines or the frozen R13 protocol/freeze/runner digests.

## Live capacity preflight verification

The R13 runner (`scripts/m5/run-measured-r13.py`) imports
`scripts/m5/disk_guard_d65.py` and calls `disk_guard.require_preflight(BASE)`
before initialization and `disk_guard.require_slot_start(...)` before/after
each slot. `require_preflight` reads live `shutil.disk_usage(path).free`; the
runner does not read a frozen free-space constant from the protocol text.

Observed on 2026-12-19 after the owner-authorized Group 1 compact-retention
cleanup:

| Check | Observed | Required | Result |
|---|---:|---:|---|
| Live free bytes at `~/AIorchestrator` | `127950680064` (`119.163 GiB`) | `85899345920` (`80 GiB`) preflight | **PASS** |
| `df -h /System/Volumes/Data` | 119 GiB free | — | PASS |
| Hard slot floor | `51539607552` (`48 GiB`) | checked by guard before/after each slot | configured |
| Retained evidence cap | `33285996544` (`31 GiB`) | checked by guard | configured |
| `disk_guard_d65.require_preflight` return | `127950680064` | no exception | PASS |

The earlier 27 GiB / BLOCKED statements in
[M5-PROTOCOL-R13](M5-PROTOCOL-R13.md), [M5-FREEZE-R13](M5-FREEZE-R13.md) and
[M5-CAPACITY-PLAN-D65](M5-CAPACITY-PLAN-D65.md) are preparation-time historical
observations, superseded for operational preflight by the live check above.
Those frozen files were not edited, so the frozen protocol body digest
`61da0d9f4965bc9139dbbc3d3a91bb2039341e57cd1c8a19c84240fcd53de939`, protocol
file digest `b55bff7f65e970865fcc8782b44dee24cacbdcb61a1c070a28e2d8585798c652`,
freeze file digest `b982e214e21366cffb327c09573b398350eb57c12fb3d570228ab5ce62a5bf0b`,
runner digest `32e199d31bda54291623f8f02225b7a263c3bdc1847ed6010a8dff45bca70f13`
and guard digest `2b5f1a31cf0ec406adadea2681d5517d58d851a7b0df3922506b66654e57ca37`
remain unchanged.

## Decision boundary

This review closes neither the D65 benchmark nor release acceptance. The owner
still decides separately whether to record GO/NO-GO for R13; any GO must
reference the frozen candidate `7df7bb1`, protocol/freeze/runner/config
digests, the mandatory post-GO non-counted provider USD probe, and live
capacity preflight. Release remains NO-GO until complete independent D65
results are evaluated and signed off.
