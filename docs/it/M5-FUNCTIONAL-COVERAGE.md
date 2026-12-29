# Tracciabilità della copertura funzionale

Stato: implementata offline; non implica campagne live né chiamate al
provider.

`internal/traceability` verifica la catena requisito → interfaccia pubblica →
file di implementazione nello scope del task mappato → prova osservata in
modo indipendente. Ogni collegamento mancante o invalido produce un
`Finding` e una `RepairAction` mirata (`repair` per lacune di piano/scope/
interfaccia, `verify` per prove mancanti, fallite, non osservate o senza
riferimento).

L'approvazione (`orchestrator.CanApproveTask`) accetta una matrice
funzionale opzionale `Functional *traceability.Matrix`; quando presente deve
essere completa, altrimenti l'approvazione è rifiutata.
`Matrix.RequireComplete` è il controllo indipendente prima della consegna.
Una prova mancante non diventa un warning e non innesca un replan ampio:
innesca verifica mirata o riparazione circoscritta.
