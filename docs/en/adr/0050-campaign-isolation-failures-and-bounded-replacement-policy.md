# ADR 0050 — Campaign isolation, infrastructure failures and bounded replacement policy

Status: **ACCEPTED (2026-12-26) — owner ratification recorded in
`docs/en/M5-OWNER-DECISION-ADR0050.md` with binding conditions.** T09–T11
offline implementation is authorized under those conditions; live diagnostic
continuation and all live qualifications remain suspended during consolidation.
The default fail-closed/zero-unknown rules remain in force.

## Context

The current M5 campaign ledger and gateway are intentionally fail-closed:

- `campaign_ledger` records a reservation before the gateway sends a provider
  request and rejects reservations/run admission when any unresolved unknown
  cost exists in the run or campaign (`ErrCostUnknown`); a campaign deadline
  expiry marks pending slots timed out and expected calls unknown.
- The gateway reserves a request before the upstream call; a stream failure
  without terminal usage leaves the gateway request expected/unknown, keeps
  the reservation exposed, marks the authorization uncertain and refuses
  replay. The effective policy is a campaign-global stop on unknown, open
  incident or pending intent.
- A run owns a durable journal, execution intent/effect history and a fixture
  root; infrastructure failures are not currently isolated from the global
  qualification ledger.

Observed R67–R69 evidence (see `evals/failures/catalog.json`):

- R67 slot 6 P3-R2: upstream stream `connection reset by peer` after response
  start; unknown call/reservation 0.108134 USD, open `launch_uncertain`
  incident, pending intent, campaign stopped, slots 7–15 pending.
- R68 slot 4 P4: `connection reset by peer` before response headers; unknown
  call/reservation 0.108134 USD, open `launch_uncertain` incident, pending
  intent, campaign stopped, slots 5–15 pending.
- R69 slot 2 P2: provider returned explicit HTTP 429
  `GoUsageLimitError` weekly Go quota refusal during review; gateway logged
  upstream refusal, request stayed unknown with 0.557056 USD reservation,
  intent stayed authorized, attach failed, campaign stopped, slots 3–15
  pending. No execution incident row was written.
- R63 slot 3 P4: upstream stream read timed out after 204 s with no terminal
  marker/usage; unknown/pending and campaign stop. R58 slot 6 had the related
  host-sleep stream timeout fixed by I194 wall-clock watchdog; R59 slot 4
  HTTP/2 reset was fixed by HTTP/1.1 production transport. Transport resets
  nevertheless recur under the current network/provider path.

Illustrative fragility only (not provider reliability measurements): with
1,500 independent calls and constant per-call interruption probability `p`,
the probability of no interruption is `(1-p)^1500`: at `p=0.05%` it is
47.2%, at `p=0.10%` it is 22.3%, at `p=0.20%` it is 5.0%. Real errors can be
correlated; the formula is not a provider estimate.

The zero-unknown rule remains a release requirement: a long campaign with
unresolved unknown cost cannot become GO LIVE by starting a new domain. A new
domain cannot prove that a previously possibly sent request was not executed.
There is no assumed provider reconciliation API.

## Decision requested

The owner must decide the following points before any policy or code change
(T09/T10/T11 implementation):

1. **Admissible replacement events.** Confirm whether any bounded replacement
   is allowed. If yes, only deterministic events with proof that no provider
   request was sent and no cost/uncertainty exists (for example a pre-send
   local failure after reservation, with an explicit audited reservation
   release) may qualify. A stream reset/timeout or attach failure after a
   request may have been sent is **not** admissible; it stays unknown and
   blocks.
2. **Explicit provider refusal.** Decide whether an explicit non-200 provider
   refusal with authoritative response and no usage (such as HTTP 429 quota
   refusal in R69) may be settled deterministically as zero cost, or must stay
   unknown. This ADR recommends leaving it unknown until an authoritative
   billing/reconciliation proof exists; changing it requires an explicit
   owner decision and new tests.
3. **Bounded replacement limits and scoring.** If replacements are allowed:
   at most one replacement per admissible logical slot and at most two per
   qualification; a deterministic admissibility rule frozen before seeing any
   score; new execution ID, root, fixture, VM and journal; immutable link to
   the original execution; preserve original result and all physical costs;
   count all open reservations and additional spend inside the existing
   global cap; never reset the campaign deadline; define in advance how
   physical executions map to the 15 logical slots; never choose the best
   among candidates; an unresolved unknown/infrastructure event remains in the
   record and still blocks GO if it is in a qualification slot.
4. **Diagnostic continuation after local quarantine.** Decide whether an
   isolated diagnostic continuation is authorized after a local quarantine.
   If yes, it requires a prospective protocol, separate root/ledger/accounting
   guarantees, no qualification score promotion, and preservation of the
   original blocked campaign; no replay of an uncertain call is permitted.
5. **Provider evidence standard.** If an external reconciliation proof is
   claimed later, specify the accepted provider-native authoritative evidence;
   do not invent an API or mark an unknown settled without it.

## Proposal to ratify (not yet in force)

- Keep campaign-global stop and zero-unknown as the default for the next
  qualification package. Do not implement replicas or isolated continuation
  until the owner records an explicit decision on the points above.
- If bounded replacement is later approved, implement only the proven
  pre-send/no-usage class with explicit ledger release, immutable original →
  replacement linkage, global cap accounting, and refusal of all ambiguous
  transport/attach/429 cases. No replacement may convert an unknown call into
  observed usage by assumption.
- If diagnostic continuation is later approved, isolate it in a separate
  operational journal/domain while the global coordinator keeps the frozen
  order, logical slot identity, evidence registry and cost exposure; no new
  admission may duplicate an existing logical slot and no quiescent filter by
  run may bypass a global unknown quarantine.

## Decision matrix fixed for implementation after ratification

| Confirmed event | Treatment |
|---|---|
| Functional red gate or founded REWORK | Correction within productive budget |
| Productive attempts exhausted | Definitive product FAIL; no infrastructure replica |
| Invalid plan | Retry only within already authorized cases/limits |
| Proven no-send | Eventual bounded retry recorded per protocol, only if ratified |
| Complete terminal and verified usage | Deterministic settlement, counted once |
| Reset/timeout after possible send without usage | Unknown, reservation kept, quarantine, no replay |
| Attach failed | Determine identity, termination, effects and upstream state separately |
| Worker possibly active | Quarantine; no new work in the involved domain |
| Altered evidence, isolation violation or global budget exhausted | Global stop |
| Ambiguous state | Keep blocked and record missing evidence |
| Explicit HTTP non-200 refusal without usage | Current rule: unknown; possible settlement only by explicit owner decision |

## Consequences and implementation gates

- T09 (journal isolation), T10 (global accounting/admission), T11 (fault
  injection) remain blocked on this owner decision; no policy change is made
  in this consolidation step.
- Current fail-closed behavior remains covered by existing gateway/storage
  tests; any future change must add red tests for pre-send, post-reserve,
  pre-header reset, mid-stream reset, explicit 429 refusal, attach
  active/exited, restart/recovery idempotence, cap/reservation accounting and
  refusal of unauthorized replay.
- R67/R68/R69 and earlier roots remain preserved and are never reused or
  rescored.
