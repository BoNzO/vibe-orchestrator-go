# AUD-10 — Incarnazione di recovery: verifica del contratto (2026-12-09)

Stato: **nessuna divergenza normativa rilevata.** Solo analisi; nessun ADR e
nessun codice modificati. Questa nota registra il controllo clausola per
clausola richiesto dall'audit RC1.

## Codice esaminato

`internal/runtimeauthority/authority.go` `BeginRecovery` richiede: epoch
corrente; stato `BackendTerminated` con evidenza di terminazione; probe
trusted con macchina **running**, **stesso `MachineID`**, `InstanceID`
diverso da quello registrato e da quello terminato; poi passa a
`recovery_hold` per la riconciliazione trusted. Messaggio: "recovery must be a
new incarnation of the same machine".

## Mappatura clausole

| Fonte | Clausola | Lettura |
|---|---|---|
| ADR 0026 §4 | niente admission nel dominio in quarantena, anche dopo restart del controller | `BeginRecovery` non riapre nulla: entra in `recovery_hold` |
| ADR 0026 §9 | preservare il lavoro interrotto; azioni distruttive solo con autorizzazione owner | `Reopen`/`Activate` sono passi separati, owner-gated |
| ADR 0027 | "machine-versus-incarnation separation" | identità = macchina + incarnazione di boot; nuovo `InstanceID` = nuovo boot della stessa macchina |
| ADR 0027 | "epoch rejection across a new VM incarnation" | proprietà dimostrata del flusso, non obbligo di creare una VM diversa |
| M2 §22 (live) | terminazione → `recovery_hold` → proof → `reopen` epoch 3 | sequenza implementata coerente |

## Conclusione

Il requisito è **stessa macchina, boot fresco**: `MachineID` uguale,
`InstanceID` diverso. È l'unico modo per provare dal probe trusted sia che
l'incarnazione terminata è sparita sia che il backend che serve il recovery
non è quello in quarantena. Non è una ricreazione arbitraria di VM: una
macchina *diversa* è rifiutata. Un crash del controller con VM sana non passa
da `BeginRecovery` (serve `BackendTerminated`): usa il lifecycle offline
(`vibe offline resume`/`recover-result`), che non riavvia la VM.

I journal storici restano in contenimento.

## Proposta (non applicata; decisione owner)

Ammettere recovery sulla *stessa incarnazione* dopo un quiesce oracle trusted
(senza terminazione del backend) è un cambio normativo: serve una nuova
clausola ADR con l'evidenza richiesta e la riapertura delle admission, più
test. Deliberatamente non implementato. La decisione accettata (ADR 0027)
resta in vigore.

## Rapporto con il retirement dell'identità runtime

Il retirement è una decisione separata e già accettata: `Reopen`/`Activate`
ruotano generazione ed epoch, il vecchio guest è rifiutato (`stale_epoch`), il
grant è revocato, e M2 §22 registra la sequenza live (terminazione →
`recovery_hold` → proof → reopen epoch 3). `BeginRecovery` implementa
l'ingresso in `recovery_hold` per una macchina terminata; non ritira l'identità
da sé, non riapre le admission e non riconcilia i journal. L'identità macchina
è preservata (`MachineID` uguale) mentre cambia l'incarnazione di boot:
esattamente la separazione machine-vs-incarnation di ADR 0027.

## Decisioni owner ancora necessarie

1. **Recovery same-boot**: se un quiesce oracle trusted basta per recuperare
   senza un boot fresco. Cambia la semantica di ADR 0026/0027; documentato,
   non implementato.
2. **Reconciliation verifier di produzione**: in produzione non è cablato un
   `ReconciliationVerifier`, quindi reconciliation/reopen non è disponibile
   fuori dalle fixture. Cablarlo è una decisione owner (nuovo componente
   trusted).
3. **Prevenzione host auto-start fuori da macOS**: I97 attesta oggi launchd;
   altre piattaforme falliscono chiuse e non possono produrre un claim
   positivo di restart.
4. **Journal storici**: restano in contenimento e richiedono una riconciliazione
   esplicita dell'owner; nulla qui li riapre.
