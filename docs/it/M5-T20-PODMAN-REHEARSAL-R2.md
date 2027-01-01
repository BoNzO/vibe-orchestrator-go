# M5 T20 rehearsal infrastrutturale Podman R2 — PASS

Data: 2026-12-27. Stato: **PASS — secondo rehearsal reale autorizzato con una
singola VM completato e VM rimossa in sicurezza.** Nessuna chiamata provider,
probe quota, credenziale, campagna o arm C. Il precedente report
FAILED_INCOMPLETE (`M5-T20-PODMAN-REHEARSAL.md`) resta preservato invariato.

- Podman `6.2.0`; VM `vibe-t20-reh2-1227T064257` (<=30 caratteri, assente prima).
- Report: `~/AIorchestrator/m5-t20-rehearsal-report-20261227T064257Z.json`
  SHA-256 `8a15b402b7d0bd9a818fc70c88364fca34dd5b36e0cccb4a7bf596d69ddfcd41`.
- Percorso operativo condiviso reale `VMLease`/`provision_guest` e wrapper
  subprocess `t20_subprocess.run_external`, coerente con i digest del package R2.
- Verificati realmente: inventario iniziale/assenza nome, capacità, init,
  inspect identità, start, SSH, `podman info`, mount `/fence`, permessi
  storage/runroot `700`, caricamento `opencode.tar`/`golang.tar` con input
  binario, `image exists` e `image inspect` sugli ID congelati
  `sha256:9e252243...` e `sha256:85748d63...`, copia controller chmod 700 e
  SHA-256 host/guest `e319bcbb6997843f624075f7904f1b1ac006f458d74f3d0f529fda94c0f12c39`,
  precondizioni locali, teardown stop/rm exit 0, inventario finale valido con
  VM estranee invariate e nessun processo residuo.
- Nessuna credenziale provider montata; nessuna VM aggiuntiva creata; nessun
  lock R2 consumato; GO R2 resta DRAFT — NOT APPROVED.
