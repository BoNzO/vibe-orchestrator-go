# M5 T20 offline preflight evidence

Date: 2026-12-26. Command:
`PYTHONDONTWRITEBYTECODE=1 python3 scripts/m5/t20_offline_preflight.py --package ~/AIorchestrator/m5-t20-package`
and `python3 scripts/m5/run_t20_diagnostic.py --validate-only --package ~/AIorchestrator/m5-t20-package`.
No provider call, probe, VM launch or live campaign; only offline builds/checks.

Result at clean packaging commit `d5557437aa576322a3d5df0c2faef5da63ac6833`
(candidate product commit `797e331688db8f489ee6993a08aaae6848ecaa92`, only
docs/scripts/m5/tests/benchmark/m5/tests/m5_t20 packaging changes afterward):

- `offline_preflight`: **PASS**, errors `[]`.
- `worktree_clean`: true; candidate is ancestor of HEAD; post-candidate changes
  only packaging/docs/scripts/tests (no `internal/`, `cmd/`,
  `verification-recipes/`, `go.mod`, `go.sum`, `Makefile`, `scripts/check`).
- Run order SHA-256 `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81`
  (5 C-only slots P1..P5, validation errors `[]`).
- T20 policy SHA-256 `7a105dbcbb3cc4014c3e34bd9cedb69f95f9ad123b73aebe187e434727d669ab`;
  caps/order/quota/replica/success-criteria policy errors `[]`.
- Package manifest SHA-256 `7cd1ad1ad0574184fe947de82008664d0860e4cf631163a73965a4d17d090c79`;
  configs manifest SHA-256 `ea892a535bacb2373cd9abee31ab6e2ef4dbb17792753ff6ebe8edccc537ae05`;
  configs manifest.sha256 `28bd54de9378818a4076e1f1864833a90db192aadeda664321b28026a86a66ab`.
- Binaries: vibe `c4816db819cdb2f53a12af7a2d6a1ec1caf598819b7ef7d3c2488e20f260c908`;
  vibe-phaseb-linux-arm64 `5329c73a68a7566016aacd879bf467f53518dcd78b90c53b7a50c9e6e9e77595`;
  relay/vibe-m2-relay `37d923e0a180c590545041f964943bd7e3a3f4cf2795633468f01268f993c7e7`.
- Protocol SHA-256 `43524a3baff99006fa617612cf97581edc124c606239017844a80b25af0cbe8e`;
  recipe manifest `729174de293761a1d7e384629ee568909a191029102e50041263d570b2a7e741`.
- Persistent inputs verified: opencode `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea`,
  helper `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049`,
  images golang `f045696c93430bbcebc8728a958be316b66f3bc03bb56d64aa5c55b402327d56`
  and opencode `67afa984eff1a6efc8485a6bcc65b468d511db87d363ea1eccfca6183f1313a1`,
  protected evaluator seal `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592`.
- Persistent baselines P1–P5 validated (commit/tree/clean/locked digests);
  public checks/task-run split validated by existing renderer/preflight.
- Accounting/admission markers present: migrations 0029 quota policy/evidence,
  0030 reconciliation authority; recipes embedded manifest/integrity.
- Isolation: historical R69 roots present and untouched; T20 package persistent
  directory `~/AIorchestrator/m5-t20-package` contains no live state DB, root or
  journal; historical DBs are not referenced/reused; new campaign ID
  `m5-t20-diagnostic`; new root/VM/journal to be created only after owner GO.
- Capacity: free disk 73,820,835,840 bytes (>= 2 GiB); caps/deadline/quota
  policy validated. `t20_status.py` on absent DB reports `state_db_absent`
  read-only.
- Runner `--validate-only`: offline_checks PASS; live `--execute` remains
  blocked pending separate approved owner GO (GO draft is DRAFT).
