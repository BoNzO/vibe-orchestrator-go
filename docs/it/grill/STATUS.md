# Stato hardening

**Accettazione tecnica M1:** 2026-11-28, approvata dall'Architect nel perimetro offline personal-first verificato. È l'accettazione della milestone, non della release hardened v1 né del prodotto. Il [report finale M1](https://github.com/BoNzO/vibe-orchestrator-go/blob/ef603b855a02759d420fe40964b0df80ec0116c4/M1-FINAL-REPORT.md) contiene la matrice requisito/test/evidenza e l'output completo dell'ultimo `make check`: **GATE GREEN, coverage 80,8%, floor 79%**.

Le decisioni D1–D65 sono registrate come obiettivi di disegno; la revisione 1.2 non estende l'accettazione tecnica M1. Gli ADR esistenti 0020–0028 restano in vigore (0020–0025 hanno ricevuto note di affinamento v1.2); i nuovi ADR di hardening 0029–0036 descrivono modifiche future. [HARDENING-SPEC](../../en/grill/HARDENING-SPEC.md) e [RELEASE-ACCEPTANCE](../../en/grill/RELEASE-ACCEPTANCE.md) sono stati aggiornati con i requisiti H08–H20. La [verifica di compatibilità](../../en/grill/V1.2-INTEGRATION.md) elenca le possibili modifiche incompatibili.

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

## Stato degli obiettivi aggiunti nella revisione 1.2

H08–H20 (D53–D65) sono concordati come obiettivi di disegno. Questa integrazione documentale non ne attesta l'implementazione né la verifica indipendente. Le evidenze M1 sopra riportate restano valide nel loro perimetro; il benchmark diagnostico B non cambia le soglie originali A/C.

**Priorità attuale:** la portabilità dell'host nativo Linux/Windows è secondaria. Il pre-commit verifica l'host corrente e gli invarianti di sicurezza necessari; build e fixture specifiche delle piattaforme sono controlli separati. Resta obbligatorio l'isolamento del guest Linux previsto da H03.

## Snapshot di evidenza 2026-12-09 (registrato)

M2 H.1 e F.2 sono accettate (M2 §21/§22); M4 ha consegnato ADR 0040–0044 e
I98–I102. Campagne live FM-08/09/10-L/12-L, FM-22 e H.2–H.5 eseguite con i
limiti dichiarati per card; baseline real-provider M3.5 PASS entro i cap
owner; pilota FreeHand chiuso con NO-GO sullo switch di ruoli. Finding RC1
AUD-01/02/03/10/11 chiusi. La tabella H01–H07 sopra non cambia con questa
evidenza: H04, H06 e H07 dipendono ancora da M3–M5, e
[RELEASE-ACCEPTANCE](RELEASE-ACCEPTANCE.md) mantiene ogni casella aperta.
