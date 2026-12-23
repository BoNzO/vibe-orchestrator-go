# M5 R56 final C-only 15-slot qualification capacity plan

Date: 2026-12-23 (UTC). Status: prospective capacity plan for final R56
15-slot C-only qualification campaign `m5-measured-r56`, covered by R49
standing owner authorization through GO LIVE. R55 P5-only PASS diagnostic;
R54 and earlier diagnostics preserved; release remains **NO-GO** until signed
C-only qualification >=135/150 and all release gates pass.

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

- New root `~/AIorchestrator/m5-measured-r56/20261223T190000Z` with new DB,
  order copy, logs and fixtures; all prior roots (`r55` down to `r12`) are
  preserved and never reused or modified.
- 15 fresh per-slot fixture roots and transient Podman machines
  `vibe-m5r56-s01` ... `vibe-m5r56-s15` (4096m guest memory), each removed at
  slot end. Historical VM `vibe-m5r12-20261218T172000Z` remains stopped and
  preserved.
- Podman policy permits only stopped default + exact stopped R12; unknown or
  running machines/processes refuse admission.
- Persistent baselines remain at `~/AIorchestrator/m5-baselines-20261220`
  (I170), validated before any provider call. The runner deletes only its own
  transient slot VM and never deletes historical evidence.
- Regenerable caches and old clean clones/builds were cleared so host free
  space is above 80 GiB before the campaign; per-slot floor remains 48 GiB.
