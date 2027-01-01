# M5 R5 contained worker-stream failure remediation

Date: 2026-12-18. R5 (`m5-measured-r5`) completed all 45 slots but arm C slots
3–43 failed: slot 3 worker task 2 ended with `offline launcher: invalid event
stream` after the container exited cleanly, leaving an open `launch_uncertain`
execution incident and an authorized intent; all 14 later C slots then failed in
`--plan` with `storage: execution domain quarantined` because the shared DB
correctly blocks new work while any incident is open.

Fix (I156): after the worker is confirmed exited, inactive and exit 0, stream
validation failure is a contained deterministic failure. The launcher now
persists the raw stdout as an observed output effect for diagnosis, tears down
M2 relay/network/grant, and returns a typed contained failure without opening
`launch_uncertain`. The offline pipeline preserves and settles the intent
aborted through the trusted discovery/resolver path, so the next C run in the
same DB can proceed without hiding historical uncertainty. Uncertain failures
before termination still open `launch_uncertain` and stay fail-closed.

R5 evidence remains immutable and is not reused for scoring; a new campaign
requires a new protocol/freeze/GO on the corrected commit.
