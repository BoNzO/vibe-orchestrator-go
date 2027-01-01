# M5 T20 owner GO — quota client fix (DRAFT — NOT APPROVED)

Status: **DRAFT — separate explicit owner GO required. No new GO is registered
or authorized by this document.**

The previous owner GO `~/AIorchestrator/m5-t20-owner-go-20261227.json` remains
the historical authorization for the blocked attempt
`T20 PREFLIGHT_FAILED — QUOTA_CLIENT_INITIALIZATION` on the previous package;
it is not reused for the prospective quota-client-fix package.

A future explicit owner GO must bind at least:

- campaign `m5-t20-diagnostic`, protocol `M5-T20-DIAGNOSTIC`;
- candidate commit full `eca7fbbec72b638974c0f60c4083697702679e21`;
- package manifest `5d2ed80d6d7bc7442cae4ba1be7e3dc5e3d9f7a64216549fdba56674fe68c1ba`;
- protocol `d5612759c42f64a9a7f9c2799768a8fab77ccc806637bcdb085ade8f1d123fcc`;
- runner `57d1675ee7075568eb00df895f29b67f80581ac39bc40b6d1136695c69f38568`;
- policy `5f27c9770cd0167406290b26c5d5e2db2d876cc76a5e5b0d08ffd6b5f4965016`;
- run order `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81`;
- configs manifest `3032a4c654ece14985295874b8463ad5cc1693ad28594475a6afcc97f1fa1fa4`;
- 5 C-only slots P1–P5, caps 5.00 USD global / 1.00 USD per-run, 5h deadline,
  mandatory quota TTL 900s / min-free 10%, ADR 0050/0051, R69 preserved.

Owner identity and `decision_date` must be supplied explicitly with the new GO.
No live action is performed under this draft.
