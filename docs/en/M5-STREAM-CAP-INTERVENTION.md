# M5 arm C normalized stream-cap intervention

Status: prospective code/test intervention recorded 2026-12-18; no new campaign
is authorized or started. Historical R12 protocol, freeze, slots, logs and
signed verdicts remain immutable and are not rescored.

## Observed incident (distinct from the 40 criteria)

R12 slot 6 (`r12-s06-p3-r2-c`) exceeded the arm C explicit provider response
ceiling: normalized chat stream `524358` bytes against `524288` bytes
(`512 KiB`), 70 bytes over. The gateway failed closed, kept the gateway request
expected, recorded the campaign call as `unknown` with its reservation, and
revocation reported upstream uncertainty; the terminated worker containment
still yielded fail-closed `launch_uncertain`. No monetary cost was fabricated.

## Limit verification and chosen bound

The candidate `2 MiB` ceiling was tested against the explicit worst-case
reservation calculation before changing the limit. For character-priced Claude
Haiku 5.5 (`request 320 KiB`, `$0.10/M` input, `$0.50/M` output):

| Normalized response cap | Input worst case | Output worst case | Per-request reservation | Gateway/storage bound (`<= 1 USD`) | Run cap (`3.21 USD`) |
|---:|---:|---:|---:|---|---|
| 512 KiB (old) | 0.032768 USD | 0.262144 USD | 0.294912 USD | accepted | accepted |
| 2 MiB (rejected) | 0.032768 USD | 1.048576 USD | 1.081344 USD | **rejected** | within run cap |
| 1 MiB (selected) | 0.032768 USD | 0.524288 USD | 0.557056 USD | accepted | accepted |

`2 MiB` cannot be authorized because the exact worst-case per-request
reservation exceeds the gateway/storage `MaxRequestCostUSD <= 1` bound; clamping
the bound below the true worst case would violate fail-closed accounting. The
selected `1 MiB` ceiling is the next power-of-two bound above the observed
stream, keeps the exact worst-case reservation within both the 1 USD
per-request bound and the 3.21 USD run cap for every allowlisted model
(DeepSeek V4.1 Flash worst case `0.1081344 USD`; Muse Spark 1.3 Contributor
`0.0328192 USD`), and is derived from `M2RealExplicitResponseBytes` through the
existing `m2RealLimitsWithBytes`/`validateM2RealBudget` calculation so the
gateway does not receive a cap and a smaller reservation bound.

## Invariants and tests

- `I162`: `M2RealExplicitResponseBytes = 1 << 20`; explicit worst-case request
  bound equals `m2RequestCostBound(spec, limits)` and stays within per-request
  (1 USD) and per-run (3.21 USD) caps for every allowlisted model;
  `TestM2RealExplicitResponseCeilingFitsWorstCaseBudgets` also pins that the
  rejected 2 MiB candidate bounds Claude at 1.081344 USD and that 1 MiB yields
  0.557056 USD.
- Under-ceiling complete response:
  `TestGatewayArmCResponseUnderCeilingAccountsFinalUsage` sends a 600 KiB
  normalized chat response with final usage and `[DONE]`, asserting gateway
  authorization, observed request/usage/cost, reservation bound and successful
  revoke.
- Over-ceiling failure:
  `TestGatewayArmCOverCeilingLeavesUnknownWithReservation` sends a stream above
  1 MiB, asserting the campaign call is `unknown`, the gateway request remains
  `expected` with zero fabricated monetary cost, the reservation bound is
  `0.557056 USD`, `Summary` is unavailable, `Revoke` stays uncertain and the
  authorization state is `uncertain`.
- Raw ceiling separation:
  `TestCopyChatBoundedKeepsRawAndNormalizedCeilingsSeparate` exercises the
  independent raw ceiling and normalized ceiling; production keeps the raw
  `64 MiB` ceiling unchanged while the normalized cap is the explicit response
  limit.

These are prospective changes on the current commit; they do not reopen R12 and
do not authorize a new measured run. Any future campaign requires a new owner
decision, frozen protocol/configs/commit and GO.
