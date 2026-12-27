# M5 T20 diagnostico R2 (sintesi IT)

Stato: package prospettico **non READY / non autorizzato live**; rehearsal
Podman reale incompleto (vedi `M5-T20-PODMAN-REHEARSAL.md`). Il precedente
tentativo `T20 PRE_EXECUTION_VM_PREPARATION_FAILED` e tutte le evidenze/GO/lock
precedenti sono preservati e non riutilizzati.

- Nuovo Campaign ID indipendente: `m5-t20-diagnostic-r2`
- Candidato invariato: `eca7fbbec72b638974c0f60c4083697702679e21`
- Packaging head: `9304140e6f1d951f7a5a15cdd218dcaa2c20090a`
- Package: `~/AIorchestrator/m5-t20-package-r2`
- Package manifest: `cc0ceaac5a5a8dc3dd1701ab7e8c85f168d7423b3fd3277f5f9e6f7d84245d85`
- Protocollo: `a1828fa2eb026def5bff30288f34f3f132dba5a4f81633424991616f6af4b3d0`
- Runner: `03e4a3a02e619b994bfe2ee0e2e0ad931f10419c3ce67bc3e58c7ae73cd0194f`
- Policy: `04fc42239151bd5654c6f5a19d57c4aca0811ab6438327ce112570a32c8470ad`
- VM lifecycle: `e6b7c6df1186d49661a765d8fe1c3462e6389d5904ef32ff48b3642ff4523140`
- Configs manifest: `dbd20546fcddf0eff51f7ef471af1e811ccffd59544c644a9bc6d14cfa7070f9`

Correzioni: VMLease proprietaria, nessun pre-clean distruttivo, inventario
iniziale/finale obbligatorio, rifiuto collisioni/VM preesistenti, nome VM
<=30 caratteri (limite Podman 6.2.0 verificato), input binari immagini in
modalità bytes/binary; test ermetici Podman 6.2.0 completi. Rehearsal reale:
una VM creata/avviata, SSH/podman info/mount `/fence`/permessi 700 verificati,
teardown stop+rm+inventario verificato, VM estranee intatte; caricamento
immagini fallito sul difetto input binario ora corretto, quindi verifica reale
immagini/controller incompleta. Non creata una seconda VM senza autorizzazione.
Offline preflight/validate-only/sintetico GO PASS; 211 invarianti. Serve
autorizzazione owner per un singolo rehearsal reale aggiuntivo e nuovo GO live.
