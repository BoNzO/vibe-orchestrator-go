# Definition of Done

Un task è fatto quando valgono TUTTE queste condizioni:

1. `make check` è verde su un checkout pulito. È obbligatorio e
   completo: format, build, vet, golangci-lint, staticcheck, deadcode,
   contratto docs, dashboard UI, test `-race`, ratchet di copertura,
   gitleaks e govulncheck. Uno strumento mancante è un gate rosso
   (`make tools` installa le versioni pinnate); la CI esegue lo stesso
   script. Niente viene saltato.
2. Le nuove funzionalità hanno test automatici, incluso almeno un test di
   regressione per ogni bug corretto.
3. I docs toccati sono aggiornati: `README.md` (con data di
   “Ultimo aggiornamento”), `docs/en|it`, campi `description` dei comandi.
4. Un Conventional Commit per cambio logico; niente file non correlati
   nello stage.
5. Niente `TODO`/`FIXME` lasciati indietro, salvo issue tracciata con link.
6. Nessuna regressione di performance oltre il rumore (`make bench`
   prima/dopo sui cambi sospetti).
7. Il contratto di qualità regge: ogni invariante toccato è ancora fissato
   da un test verde (`docs/it/INVARIANTS.md`), la soglia di copertura non
   è stata abbassata (`.quality/coverage-floor`) e ogni nuovo tradeoff è
   scritto in `docs/it/ACCEPTED-RISKS.md`.
