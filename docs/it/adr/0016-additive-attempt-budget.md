# ADR 0016 — Il budget di tentativi è additivo tra le versioni del piano

**Stato:** accettato · **Data:** 2026-11-21

## Contesto

Il tetto di tentativi del run è `max_attempts × task del piano`, fissato
all'avvio (`StartRun`) e alzato dal planner solo quando un replan portava
*più* task della versione precedente
(`BumpAttemptCap(maxAttempts × nuoviTask)`, solo in salita).

Quella regola presupponeva che il tetto misurasse la forma del piano, non
il lavoro già fatto. In realtà il tetto viene consumato dai tentativi:
esaurita l'allowance del piano iniziale, un replan con lo *stesso* numero
di task calcolava esattamente il tetto già in vigore, quindi
`BumpAttemptCap` non cambiava nulla. `CheckRunBudget` rifiutava poi il
primo nuovo tentativo con "attempt budget exhausted" e il run non poteva
eseguire i task appena pianificati: il tetto era diventato un'allowance
per l'intera vita del run invece di un budget per il lavoro residuo.

## Decisione

- Il planner imposta il tetto a **`usati + max_attempts × len(nuoviTask)`**,
  dove `usati` è `CountRunAttempts(run)` nella stessa transazione che
  salva la nuova versione del piano.
- `BumpAttemptCap` resta solo in salita: un piano che si riduce non abbassa
  mai il tetto e nessuna versione revoca un budget già concesso.
- L'invariante non cambia nello spirito: `max_attempts` limita ancora i
  tentativi per task per versione del piano, e `MaxReplans` limita ancora
  quante volte il piano può crescere. Cambia solo l'aritmetica, che
  diventa additiva.

## Conseguenze

- Un replan dopo un tetto esaurito viene eseguito: ogni task della nuova
  versione riceve la sua allowance intera sopra quanto già speso.
- Il tetto non è più derivabile dal solo ultimo piano; registra la storia.
  `vibe report` mostra il valore persistito, che è quello che il motore
  applica.
- Un ciclo di replan che continua a fallire può consumare
  `max_attempts × task` per versione; il limite che lo ferma è `MaxReplans`,
  non il tetto dei tentativi.
- Fissato da `TestReplanRaisesAttemptCapOnTopOfSpentAttempts` (4 spesi + 2
  task × 3 = 10, dove la vecchia regola lasciava 6) e dal già esistente
  `TestRequestReplanRaisesAttemptCap` (0 spesi → 9, invariato).
