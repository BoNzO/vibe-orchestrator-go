# M5 T20 preflight failure — quota client initialization (zero slots)

Status: **T20 PREFLIGHT_FAILED — QUOTA_CLIENT_INITIALIZATION**
Recorded: 2026-12-27 (attempt timestamp `2026-12-26T23:34:11Z`).

The owner GO recorded for the initial T20 freeze
(`~/AIorchestrator/m5-t20-owner-go-20261227.json`, SHA-256
`9377fe205db35ee0e43d825d0b52e26e612051dc8c2d81270749eabb6cbbd789`) was used
only for this blocked preflight attempt on the previous package. It is not
reused for any future candidate or package.

## Frozen identity of the blocked attempt (preserved, not rewritten)

- Candidate product commit: `93ceb4b0007e9bf4149cb98e129a3ff62c05272c`
- Previous package manifest SHA-256: `9f8583388afb7bb59e45f576b8e7ebb62db28b1b8c999dc05dc21dbc51ec5e71`
- Previous freeze documentation commit: `6c5e5d8`
- Previous runner SHA-256: `0349094f12e3ed3712c327c2db41807b704d46cbce1641f8b72409327f40547b`
- Previous protocol SHA-256: `b45055de49e6fa186fb4ff59556f9ae7ceb2ed9f2be8d050af64fc85123c24c0`
- Previous policy SHA-256: `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016`
- Planned fresh root: `~/AIorchestrator/m5-t20-diagnostic-20261226T233411Z`
  (**not created**)
- Runner log: `~/AIorchestrator/m5-t20-diagnostic-run-20261226T233411Z.log`

## Diagnostic

The runner stopped at the pre-init quota probe before campaign initialization:

```json
{
  "errors": ["pre-init quota: quota_unknown probe output invalid"],
  "quota": {"exit": 1, "reason": "probe output invalid", "status": "quota_unknown"},
  "slots": [],
  "status": "STOPPED",
  "verdict": "NO_GO"
}
```

Direct execution of the previous `build/m5-quota-probe` with the synthetic
credential path exited 1 with stderr `m5-quota-probe: gateway initialization
failed`; no credential content or bearer was emitted.

Root cause: the productive quota paths called `gateway.New` with a nil
transport, but `gateway.New` is intentionally reserved for fixture loopback
construction and rejects nil transport with `gateway: durable ledger required`.
The same defect existed in `cmd/m5-quota-probe/main.go` and in Phase B's
`newProviderQuotaGateway` helper. The error occurs before any network request.

## Effects preserved

- Owner GO for the previous attempt: preserved at the path and digest above.
- Slots executed: **0**
- Inference provider calls: **0**
- Spend: **0**
- Podman/VM created: **0**
- Campaign database created: **0**
- Operational campaign root created: **no**
- Historical R69 and all previous campaigns: untouched.

No previous freeze document was rewritten. The prospective corrected candidate
and package are recorded separately and require a new explicit owner GO.
