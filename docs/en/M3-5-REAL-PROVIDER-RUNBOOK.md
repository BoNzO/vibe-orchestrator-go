# M3.5 real-provider runbook (owner-gated)

Status: **prepared, not executed.** No paid call is made by any step in this
document. Execution requires the owner-only inputs below; ADR 0038 stays in
force until the resulting evidence is reviewed.

## Owner-only inputs

1. Provider key file: absolute, canonical, private regular file (0600,
   owner-only, no symlink, 1..4096 printable bytes). Read and zeroed by
   `readProviderKeyFile`.
2. Budget evidence: a 0 USD spend allowance scoped to that key identity,
   recorded by the owner, plus the explicit per-run caps
   (`--m2-max-requests`, `--m2-max-cost-usd`).
3. Acknowledgement flag `--m2-real-ack owner-authorized-real-provider`.

Missing any input is a hard refusal; there is no fallback to the real service.

## Dry run (free, mandatory before the paid run)

The identical production profile can be pointed at a loopback synthetic
upstream (documented diagnostic): `--m2-provider-upstream http://127.0.0.1:PORT`.
The non-loopback upstream is refused. This proves the plumbing, the allowlist
and the budget guard without provider traffic; it is already pinned by
`internal/cli/offline_m2_live_test.go`.

Sequence:

```
vibe offline run-plan ... \
  --m2-real-provider \
  --m2-provider-upstream http://127.0.0.1:<port> \
  --m2-provider-key-file <temp-key> \
  --m2-real-ack owner-authorized-real-provider \
  --m2-max-requests 4 --m2-max-cost-usd 0.50
```

Expected: completed run, usage observed on the local gateway, every grant
revoked, no public egress.

## Paid run (only after the owner supplies the inputs)

- Model: only the exact allowlisted ID (`deepseek-v4.1-flash`, I85); mock
  aliases are rejected.
- Caps: requests and USD per run; the worst-case bound must fit under the cap
  or the profile refuses to start.
- Evidence to collect: request/usage ledger, grant revocation, candidate and
  output hashes, the run delivery manifest (I100/I104 digests), and the
  provider-side cost report for the key.
- Stop conditions: any allowlist refusal, any budget breach, any unrevoked
  grant, or any uncertain effect → stop, quarantine, report; never retry blindly.

## Matrix coverage this unlocks

FM-14, FM-15, FM-16, FM-17, FM-23, FM-24 (`docs/en/M4-OPERATIONAL-MATURITY.md`).
Until then they stay PENDING; the synthetic proofs are not a substitute.
