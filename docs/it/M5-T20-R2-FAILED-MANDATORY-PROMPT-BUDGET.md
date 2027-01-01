# M5 T20 R2 — FAILED_MANDATORY_PROMPT_BUDGET (chiuso, preservato)

Data: 2026-12-27. Classificazione: **T20_R2_FAILED_MANDATORY_PROMPT_BUDGET**.
Stato: **CHIUSO — NESSUNA RIPRESA, NESSUN RIUTILIZZO.**

## Evidenza preservata

- Campaign ID: `m5-t20-diagnostic-r2` (mai ripresa o riutilizzata).
- Root/DB/journal: `~/AIorchestrator/m5-t20-diagnostic-r2-20261227T070406Z`
  (evidenza storica in sola lettura; DB preservato non modificato).
- Log run: `~/AIorchestrator/m5-t20-diagnostic-r2-run-20261227T070406Z.log`.
- Evidence manifest SHA-256: `5b2df5df1ba3c5bc47bd95550bafeeeace070fdb1bc8e809a069d1a723d397d8`.
- Package: `~/AIorchestrator/m5-t20-package-r2` (preservato invariato).
- Lock/GO draft: `~/AIorchestrator/m5-t20-diagnostic-r2-attempt.lock`,
  `docs/en/M5-OWNER-DECISION-T20-R2-GO.md` (DRAFT — NOT APPROVED).

## Fallimento osservato

Slot 1 (P1) ha completato il planner (piano v1, 23 chiamate
observed/measured, 0,03195749 USD, zero unknown/expected, zero incidenti o
intent pending). Il lancio developer è poi fallito prima di qualsiasi
chiamata worker con:

`phaseb: guest authority session wrapper failed; inner cause: exit status 1: orchestrator: offline recipe: recipe: mandatory prompt exceeds context budget`

L'orchestratore aveva chiamato `BeginTaskAttempt` prima di costruire/validare
il prompt developer, lasciando task `rdDIwLXMwMS1wMS1yMS1j.v1.tVC0wMQ` e
attempt `att_jpy3f3gkna0t49x948vg` in `running` senza manifest/review/delivery.
Gli slot 2–5 sono rimasti pending; teardown VM verificato. DB/root storici non
vengono modificati da questo record né dalla preparazione R3.

## Causa e correzione prospettica

Il messaggio progetto P1 R2 è di 2545 byte UTF-8, il budget ricetta era 6000
mentre le istruzioni globali developer duplicavano regole specifiche di stack,
e la composizione falliva solo dopo l'avvio attempt. R3 introduce
prospetticamente misura esplicita in byte UTF-8 con telemetria Unicode/token,
composizione per sezioni con deduplicazione significance-aware ed errori
strutturati di overflow, regole globali developer ristrette a sole regole
trasversali con regole stack spostate nelle ricette versionate, report
deterministico P1–P5/generico e budget motivati, validazione fattibilità
prompt dei piani e validazione prompt prima di `BeginTaskAttempt`, così i
fallimenti deterministici pre-lancio non lasciano task/attempt running né
effetti di esecuzione. L'evidenza R2 resta solo storica.
