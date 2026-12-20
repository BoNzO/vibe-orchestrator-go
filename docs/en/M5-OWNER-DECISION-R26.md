# M5 R26 owner decision — GO for targeted C-only P1/P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-20 after the owner confirmed
explicit GO for the frozen R26 package (`79720b4` code candidate, `540bd2c`
prospective freeze package) for only the two C-only P1/P2 slots, with the
same 1.00 USD campaign/per-run cost caps and token caps
`max_input_tokens=16000000`, `max_output_tokens=393216`. **GO** only for the
targeted R26 C-only two-slot trial `m5-measured-r26`. Release remains
**NO-GO / withheld**; R25/R24/R23 are closed FAIL and preserved (DB `open`,
never resumed); R22 remains closed and preserved; R21/R20/R19 remain
stopped/failed untouched; R18/R17/R16/R15/R12 and all historical evidence
remain preserved; no historical probe/result is reused and no A/B is
authorized.

## Recorded owner decisions

1. **R26 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r26-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r26-s02-p2-r1-c`), campaign `m5-measured-r26`, on code candidate
   `79720b48d1895a709fa80d4762fa62b0a37d7b50` (`79720b4`). No A/B slot; no
   R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe, result or
   root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; deadline
   **2 hours**; unknown/unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R26 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r26:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (preparation observed `86716383232` bytes free, `80.76 GiB`), Podman
   policy only stopped default + exact stopped R12 with no active R12
   processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks both
   slots and is recorded; R25/R24/R23/R22/R21/R20/R19 are not retried.
4. **Gate split and repair:** task-scope verification runs repository
   `go build ./...`, `go vet ./...`, and repository `go test ./...` without
   the run-only public PRD acceptance file; run scope restores the public
   acceptance file and runs `go test ./...` including it. Failed run-scope
   manifests create at most `MaxAttempts` durable repair tasks over the union
   of plan-authorized expected files with the finding in the developer prompt;
   completion remains blocked until fresh run manifest green or repair budget
   exhausted (I177), including through the guest remote loop protocol via the
   typed `loop_checks_failed` class. Failure-focused excerpts remain
   bounded/redacted (I175).
5. **Task-increment review scope:** reviewer R and supervisor X judge only the
   listed task files against task acceptance criteria at their interfaces;
   unchanged callers and later-task wiring outside the task file list are out
   of scope, a concern requiring outside files is not blocking and must not
   choose REWORK, and REWORK is reserved for critical/major in-scope findings
   while minor notes never block APPROVE (I148).
6. **Success boundary:** R26 live pass requires both runs `completed`,
   verification and review successful, `public_checks_passed: true` for both
   slots, no open incident/pending intent/unknown call/reservation, and P1/P2
   public contract satisfaction; the independent protected evaluator remains
   separate and signed. Even a pass triggers only a separately authorized
   C-only 15-slot qualification (P1–P5 x3); release remains NO-GO pending
   >=135/150 signed independent C evaluation, applicable security/recovery
   gates and separate owner release sign-off. A failure leaves R26 preserved
   and does not start A/B or resume R25/R24/R23/R22.
7. **Historical preservation:** R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/
   R12 remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `79720b48d1895a709fa80d4762fa62b0a37d7b50` |
| Freeze package docs commit | `540bd2c` |
| R26 protocol body SHA-256 | `e06f83d69a6cc98e7c3bfd0c145fc297531dc6657810674523c32f85df899cc4` |
| R26 protocol file SHA-256 | `a627cbaf9f662486e500482c0e58e8ceaf7b074c17b0cc7dc90495cc12d4e9df` |
| R26 freeze record SHA-256 | `f9584caef5140bde9756439f2d3da2e68172c4aa22af6a6b6317ced1c32e29ab` |
| R26 capacity plan SHA-256 | `4df11028b1c1ec7fc8883f0e78d1293b5e13818105b8549a720cb0ba0a1f7861` |
| R26 runner SHA-256 | `893bc8c6923239ec3714f2ada41b0fb3b6ee175469f7aee167ee3f9ff4003e88` |
| R26 config renderer SHA-256 | `724d0eaa2c1de118b2102c4546f9142f9730488ef67d9a5a6afa28c8a56673b3` |
| R26 package anti-drift test SHA-256 | `974b9473b8ebfd8c5a92f8af228fcbbd8508b8c14640551ee40772efa3362b0e` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R26 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R26 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R26 arm C configs manifest | `5f17a3652a003a734697ac302e62cc7dcefb769497be4a07ed9f0aca2bafb96e` |
| R26 arm C configs `manifest.sha256` | `fcb1cc1b5cc72d141a31d9e2ce08998936210b4d4478bf51227f1541a84b346a` |
| Host / guest / relay binaries | `bcd1ba08…d1df` / `311e8245…f259` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r26` / `r26-s01-p1-r1-c`, `r26-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r26/20261220T230000Z` |
| R26 preparation evidence | `~/AIorchestrator/m5-freeze-r26/20261220T230000Z/` |

This decision authorizes only the targeted two-slot P1/P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only qualification and owner release sign-off.
