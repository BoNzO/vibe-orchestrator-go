# M5 retention register — compact historical retention and Group 1 removal

Status: compact retention policy registered 2026-12-19 before Group 1 removal;
Group 1 removal executed 2026-12-19 under that policy. Release remains **NO-GO / withheld**; this policy changes only
local historical retention, not release acceptance, R13 authorization, the
frozen R13 package inputs or the excluded VM R12.

## Retention policy

Owner-approved compact retention for closed historical campaigns R1–R12:

| Retain | Purpose |
|---|---|
| Decisions, protocols, commits, reports, metrics, final SQLite DBs, manifests and signed verdicts (`*.json` + `*.sig`) | Reconstruct campaign results, costs and decisions |
| Essential logs, evaluator raw outputs, proofs/records/prompts and evaluated candidate snapshots (`evaluation/artifacts`) | Verify verdicts and investigate contestations |
| All R13 package inputs (`clean-7df7bb1`, `build-7df7bb1`, frozen images, pinned OpenCode, `measured-configs-r13`, evaluator seal, pinned P1–P5 baselines, protocol/freeze/runner/guard) | Keep the R13 freeze package intact |
| R12 VM raw disk and config | **Excluded** from removal; currently running and preserved |

Removed under Group 1: historical fixture/runtime trees, module and verifier
caches, A/B workspaces and arm homes, baseline/worktree copies, stage copies,
runtime binary copies, historical clean/build clones, dry-run runtime
subdirectories and historical image copies. Two ambiguous scopes were
restricted by the owner before execution:

- `m5-dry-run/phaseb-*`: remove only runtime subdirectories/binaries
  (`arm-a`, `arm-b`, `arm-home`, `bin`, `source`, `stages`,
  `verifier-modcache`, `vibe`, and empty `control`/`protected`/
  `verification-scratch`); keep every evidence file and `proofs/`, `records/`,
  `run/`, `report.md`, `state.db*`, logs and configs.
- `m5-recovery-r1/20261217T-live/*/fixture*`: remove only
  `fixture/source`, `fixture/bin`, `fixture/stages` and `fixture/relay` where
  present; keep all fixture root evidence files and `proofs/`, `records/`,
  `run/`.

## Pre-removal verification (2026-12-19)

- **Signed verdicts**: 98/98 `*.json` files in
  `~/AIorchestrator/m5-protected/results` verified with
  `ssh-keygen -Y verify -f seal/allowed_signers -I francesco -n m5-protected`;
  98 `.sig` files, no orphan or missing signatures; evaluator seal and manifest
  unchanged.
- **R13 inputs**: `clean-7df7bb1` clean at
  `7df7bb198e14decc65810e33b3888c5d623b2d5f`; binaries, images, pinned OpenCode
  `1.18.34`, `measured-configs-r13` (`manifest.sha256` OK), `provider.key`,
  `m5-protected`, pinned P1–P5 baselines, `m5-freeze-r13` protocol/freeze/runner
  digests verified present and unchanged; repository clean on `c7c66f3`.
- **A+B kept manifest**: 32,772 kept files, 2.151 GiB logical, hashed in
  `~/AIorchestrator/m5-retention-20261219/kept-before.sha256`. Compact A+B
  evidence is ~1.41 GiB; the remaining kept bytes include R13 inputs.
- **Removal plan**: 1,010 exact top-level paths listed in
  `~/AIorchestrator/m5-retention-20261219/removal-plan.tsv`, 99.72 GiB
  logical file bytes (hardlink-aware unique recovery expected lower, ~66.9
  GiB), 2,750,003 files. No planned path overlaps A+B evidence or R13 inputs.

## Audit consequences recorded before removal

After Group 1 removal, historical campaigns retain compact evidence to
reconstruct results, costs, decisions, signed verdicts, logs, evaluator raw
outputs, proofs/records/prompts and evaluated candidate source snapshots.
They no longer retain full runtime fixtures, copied baselines, module
caches, stage checkout trees or runtime binary copies; therefore full
historical runtime/container replay and re-creating local module caches from
those copies are no longer possible. Existing manifests may reference removed
files: they document claimed history but those removed bytes cannot be
re-verified locally. The removed path list, sizes and pre/post free-space
measurements are preserved in `~/AIorchestrator/m5-retention-20261219/`.
VM R12 removal remains separately unauthorized and is not covered by this
policy execution.

## Executed Group 1 removal outcome (2026-12-19)

- **Targets removed**: 1,010 exact paths, 2,750,003 files, 99.723 GiB
  logical file bytes (hardlinks counted per path; actual disk recovery
  measured below).
- **Removed-path record**:
  `~/AIorchestrator/m5-retention-20261219/removed-paths.tsv` (path, type,
  logical bytes, files) and `removed-paths.txt` (one exact path per line);
  plan in `removal-plan.tsv`. Every planned path is absent after removal.
- **Space before**: `free_bytes=52310564864` (`48.718 GiB`; `df` 49 GiB free).
- **Space after**: `free_bytes=129095520256` (`120.230 GiB`; `df` 120 GiB
  free). Recovered: **76,784,955,392 bytes (~71.5 GiB)**.
- **Kept evidence unchanged**: `kept-before.sha256` and `kept-after.sha256`
  both cover 32,772 files and are byte-identical
  (`KEPT_MANIFEST_IDENTICAL`). All 98 signed verdicts/evaluator seal remain
  valid; R13 inputs re-verified: config manifest OK, host/guest/relay binary
  hashes unchanged, image/OpenCode hashes unchanged, pinned P1–P5 baseline
  commits clean and unchanged, protocol/freeze/runner/guard digests unchanged,
  repository clean at policy commit `6077840`.
- **Not touched**: R12 VM raw disk/config (still running and preserved), group
  A+B evidence, R13 freeze package inputs, `m5-freeze-r13`, `m5-protected`,
  `m5-product-fixes`, historical measured-configs/logs.
- **Note**: read-only Go module-cache files required making the Group 1
  directories writable before `rm`; the operation resumed from the exact
  planned path list and no path outside the plan was touched.

## Post-removal finding and helper protection (2026-12-19)

The R13 preflight after Group 1 removal exposed a cleanup error: the Group 1
path `<campaign>/bin` included `m5-measured-r12/20261218T172000Z/bin` and
therefore removed the frozen fixture helper `m5-init-authority` (SHA-256
`b1e72cf14fedbd454e6d56b751d5af9b77b9978a733faa2208e10e09346347cd`), which was
a required R13 input. A read-only search found no exact backup copy; only
`m5-dry-run/phaseb-r8-failed-setup-20261217T001340Z/m5-init-authority.old`
(SHA-256 `b92f47d3057ecc118926c53e47e52567fdeee5044d40d9bb3aabc79e235b39ea`)
and `helper-src/main.go` remained. The `.old` binary was not substituted under
the frozen digest. R13 failed preflight with zero slots/zero campaign DB; see
[M5-R13-PREFLIGHT-FAILED](M5-R13-PREFLIGHT-FAILED.md).

Protection rule for future freezes:

- Frozen helper binaries must live under the dedicated protected directory
  `~/AIorchestrator/m5-freeze-inputs/`, never under a historical campaign
  root's `bin/`; future removal inventories must explicitly exclude and verify
  every helper path and digest listed by the active freeze record.
- The R14 helper is rebuilt from tracked source
  `cmd/m5-init-authority/main.go` and stored at
  `~/AIorchestrator/m5-freeze-inputs/m5-init-authority` with SHA-256
  `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049`. It is an
  R14 input and must not be modified or removed by retention cleanup.
