# M5 T20 diagnostico R2 (sintesi IT)

Stato: package prospettico **offline verificato e rehearsal Podman reale R2
PASS; non autorizzato live** (vedi `M5-T20-PODMAN-REHEARSAL-R2.md`). Il precedente
tentativo `T20 PRE_EXECUTION_VM_PREPARATION_FAILED` e tutte le evidenze/GO/lock
precedenti sono preservati e non riutilizzati.

- Nuovo Campaign ID indipendente: `m5-t20-diagnostic-r2`
- Candidato invariato: `eca7fbbec72b638974c0f60c4083697702679e21`
- Packaging head: `9d78792db358629dbd9b9ac461ae96a3f6158c79`
- Package: `~/AIorchestrator/m5-t20-package-r2`
- Package manifest: `f322d56a61ef693f197668cf6819d1202f0d8db2b3f7d14b98af899138b753e6`
- Protocollo: `015661e37792cb34425793a4011407aebb72e7127654bbeb33f29975dbe0514d`
- Runner: `b19142f59a0274ad13d6607ed2fb520aaefe32a0c03517ebca5b0db69c4a7f45`
- Policy: `04fc42239151bd5654c6f5a19d57c4aca0811ab6438327ce112570a32c8470ad`
- VM lifecycle: `d3ba5dcbac93347cbdff6ad9b5607069a8b6c3586ae78b76822d9aa8ad40f2c5`
- Subprocess: `00993beb331efabb36260621743b580a853b316ea9ac973ce20cde1a3d29dc48`
- Configs manifest: `dbd20546fcddf0eff51f7ef471af1e811ccffd59544c644a9bc6d14cfa7070f9`

Correzioni: VMLease proprietaria, nessun pre-clean distruttivo, inventario
iniziale/finale obbligatorio, rifiuto collisioni/VM preesistenti, nome VM
<=30 caratteri (limite Podman 6.2.0 verificato), input binari immagini in
modalità bytes/binary; test ermetici Podman 6.2.0 completi. Rehearsal reale secondo autorizzato: PASS su VM `vibe-t20-reh2-1227T064257`,
caricamento entrambe immagini e verifica Id/digest, controller copiato e
SHA-256 verificato, mount/permessi/precondizioni locali verificati, teardown e
inventario finale verificati, VM estranee intatte, nessun processo residuo,
nessuna credenziale/provider. La VM del primo rehearsal FAILED_INCOMPLETE e il
suo report restano preservati. Offline preflight/validate-only/sintetico GO
PASS; 212 invarianti. GO R2 resta DRAFT — NOT APPROVED: serve nuovo GO owner
esplicito per l'esecuzione live.
