# M5 R29 owner decision — GO for targeted C-only P1/P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-21 after the owner confirmed
explicit GO for the frozen R29 package (`42c4c2f` code candidate, `3cf1812`
prospective freeze package) for only the two C-only P1/P2 slots, with the
same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`, and token
caps `max_input_tokens=16000000`, `max_output_tokens=393216`. **GO** only for
the targeted R29 C-only two-slot trial `m5-measured-r29`. Release remains
**NO-GO / withheld**; R28/R27/R26/R25/R24/R23 are closed and preserved (R27
unrun after NO-GO; R28/R26/R25/R24/R23 DB `open`, never resumed); R22 remains
closed and preserved; R21/R20/R19 remain stopped/failed untouched; R18/R17/
R16/R15/R12 and all historical evidence remain preserved; no historical
probe/result is reused and no A/B is authorized.

## Recorded owner decisions

1. **R29 GO:** authorize exactly two consecutive arm C slots on fresh fixtures
   and fresh per-slot VMs: slot 1 `P1-R1-C` (`r29-s01-p1-r1-c`) and slot 2
   `P2-R1-C` (`r29-s02-p2-r1-c`), campaign `m5-measured-r29`, on code candidate
   `42c4c2f1d2a6c7e3778fb56e9fface45f4484124` (`42c4c2f`). No A/B slot; no
   R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/R17/R16/R15/R12 fixture, probe,
   result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   remains frozen per `M5-RATIFICATION`; deadline **2 hours**; unknown/
   unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R29 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r29:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB (preparation observed `86772297728` bytes free, `80.81 GiB`, with
   regenerable Go caches cleared), Podman policy only stopped default + exact
   stopped R12 with no active R12 processes, persistent baseline/config/order/
   cap/policy/binary/helper/evaluator verification. Any probe or live preflight
   failure blocks both slots and is recorded; R28/R27/R26/R25/R24/R23/R22/R21/
   R20/R19 are not retried.
4. **Concrete repair changes being live-verified:** repair task IDs are
   namespaced by run (`run-repair-<runID>-<n>`) so runs sharing a campaign
   database never collide on `tasks.id`; repair task descriptions and
   reviewer R/supervisor X prompts state that run-only protected public test
   files are intentionally absent from the task snapshot, must not be edited,
   are re-run by the host after approval, and never justify BLOCKED or REWORK
   solely because a finding names an unavailable protected test (I148/I177).
5. **Gate split and repair:** task-scope verification runs repository
   `go build ./...`, `go vet ./...`, and repository `go test ./...` without
   the run-only public PRD acceptance file; run scope restores the public
   acceptance file and runs `go test ./...` including it. Failed run-scope
   manifests create at most `MaxAttempts` durable repair tasks over the union
   of plan-authorized expected files with the finding in the developer prompt;
   completion remains blocked until fresh run manifest green or repair budget
   exhausted (I177), including through the guest remote loop protocol via the
   typed `loop_checks_failed` class. Failure-focused excerpts remain
   bounded/redacted (I175). Developer prompts carry mapped PRD constraints and
   bounded review/gate feedback (I179); planner prompts require canonical
   expected-file paths (I178).
6. **Task-increment review scope:** reviewer R and supervisor X judge only the
   listed task files against task acceptance criteria at their interfaces;
   unchanged callers and later-task wiring outside the task file list are out
   of scope, a concern requiring outside files is not blocking and must not
   choose REWORK, and REWORK is reserved for critical/major in-scope findings
   while minor notes never block APPROVE (I148).
7. **Success boundary:** R29 live pass requires both runs `completed`,
   verification and review successful, `public_checks_passed: true` for both
   slots, no open incident/pending intent/unknown call/reservation, and P1/P2
   public contract satisfaction; the independent protected evaluator remains
   separate and signed. Even a pass triggers only a separately authorized
   C-only 15-slot qualification (P1–P5 x3); release remains NO-GO pending
   >=135/150 signed independent C evaluation, applicable security/recovery
   gates and separate owner release sign-off. A failure leaves R29 preserved
   and does not start A/B or resume R28/R27/R26/R25/R24/R23/R22.
8. **Historical preservation:** R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/R18/
   R17/R16/R15/R12 remain untouched; R12 VM remains stopped and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `42c4c2f1d2a6c7e3778fb56e9fface45f4484124` |
| Freeze package docs commit | `3cf1812` |
| R29 protocol body SHA-256 | `3534fa3af3ae4381b6b92e4a5647343332fea5675afac8b5587d87a5a34f327f` |
| R29 protocol file SHA-256 | `ddf16caa0e786afc1c70d8c4780efb318d88b70ad616dc031d42ba5433921200` |
| R29 freeze record SHA-256 | `4bf4a58386376df42f90a3b99cd22815677326b85d62ae27369b77b0ac57663f` |
| R29 capacity plan SHA-256 | `15a9c9983c46cb985113724b461bc45d0fec1d9b20404a049448f80b8de5a118` |
| R29 runner SHA-256 | `d85cf27ea3e79c69c4d2d32abd67ad891dc5453fffc408707eaa39ee04af312d` |
| R29 config renderer SHA-256 | `14f8f1ec65fd17a4cdba694e36c7eb579e4d13ea6024cc305ea6e14ac638b5ce` |
| R29 package anti-drift test SHA-256 | `a70f47897f0ec34739a94ec16e10611f7354e641fb5216b85e9fa51784e6fcc4` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R29 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R29 run order SHA-256 | `46e18b310d0197248d07fd6f6b05bbdf95bb0eb4fbc568a2800140162686f407` |
| R29 arm C configs manifest | `6a45870071dba9125cc9da90dfcc077f937fe4a1f3a253ff648cdd1c5a61808d` |
| R29 arm C configs `manifest.sha256` | `dc14ed9140401a3abb419af6650d18fe19f885aab185b11e7bbf2e880642ef80` |
| Host / guest / relay binaries | `40b95f06…e6d2` / `1d1057e9…4053` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run IDs | `m5-measured-r29` / `r29-s01-p1-r1-c`, `r29-s02-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r29/20261221T110000Z` |
| R29 preparation evidence | `~/AIorchestrator/m5-freeze-r29/20261221T110000Z/` |

This decision authorizes only the targeted two-slot P1/P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only qualification and owner release sign-off.
