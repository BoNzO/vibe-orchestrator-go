# M5 R23 owner decision — GO for targeted C-only P1/P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-20 after the owner confirmed
explicit GO for the frozen R23 package (`e0c863a` code candidate, `7f6ea52`
prospective freeze package) for only the two C-only P1/P2 slots, with public
PRD checks bounded into task/run verification and the hermetic two-domain
settlement + upstream-timeout fail-closed proof complete. **GO** only for the
targeted R23 C-only two-slot trial `m5-measured-r23` under the frozen R23
protocol, freeze, runner, renderer, policy v3, probe v3, persistent baselines,
configs, run order, helper, binaries, evaluator and capacity plan. Release
remains **NO-GO / withheld**; R22 remains closed and preserved (DB `open`, not
resumed); R21/R20/R19 remain stopped/failed untouched (zero slots, zero
campaign spend, no state.db); R18/R17/R16/R15/R12 and all historical evidence
remain preserved; no historical probe/result is reused and no A/B is
authorized.

## Recorded owner decisions

1. **R23 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r23-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r23-s02-p2-r1-c`), campaign `m5-measured-r23`, on code candidate
   `e0c863ab1e35d23906a1d51e6984b2d64a4d27b3` (`e0c863a`). No A/B slot; no
   R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; deadline **2 hours**;
   unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R23 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r23:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id `deepseek-v4.1-flash` / `claude-haiku-5-5`, system
   curl, private key config, one attempt per model, no retry, sanitized
   diagnostics for success/failure including status/code/Cloudflare ray, no
   credentials); positive `usage.opencode.list_cost` with
   `billing_source=go`; live capacity >= 80 GiB (preparation observed
   `84755382272` bytes free, `78.93 GiB`, below threshold; cleanup is required
   before slot 1 without deleting historical evidence), Podman policy only
   stopped default + exact stopped R12 with no active R12 processes, persistent
   baseline/config/order/cap/policy/binary/helper/evaluator verification. Any
   probe or live preflight failure blocks both slots and is recorded; R22/R21/
   R20/R19 are not retried.
4. **Public PRD checks in the C cycle:** P1/P2 public PRD tests are bound in
   task and run scope, visible in the developer message, restored from trusted
   copies in verification; failed findings are bounded/redacted, shown to the
   agent and reviewer gate evidence, force rework on failed task checks, and
   block run completion when the run-scope check fails (I175).
5. **Success boundary:** R23 live pass requires both runs `completed`,
   verification and review successful, `public_checks_passed: true` for both
   slots, no open incident/pending intent/unknown call/reservation, and P1/P2
   public contract satisfaction; the independent protected evaluator remains
   separate and signed. Even a pass triggers only a separately authorized
   C-only 15-slot qualification (P1–P5 x3); release remains NO-GO pending
   >=135/150 signed independent C evaluation, applicable security/recovery
   gates and separate owner release sign-off. A failure leaves R23 preserved
   and does not start A/B or resume R22 as debugger.
6. **Historical preservation:** R22/R21/R20/R19/R18/R17/R16/R15/R12 remain
   untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `e0c863ab1e35d23906a1d51e6984b2d64a4d27b3` |
| Freeze package docs commit | `7f6ea52` (docs/scripts freeze package) |
| R23 protocol body SHA-256 | `6114532e514dff9bd51d34dbf6aa87ce0869339eaf5bde3dccb045adccb813cc` |
| R23 protocol file SHA-256 | `b47eabfb02222d4942ff61bda6e499c61f190eac7882afcc2076ca7d654b712f` |
| R23 freeze record SHA-256 | `9fc57485deadfd059dfd54fc419e59602ae79b45a28e967e5a71d9db3d04c961` |
| R23 capacity plan SHA-256 | `7b08362f99b2a9b1e6d96473c5c82a3b5a27357641b7a2c5a13a0e34abca186a` |
| R23 runner SHA-256 | `611ea019f1602f98c633aefe56ddd48970f32129067d59e1528e21a43dd5ea95` |
| R23 config renderer SHA-256 | `9dfba6b2de31dc4f97823c0252d326da72657e2e50774650c5c8044b260d4c6b` |
| Public controls verifier SHA-256 | `c59419f1363b2144bc8bae89e2fe4a4dbeecf283d0a90621972237e5e5ed623c` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R23 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R23 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R23 arm C configs manifest | `ec55f2c3734a21b925ad41ddfe9c2d8f556cd300cc6c13432edc6d9a8c02427a` |
| R23 arm C configs `manifest.sha256` | `e03b8a51b840850124151970f7cfd352640905a4151ac9b8e5ece3769ea2bc60` |
| Host / guest / relay binaries | `2e31b4f7…ee3d` / `d873e764…a31df` / `eb56514b…6a53` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r23` / `r23-s01-p1-r1-c`, `r23-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r23/20261220T200000Z` |
| R23 preparation evidence | `~/AIorchestrator/m5-freeze-r23/20261220T200000Z/` |

This decision authorizes only the targeted two-slot P1/P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only qualification and owner release sign-off.
