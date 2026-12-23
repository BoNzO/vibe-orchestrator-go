# M5 R58 final C-only 15-slot qualification capacity plan

Date: 2026-12-23 (UTC). Status: prospective capacity plan for final R58
15-slot C-only qualification campaign `m5-measured-r58-qualification`,
covered by R49 standing owner authorization through GO LIVE. R57 P5-only PASS
diagnostic on candidate `8c14a84`; R56 stopped at slot 2 (FAIL preserved); all
earlier roots preserved; release remains **NO-GO** until signed C-only
qualification >=135/150 and all release gates pass.

| Component | Budget |
|---|---:|
| Preflight minimum free | >= `80 GiB` (`85899345920` bytes) |
| Hard slot floor free | >= `48 GiB` (`51539607552` bytes persisted) |
| Retained campaign evidence | <= `31 GiB` |
| One transient C-slot Podman VM | <= `20 GiB` disk, `4 GiB` memory |
| Verifier container | `3072m` memory, 256m exec `/tmp` tmpfs, 768m exec cache tmpfs |
| SQLite/system reserve | >= `10 GiB` |
| Campaign deadline | `12 hours` |

## Domains and preservation

- New root `~/AIorchestrator/m5-measured-r58-qualification/20261223T230000Z`
  with new DB, order copy, logs and fixtures; all prior roots (`r57` down to
  `r12`) are preserved and never reused or modified.
- 15 fresh per-slot fixture roots and transient Podman machines
  `vibe-m5r58-s01` ... `vibe-m5r58-s15` (4096m guest memory), each removed at
  slot end. Historical VM `vibe-m5r12-20261218T172000Z` remains stopped and
  preserved.
- Podman policy permits only stopped default + exact stopped R12; unknown or
  running machines/processes refuse admission.
- Persistent baselines remain at `~/AIorchestrator/m5-baselines-20261220`
  (I170), validated before any provider call. The runner deletes only its own
  transient slot VM and never deletes historical evidence.
- Regenerable go caches and cache-only model artifacts plus old clean clones
  were cleared so host free space is above 80 GiB before the campaign; per-slot
  floor remains 48 GiB.
