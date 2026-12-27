# M5 T20 rehearsal infrastrutturale Podman — 2026-12-27

Stato: **FAILED_INCOMPLETE — una VM reale creata e teardown sicuro; serve nuova
autorizzazione per una VM reale prima della readiness.** Nessuna chiamata
provider, probe quota, credenziale, campagna o esecuzione arm C.

- Podman `6.2.0`; VM reale `vibe-m5t20-reh-1227T054658`.
- Report: `~/AIorchestrator/m5-t20-rehearsal-report-20261227T054658Z.json`
  SHA-256 `a6c7b05b999aa223a9bd74b74bb718f997b4750e4c4c70e8df8047f111777928`.
- Podman rifiuta nomi macchina oltre 30 caratteri (verificato realmente); i
  tentativi preliminari sono stati rifiutati prima della creazione VM. `VMLease`
  ora rifiuta fail-closed nomi fuori 1..30 e il rehearsal usa un nome corto.
- La VM reale è stata creata, identità-verificata, avviata; SSH e `podman info`
  OK; mount `/fence` visibile; directory storage/runroot create con permessi 700.
- Il caricamento immagini è fallito per `'_io.BufferedReader' object has no
  attribute 'encode'`: input binario passato con text mode al wrapper subprocess.
  Corretto nel codice condiviso di provisioning (lettura bytes + modalità binaria)
  e coperto da test ermetico.
- Teardown verificato: stop -> rm -> inventario finale valido senza VM; VM
  preesistenti estranee invariate; nessun processo residuo; nessuna credenziale
  provider montata.
- Non raggiunti: verifica reale digest immagini, copia/digest controller,
  precondizioni locali complete del rehearsal. Non è stata creata una seconda VM
  reale senza nuova autorizzazione owner.
- Il package R2 è prospettico e non autorizzato live; serve un rehearsal reale
  singolo completato e un nuovo GO owner esplicito.
