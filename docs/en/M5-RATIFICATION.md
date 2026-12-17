# M5 owner ratification

Status: ratified by the owner on 2026-12-15; amended by the owner on 2026-12-16 and 2026-12-17.

The owner explicitly approved the following frozen documents in full:

| Document | SHA-256 |
|---|---|
| `docs/en/M5-PROTOCOL.md` | `63f5172a1d8a96048ade760a2ecd33a46b4c1e89332130ce87804190288be7d0` |
| `docs/en/M5-FREEZE.md` | `5b4ed2013d100adcf5bfa529a14ea824c27def285b19c83b96e7d65e266f25ed` |
| M5 protocol body (digest line omitted) | `9de713cc68cb5952223f1b73aee9c39edbf51d18e81e08d2dc7e0f6eab0c2993` |

The pre-ratification status lines inside the frozen documents remain part of
the frozen text; this record is the owner decision that adopts those exact
digests. The owner approved the protocol and freeze record completely,
including the USD caps, model policy, image digests, arm-B script, recovery
roster and protected-evaluator ownership. On 2026-12-16 the owner authorized an
amendment raising the Claude Haiku 5.5 and DeepSeek V4.1 Flash output caps to
8192 tokens and normalizing repeated intermediate chat SSE usage before the
response byte ceiling; the amended digests above replace the prior record. On
2026-12-17 the owner froze `max_attempts: 2` for the measured arm C Phase B
configuration. On 2026-12-17, following the [M5 feasibility note](M5-FEASIBILITY.md),
the owner approved a prospective new protocol version raising the campaign
timeout from one hour to twelve hours; the amended digests above replace the
prior record and R2–R9 remain unchanged. The protected evaluator package is
verified and sealed in [M5-EVALUATOR-FREEZE](M5-EVALUATOR-FREEZE.md) pending
owner approval; the dry-run closure remains in
[M5-DRY-RUN-CLOSURE](M5-DRY-RUN-CLOSURE.md).

This ratification does not authorize the 45 measured runs by itself. Before
the measured campaign, the owner must approve the corpus and sealed evaluator
and record the final GO decision against this exact protocol version, freeze
record and code commit. A material change requires a new protocol version and
new run IDs.
