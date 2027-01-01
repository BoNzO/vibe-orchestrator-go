# M5 R16 C-only validation — blocked at live preflight (zero slots)

Status: closed/blocked at preflight on 2026-12-20. The owner GO recorded in
[M5-OWNER-DECISION-R16](M5-OWNER-DECISION-R16.md) (`3596742`) authorized only
the frozen two-slot C-only validation; **no slot started and no campaign
`state.db` was created**. Release remains **NO-GO / withheld**; R15 and all
historical evidence remain immutable.

## What ran under the R16 GO

- Post-GO non-counted provider USD probe: **PASS** for both models, single
  direct HTTPS chat-completions probe pair outside campaign accounting:
  - `opencode-go/deepseek-v4.1-flash`: `cost=0`, `list_cost=1.005e-05`,
    `allowance=6.03e-06`, `billing_source=go`, input 35 / output 8 tokens;
    raw response SHA-256 `a43d47f2a94968a6e5769b7e32df76ff62eeb07117f706f32c39f1bc538391e2`.
  - `opencode-go/claude-haiku-5-5`: `cost=0`, `list_cost=3.6e-06`,
    `allowance=1.44e-05`, `billing_source=go`, input 16 / output 4 tokens;
    raw response SHA-256 `f0ccbaf82320d0c04b5bbb27bba59ab4c7e0cbd16e15882378f056e37615d2ce`.
  - Evidence: `~/AIorchestrator/m5-measured-r16/20261220T000000Z/probe/`
    (file SHA-256: deepseek `2746aa15a80f7b70cbbf89737627e07ac0ba512ac8d019d8ee3cdc3ebf65ae89`,
    haiku `85e24c0b849a7ceb3604f35654a627eb97fd9638478de6fd4bc1090d38336358`).
- Live preflight before campaign initialization: **FAIL**.

## Preflight failure

The R16 runner's `verify_preflight()` refused before `init_campaign()` or any
slot/provider call because all pinned baseline inputs under
`/private/tmp/vibe-m5-baselines-20261215` (`p1`, `p2`, `p3b`, `p4`, `p5`) are
not valid Git checkouts:

- `git -C <baseline> rev-parse HEAD` exits 128:
  `fatal: .git non è un repository Git (né lo è alcuna delle directory genitrici)`;
- each baseline is missing `.git/HEAD`, `.git/config` and refs under
  `.git/refs/heads` (empty), and the locked `go.mod`, `go.sum` and `LICENSE`
  files are missing from the worktrees;
- baseline directories show external modification timestamp `20 dic 00:00`
  and were already damaged before this preflight; this attempt did not alter
  or restore any baseline input.

The independent live preflight record is
`~/AIorchestrator/m5-measured-r16/20261220T000000Z/logs/preflight-after-probe.txt`.
All other preflight items passed at the time of failure: candidate clone
`a4c29af...` clean, policy/order/cap digests and order valid, binary/config
digests and arm C config preflight valid, evaluator seal signature valid,
live free space `105364873216` bytes (~98.1 GiB) >= `80 GiB`, Podman inventory
only stopped default + exact stopped historical R12 VM, and no state database
existed.

## State after refusal

- Campaign `m5-measured-r16`: not initialized; no `state.db`, no `order.csv`,
  no slots, no report, zero measured calls, zero campaign cost.
- R16 attempt directory retains only the two probe artifacts and the preflight
  record; no slot or provider call was made by the campaign.
- R12 VM/helper, R15 and R1–R15 fixtures/DBs/logs/signed verdicts remain
  untouched. I169 has not yet been live-verified by R16.

## What a future attempt requires

R16 is not resumed or retried automatically. A future C-only attempt requires
an explicit owner decision to restore or recreate fresh baseline checkouts
from the pinned public commits/trees in
[the baseline lock](grill/M5-BASELINE-LOCK.md) outside the damaged temporary
directories, verify exact commits/trees/clean status and file hashes, then a
new explicit owner GO/preflight record; no A/B and no release acceptance is
authorized by this failed preflight.
