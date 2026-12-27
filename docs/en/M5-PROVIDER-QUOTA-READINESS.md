# M5 provider quota readiness analysis (T10 / Q01)

Last updated: 2026-12-26. Scope: offline analysis of the OpenCode Go weekly
quota observed in R69 and the existing gateway/ledger code. No provider call,
probe request or credentialed API was executed for this analysis.

## Evidence available in the repository

- R69 (`docs/en/M5-R69-QUALIFICATION-RESULT.md`) stopped slot 2 after the
  review request `intent_1j1amwj7f9sadfv04wcg` returned HTTP 429
  `GoUsageLimitError` for the weekly Go plan quota (reset reported in about
  3 days). The call was recorded unknown, its reservation (0.557056 USD) and
  pending intent stayed open, attach failed and no incident row was created.
- `internal/gateway/gateway.go` (`ProbeUsage`) reads `/v1/usage` with the
  provider credential. It parses `rolling`, `weekly` and `monthly` meters
  (`status`, `percent`, `resetsAt`). `UsageStatus.Ready` requires every meter
  to be `ok` with `percent < 100`.
- The additive diagnostic classifier in `internal/gateway/refusal.go`
  separates `provider_quota_exhausted` from `rate_limit`, authentication,
  authorization, model unavailability, timeout, connection reset, relay
  error, incomplete response and missing usage. It is diagnostic only:
  every refusal stays `billable_uncertain=true` and `replay_allowed=false`.
- The campaign ledger keeps the reservation on unknown, refuses blind replay,
  blocks completion on unknown and allows `unknown -> observed` only through
  `ReconcileCall`/`ReconcileExecutionCall` with a single-use 64-hex
  authoritative evidence digest and measured cost.

## Concepts that must remain distinct

| Concept | Owner | Meaning | Not equivalent to |
|---|---|---|---|
| Global monetary cap | campaign ledger (`global_cap_usd`) | maximum observed + reserved USD across all physical executions/replicas | provider plan quota |
| Per-run cap | campaign ledger (`per_run_cap_usd`) | maximum observed + reserved USD for one run | provider request allowance |
| Reservation | campaign ledger (`campaign_calls`, `campaign_execution_calls`) | conservative exposure before send, retained on unknown | observed cost |
| Observed cost | ledger after final usage | measured provider cost settled once | estimated or allowance |
| Plan quota | provider `/v1/usage` weekly/rolling/monthly meters | included Go plan window consumption and reset time | USD cap; extra credit could still be billable |
| Rate limit | provider HTTP 429 without quota marker | short-term request throttling | exhausted weekly quota |
| Token/output limits | gateway `Limits` (`MaxOutputTokens`, token caps) | per-request/run token bounds | monetary budget |
| Deadline | campaign `deadline_at` | absolute campaign wall deadline, never reset by replicas | quota reset time |

## Observability limit

The provider exposes a point-in-time usage meter; the repository documents
no atomic quota reservation or reconciliation API. The meter can say that a
window is close to or at 100% before a call, but it cannot reserve remaining
quota for concurrent calls or prove that a failed request was not billed.
Therefore:

1. **Preflight (real profile only):** call `ProbeUsage` before starting live
   work; require `UsageStatus.HeadroomOK(minFreePercent)` with a conservative
   margin derived from the historical per-slot call share (not from a new
   provider API). Today R69 reached 429 despite the USD ledger having
   headroom, so a point-in-time `Ready` at start is not sufficient for a
   long qualification.
2. **During the run:** a 429 must be classified (`provider_quota_exhausted`
   vs `rate_limit`) and recorded as unknown with its reservation; admission
   and completion stay blocked. No automatic wait/retry/replay is allowed.
3. **Reconciliation gap:** zero-cost reconciliation remains unavailable
   unless the owner obtains authoritative provider billing evidence and
   approves a deterministic rule. A new root, VM, journal or execution ID is
   not evidence of non-billing.
4. **Historical strategy:** R69 is stopped with an unresolved unknown and can
   never reach a positive qualification or transfer its score; its 0.557056 USD
   reservation remains a separate historical economic exposure. Per owner
   decision `docs/en/M5-OWNER-DECISION-R69-GOVERNANCE.md` and ADR 0051, that
   historical unknown does not permanently forbid an independent future
   diagnostic campaign, provided all ADR 0050 isolation conditions are
   demonstrated, a separate budget/campaign/DB/journal/VM is frozen and a
   separate owner GO is granted. A future live diagnostic/qualification must
   wait for the provider weekly window to reset, verify `HeadroomOK` with
   sufficient margin, freeze the quota window/deadline and monitor evidence
   before every slot/replica; a 429 still triggers the fail-closed stop.

## Recommendation captured for T19/T20

T19 simulation includes low-headroom and quota-exhausted scenarios using
`UsageStatus.HeadroomOK` and `ClassifyProviderRefusal`, with simulated
provider dependencies only. T20 live work must not start without a separate owner GO and while the weekly
quota window lacks adequate headroom; R69's historical unknown remains
preserved and blocks only R69 qualification/score, not an independently isolated
future campaign under ADR 0051. There is no invented reconciliation API and no
automatic replay.

## A05 — Operational integration of HeadroomOK and quota decisions

HeadroomOK is no longer test-only:

- `gateway.EvaluateQuota` evaluates a point-in-time `/v1/usage` probe into an
  explicit decision (`quota_available`, `quota_insufficient`, `quota_unknown`,
  `quota_stale`, `rate_limited`, `auth_failed`, `timeout`,
  `connection_reset`, `refused_before_send`, `potentially_received`) while
  keeping monetary caps, per-run caps and reservations separate.
- `ProbeUsage` returns classified `ProbeError` values (quota vs rate vs auth vs
  timeout vs reset vs invalid response); a probe never sends an inference
  request.
- Campaign migrations 0029 add immutable quota policy/evidence tables.
  `m5 init --require-provider-quota --provider-quota-ttl --provider-quota-min-free`
  freezes the policy; `Ledger.RecordProviderQuotaCheck` records the decision
  and `AdmitRunWithRoot` / `RegisterReplicaExecution` fail closed with
  `ErrQuotaBlocked` when evidence is missing, insufficient, unknown or stale.
- `m5 run --arm C` probes and records provider quota before admission when the
  campaign policy requires it; `phaseb.ProbeProviderQuota` uses the existing
  read-only `/v1/usage` endpoint and zeroes the credential after use.
  `phaseb.providerPreflight` checks `HeadroomOK(10)` and refuses before any
  inference send.
- The evidence remains a point-in-time preflight, not a certified quota
  reservation; no provider reconciliation API is invented.


## Read-only quota client and diagnostics (T20 quota-client fix)

Provider quota consultation now uses one read-only client shared by
`cmd/m5-quota-probe` and Phase B: `gateway.NewUsageClient` reuses the same
upstream, credential, production transport, TLS, redirect, timeout and usage
parsing/classification components as the inference gateway, but exposes only
`ProbeUsage` (`GET /v1/usage`) and `Close`. It cannot authorize intents, serve
inference requests, create grants or mutate campaign accounting. The inference
constructor `gateway.New` remains fixture-only and still refuses production with
a nil transport; durable-ledger requirements for inference are unchanged.

Credentials are validated through the shared private canonical regular-file
loader (`credential_unavailable` / `credential_invalid`) without exposing
content. The command emits schema-versioned sanitized JSON for both decisions
and pre-decision failures with classes including `client_initialization_failed`,
`credential_unavailable`, `credential_invalid`, `transport_failure`,
`provider_refusal`, `quota_insufficient`, `quota_unknown`,
`invalid_provider_response`, `invalid_probe_output` and `internal_error`.
Pre-init probes create no campaign database; post-init Phase B probes record
the decision through the campaign ledger before admission. The runner validates
exit-code/schema/decision consistency and keeps failures fail-closed.

Hermetic tests drive the real Go command/constructor and Phase B path against
loopback HTTP fixtures (no real provider calls), cover available/insufficient/
week-exhausted/rolling-exhausted/month-exhausted/malformed/incomplete/401/403/
429/timeout/connection-reset/credential failures and verify the full
pre-init -> init -> Phase B -> `AdmitRunWithRoot` chain plus negative paths.
