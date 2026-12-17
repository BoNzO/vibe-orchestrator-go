# M5 final owner decision — GO

Status: final owner decision recorded on 2026-12-17. This is a post-approval
decision record; it does not amend the frozen protocol/freeze/ratification
digests or the approved candidate commit `b332a0b7bcf58095c2a52da71a21e710de723d7d`.
No measured run was started while recording this decision.

## Approvals and conditions closed

The owner recorded the following decisions on 2026-12-17:

1. **Feasibility / protocol version:** new prospective protocol version with a
   **12-hour campaign deadline**, replacing the one-hour deadline prospectively.
   R2–R9 remain unchanged historical dry-run evidence.
2. **Corpus, rubric and evaluator:** approved the five PRD P1–P5, the
   50-criterion rubric, evaluator identity **Francesco Marconi** and the sealed
   protected roster, subject to manifest/signature verification. Verification
   passed: manifest `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592`,
   `Good "m5-protected" signature for francesco`.
3. **Environment and protocol conditions:** approved the environment manifest,
   the frozen P1–P5 arm C static configurations (`manifest.json` SHA-256
   `6a03e105ef877b078d52b6db7e18b93df119ff8a55c59590892bd49a9b9edfcb`), the
   explicit **provider-default, not independently measured** treatment for
   non-exposed model settings, the sealed host-side evaluator runtime with no
   separate OCI evaluator image, and the updated protocol/freeze/ratification
   digests.
4. **Final decision:** **GO** for the 45 measured runs against exact code commit
   `b332a0b7bcf58095c2a52da71a21e710de723d7d` and protocol body digest
   `dfa46887f337a67be948bdbb7371d712229c3a53ac80e8bb903d361f4bf42020`.

## Approved candidate and digests

| Artifact | Value |
|---|---|
| Approved code/commit candidate | `b332a0b7bcf58095c2a52da71a21e710de723d7d` |
| Protocol file SHA-256 | `c8a83bfde5d769a0562f4723d55274f1214b202b36ff81f0b33b20d15a354a3c` |
| Protocol body SHA-256 (digest line omitted) | `dfa46887f337a67be948bdbb7371d712229c3a53ac80e8bb903d361f4bf42020` |
| Freeze record SHA-256 | `3ecc61f17f0c83d5ea9890e4e651142e0b802c93acd22c83471dff2de550cb93` |
| Ratification record SHA-256 | `de17a1254d08d45074a24fcc44eeedae59da3232fcac7dc8eab6d0be8464a176` |
| PRD corpus SHA-256 | `24fb2935278a6d33e4eaba5bf8f98c088e7f3919d60226d37374272ac6692fea` |
| Baseline lock SHA-256 | `3fcd283fa7e7d9ba4b1980b8076b994476cd59762007e428bb3fca818747f61e` |
| Evaluator rubric JSON SHA-256 | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| Protected evaluator manifest SHA-256 | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` |
| Arm C static configs manifest SHA-256 | `6a03e105ef877b078d52b6db7e18b93df119ff8a55c59590892bd49a9b9edfcb` |
| Clean-checkout gate | `GOTOOLCHAIN=go1.27.5 make check` → GATE GREEN, coverage 79.7% (floor 79%) |
| Host `vibe` SHA-256 / VCS | `926cc62b87b1b493798720d765f838415a0eb9f03f1dd9c3393cde27adaf2693`; `vcs.revision=b332a0b...`, `vcs.modified=false` |
| Guest controller SHA-256 | `1965839d340cfc18e702654a49d6e5b376754460dd2599d250d43cc0e4001da7` |
| Relay SHA-256 | `83b35b5f844f8398d5460e48a23b2c6ec295e7a737abcde2414b4dbae21ec612` |
| OpenCode `1.18.34` digest | `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea` |

## Boundaries retained

- The dry-run phase remains closed; R9 is the final dry run and no R10 is
  planned.
- Live limits remain explicit: arm C never completed or delivered; no live
  observation beyond 15 minutes exists (R9 ended at 13m17s on grounded rework).
- Hermetic tests are not represented as live proof; R2–R9 are not measured
  results.
- This GO authorizes planning the 45 measured slots and independent evaluation;
  no measured slot was executed while recording this decision.
- The environment manifest's declared limits remain recorded (provider defaults
  are not independently measured; arm C static configs freeze the 12-hour
  wall budget; evaluator is the sealed host-side runner).
