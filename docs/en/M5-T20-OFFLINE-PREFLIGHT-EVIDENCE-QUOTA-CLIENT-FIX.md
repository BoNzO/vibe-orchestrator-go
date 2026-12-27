# M5 T20 offline preflight evidence — quota client fix

Date: 2026-12-27. Offline/hermetic only: no provider call, live probe, spend,
VM launch or campaign execution. Previous blocked attempt and freeze preserved.

## Candidate and package identity

- Candidate product commit (full): `eca7fbbec72b638974c0f60c4083697702679e21`
- Packaging head in manifest: `eca7fbbec72b638974c0f60c4083697702679e21`
- Package manifest SHA-256: `5d2ed80d6d7bc7442cae4ba1be7e3dc5e3d9f7a64216549fdba56674fe68c1ba`
- Configs manifest SHA-256: `3032a4c654ece14985295874b8463ad5cc1693ad28594475a6afcc97f1fa1fa4`
- Configs manifest.sha256: `942fa414358c5495280730acc88e58b0c1d78bb221666d67e8c40aa178bda062`
- Protocol SHA-256: `d5612759c42f64a9a7f9c2799768a8fab77ccc806637bcdb085ade8f1d123fcc`
- Runner SHA-256: `57d1675ee7075568eb00df895f29b67f80581ac39bc40b6d1136695c69f38568`
- Policy SHA-256: `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016`
- Relay SHA/relay_hash: `9d02e089c60475823861efc366d43eb7d3d9956226c0bda52975865f236dfa47`
- Binaries: `vibe` `87020a48...`; `m5-quota-probe` `85f88e01...`;
  `vibe-phaseb-linux-arm64` `e319bcbb...`; `vibe-m2-relay` `9d02e089...`;
  all built with Go 1.27.5 (`go version -m` shows go1.27.5 and expected
  package paths); file types Mach-O arm64 for host/probe and ELF ARM64 for
  guest/relay; configs relay_hash matches package relay digest.

## Red-before-fix evidence

Before the fix, the two production-constructor regressions failed on the same
constructor used in production:

```
--- FAIL: TestQuotaProbeProductionConstructorInitializes
    production quota probe constructor failed: gateway: durable ledger required
--- FAIL: TestProviderQuotaProductionConstructorInitializesWithoutLedger
    production phaseb quota constructor failed: gateway: durable ledger required
```

After the fix both pass; `gateway.New("https://opencode.ai/inference/go", key,
nil)` still fails with `durable ledger required` (`TestUsageClientProductionConstructorAndReadOnlySurface`).

## Offline validation evidence

- Targeted Go tests: gateway read-only client/classification/credential tests;
  command loopback cases and compiled-binary offline smoke; Phase B
  constructor/diagnostic/ledger tests; T20 quota chain tests.
- `tests/m5_t20_quota_chain_tests.py`: fixture package validation + synthetic GO
  validation followed by the real Go Phase B quota chain test;
  `T20_QUOTA_CHAIN_TESTS_OK`.
- Clean clone at `eca7fbb` with `GOTOOLCHAIN=go1.27.5 make check`:
  **GATE GREEN**, coverage 79.6% (floor 79%), 209 invariants (I215 added), no
  production function at 0%.
- Real package helper smoke (offline): compiled `build/m5-quota-probe
  --provider-key-file <missing>` exits 1 with schema-versioned JSON
  `error_class=credential_unavailable`, `decision.status=quota_unknown`, no
  stderr and no `gateway initialization failed`.
- Synthetic GO compatibility against the definitive package (temporary fixture
  only; not recorded, no real identity/signature, no live path):
  **GO_SCHEMA_VALIDATION_PASS**; all 22 single-field mandatory mutations
  rejected, including abbreviated/different candidate and every bound digest.
- Clean-tree offline preflight and `--validate-only`: PASS/errors `[]` after the
  freeze documentation commit (verified in the final gate run).
- Quota chain: pre-init read-only probe creates no campaign DB; after real
  SQLite migration/init with mandatory policy, Phase B second probe persists
  its decision and `AdmitRunWithRoot` admits slot 1; negative paths cover
  insufficient before/after init, stale evidence, second-probe error,
  persistence error, and available-then-exhausted (second probe required and
  cannot be skipped). No inference was sent in any test.
