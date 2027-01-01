# M5 R23 result — targeted C-only P1/P2 quality and reliable completion

Date: 2026-12-20. Status: **R23 FAIL (NO PASS)**. Both frozen C-only slots
ended blocked/failed without satisfying the mandatory public PRD checks; no
run reached `completed`. Release remains **NO-GO / withheld**. R22 remains
closed and preserved (DB `open`, never resumed); R21/R20/R19/R18/R17/R16/R15/
R12 and all historical evidence remain preserved. R23 is not retried or
resumed automatically; no A/B is authorized and the 15-slot C-only
qualification was not started.

## Recorded run

- Campaign: `m5-measured-r23`, root
  `~/AIorchestrator/m5-measured-r23/20261220T200000Z`, DB status `open`.
- Frozen code commit: `e0c863ab1e35d23906a1d51e6984b2d64a4d27b3` (`e0c863a`);
  freeze package `7f6ea52`; owner GO `0312be4`.
- Probe v3 after GO passed both models: claude-haiku-5-5 `ok` / status `200`
  / `go` / `list_cost=3.8e-06`; deepseek-v4.1-flash `ok` / status `200` /
  `go` / `list_cost=1.065e-05` (sanitized diagnostics in `probe/`).
- Campaign accounting: 89 observed calls (slot 1: 66, slot 2: 23),
  **0 unknown**, **0 expected/uncertain**, **0 reserved** at end, observed cost
  **0.108028 USD** (slot 1 `0.085852`, slot 2 `0.022175`), within the 1.00 USD
  campaign/per-run caps and 2-hour deadline.
- Incidents/effects: 0 open execution/domain incidents, 0 pending intents,
  0 expected effects; both slot VMs torn down (`teardown_ok=true`);
  lifecycle intents 2 per slot, bound lifecycle results 2 per slot.
- Policy snapshots: slot 1 `action=continue`, slot 2 `action=end`,
  `i169_verified=true`; both slots `public_checks_passed=false`,
  `run_status=failed`, `unknown_calls=0`.

## Slot outcomes

| Slot | Project | Run ID in journal | Result | Public check / manifest |
|---|---|---|---|---|
| 1 | P1 | `r22-s01-p1-r1-c` | `failed` / run `blocked`; task blocked after 2 attempts (`recorded gates are red`) | task-scope `p1-go-test` failed both attempts; no run-scope manifest |
| 2 | P2 | `r22-s02-p2-r1-c` | `failed` / run `blocked`; task blocked after 2 attempts (`recorded gates are red`) | task-scope `p2-go-test` failed both attempts; no run-scope manifest |

- **P1:** both task manifests `failed`, exit 1. The persisted bounded
  `output_excerpt` for `p1-go-test` was filled by early successful package
  lines from `go test ./...` and was truncated before the failing package
  detail, so the concrete public finding was not visible to the agent from
  the excerpt. The task never reached review/approval and no run-scope
  manifest or completion was produced.
- **P2:** attempt 1 failed both public checks (`second cancel = 204, want
  refusal`; `missing room = 201, want 4xx`); attempt 2 still failed
  `missing room = 201, want 4xx`. Task blocked after 2 attempts; no run-scope
  manifest or completion.

## Pass criteria verdict

All mandatory R23 live pass criteria are unmet:

- both runs did **not** finish `completed`;
- mandatory public PRD checks were **not** green in task or run scope
  (`public_checks_passed=false` for both slots);
- verification/review did not conclude successfully (task verification red,
  no approval/review completion);
- no open incident/pending/unknown/reservation was left behind, and public
  contract satisfaction failed.

R23 therefore fails. It does not authorize A/B debugging, does not reuse R22
or historical results, and does not start the 15-slot qualification. Release
remains NO-GO.

## Package defects recorded (do not patch frozen R23 retroactively)

1. **Run/VM naming drift:** the frozen R23 runner emitted run IDs
   `r22-s01-p1-r1-c` / `r22-s02-p2-r1-c` and VM names `vibe-m5r22-s01/02`
   because two lowercase `r22` literals were not migrated to `r23`. The
   campaign ID, root and fixtures were fresh `m5-measured-r23` and R22 was
   untouched, but the names did not match the protocol/owner decision. A
   future package must migrate and test all slot/run/VM naming constants.
2. **Excerpt truncation hides late failures:** `go test ./...` emits many
   package lines before a failing package; taking the first 2048 bytes of
   stdout can drop the actual failure detail from the agent-visible finding.
   A future package should retain failure-relevant output (for example tail
   or failed-test extraction) with a regression test before another live run.

No R23 retry or resume is authorized by this result. Any follow-up requires a
new owner decision and a new frozen package.
