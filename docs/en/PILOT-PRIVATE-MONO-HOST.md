# Private mono-host pilot

The target is one macOS ARM64 host, a dedicated Linux ARM64 Podman guest, one
operator and approver, and the local dashboard. The supported pilot flows are
synthetic `trial-v1` for qualification and `personal-v1` for real work. The
M5 release assessment and campaign guard still apply to their own scope.

The operator selects approved repositories, provider, request and run budgets,
minimum free disk space, retention and recovery targets before live qualification.
Real work requires bounded planning consent, quota preflight, persisted owner
approval and the integrated evidence. The credential and journal remain on the host.

- The bundle names the clean source commit and hashes the executables, schemas
  and runbook. It pins the registry content digest and the local runtime image ID
  separately. Verification uses a public key supplied from outside the bundle.
- Preparation and finalization are separate. A failed mount probe can be retried
  against the same prepared run. Finalization checks the actual VM and share
  before creating authority. The local preflight checks the finalized VM,
  authority, images and filesystem independently of provider quota.
- Backup is serialized against the lifecycle's host state lease. A verified
  checkpoint preserves the journal, configuration, authority, available
  delivery evidence and candidate Git objects. Restore outputs an inspection
  archive. It cannot safely reauthorize an earlier ledger or recreate runtime
  identity. Same-schema binary rollback uses the preserved current state.
- Release remains gated on a complete `make check`, pinned OpenCode
  compatibility, signed packaging and synthetic, real and rollback rehearsals
  on the actual target. The operator verifies the final candidate and retains
  the recovery evidence before promotion.

See [Pilot runbook](PILOT-RUNBOOK.md).
