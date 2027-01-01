# M5 R14 runner continuation amendment

Date: 2026-12-19. Status: owner-authorized operational fix to continue the
active R14 campaign after slot 3 failed before admission. Campaign ID
`m5-measured-r14`, root `~/AIorchestrator/m5-measured-r14/20261219T113615Z`,
code candidate `8c4fde13386d9ba88138e5e599ab5354e3584f5c`, protocol
`60ee7122…39f3bc`, configs `1d21dca3…b53134` / `26ae5c99…58637`, helper
`8b1bbf68…c1049`, binary digests and budgets are unchanged. Slots 1–2 are
preserved completed; slots 3–45 remain pending; no historical evidence or R12
VM is modified. Release remains NO-GO.

## Observed defect and minimal fix

The frozen runner built a Podman VM name of
`vibe-m5r14-20261219T113615Z-s03` (> 30 characters), so `podman machine init`
failed before slot 3 admission and the loop stopped. The old runner
`scripts/m5/run-measured-r14.py` is preserved unchanged. The continuation
runner `scripts/m5/run-measured-r14-continue.py` SHAs:
`361f360fcdeabbfa92a9c2ab8dd2624022a464dd4b79757d208f30951817c7cf` and changes only VM naming to `vibe-m5r14-s<NN>` (15 characters
for slots 1–45), with a Go regression test
`TestR14ContinuationVMNamesFitPodmanLimit`. All preflight, budget, deadline,
isolation, helper and evaluation controls remain the frozen R14 checks. The
continuation resumes the same campaign DB at slot 3; completed slots are
skipped, pending slot 3 is re-prepared cleanly, and the same 10.70 USD campaign
/ 3.21 USD per-run caps continue from observed R14 accounting.

Owner instruction: “Fixa il problema e procediamo con la campagna.” This
amends only the operational runner naming; release remains NO-GO.
