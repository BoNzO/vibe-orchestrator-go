# M5-T20-DIAGNOSTIC-R7

R7 preserves review and gate findings. Offline baseline comparison is advisory only. Every failure stays blocked. Live latency risk remains open for production.

[Protocol](../en/M5-PROTOCOL-T20-DIAGNOSTIC-R7.md)

## Offline comparison

Use `python3 -B scripts/m5/t20_flake.py < observations.json` after a failed gate.
Exit 1 is deliberate for every verdict. The tool reads sanitized diagnostic
metadata only. Keep the original logs and verify their provenance separately.
The helper `compare(capture, **review)` calls an isolated collector for baseline
then candidate in each of two rounds. No campaign runs this automatically.

Supply an object with `rows`, `outside_scope`, `independence_proven` and
`regression_proven`. The booleans are external review conclusions. File paths
alone cannot establish causality. Each row has side (baseline or candidate),
round (1 or 2), test name in test, outcome (pass or fail), SHA-256 values for
source tree (source), test_digest, environment, unique execution record
(evidence) and normalized failure (signature, empty on pass).
Use the same pinned environment, inputs and test for both sides.

Candidate-only failures in scope suggest REWORK. Established regressions
give FAIL. Matching failures with independent out-of-scope evidence give
BASELINE_FLAKY_CONFIRMED for mixed baseline outcomes or BASELINE_DEFECT
for two baseline failures. Insufficient evidence stays BLOCKED.
No classification changes the original gate or authorizes another attempt.
