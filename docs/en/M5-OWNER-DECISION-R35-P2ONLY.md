# M5 R35 P2-only owner decision — GO for targeted C-only P2 quality and reliable completion

Status: final owner decision recorded on 2026-12-21 after the owner confirmed
explicit GO for the frozen R35 P2-only package (`29f70a2` code candidate,
`5ee0e9d` prospective freeze package) for only the single C-only P2 slot, with
the same 1.00 USD campaign/per-run cost caps, frozen `max_attempts=2`, and
token caps `max_input_tokens=16000000`, `max_output_tokens=393216`. **GO** only
for the targeted R35 P2-only trial `m5-measured-r35` / `r35-s01-p2-r1-c`.
Release remains **NO-GO / withheld**; R34 was never run (NO-GO) and remains
unrun; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22 are closed and
preserved (DB `open`, never resumed; R27 unrun after NO-GO); R21/R20/R19 remain
stopped/failed untouched; R18/R17/R16/R15/R12 and all historical evidence
remain preserved; no historical probe/result is reused and no A/B is
authorized. P1 live results remain diagnostic only and are not transferable to
the final C-only 15-slot qualification.

## Recorded owner decisions

1. **R35 P2-only GO:** authorize exactly one arm C slot on fresh fixture and
   fresh per-slot VM: slot 1 `P2-R1-C` (`r35-s01-p2-r1-c`), campaign
   `m5-measured-r35`, on code candidate
   `29f70a24b85999f5bbceea0dd27f294032523880` (`29f70a2`). No P1 slot; no A/B
   slot; no R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/R20/R19/
   R18/R17/R16/R15/R12 fixture, probe, result or root reused.
2. **Provider spend authorized:** campaign ceiling **1.00 USD** and per-run
   ceiling **1.00 USD**; static arm C provider budget remains `100` requests /
   `3.21 USD` and does not increase the effective cap; run token caps
   `max_input_tokens=16000000`, `max_output_tokens=393216`; `max_attempts=2`
   remains frozen per `M5-RATIFICATION`; deadline **2 hours**; unknown/
   unverifiable cost fails closed.
3. **Mandatory post-GO pre-slot gates:** fresh R35 non-counted probe for both
   `opencode-go/deepseek-v4.1-flash` and `opencode-go/claude-haiku-5-5`
   through `scripts/m5/usd_probe_v3.py` (own identity
   `probe:m5-measured-r35:<model>`, gateway-derived `x-opencode-session`,
   bare API body model id, system curl, private key config, one attempt per
   model, no retry, sanitized diagnostics for success/failure including
   status/code/Cloudflare ray, no credentials); positive
   `usage.opencode.list_cost` with `billing_source=go`; live capacity >= 80
   GiB, Podman policy only stopped default + exact stopped R12 with no active
   R12 processes, persistent baseline/config/order/cap/policy/binary/helper/
   evaluator verification. Any probe or live preflight failure blocks the slot
   and is recorded; R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22/R21/
   R20/R19 are not retried.
4. **Concrete change being live-verified:** `29f70a2` stops and removes the
   per-intent relay when a read-only launcher fails deterministically after
   its agent container is confirmed exited/inactive, preventing a leftover
   `io.vibe.managed=relay` container from poisoning the next execution
   preflight inventory in the same slot (I183). Inherited fixes remain
   live-revalidated together: reverted over-constrained planner paragraph
   (I180), bounded one-time planner retry (I182), clean guest REPLAN stop
   (I181), reviewer REPLAN boundary (I148), per-model 2 MiB token-priced /
   1 MiB character-priced response ceiling (I162), run-namespaced repair
   tasks/absent-protected-test semantics (I148/I177), mapped PRD constraints
   and bounded review/gate feedback (I179), remote checks-failed repair trigger
   (I177), run-only public test paths (I177), failure-focused excerpts (I175),
   task-increment reviewer scope/minor notes (I148).
5. **Gate split and repair:** task-scope verification runs repository
   `go build ./...`, `go vet ./...`, and repository `go test ./...` without
   the run-only public PRD acceptance file; run scope restores the public
   acceptance file and runs `go test ./...` including it. Failed run-scope
   manifests create at most `MaxAttempts` durable repair tasks over the union
   of plan-authorized expected files with the finding in the developer prompt;
   completion remains blocked until fresh run manifest green or repair budget
   exhausted (I177); repair task IDs are run-namespaced.
6. **Task-increment review scope:** reviewer R and supervisor X judge only the
   listed task files against task acceptance criteria at their interfaces;
   unchanged callers and later-task wiring outside the task file list are out
   of scope, a concern requiring outside files is not blocking and must not
   choose REWORK, and REWORK is reserved for critical/major in-scope findings
   while minor notes never block APPROVE (I148).
7. **Success boundary:** R35 P2 pass requires the run `completed`,
   verification and review successful, `public_checks_passed: true`, no open
   incident/pending intent/unknown call/reservation, and P2 public contract
   satisfaction; the independent protected evaluator remains separate and
   signed. Per owner direction, if P2 passes, proceed with P3–P5 (each under a
   new frozen package and explicit owner GO). P1 live results from R29/R30/
   R31/R32/R33 remain diagnostic only and return in the final C-only 15-slot
   qualification (P1–P5 x3) with signed independent evaluation on the
   definitive candidate. Release remains NO-GO pending >=135/150 signed
   independent C evaluation, applicable security/recovery gates and separate
   owner release sign-off. A failure leaves R35 preserved and does not start
   A/B or resume R34/R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/R22.
8. **Historical preservation:** R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23/
   R22/R21/R20/R19/R18/R17/R16/R15/R12 remain untouched; R12 VM remains stopped
   and preserved.

## Approved artifacts

| Artifact | Value |
|---|---|
| Measured code candidate commit | `29f70a24b85999f5bbceea0dd27f294032523880` |
| Freeze package docs commit | `5ee0e9d` |
| R35 P2-only protocol body SHA-256 | `0f4d2f26e1ca56311c84dbdc19c94d09b4276f2e6f964495d6e4ff71f8a5597a` |
| R35 P2-only protocol file SHA-256 | `f897fc0094d996b231dc7a563cad824bae7dff78fa11cde6e9f269359080e38d` |
| R35 P2-only freeze record SHA-256 | `c0db286d045c6cb742786e12d80f5ada236674e448ec612e839c2f06f4068b33` |
| R35 P2-only capacity plan SHA-256 | `ccf4a35e8268e93782e77192f37bc295c3d3b97dfe2f6b9536113824cb60e341` |
| R35 P2-only runner SHA-256 | `ba6c177027622c361d9b8a8162142b92596842de97c7ce2e270c4ed0c1efcd9b` |
| R35 P2-only config renderer SHA-256 | `914cecb8b5afd7f59b8eb4964f8c87577026789557c0d36f8b01dd8968e6c8ea` |
| R35 P2-only package anti-drift test SHA-256 | `b304267a708339966cfb3f0f0d658b4212740e9e27910b15936accf80427c5a9` |
| Probe v3 client SHA-256 | `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` |
| R35 policy v3 SHA-256 | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` |
| R35 P2-only run order SHA-256 | `1b41e197874559f396aa46556fb143ecd0c018910d6e01d1e640348cb5c591e9` |
| R35 P2-only arm C configs manifest | `14fe9c59899764af1dfad134faf9cc7ec7b6ebbd0656fa53a67f61330e59accf` |
| R35 P2-only arm C configs `manifest.sha256` | `185a258ba9272eb9ef3aacf56a25b51e8bc25f2d941bc4284c17addbd997d3d7` |
| Host / guest / relay binaries | `9e726760…c9fb` / `7f022bce…d52c` / `70f39924…9bf6` |
| Protected helper | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` |
| Evaluator manifest | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
| Campaign / run ID | `m5-measured-r35` / `r35-s01-p2-r1-c` |
| Caps / deadline | `1.00 USD` campaign; `1.00 USD` per-run; `max_attempts=2`; token caps `16000000`/`393216`; 2-hour deadline |
| Evidence root | `~/AIorchestrator/m5-measured-r35/20261221T200000Z` |
| R35 preparation evidence | `~/AIorchestrator/m5-freeze-r35-p2only/20261221T200000Z/` |

This decision authorizes only the targeted single-slot P2 C-only trial; release
remains NO-GO and the functional threshold still requires a later separate
C-only 15-slot qualification and owner release sign-off.
