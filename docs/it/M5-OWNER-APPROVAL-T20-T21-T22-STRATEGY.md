# Richiesta di approvazione owner — strategia T20/T21/T22 (BOZZA, NON APPROVATA)

Questa è una richiesta di revisione, non un record GO. Nessuna campagna,
chiamata al provider o qualificazione è autorizzata. La bozza ADR è
`docs/it/adr/0053-t20-t21-t22-generalization-qualification.md`.

Decisione richiesta: approvare o rifiutare l'ADR 0053, che mantiene T20
diagnostico sui progetti noti, mantiene T21 come qualificazione di candidato
congelato con ≥135/150 firmato più gate di rilascio, e aggiunge un test
indipendente T22 di generalizzazione su progetti mai visti come condizione
aggiuntiva per il GO di produzione. La soglia 135/150 da sola resta
insufficiente.

Prerequisiti preparati: pulizia della contaminazione nel livello generale,
tracciabilità della copertura funzionale, politica di recupero
differenziata, manifest delle popolazioni di benchmark e ricetta P5
congelata per lo sviluppo. Pacchetti, verdetti ed esposizioni incerte
storici R8–R30 restano intatti. Una futura campagna live (inclusa una
eventuale verifica R31) richiede un GO esplicito separato dell'owner.
