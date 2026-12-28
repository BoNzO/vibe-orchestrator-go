# Timeout verifier R12: evidenze e correzione

Ultimo aggiornamento: 2026-12-28

Il comando Podman del check run-scope `p1-go-test` conservato in R12 è iniziato alle 08:40:06.337Z ed è terminato alle 08:50:02.755Z dopo 596,417 s. Il timeout di policy era 600 s; il contesto parent è iniziato prima della copia dello snapshot e del comando container. Il runtime ha restituito `context deadline exceeded`, senza exit status, mettendo l'effetto in quarantena e aprendo `verification_runtime_uncertain`. Il file CID conteneva un ID valido, ma la telemetria originale non ispezionava il container dopo la scadenza. L'evidenza non dimostra fallimento del test, OOM, crash Podman o guasto della VM. Il teardown della VM è riuscito. I check del task P1 erano passati.

`runCheck` registra ora la deadline effettiva più restrittiva fra check e parent. Dopo la quarantena esegue un inspect read-only limitato a tre secondi. La telemetria distingue identità mancante, inspect fallito, running/exited/paused/dead e OOM. Nessuna osservazione chiude l'effetto o produce un manifest di verifica. I test coprono ogni ramo diagnostico, la deadline ereditata e il ledger fail-closed.

Questa modifica non fa passare un check che supera il limite di policy esistente di 600 secondi. Prima di un altro tentativo live a cinque slot occorre misurare `p1-go-test` sul candidato e sul profilo risorse della VM sotto carico rappresentativo, approfondendo le durate vicine al limite. Servono un nuovo package live e una nuova decisione owner. R8–R12 e i loro ledger restano in sola lettura; release NO-GO.
