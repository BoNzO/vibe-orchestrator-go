# M5 T20 diagnostic owner GO (DRAFT — NOT APPROVED)

Status: **DRAFT — separate explicit owner GO required. Not authorized.**

The owner must issue a new explicit GO message before any live T20 probe,
campaign initialization or slot execution. Suggested record contents:

- Approve campaign `m5-t20-diagnostic`, protocol `M5-T20-DIAGNOSTIC`, package
  manifest digest `<recorded in freeze doc>`, candidate commit `797e331`.
- Approve 5 C-only slots P1–P5 once, 5.00 USD global / 1.00 USD per-run caps,
  5-hour deadline, mandatory provider quota policy (TTL 15m, min-free 10%),
  ADR 0050 replica policy, R69 preservation/governance ADR 0051.
- Authorize only the live execution/probes necessary for T20; no A/B, no
  historical mutation, no T21/T22/release authorization.
- Record the live preflight/quota result and owner identity/date.

Runner `run_t20_diagnostic.py` refuses live execution without an APPROVED
owner GO record; live mode is not implemented beyond this guard until owner GO.
