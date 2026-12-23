# M5 R56 final C-only 15-slot qualification result — stopped after slot 2

Date: 2026-12-23 (UTC). Status: **R56 FAIL / stopped closed**. The 15-slot
qualification on candidate `20c31c2` started cleanly: slot 1 P1 completed
end-to-end (`r56-s01-p1-r1-c`, 102 observed calls, 0 unknown, 0.129973 USD,
trusted-verification manifest `c9410dd3…91c7`, delivery manifest
`b6dcc560…b590`, teardown ok). Slot 2 P2 (`r56-s02-p2-r1-c`) planned and
auto-approved two tasks, then the DeepSeek worker emitted two unavailable
`bash` tool calls in its first provider response; OpenCode's
`doom_loop=deny` rule turned the repeat into a fatal `UnknownError` exit 1
while the upstream stream was open, which cancelled the provider request and
left one unknown call/reservation (`0.108134 USD`), one open
`launch_uncertain` incident and one pending intent; policy stopped the
campaign and left slots 3–15 pending. **Release remains NO-GO.** R56 is
preserved (DB `open`) and is never resumed or reused; all historical roots
remain intact.

## Recorded campaign

- Campaign `m5-measured-r56`, root
  `~/AIorchestrator/m5-measured-r56/20261223T190000Z`, frozen code
  `20c31c21230977556cca2c23a5fc52b963f6d0dc`, freeze `7746ebf`; probe v3 ok
  both models; live preflight PASS; 15-slot order digest `3349f88b…1027`.
- Accounting: **110 calls: 109 observed, 1 unknown**; observed cost
  **0.143438 USD**, reserved **0.108134 USD**, provenance `unknown`; input
  tokens 3420615, output tokens 118930; campaign deadline preserved; all VMs
  torn down (`vibe-m5r56-s02` removed, historical R12 VM untouched).
- Slot 1 `r56-s01-p1-r1-c` `completed`: 2 plan tasks plus 1 run-repair task
  approved; task 1 unknown attempt then succeeded, task 2 and repair approved;
  run-scope `p1-go-test` passed, zero unknown/incidents/pending, teardown ok.
- Slot 2 `r56-s02-p2-r1-c` `failed`: plan `plan_jb13ys6ybvs5x0q4p3gg` approved
  (2 tasks); task 1 attempt 1 remained `running`; 8 calls (7 observed, 1
  unknown), 0.013465 USD observed + 0.108134 USD reserved; open incident
  `launch_uncertain` on `intent_vvxgmcyq42ttypvkes5g`; pending intent same;
  policy `stop` reason: unknown cost, open incident, unsettled intent,
  `offline launcher: attach failed`. Slots 3–15 pending, never started.

## Root cause and fix

The worker sandbox exposes only file tools (`edit/glob/grep/read/todowrite/
write`); `bash` is denied, but the developer prompt still said "your shell is
restricted to read-only git commands", so DeepSeek tried `bash` twice in one
turn. With `doom_loop: deny`, the repeated unavailable tool call became a
fatal OpenCode `UnknownError` (exit 1) before the provider stream finished,
cancelling the gateway request and leaving an unknown call that fail-closed
policy cannot settle or campaign-resume.

Fixed structurally in `8c14a84` (gate GREEN, coverage 80.0%, 187 invariants):

1. The offline developer prompt now states explicitly that there is no shell
   or bash tool, forbids calling bash/command runners, limits inspection and
   edits to read/grep/glob/edit/write, tells the model never to retry an
   unavailable or rejected tool, and frames verification commands as context
   rather than actions (I193; `TestOfflineDeveloperPromptForbidsUnavailableShellTools`).
2. The worker config keeps `bash`/`webfetch`/`task`/`skill` denied and
   `external_directory` denied, but sets `doom_loop: allow` so repeated
   invalid/unavailable tool calls remain normal tool errors recoverable within
   existing request/cost/time caps instead of a fatal exit that cancels an
   in-flight provider stream (I171; `TestM2WorkerConfigExplicitlyDeniesPermissionAsks`).

R56 remains FAIL and preserved. R57 repeats the P5-only gate on the new frozen
candidate `8c14a84` before any new qualification campaign.
