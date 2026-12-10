# Hardened V1 — release readiness (2026-12-09)

Status: **NOT YET SIGNED OFF.** This page is the evidence index for the
owner decision; nothing here substitutes the owner sign-off.

## Gates

| Gate | Status | Evidence |
|---|---|---|
| `make check` (lint, deadcode, docs contract, eval corpus, tests, coverage ≥ 79, secrets, vulns) | **GREEN** | gate log; S3 = 110 invariants |
| Failure matrix hermetic | PASS (declared set) | M3/M4 reports |
| Failure matrix live | FM-08, FM-09, FM-10-L, FM-12-L PASS; FM-22 PASS (host integration); FM-06/07 live in M2 §22 | `docs/en/evidence/` |
| H.2–H.5 live | **PASS** — fs/credential, network/egress, runtime limits (timeout/output/tmp/PID/OOM), pinned env; Web ingress and runtime-incompat stay hermetic by policy | `H-2-L`, `H-3-L`, `H-4-L`, `H-4B-L`, `H-4C-L`, `H-5-L` |
| Real-agent SMOKE (`docs/en/SMOKE.md`) | **PENDING OWNER** — requires an authenticated real model (paid); not authorized for this session | — |
| M3.5 real provider | **BASELINE PASS**; fault injections FM-14/15/16/17/23 PASS; FM-24 hermetic-only | `docs/en/evidence/M3-5-REAL-L.yaml`, `FM-14-L…FM-17-L`, `FM-23-L`, runbook |
| FreeHand pilot (≤ 50 USD) | **EXECUTED + ROOT-CAUSED** — A 6/6, C 6/6, D 8/8 post-fix (transport fix I114); still no role switch without more repetitions | `docs/en/FREEHAND-PILOT-REPORT.md` |
| Distribution | `make dist` builds six targets with SHA256SUMS | `dist/` (not committed) |
| Docs | bilingual; invariants and contract counters updated | repo |

## Known limits carried into the sign-off

- H.2–H.5 were completed live on 2026-12-09 (cards `H-2-L…H-5-L`); the
  remaining limits are declared per card: runtime-incompatible images are
  unreachable by the pinned-digest policy, the full Web ingress matrix and CPU
  saturation stay hermetic/attested, and a denied tool call quarantines as
  `launch_uncertain` by design (ADR 0026).
- Real-provider runs were executed within owner caps (M3.5 baseline and the
  FreeHand pilot); no unrestricted provider traffic is claimed.

## Sign-off block (owner)

```
recorded: GO, owner, 2026-12-09 - for the M2-M4 evidence set and the live
  campaigns listed above
scope: that evidence set; residuals named below
perimeter: this is NOT hardened v1 release acceptance. The release checkboxes
  in docs/en/grill/RELEASE-ACCEPTANCE.md remain open, M5 is not demonstrated,
  and the hardened release is not evaluated or declared accepted here.
residuals: H.2-H.5 limits as declared per card; SMOKE via the M3.5 real
  baseline; FreeHand pilot executed with NO-GO on role switching.
```

