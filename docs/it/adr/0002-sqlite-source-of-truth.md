# ADR 0002 — SQLite come fonte di verità

**Stato:** accettato · **Data:** 2026-11-19

## Contesto

Run, task, lease, approvazioni e audit trail richiedono persistenza
resistente ai crash senza servizi esterni (PRD: local-first, SQLite).

## Decisione

- **Driver pure-Go** (`modernc.org/sqlite`, pinnato a una versione
  compatibile con la toolchain CI): niente CGO, cross-compilazione semplice.
- **Un solo writer** (`SetMaxOpenConns(1)`), WAL, `foreign_keys=ON`,
  `busy_timeout`, `synchronous=FULL`.
- **Audit append-only:** trigger SQLite che rifiutano `UPDATE`/`DELETE` su
  `events`; ogni cambio di stato committa il suo evento nella stessa
  transazione.
- **Migrazioni versionate** applicate in ordine, ciascuna nella propria
  transazione, con **backup pre-upgrade consistente via `VACUUM INTO`**
  (una copia del file perderebbe il contenuto WAL non checkpointato).
- **Timestamp a larghezza fissa** (`2006-01-02T15:04:05.000000000Z07:00`):
  l’ordine lessicografico coincide con quello cronologico.
- **Lease con fencing:** una sola lease attiva per task; il token deve
  crescere monotonicamente, imposto dallo store, così un worker obsoleto
  non può mai scrivere sopra un tentativo più recente.
- **L’evidenza dei requirement delle review** è persistita (migrazione
  0002), non solo validata in memoria.

## Conseguenze

- I metodi storage prendono un `Conn` (`*sql.DB` o `*sql.Tx`); i servizi
  compongono transizioni ed eventi dentro `Transact`.
- I nuovi cambi di schema aggiungono una migrazione numerata; DDL ad hoc
  vietato.
- Le operazioni di lease stanno dentro la transazione del tentativo.
