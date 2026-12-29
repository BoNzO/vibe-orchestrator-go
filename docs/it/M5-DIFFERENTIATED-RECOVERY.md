# Politica di recupero differenziata

Stato: implementata offline; non implica campagne live né chiamate al
provider.

`internal/orchestrator/recovery_policy.go` classifica errori tipizzati in
dieci classi di recupero e associa a ciascuna una sola azione circoscritta
con traccia deterministica:

1. schema planner → correzione mirata limitata dello schema;
2. output lungo → retry limitato con output compatto;
3. errore di compilazione → riparazione mirata entro gli expected files;
4. test funzionali falliti → riparazione mirata con prova osservata richiesta;
5. review ambigua → escalation all'owner, nessun replan automatico;
6. task troppo grande → replan controllato con split solo entro il budget
   persistito di replan;
7. violazione di scope → rework mirato entro gli expected files;
8. infrastruttura → retry limitato sullo stesso scope;
9. chiamata provider incerta → stop/quarantena, mai retry o replan;
10. requisiti ambigui → escalation all'owner, nessun replan automatico.

La classificazione usa errori sentinella wrappati, mai analisi di testo
libero. Budget di tentativi o replan esauriti producono escalation senza
aggirarli; il replan per task troppo grande porta vincoli espliciti di split
e preservazione più una traccia.
