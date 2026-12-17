# M5 owner ratification

Status: ratified by the owner on 2026-12-15; amended by the owner on 2026-12-16 and 2026-12-17.

The owner explicitly approved the following frozen documents in full:

| Document | SHA-256 |
|---|---|
| `docs/en/M5-PROTOCOL.md` | `c8a83bfde5d769a0562f4723d55274f1214b202b36ff81f0b33b20d15a354a3c` |
| `docs/en/M5-FREEZE.md` | `3ecc61f17f0c83d5ea9890e4e651142e0b802c93acd22c83471dff2de550cb93` |
| M5 protocol body (digest line omitted) | `dfa46887f337a67be948bdbb7371d712229c3a53ac80e8bb903d361f4bf42020` |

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
prior record and R2–R9 remain unchanged. The same amendment records
provider-default treatment for non-exposed model settings, the sealed
host-side evaluator runtime (no separate OCI image), and frozen arm C static
per-project configs in [M5-ARM-CONFIGS](M5-ARM-CONFIGS.md). The protected
evaluator package is verified and sealed in
[M5-EVALUATOR-FREEZE](M5-EVALUATOR-FREEZE.md); the owner approved corpus,
rubric and evaluator subject to manifest/signature verification (passed). The
dry-run closure remains in [M5-DRY-RUN-CLOSURE](M5-DRY-RUN-CLOSURE.md).

On 2026-12-17 the owner recorded **NO-GO** for the 45 measured runs against
commit `cd322ab791cd686a93e0d078421250871d15f972` and the prior protocol digest
`9de713cc…`, conditioned on closing the environment/runtime/config items above.
After their closure, a new owner GO or NO-GO against the updated final commit
and digests is required; this ratification does not authorize measured runs by
itself. A material change requires a new protocol version and new run IDs.
