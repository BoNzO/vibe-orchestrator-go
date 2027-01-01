# Timeout verifier R12: evidenze e correzione

Ultimo aggiornamento: 2026-12-28

Il comando Podman del check run-scope `p1-go-test` conservato in R12 è iniziato alle 08:40:06.337Z ed è terminato alle 08:50:02.755Z dopo 596,417 s. Il timeout di policy era 600 s; il contesto parent è iniziato prima della copia dello snapshot e del comando container. Il runtime ha restituito `context deadline exceeded`, senza exit status, mettendo l'effetto in quarantena e aprendo `verification_runtime_uncertain`. Il file CID conteneva un ID valido, ma la telemetria originale non ispezionava il container dopo la scadenza. L'evidenza non dimostra fallimento del test, OOM, crash Podman o guasto della VM. Il teardown della VM è riuscito. I check del task P1 erano passati.

`runCheck` registra ora la deadline effettiva più restrittiva fra check e parent. Dopo la quarantena esegue un inspect read-only limitato a tre secondi. La telemetria distingue identità mancante, inspect fallito, running/exited/paused/dead e OOM. Nessuna osservazione chiude l'effetto o produce un manifest di verifica. I test coprono ogni ramo diagnostico, la deadline ereditata e il ledger fail-closed.

Questa modifica non fa passare un check che supera il limite di policy esistente di 600 secondi. Prima di un altro tentativo live a cinque slot occorre misurare `p1-go-test` sul candidato e sul profilo risorse della VM sotto carico rappresentativo, approfondendo le durate vicine al limite. Servono un nuovo package live e una nuova decisione owner. R8–R12 e i loro ledger restano in sola lettura; release NO-GO.


## Misurazione offline p1-go-test R12 e causa radice

Data: 2026-12-28. VM Podman dedicata VMLease (`libkrun`, 2 CPU, 4096 MiB),
immagine verifier congelata `sha256:85748d...`, candidato R12
`3d45304cd29fedc237d3e60b7fb5b9e312571369` più test pubblico P1 protetto,
`/work` e module cache read-only, `/go-cache` tmpfs 1536m freddo per container,
`GOMAXPROCS=2`, `GOFLAGS=-p=2`, nessuna credenziale provider, nessun DB
campagna. Harness: `scripts/m5/t20_r12_verifier_benchmark.py` e
`scripts/m5/t20_r12_verifier_sequence_probe.py`.

Esecuzioni con QoS launchd normale (senza `ProcessType=Background`):

| Misura | Run 1 | Run 2 | Run 3 |
|---|---:|---:|---:|
| Preparazione snapshot (copia/chmod/hash) | 0,609 s | 2,825 s | 0,411 s |
| Latenza avvio container Podman | 5,023 s | 0,287 s | 0,268 s |
| Durata `go test ./...` nel container | 94,065 s | 97,727 s | 129,005 s |
| Totale host con inspect/cleanup | 99,174 s | 99,353 s | 129,911 s |
| CPU di picco (campione podman stats) | 121,04% | 128,19% | 120,69% |
| Memoria di picco | 1203,2 MiB | 1131,5 MiB | 1300,5 MiB |
| Stato finale container | exited 0, no OOM | exited 0, no OOM | exited 0, no OOM |

Tutte e tre le run sono passate con margine peggiore 471,0 s (4,65x) rispetto
ai 600 s. La sonda sequenziale con trasporto produttivo (build/vet/test poi
`p1-go-test` nella stessa VM) ha misurato 64,39 s / 69,33 s / 99,63 s /
106,86 s. Preparazione snapshot e avvio Podman sono sotto 3 e 6 secondi e non
sono la causa del timeout.

Causa radice: `scripts/m5/t20_launcher.py` generava il plist launchd con
`ProcessType=Background`. Launchd applica QoS/I-O throttling background al job
e all'albero runner/guest-controller/VM Podman, rallentando di più volte i
check verifier e l'I/O VM (live R10/R11/R12 `p1-go-test`: 422-596 s; check
task live ~180-478 s contro ~64-129 s offline). La stessa preparazione fixture
con plist Background non ha completato la copia hardlink in oltre cinque
minuti ed è stata interrotta, mentre il plist generato dal launcher corretto
(Standard QoS) ha completato tre run complete. La correzione rimuove
`ProcessType=Background` (QoS Standard predefinita) e aggiunge una regressione
che rifiuta `ProcessType`/`Background` nel plist generato. Timeout 600 s,
quarantena fail-closed, limiti risorse/sicurezza container e tutti gli altri
controlli di policy restano invariati. Verifica dopo la correzione:
`p1-go-test` 94,1-129,0 s (margine peggiore 471 s < 600 s), nessun OOM, nessun
timeout; gate GREEN. Evidenze R8-R12 restano in sola lettura; release ancora
NO-GO finché un nuovo package R13 e un GO live separato non provano P1-P5
end-to-end.


### Verifica offline percorsi verifier P1-P5 dopo la correzione launcher

`scripts/m5/t20_verifier_benchmark.py --source p12345 --variants E`
(baseline pinned, immagine verifier e module cache congelati, timeout 600 s per
check, plist launchd Standard QoS corretto):

| Progetto | build | vet | test | esito |
|---|---:|---:|---:|---|
| P1 | 39,1 s | 43,1 s | 92,2 s | pass |
| P2 | 41,2 s | 48,9 s | 47,8 s | pass |
| P3 | 113,0 s | 106,1 s | 113,9 s | pass |
| P4 | 23,1 s | 27,5 s | 32,7 s | pass |
| P5 | 48,5 s | 52,3 s | 57,0 s | pass |

Il check singolo peggiore è 113,9 s (margine 486,1 s sotto il limite invariato
di 600 s). Tutti i check sono usciti 0 senza timeout o OOM e con teardown VM
verificato. Anche la matrice prompt/rework P1-P5 passa offline.
