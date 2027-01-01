# ADR 0051 — Chiusura storica R69 e policy per campagne diagnostiche indipendenti

Stato: **ACCETTATO (2026-12-26)** — decisione owner registrata in
`docs/en/M5-OWNER-DECISION-R69-GOVERNANCE.md` (sintesi IT in
`docs/it/M5-OWNER-DECISION-R69-GOVERNANCE.md`).

R69 resta storica, preservata ed esclusa da qualificazione/score: chiamata
unknown, riserva 0.557056 USD, pending intent, database, journal, log, evidenze
e risultati immutabili; vietati riconciliazione artificiale, costo zero, replay,
riapertura, cancellazione/alterazione, promozione a score. L'esposizione
0.557056 USD è registrata separatamente come esposizione economica storica, non
diventa costo observed e non si azzera. Una futura campagna diagnostica
indipendente richiede GO owner separato e isolamento ADR 0050 dimostrato
(nessun writer storico attivo, nessun effetto incerto condiviso, nuovo campaign
ID, database/journal operativi indipendenti, nuovi execution ID, fixture/VM
indipendenti, budget separato, nessun riuso richieste/autorizzazioni, nessun
bypass quarantene globali, accounting conservativo, nessuna promozione
diagnostica a score). Un nuovo database da solo non è prova: se mancano
condizioni resta il blocco con requisito mancante nominato. L'unknown R69 blocca
per sempre la qualificazione di R69 ma non una futura campagna indipendente con
isolamento dimostrato. Nessuna garanzia fail-closed o idoneità release cambia.
