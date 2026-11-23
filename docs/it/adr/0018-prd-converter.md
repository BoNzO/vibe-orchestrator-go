# ADR 0018 — Un convertitore di PRD con un modello dedicato

**Stato:** accettato · **Data:** 2026-11-23

## Contesto

La piattaforma consuma il PRD in una sola forma: una tabella Markdown dei
requisiti la cui prima cella è un ID canonico `FR-##`/`NFR-##`, una riga
testabile per requisito. I PRD reali arrivano in altre forme — prosa, user
story, numerazione `REQ-1` — e `plan` li rifiuta. Finora l'unico aiuto era
`prd check --suggest`, che stampa consigli e non scrive nulla: l'operatore
doveva comunque riscrivere il documento a mano.

## Decisione

- Un quarto agente **opzionale** (`agents.converter`) riscrive un PRD nel
  formato della piattaforma. Se non è configurato, la conversione prende
  in prestito il **modello** dell'architetto ma mantiene le istruzioni del
  convertitore, così la risposta resta un documento Markdown e non il
  piano JSON dell'architetto.
- La definizione del convertitore (`prd-converter.md`) viene sempre
  creata da `init`; `doctor` la controlla solo quando un converter è
  configurato.
- `ConvertPRD` esegue il modello in una directory temporanea con il PRD
  inline, quindi non può toccare il workspace, e rifiuta ogni risposta che
  fallisce la stessa regola degli ID che impone il planner. Una risposta
  rifiutata è un errore, mai un documento che il chiamante potrebbe
  scrivere; la CLI la conserva come `<out>.rejected.md`.
- `vibe prd convert` non sovrascrive mai l'input: `--out` vale
  `<input>.vibe.md` e un alias dell'input viene rifiutato.

## Conseguenze

- Si può consegnare un PRD non ottimizzato e ottenerne uno pianificabile,
  da CLI, da `new-project --convert` o dal bottone Adapt della dashboard.
- La regola degli ID garantisce che il documento sia *pianificabile*, non
  *fedele*: il PRD convertito è una proposta che l'operatore rivede prima
  del plan. Il residuo è registrato in `ACCEPTED-RISKS.md`.
- I `vibe.yaml` esistenti restano validi (il converter è opzionale), ma un
  workspace già inizializzato ha bisogno di `vibe init --agents` una volta
  per ottenere la definizione del convertitore.
- Fissato da I16 (`TestPRDConvertRefusesInvalid`,
  `TestPRDConvertNeverOverwritesInput`).
