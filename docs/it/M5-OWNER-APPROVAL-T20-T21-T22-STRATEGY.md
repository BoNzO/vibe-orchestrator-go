# Approvazione owner — strategia T20/T21/T22 (APPROVATA)

Stato: **APPROVATA — decisione owner 2026-12-29** ("Procediamo").
Owner: Francesco Marconi. ADR accettata:
`docs/it/adr/0053-t20-t21-t22-generalization-qualification.md`.

Strategia approvata: T20 diagnostico/regressione sui progetti noti P1–P5 con
ricette congelate; T21 qualificazione di candidato congelato con ≥135/150
firmato più gate di rilascio; T22 test indipendente di generalizzazione su
repository mai visti come condizione aggiuntiva per il GO di produzione,
quindi 135/150 da solo è insufficiente. Popolazioni sviluppo, validazione e
blind restano disgiunte e il disegno comparativo A/B/C0/C1/C2 resta invariato.

Questa approvazione autorizza la strategia e il passo successivo richiesto
separatamente. Ogni campagna live (inclusa una verifica T20 come R31, T21 o
T22) richiede comunque un proprio GO esplicito dell'owner, pacchetto
congelato e root dedicata. Pacchetti, verdetti ed esposizioni incerte storici
R8–R30 restano intatti.
