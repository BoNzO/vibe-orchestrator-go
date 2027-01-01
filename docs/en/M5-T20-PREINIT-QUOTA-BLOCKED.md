# M5 T20 pre-init quota blocked — 2026-12-27

Status: **T20 PRE_INIT_QUOTA_BLOCKED** (zero slots; stopped before campaign
initialization by the frozen stop policy).

This attempt used the prospective quota-client-fix package and the new owner
GO `~/AIorchestrator/m5-t20-owner-go-20261227-quota-client-fix.json` (SHA-256
`aacbb7c6425e2011dabff74d34c4dac3e114115f05ffd64dcd15ad82bd35d48d`). The
earlier blocked quota-client-initialization attempt and the earlier owner GO
`~/AIorchestrator/m5-t20-owner-go-20261227.json` remain preserved unchanged.

## Frozen package used

- Candidate: `eca7fbbec72b638974c0f60c4083697702679e21`
- Package manifest SHA-256: `5d2ed80d6d7bc7442cae4ba1be7e3dc5e3d9f7a64216549fdba56674fe68c1ba`
- Protocol SHA-256: `d5612759c42f64a9a7f9c2799768a8fab77ccc806637bcdb085ade8f1d123fcc`
- Runner SHA-256: `57d1675ee7075568eb00df895f29b67f80581ac39bc40b6d1136695c69f38568`
- Policy SHA-256: `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016`
- Configs manifest SHA-256: `3032a4c654ece14985295874b8463ad5cc1693ad28594475a6afcc97f1fa1fa4`

## Evidence

- Attempt timestamp/root requested: `~/AIorchestrator/m5-t20-diagnostic-20261227T005614Z`
  (**root not created**)
- Runner log: `~/AIorchestrator/m5-t20-diagnostic-run-20261227T005614Z.log`
  SHA-256 `743a756c74d8ace7834bbae469abb5af65683dd38c958dafd13ab5dce7036fb2`
- Real read-only quota probe (`gateway.NewUsageClient` via frozen
  `m5-quota-probe`) observed at `2026-12-27T00:56:16.95828Z`:
  - decision: `rate_limited` / `provider_refusal` (exit 3)
  - rolling `0%` status `ok` reset `2026-12-27T05:56:16.835Z`
  - weekly `100%` status `rate-limited` reset `2026-12-28T00:00:00.000Z`
  - monthly `50%` status `ok` reset `2027-01-11T08:00:28.000Z`
  - `authoritative_available=false`, `min_free_percent=10`, `ttl_seconds=900`
  - `HeadroomOK` failed on the weekly window.
- Slots: **0**
- Inference calls: **0**
- Spend: **0.00 USD**
- Reservation: **0.00 USD**
- Campaign database: **not created**
- VM created: **none**
- R69 and all previous campaigns: untouched.

No product change was introduced on the basis of this outcome. This is a
provider precondition stop, not a functional arm C failure.

## Protocol compatibility for a later attempt

The previous attempt stopped before `m5 init` and created no campaign root or
state DB. The frozen protocol requires a fresh root/new DB and refuses an
existing campaign DB; it does not require a different frozen campaign ID when
no campaign state was initialized. A single later attempt may therefore use
the same frozen campaign ID `m5-t20-diagnostic` with a new independent root,
new DB/journal and a new explicit owner GO. No freeze/package change is needed.
A subsequent conditional owner GO is registered separately at
`~/AIorchestrator/m5-t20-owner-go-20261228-quota-reset.json` (valid only for one
attempt not before `2026-12-28T00:15:00Z`); it does not reuse the previous GO.
