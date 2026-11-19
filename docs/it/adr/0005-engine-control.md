# ADR 0005 — Controllo engine: start, pause, resume, verify e recovery

**Stato:** accettato · **Data:** 2026-11-20

## Contesto

E0–E7 ha costruito planning, esecuzione e review, ma nessun servizio
muove la run tra i suoi stati: niente porta `ready → running`, niente
arma il completamento, niente mette in pausa o riprende, e un crash
lascia task `running` senza riconciliazione. I budget esistevano come
righe storage e funzioni pure senza wiring; gli skip avevano
l'applicazione ma non la richiesta.

## Decisione

- **Transizioni engine esplicite.** `StartRun` (`ready → running`)
  registra l'engine owner e assicura la riga budget;
  `PauseRun`/`ResumeRun` parcheggiano e riavviano il lavoro;
  `RequestHuman` parcheggia in attesa di giudizio;
  `ApplyRunVerifying` arma il completamento solo quando ogni task del
  piano attivo è approvato o skippato.
- **La recovery marca unknown, mai replay.** `RecoverRun` trova i task
  ancora `running`, marca `unknown` l'ultimo attempt running, rilascia
  la lease con il fencing token memorizzato (il token più nuovo di un
  engine vivo fallisce closed) e blocca task e run per decisione
  esplicita.
- **Budget enforced e registrati.** `EnsureBudget` crea i cap una volta
  allo start; `CheckRunBudget` deriva l'uso dalle righe persistite
  (attempt avviati, replan usati, secondi wall) e rifiuta i limiti
  esauriti; ogni attempt concluso accumula token e costo sul budget
  nella stessa transazione dell'esito.
- **Gli skip richiedono una decisione fresca.** `RequestSkipApproval`
  lega un task con rischio e TTL; approvazioni scadute non possono
  essere decise (`DecideApproval` le rifiuta) né applicate tardi
  (`ApplySkipTask` ricontrolla la scadenza).

## Conseguenze

- Loop E8: start → (pause/resume) → verify → complete, con recovery e
  gate di budget a ogni passo.
- Il loop autonomo e la CLI restano lavoro E9; E8 fornisce le
  primitive guarded che comporrà.
