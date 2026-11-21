# ADR 0013 — Gating del piano: solo dipendenze escluse dallo snapshot, diff non vuoti, ID strict, planning web staccato

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

Un follow-up della review sull'hardening non ancora committato ha trovato quattro problemi:

1. La lista di esclusione dallo snapshot copriva directory di build (`dist`, `build`, `coverage`) che sono legittimi deliverable dell'agente: un task che li produce non poteva mai soddisfare il diff, mentre un gate che ci scriveva dentro passava in silenzio.
2. Nulla obbligava un task a lasciare una modifica reale: un attempt no-op con claim vuoto poteva arrivare in verifying ed essere approvato su evidence inventata.
3. Un PRD che mescola schemi di ID (o con ID malformati) perdeva i requisiti non canonici in silenzio: la coverage era calcolata solo sull'insieme estratto.
4. Un refresh del browser durante il planning via web cancellava il contesto della richiesta, abortendo l'architect e lasciando la run in `planning` (recuperabile, ma ostile).

## Decisione

- **Lo snapshot esclude solo le directory di dipendenze** (`node_modules`, `.venv`, `vendor`, `.gradle` e simili alberi gestiti dai package manager). Gli output di build restano nell'impronta: sono validi deliverable e i write dei gate lì dentro continuano a fallire in modo visibile.
- **`ValidateDiff` rifiuta un diff vuoto quando sono dichiarati expected files.** Un task che dichiara `expected_files` deve lasciare almeno una modifica nel worktree; un attempt no-op fallisce prima di verifying.
- **Gli ID requisito non riconosciuti fanno fallire il piano in modo esplicito.** `FindStrayRequirementIDs` riporta le prime celle di tabella a forma di ID ma fuori dallo schema `FR-##`/`NFR-##`, limitandosi alle tabelle che dichiarano già un ID canonico (una tabella di soli `step-##` non è una tabella requisiti e resta intatta). `PlanRun` rifiuta il PRD elencando ogni ID spurio invece di descooperlo in silenzio; il replan riusa lo snapshot già hashato, quindi non serve un secondo controllo.
- **Il planning via web è staccato dalla richiesta.** `handleCreateRun` esegue `PlanRun` con `context.WithoutCancel`: un refresh o una disconnessione non uccidono più l'architect. I timeout propri del planner restano il limite; uno shutdown del server a metà planning lascia una run `planning` recuperabile, che `RecoverRun` resetta.

## Conseguenze

- Gli attempt in `dist/` e simili funzionano di nuovo; il costo di
  hashing delle dipendenze resta eliminato dove conta
  (`node_modules` era la parte misurata).
