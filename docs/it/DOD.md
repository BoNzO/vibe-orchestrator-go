# Definition of Done

Un task è fatto quando valgono TUTTE queste condizioni:

1. `make check` è verde su un checkout pulito (format, build, vet, test,
   contract docs; lint e scan locali opzionali). La CI esegue il linter
   con versione fissata e gli scan di sicurezza.
2. Le nuove funzionalità hanno test automatici, incluso almeno un test di
   regressione per ogni bug corretto.
3. I docs toccati sono aggiornati: `README.md` (con data di
   “Ultimo aggiornamento”), `docs/en|it`, campi `description` dei comandi.
4. Un Conventional Commit per cambio logico; niente file non correlati
   nello stage.
5. Niente `TODO`/`FIXME` lasciati indietro, salvo issue tracciata con link.
6. Nessuna regressione di performance oltre il rumore (`make bench`
   prima/dopo sui cambi sospetti).
