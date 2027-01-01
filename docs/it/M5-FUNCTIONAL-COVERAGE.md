# Tracciabilità della copertura funzionale

Stato: integrata nei percorsi produttivi di approvazione e delivery; solo
offline, nessuna campagna live né chiamata provider implicata.

`internal/traceability` verifica la catena requisito → interfaccia pubblica →
file di implementazione nello scope del task mappato → prova osservata in
modo indipendente. Ogni collegamento mancante o invalido produce un
`Finding` e una `RepairAction` mirata (`repair` per lacune di piano/scope/
interfaccia, `verify` per prove mancanti, fallite, non osservate, di altro
candidato o senza riferimento).

## Integrazione produttiva (F1)

- `BuildApprovalInput` deriva una matrice funzionale task-scoped dai mapping
  requisito-task persistiti, dagli expected files e da prove osservate di gate
  o manifest di verifica fidato. Il testo di review del modello resta
  consultivo e non sostituisce mai la prova osservata.
- `ApplyTaskApproval` rifiuta l'approvazione se la matrice manca o è
  incompleta; un task senza scope di implementazione, interfaccia pubblica o
  prova legata all'attempt non può essere approvato.
- `BuildDeliveryManifest` costruisce una matrice a livello run su tutti i
  requisiti e task del piano: un requisito trasversale richiede prova osservata
  per ogni task mappato. La copertura incompleta è dichiarata in `incomplete`
  e `WriteDeliveryManifest` fallisce in modo fail-closed invece di scrivere il
  delivery.
- Le osservazioni legate a un altro candidato sono rifiutate. I percorsi
  legacy opzionali senza requisiti restano invariati.
- Nessuna modifica a budget/tentativi, soglie, evaluator protetto o ricette.
