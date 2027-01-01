# M5 protected evaluator freeze

Status: evaluator package verified, corrected and sealed, 2026-12-17. The
owner approved the evaluator identity (Francesco Marconi), rubric and protected
roster on 2026-12-17 **subject to manifest/signature verification**; the
verification passed (signature good for francesco, all manifest entries OK).
This record does not authorize measured runs; final protocol ratification and
GO decision remain pending before any measured slot.

## Identity and location

- Evaluator and owner: **Francesco Marconi** (`rubric.json` evaluator and
  `allowed_signers` identity `francesco`).
- Private package: `~/AIorchestrator/m5-protected` (outside the repository,
  mode `0700`, never mounted into or copied to an arm A/B/C workspace).
- Signature identity: Ed25519 key in `seal/allowed_signers`, key fingerprint
  `SHA256:9bsxLSqDr6ofWsxZ3yiS2LswtybDBglBWrjU1v9NTWc`; namespace
  `m5-protected`.
- Signature verification: `Good "m5-protected" signature for francesco` on
  `seal/manifest.sha256`; all manifest entries check OK.

## Frozen digests

| Artifact | SHA-256 |
|---|---|
| `rubric/rubric.json` | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| `cases/P1/m5_protected_test.go` | `0679b6320d2636c4c9e37436ddaa194badb0b519e06623b708d91c4c649f353a` |
| `cases/P2/m5_protected_test.go` | `58919d050e428763babf3f829bb9b768313797f641612fa340288aa91ff045af` |
| `cases/P3/m5_protected_test.go` | `a9e7cf00545c2d862c406bb601eb1f929b1d1d3626e54c6c43614d4461131b56` |
| `cases/P4/m5_protected_test.go` | `6dab58ddb5946e1feec66f19b7aebbe37572047df57b024f789fe9ac84cd4b23` |
| `cases/P5/m5_protected_test.go` | `b72d0d08f71729d29665cb7691491296bde4eb749fc175ceda7a7e808b61bbc5` |
| `runner/run.sh` | `e7a8c0a8da6b54954ec521a96dc5394182ef2fa26ce2b50a686c62070e8f5a80` |
| `runner/seal.sh` | `ca8bb707a8453dfa01067c8d815e61d57e5cbbec924abc6a6053667f9d921020` |
| `runner/sign-results.sh` | `d7112f307086543c54f4e41c115547d1c691312a96a35b973a8d46b0022aa643` |
| `seal/manifest.sha256` | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` |
| `seal/manifest.sha256.sig` | `3b94784314d115769b89c7ac058af19c7dca756739ffbfa744452800dd1b48a8` |

The manifest and signature cover the rubric, all five protected test files and
the three runner scripts. `results/` contains only its README; no signed
measured results exist.

## Baseline verification (2026-12-17)

The sealed runner copied each disposable baseline and ran
`go test -json <pkg> -run '^TestM5Protected<PN>_' -count=1` under
`GOTOOLCHAIN=go1.27.5`. All 10 test functions per project executed (50 total)
with zero skips; baseline checkouts stayed clean before and after. Logs are
preserved in `~/AIorchestrator/m5-runtime/phase4-protected-baselines` and the
pre-fix logs/seal are in its `before-fix/` subdirectory.

| Project | Baseline commit | Passed on baseline | Failed on baseline | Expected meaning |
|---|---|---:|---:|---|
| P1 | `361889026b2c39504cce1982bcc084b49ceba161` | 3 | 7 | Missing `--fail-on-duplicates` / `DUPLICATE_INPUT` and strict refusal; existing default/output/source invariants already pass. |
| P2 | `836b87a4b7edecebc8eee56438a11db778cc325b` | 4 | 6 | Missing room conflict, room validation, idempotency replay, cancellation/restart behavior; existing stylist conflict and adjacent-interval behavior already pass. |
| P3 | `1a14891bd27d46d4bacbe1164493d2d6ce4a4a41` | 4 | 6 | Full reconcile and CLI miss equal-size/equal-mtime content edits; unchanged/ordinary/file-event/negative criteria that baseline supports remain pass. |
| P4 | `90cdcde2a969a5a9f176f9116bfe7e91b153c1c8` | 4 | 6 | Missing `config:upgrade`; existing unknown-command/secret/negative checks pass only because the command is absent and are combined with the failing conversion criteria. |
| P5 | `bf11267da93ebdf53a9722c940d497be97d94454` | 0 | 10 | API starts after `migrator init` + `migrate`; reservation endpoint and balance fields are absent (404/missing fields). |

Two protected-test harness defects were found by this baseline verification and
fixed before re-sealing:

1. **P3**: the helper rewrote the original note after indexing, changing the
   mtime and invalidating the equal-size/equal-mtime scenario. It now edits the
   already-indexed file in place and restores its exact mtime.
2. **P5**: the API requires the migrator control table (`migrator init` before
   `migrate`) and non-empty Betterstack logger settings. The harness now runs
   both migration steps and sets a dummy local logger token/host so startup
   failure is not mistaken for missing reservations.

A failed, skipped, waived, stale or indeterminate criterion scores zero; only
`fulfilled` scores one. Verdicts are recorded with arm/run identity, criterion
ID, evidence digest, reason, evaluator identity and timestamp, and signed via
`runner/sign-results.sh` after candidate processes stop.

## Owner approval

**Owner approval: GRANTED conditionally on 2026-12-17, verification PASSED.**
The owner approved the evaluator identity (Francesco Marconi), the 50-criterion
rubric and this sealed protected roster subject to manifest and signature
verification; the verification above passed. Final protocol ratification and
GO/NO-GO remain separate owner decisions.
