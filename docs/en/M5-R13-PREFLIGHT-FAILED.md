# M5 R13 measurement attempt — closed at preflight (zero slots)

Status: closed/blocked at preflight on 2026-12-19. No measured slot started and
**no campaign `state.db` was created**. The owner GO recorded in
[M5-OWNER-DECISION-R13](M5-OWNER-DECISION-R13.md) (`85c2847`) remains a
historical decision for R13; R13 is not reused or resumed. Release remains
**NO-GO / withheld**.

## What ran under the R13 GO

- Non-counted USD metering probe after GO: **PASS** for
  `opencode-go/deepseek-v4.1-flash` (`cost=0`, `list_cost=1.005e-05`,
  `billing_source=go`) and `opencode-go/claude-haiku-5-5` (`cost=0`,
  `list_cost=3.6e-06`, `billing_source=go`); evidence under
  `~/AIorchestrator/m5-measured-r13/20261219T001222Z/probe/`.
- Live disk preflight: PASS at initial check; after retention cleanup free
  space was ~118 GiB (>= 80 GiB).
- VM R12 was verified to have 0 running containers and no host runner
  process; only `podman machine stop vibe-m5r12-20261218T172000Z` was executed
  under separate owner authorization. Disk/config/containers/evidence were
  preserved; pre/post state is in
  `~/AIorchestrator/m5-measured-r13/20261219T001222Z/r12-vm-stop-record.txt`.

## Preflight failure before slot 1

`~/AIorchestrator/m5-measured-r13/20261219T001222Z/preflight-after-stop.txt`
records both failures:

1. **Missing frozen helper**: `m5-init-authority` with frozen SHA-256
   `b1e72cf14fedbd454e6d56b751d5af9b77b9978a733faa2208e10e09346347cd` was
   absent. The Group 1 compact-retention cleanup removed
   `m5-measured-r12/.../bin` including that unique helper copy; this was a
   cleanup error recorded in [M5-RETENTION-REGISTER](M5-RETENTION-REGISTER.md).
   A read-only search found no exact copy; only `m5-init-authority.old`
   (different SHA `b92f47d3…`) exists and was not used as the frozen helper.
2. **Frozen runner machine inventory too strict for the preserved R12 VM**:
   after stopping R12, the runner still refused because the inventory listed
   the stopped historical machine `vibe-m5r12-20261218T172000Z`.

No `state.db`, order file, campaign slot or provider call for a measured slot
was created. The R13 attempt directory retains only probe evidence and the
preflight failure/stop records.

## Resolution path (prospective R14)

A new prospective package [M5-PROTOCOL-R14](M5-PROTOCOL-R14.md) /
[M5-FREEZE-R14](M5-FREEZE-R14.md) uses a rebuilt helper from
`cmd/m5-init-authority/main.go` stored in protected
`~/AIorchestrator/m5-freeze-inputs/` and a preflight policy that permits only
the exact stopped historical R12 VM plus stopped `podman-machine-default`,
while refusing unknown/running machines and active R12 processes. New package
requires new owner GO and a fresh non-counted probe after that GO.
