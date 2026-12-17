# M5 arm C historical-root admission defect

Status: defect card and diagnosis recorded, 2026-12-17. The measured campaign
`m5-measured` at commit `b332a0b7bcf58095c2a52da71a21e710de723d7d` remains
closed and immutable. This document does not change any slot, signed verdict,
metric, baseline or rubric from that campaign.

## Defect scope

Fourteen arm C slots failed after plan approval while admitting the worker with:

```text
admission historical effects: offline remote journal audit_idle:
runtimeauthority: guest is not authorized:
offline product verifier: artifact outside trusted roots
```

Affected slots and runs:

| Slot | Run ID | Project | Rep | Current fixture root |
|---:|---|---|---:|---|
| 5 | `s05-p2-r1-c` | P2 | 1 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s05-p2-r1-c/fixture` |
| 7 | `s07-p3-r1-c` | P3 | 1 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s07-p3-r1-c/fixture` |
| 12 | `s12-p4-r1-c` | P4 | 1 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s12-p4-r1-c/fixture` |
| 14 | `s14-p5-r1-c` | P5 | 1 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s14-p5-r1-c/fixture` |
| 18 | `s18-p3-r2-c` | P3 | 2 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s18-p3-r2-c/fixture` |
| 20 | `s20-p4-r2-c` | P4 | 2 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s20-p4-r2-c/fixture` |
| 22 | `s22-p5-r2-c` | P5 | 2 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s22-p5-r2-c/fixture` |
| 26 | `s26-p1-r2-c` | P1 | 2 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s26-p1-r2-c/fixture` |
| 28 | `s28-p2-r2-c` | P2 | 2 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s28-p2-r2-c/fixture` |
| 33 | `s33-p5-r3-c` | P5 | 3 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s33-p5-r3-c/fixture` |
| 34 | `s34-p1-r3-c` | P1 | 3 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s34-p1-r3-c/fixture` |
| 39 | `s39-p2-r3-c` | P2 | 3 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s39-p2-r3-c/fixture` |
| 41 | `s41-p3-r3-c` | P3 | 3 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s41-p3-r3-c/fixture` |
| 43 | `s43-p4-r3-c` | P4 | 3 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s43-p4-r3-c/fixture` |

All fourteen share one frozen campaign SQLite journal/state database. In every
case the first rejected historical intent was the earliest C-slot intent
`intent_tdjg4wyqrv2tmvdzr29g` (run `s03-p1-r1-c`, phase `settled`, outcome
`aborted`), whose workspace is:

```text
~/AIorchestrator/m5-measured/20261217T114946Z/slots/s03-p1-r1-c/fixture/source
```

Its historical effect rows include checkpoint, staging, output, container and
runtime resources under the `s03` fixture root; the same rejection applies to
the other retained `s03` intents and effects. The current slot trusted only its
own `fixture/stages` and `fixture` roots (and the `/fence` guest mapping to its
own fixture), so every historical host path from a prior C slot was outside the
current trusted roots.

## Reconstructed chain for `s05-p2-r1-c`

1. `phaseb.ComposeWithCommand` constructs `offline.NewProductVerifier(db,
   c.Proofs, c.Stages, c.Root)` for the current slot and maps guest `/fence`
   to the current `s05` fixture root.
2. Its host audit journal maps every historical/pending intent and effect with
   `ProductVerifier.MapResource`, which accepts only the current trusted roots.
3. On worker admission the guest calls remote journal `audit_idle`; the host
   `StorageJournal` delegates to `discovery.Discovery.AuditIdle` through
   `hostAuditJournal.History`.
4. Mapping the first historical intent workspace under
   `slots/s03-p1-r1-c/fixture` fails with
   `offline product verifier: artifact outside trusted roots`.
5. The error crosses the guest authority session and aborts `--run` before
   the worker starts. The same path is reproduced for the other thirteen slots
   because the shared journal retains prior C-slot roots while each new slot
   trusts only its own fixture root.

Root cause: a campaign-scoped historical-effect audit had only slot-local
trusted roots; the frozen code had no durable, coordinator-owned registry
binding each campaign run/slot to its exact canonical fixture root and fixture
identity.

## First C slot is separate

Slot 3, run `s03-p1-r1-c`, is not part of the historical-root rejection. It
passed check, plan, owner approval, planner/reviewer cycles and two attempts.
Both plan and build reviewers returned `REWORK` because the candidate
registered `--fail-on-duplicates` in `internal/cli/reconcile.go` but never
consulted it in exit decisions (including batch paths), so duplicate input
still exited 0 despite the documented exit code 4. The task was blocked after
`max_attempts: 2` with a grounded supervisor REWORK, not a timeout. The
candidate was incomplete against the P1 requirement and the review/supervision
checks worked as intended; this is a product outcome, not the root-registry
defect. No rubric, baseline or P1 prompt was changed.

## Preserved evidence integrity snapshot

Read-only verification on 2026-12-17 confirmed no original campaign file was
modified:

- `closure/manifest.sha256` checked 869 files; file SHA-256
  `037476ac866d55d2fee83882edee0986194360950df73f6d7d1cf128d9dcbbf2`.
- `closure/protected-results.sha256` checked 90 files under
  `m5-protected`; file SHA-256
  `a4500972bf8fc2fff8d62b2a2eb9eb0a51da9fefc7d3a5594b9f43827f7df93b`.
- `closure/slots-evidence.sha256` checked 37 evidence files; file SHA-256
  `3dd6c65cbf7001907d7bfe06a3b97f09363cbaf37146edf7838ef5992a652737`.
- `state.db` SHA-256
  `7541dd50a6e755a1c806d8e52f532aa27adbf005702e78970639a7a2a917905f`.
- `report.md` SHA-256
  `ce0c923e70d74dd529e1421130d4d2aed5125f4a7e910a77bc43ffc907ca65cf`.
- 45/45 signed protected result files verified with `ssh-keygen -Y verify`
  (`m5-protected`, signer `francesco`) and each raw result log matched its
  recorded SHA-256.

Raw checks are preserved outside the campaign at
`~/AIorchestrator/m5-remediation/20261217-campaign-roots/`.
