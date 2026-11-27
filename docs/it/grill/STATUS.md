# Stato hardening

**Accettazione tecnica M1:** 2026-11-28, approvata dall'Architect nel perimetro offline personal-first verificato. È l'accettazione della milestone, non della release hardened v1 né del prodotto. Il [report finale M1](../../../M1-FINAL-REPORT.md) contiene la matrice requisito/test/evidenza e l'output completo dell'ultimo `make check`: **GATE GREEN, coverage 80,8%, floor 79%**.

Le decisioni D1–D52 e gli ADR 0020–0026 restano vincolanti. [HARDENING-SPEC](../../en/grill/HARDENING-SPEC.md) e [RELEASE-ACCEPTANCE](../../en/grill/RELEASE-ACCEPTANCE.md) restano obiettivi normativi invariati.

| Requisito | Stato attuale | Evidenza M1 accettata | Lavoro residuo |
|---|---|---|---|
| H01 — autorità e lifecycle del piano | Perimetro offline accettato tecnicamente | Lo scheduler esistente crea run, piano autorizzato, task e attempt; il resume usa lo scope durevole e distingue l'accettazione del task | Lifecycle agentico completo e verifica dell'owner nelle milestone successive |
| H02 — integrità workspace e checkpoint | **M1 accettata tecnicamente nel perimetro offline** | Ownership canonica, workspace isolato, checkpoint privato, intent/ledger durevoli, 11 recovery del risultato, 11 abort verificati con nuova ammissione, sei casi ambigui bloccati, evidenza storica manomessa respinta | Fencing remoto non dimostrato; le operazioni remote incerte restano in quarantena |
| H03 — isolamento dell'esecuzione | Fixture Podman offline verificata; requisito completo pendente fino a M2 | Esecuzione live rootless e seconda run dopo abort; nessun fallback sul runner host | Gateway e Planner/Reviewer/gate isolati richiedono M2–M3 |
| H04 — verifica ed esito | Pendente fino a M3 | Esito esecutivo durevole distinto dall'approvazione del task | Verifica trusted e accettazione funzionale |
| H05 — risorse ed errori | Contenimento dell'incertezza M1 verificato; requisito completo pendente fino a M4 | Blocco persistente dell'admission dopo crash/riavvio per operazioni runtime senza acknowledgment | Budget e recovery obbligatoria dell'incertezza remota restano aperti |
| H06 — delivery, integrazione e cancellazione | Pendente fino a M4 | Nessun merge, push o recovery distruttiva automatica in M1 | Lifecycle di delivery e integrazione |
| H07 — policy di release | Pendente fino a M5 | Gate e test della milestone M1 accettati | Benchmark e criteri di accettazione indipendenti restano obbligatori |

**Limiti conservati:** nessun fencing remoto verificato; nessuna adozione automatica di journal legacy non registrati; l'autorità locale copre controller cooperanti dello stesso account OS; nessuna garanzia contro il rollback simultaneo di tutte le risorse attendibili. L'incertezza remota resta in quarantena indefinitamente senza fencing verificato secondo ADR 0026 ed è un blocker di release dove la recovery è obbligatoria. M2–M5 non sono implementate né validate da questa accettazione M1. Nessun criterio di release è stato modificato.
