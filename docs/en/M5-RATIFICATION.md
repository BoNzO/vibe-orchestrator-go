# M5 owner ratification

Status: ratified by the owner on 2026-12-15; amended by the owner on 2026-12-16 and 2026-12-17.

The owner explicitly approved the following frozen documents in full:

| Document | SHA-256 |
|---|---|
| `docs/en/M5-PROTOCOL.md` | `81a0e5272aeffd8e0e3874f244bc1fcd2d0520cdd97f14538745f75cceea4acc` |
| `docs/en/M5-FREEZE.md` | `5fc298e4b363415e94d78339121d2f36112a74b8428ad823a8cd759102dbc086` |
| M5 protocol body (digest line omitted) | `0c1a337b8c373a6b02aa92e700854435c6c59a1792c39362f761815380169fcd` |

The pre-ratification status lines inside the frozen documents remain part of
the frozen text; this record is the owner decision that adopts those exact
digests. The owner approved the protocol and freeze record completely,
including the USD caps, model policy, image digests, arm-B script, recovery
roster and protected-evaluator ownership. On 2026-12-16 the owner authorized an
amendment raising the Claude Haiku 5.5 and DeepSeek V4.1 Flash output caps to
8192 tokens and normalizing repeated intermediate chat SSE usage before the
response byte ceiling; the amended digests above replace the prior record. On
2026-12-17 the owner froze `max_attempts: 2` for the measured arm C Phase B
configuration; the amended freeze digest above replaces the prior record.

This ratification does not authorize the 45 measured runs by itself. Before
the measured campaign, the frozen protocol still requires the sealed protected
tests and evaluator freeze, the three-arm non-counted dry run, and the final
ratification record. A material change requires a new protocol version and new
run IDs.
