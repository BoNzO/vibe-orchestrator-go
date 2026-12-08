# ADR 0040 — Adozione delle specifiche di affidabilità come input normativo

Stato: accettato (2026-12-08)

## Contesto

Sono state sottoposte quattro proposte tecniche: affidabilità di esecuzione,
matrice guasti/recupero, policy retry/timeout e osservabilità/controlli
operativi. Sono scritte come proposte ([A] target, [P] proposta, [E] evidenza),
non come decisioni accettate, e la loro baseline precede l'accettazione formale
di M2.

## Decisione

1. I quattro documenti sono accettati come **input normativo**, non come
   evidenza. Gli originali sono archiviati in `docs/en/roadmap-inputs/` e non
   sono normativi di per sé.
2. La baseline è il repository attuale: M2 accettata (H.1 PASS §21, F.2 PASS
   §22), invarianti I1–I97, ADR 0037–0039.
3. Le finestre M2 che propongono (ER-W1/W2) sono **chiuse e superate**: non si
   riaprono. Il lavoro residuo confluisce in M3 (ADR 0039) e M4.
4. Ogni comportamento accettato diventa una riga di invariante (I98+) con test
   che fallisce prima, nello stesso commit; ADR e check cambiano insieme. I
   piani di milestone vivono in questo set di ADR e nei documenti M3/M4.
5. Questo ADR autorizza solo la pianificazione. Nessuna implementazione parte
   dal testo archiviato senza il relativo ADR e il test rosso.

## Conseguenze

- Le proposte non possono estendere lo scope in silenzio: ogni voce è mappata su
  un'invariante esistente, differita o rifiutata con motivo.
- Rifiutati qui: riaprire M2; trattare parametri numerici illustrativi come
  default; gate di costo-efficienza prima di un provider reale (ADR 0038);
  qualunque nuovo servizio, broker o ledger autorevole parallelo.

## Mappatura

- Già implementati: ER-01–05, ER-07, FM-01/02/04/05/06/07/13, TM-01/05/06/07,
  parti di accounting budget (ADR 0033) e manifest di verifica.
- Aggiunte M3: FM-10/11/12/13 (integrità di verifica) in `M3-VERIFICATION-INTEGRITY.md`.
- Pacchetti M4: retry classifier (ADR 0041), draining (ADR 0042), manifest di
  delivery (ADR 0043), proiezioni minime, dizionario metriche, identità effetti
  (ADR 0044).
- Differiti a V2: stati `retry_pending`/`parked`, circuit breaker, `/metrics`,
  pannello Attention completo, aggregazioni p50/p95.
