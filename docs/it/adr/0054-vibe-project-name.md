# ADR 0054 — Nome del progetto Vibe

Usa **Vibe** per il prodotto e `vibe` per l'eseguibile e il nome di
destinazione del repository. Il percorso di destinazione del modulo
sull'account attuale è `github.com/BoNzO/vibe`.

L'eseguibile usa già il nome scelto. Il repository remoto si chiama
`vibe-orchestrator-go` e il modulo Go è
`github.com/BoNzO/vibe-boilerplate-go`. Coordina la rinomina del remoto
e la migrazione Go nello stesso rilascio. Un owner con accesso amministrativo
deve verificare disponibilità del nome, redirect, CI, link di rilascio e
consumatori prima di cambiare il percorso di import.

Conserva invariati l'albero Git storico e i suoi percorsi. La migrazione
riguarda l'albero attivo, inclusi import e flag del linker. Compila e
verifica CLI e build di rilascio prima di pubblicare il cambio di nome.
