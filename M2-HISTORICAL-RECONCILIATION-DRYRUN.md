# Historical reconciliation dry-run (copy-only)

Status: **copy consistency PASS; reconciliation NOT DEMONSTRATED; journals remain unresolved.**

Source originals were copied read-only with metadata. No original was opened by SQLite, checkpointed, repaired, reset or modified. No credentials were read and no provider call was made.

| Journal | Original SHA-256 | Copy SHA-256 | Match | Sidecars |
|---|---|---|---|---|
| `m2-real-20261201-084517/state.db` | `c93698483c16dd8b…` | same | PASS | none observed |
| `m2-real2-20261201-101914/state.db` | `41b0364ce8b22c15…` | same | PASS | none observed |
| `m2-real3-20261201-104124/state.db` | `85dad39f4b056eaf…` | same | PASS | none observed |

Evidence: `m2-residual-evidence-20261202/historical-copy/`.

Boundaries:

- runtime fencing, quiescence evidence, effect preservation, uncertain provider request, observed accounting and actual settlement are separate properties;
- VM termination cannot retroactively establish provider usage/cost;
- no historical incident was cleared, no admission reopened, no continuity entry changed;
- no accounting value was invented;
- since settlement is not provable from these copies, the three journals remain **unresolved**.
