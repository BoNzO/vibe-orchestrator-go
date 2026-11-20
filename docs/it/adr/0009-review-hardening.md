# ADR 0009 — Hardening da review: snapshot, skip, resume, hold

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

Una review senior del codebase E0–E11 ha trovato quattro difetti reali
e path di controllo morti. Il più grave: l'audit dei file ignorati
faceva fallire gli attempt in corso a ogni lettore SQLite concorrente
(dashboard aperta, `vibe status`), perché i sidecar WAL/SHM venivano
fingerprintati come modifiche del worktree.

## Decisione

- **Gli snapshot escludono i sidecar WAL/SHM (e journal) di SQLite,
  mai il file del database.** Ogni connessione riscrive i sidecar —
  incluso il polling in sola lettura del dashboard — quindi
  fingerprinntarli fa fallire gli attempt per attività non correlate.
  Il file principale resta hash-ato: la manomissione diretta dello
  state da parte dell'agente viene comunque rilevata, e i regression
  test `ignored service state` continuano a passare.
- **Una dipendenza skippata soddisfa i dipendenti.** Skippare lavoro
  in-scope deve far proseguire la run; il completamento considerava
  già gli skip come done, e ora lo scheduler è d'accordo invece di
  andare in deadlock.
- **`resume` rifiuta le run bloccate.** Bloccato significa incidente,
  con lease potenzialmente stranded: solo `vibe recover` può uscirne,
  e il messaggio di errore lo dice esplicitamente.
- **`RetryRecoveredTask` riporta in running una run bloccata.** Il
  retry esplicito verifica già budget, attempt uncertain e lease
  rilasciato, quindi la decisione di recovery stessa riavvia la run;
  un `resume` successivo fallirebbe. Le run in pausa restano in pausa.
- **`awaiting_human` è raggiungibile.** `vibe hold` e `POST
  .../hold` parcheggiano una run in attesa di giudizio umano,
  distinto dalla pausa operatore; `resume` e il loop gestivano già lo
  stato in uscita.
- **Le directory delle run vengono create, non richieste.**
  `fsx.RunDir` crea `.vibe/runs` (solo owner) così `plan`/`serve`
  funzionano su un workspace con il solo `vibe.yaml`.

## Conseguenze

- Una dashboard aperta non fa più fallire gli attempt; gli skip
  completano; le run bloccate stampano il percorso di recovery
  invece di ciclare in silenzio.
- Rimossi `InsertRequirements` (sostituito da `UpsertRequirements`)
  e `ReadyForRetry` (sostituito da `RetryRecoveredTask`, che richiede
  in più un attempt uncertain e un lease rilasciato).
  `EnsureBudget`/`RecordUsage` restano come API pubblica di budget
  testata.
