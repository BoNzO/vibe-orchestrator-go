# Contratto di qualità del progetto — da compilare prima di scrivere codice

Ogni progetto parte fissando queste dieci decisioni. Ognuna ha un
artefatto e un controllo automatico; un progetto non è "iniziato" finché
ogni riga non è concreta e `make check` non la impone.

`make doctor` blocca (exit 2) finché questo file o i contratti a cui
rimanda contengono placeholder.

| # | Decisione | Valore in questo progetto | Imposto da |
|---|---|---|---|
| S1 | Comando di gate obbligatorio, senza step saltabili | `make check` (format, build, vet, golangci-lint, staticcheck, deadcode, contract docs, test UI, `-race`, ratchet copertura, gitleaks, govulncheck) | `scripts/check`, la CI esegue lo stesso script |
| S2 | Toolchain pinnata (identica in locale e CI) | Go 1.27.5 per sviluppo e CI (minimo prodotto 1.25.0, T20 congelata a 1.27.5), golangci-lint v2.15.0, staticcheck 2026.2.2 | `go.mod`, `Makefile` (`tools`), `.github/workflows/ci.yml` |
| S3 | Invarianti, ognuno con categoria e almeno un test esistente | 330 invarianti, tutte le otto categorie coperte | `docs/it/INVARIANTS.md`, `tests/contract_test.go` (`TestQualityContract`) |
| S4 | Soglia di copertura e politica di ratchet | soglia 79%, nessuna funzione di produzione a 0%, soglia mai decrescente | `.quality/coverage-floor`, `scripts/check`, `scripts/coverage-ratchet`, CI |
| S5 | Registro dei rischi accettati | 15 tradeoff documentati, chiusi per definizione | `docs/it/ACCEPTED-RISKS.md`, `TestQualityContract` |
| S6 | Procedura smoke manuale per ciò che i test non coprono | procedura con agente reale a run singola con triage | `docs/it/SMOKE.md` |
| S7 | Protocollo di review (cosa è un finding azionabile) | nomina un invariante violato e il test che dovrebbe coglierlo, oppure riproduce un comportamento | `docs/it/PROJECT-CONTRACT.md` |
| S8 | Freeze e criteri di uscita | freeze delle feature finché gli invarianti restano verdi; la DoD richiede un test di regressione | `docs/it/DOD.md`, `docs/it/ACCEPTED-RISKS.md` |
| S9 | Registro strumenti | `make tools` installa i linter pinnati; il gate fallisce se mancano | `Makefile`, `scripts/check` |
| S10 | Proprietà degli artefatti | il maintainer indicato nella sezione di seguito | questo file |

## Categorie di invarianti (tutte obbligatorie)

Ogni progetto deve avere **almeno un invariante per categoria**:

| Categoria | Cosa protegge | In questo progetto |
|---|---|---|
| `gate` | Il lavoro non si completa senza i controlli obbligatori | I3, I6 |
| `authz` | Nessuna azione privilegiata senza una decisione esplicita | I2 |
| `isolation` | Nulla viene scritto fuori dallo scope consentito | I10 |
| `recovery` | Un crash ovunque è recuperabile, e il recovery è idempotente | I5, I8 |
| `budget` | I limiti sono imposti e monotoni | I9 |
| `secrets` | Nessun segreto raggiunge un artefatto persistito | I4 |
| `coverage` | Ogni requisito dichiarato è coperto o l'input è rifiutato | I7 |
| `state` | Concorrenza e transizioni di stato sono serializzate e validate | I1 |

## Come istanziarlo in un progetto nuovo

1. Copia il repo come punto di partenza (non eliminare `scripts/check`,
   `tests/contract_test.go`, `.quality/` o i tre documenti di qualità).
2. Sostituisci le affermazioni degli invarianti con quelle del progetto,
   mantenendo le otto categorie e lo schema di ID `I<n>`. Ogni riga deve
   nominare un test che esiste; scrivi prima il test quando non c'è.
3. Imposta `.quality/coverage-floor` alla baseline misurata: esegui
   `go test -coverpkg=./... -coverprofile=c.out ./... && go tool cover
   -func=c.out | tail -1`. La soglia sale soltanto.
4. Compila `ACCEPTED-RISKS.md` con i tradeoff che accetti
   consapevolmente. Tutto ciò che non è elencato lì è un bug, non una
   preferenza.
5. Scrivi `SMOKE.md` per l'integrazione che i test non raggiungono.
6. Mantieni veri S1/S2: la CI deve eseguire lo stesso script con gli
   stessi strumenti.
7. Non indebolire un controllo per far passare una modifica. Se una
   regola deve cambiare, prima scrivi un ADR, poi cambia insieme regola
   e controllo.

## Protocollo di review

Un finding di review è azionabile solo quando:

- nomina l'invariante violato **e** il test che avrebbe dovuto coglierlo
  (quel test deve fallire; aggiungilo prima della fix), oppure
- riproduce un comportamento concreto: comando, risultato atteso,
  risultato ottenuto.

Tutto il resto è una preferenza e non riapre un round chiuso. I tradeoff
già elencati in `ACCEPTED-RISKS.md` sono chiusi per definizione.
