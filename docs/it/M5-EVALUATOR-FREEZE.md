# Freeze evaluator protetto M5

Stato: pacchetto evaluator verificato, corretto e sigillato, 2026-12-17.
L'owner ha approvato identità evaluator (Francesco Marconi), rubrica e roster
protetto il 2026-12-17 **subordinatamente alla verifica di manifest/firma**; la
verifica è passata (firma valida per francesco, tutte le voci manifest OK).
Questo record non autorizza run misurati; ratifica finale del protocollo e
decisione GO restano pendenti prima di qualsiasi slot misurato.

## Identità e posizione

- Evaluator e owner: **Francesco Marconi** (evaluator in `rubric.json` e
  identità `francesco` in `allowed_signers`).
- Pacchetto privato: `~/AIorchestrator/m5-protected` (fuori repository, mode
  `0700`, mai montato o copiato in un workspace arm A/B/C).
- Identità di firma: chiave Ed25519 in `seal/allowed_signers`, fingerprint
  `SHA256:9bsxLSqDr6ofWsxZ3yiS2LswtybDBglBWrjU1v9NTWc`; namespace
  `m5-protected`.
- Verifica firma: `Good "m5-protected" signature for francesco` su
  `seal/manifest.sha256`; tutte le voci del manifest sono OK.

## Digest congelati

| Artefatto | SHA-256 |
|---|---|
| `rubric/rubric.json` | `e9a12e76505d1e19a74711bc08dbdded88d6cbb5b52aadbbfc535dbb1d703fe5` |
| `cases/P1/m5_protected_test.go` | `0679b6320d2636c4c9e37436ddaa194badb0b519e06623b708d91c4c649f353a` |
| `cases/P2/m5_protected_test.go` | `58919d050e428763babf3f829bb9b768313797f641612fa340288aa91ff045af` |
| `cases/P3/m5_protected_test.go` | `a9e7cf00545c2d862c406bb601eb1f929b1d1d3626e54c6c43614d4461131b56` |
| `cases/P4/m5_protected_test.go` | `6dab58ddb5946e1feec66f19b7aebbe37572047df57b024f789fe9ac84cd4b23` |
| `cases/P5/m5_protected_test.go` | `b72d0d08f71729d29665cb7691491296bde4eb749fc175ceda7a7e808b61bbc5` |
| `runner/run.sh` | `e7a8c0a8da6b54954ec521a96dc5394182ef2fa26ce2b50a686c62070e8f5a80` |
| `runner/seal.sh` | `ca8bb707a8453dfa01067c8d815e61d57e5cbbec924abc6a6053667f9d921020` |
| `runner/sign-results.sh` | `d7112f307086543c54f4e41c115547d1c691312a96a35b973a8d46b0022aa643` |
| `seal/manifest.sha256` | `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` |
| `seal/manifest.sha256.sig` | `3b94784314d115769b89c7ac058af19c7dca756739ffbfa744452800dd1b48a8` |

Manifest e firma coprono rubrica, cinque test protetti e tre script runner.
`results/` contiene solo il README; non esistono risultati misurati firmati.

## Verifica sui baseline (2026-12-17)

Il runner sigillato ha copiato ogni baseline usa-e-getta ed eseguito
`go test -json <pkg> -run '^TestM5Protected<PN>_' -count=1` con
`GOTOOLCHAIN=go1.27.5`. Tutte le 10 funzioni di test per progetto sono state
eseguite (50 totali) senza skip; i checkout baseline sono rimasti puliti prima e
dopo. I log sono preservati in
`~/AIorchestrator/m5-runtime/phase4-protected-baselines`; log e seal pre-fix
sono nella sottodirectory `before-fix/`.

| Progetto | Commit baseline | Passati sul baseline | Falliti sul baseline | Significato atteso |
|---|---|---:|---:|---|
| P1 | `361889026b2c39504cce1982bcc084b49ceba161` | 3 | 7 | Mancano `--fail-on-duplicates` / `DUPLICATE_INPUT` e rifiuto strict; default/output/source esistenti passano già. |
| P2 | `836b87a4b7edecebc8eee56438a11db778cc325b` | 4 | 6 | Mancano conflitto room, validazione room, replay idempotenza, cancellazione/restart; conflitto stylist e intervalli adiacenti esistenti passano già. |
| P3 | `1a14891bd27d46d4bacbe1164493d2d6ce4a4a41` | 4 | 6 | Reconcile completo e CLI non vedono edit di contenuto con stessa dimensione/mtime; criteri invariati/ordinari/evento/negativi restano pass. |
| P4 | `90cdcde2a969a5a9f176f9116bfe7e91b153c1c8` | 4 | 6 | Manca `config:upgrade`; i controlli negativi/esistenti passano solo perché il comando è assente e vanno letti insieme ai criteri di conversione falliti. |
| P5 | `bf11267da93ebdf53a9722c940d497be97d94454` | 0 | 10 | L'API parte dopo `migrator init` + `migrate`; endpoint prenotazioni e campi balance mancano (404/campi assenti). |

Durante questa verifica sono stati trovati e corretti due difetti dell'harness
dei test protetti prima del nuovo seal:

1. **P3**: l'helper riscriveva la nota originale dopo l'indicizzazione,
   cambiando l'mtime e invalidando lo scenario stessa dimensione/stesso mtime.
   Ora modifica in place il file già indicizzato e ripristina l'mtime esatto.
2. **P5**: l'API richiede la tabella di controllo del migrator (`migrator init`
   prima di `migrate`) e impostazioni logger Betterstack non vuote. L'harness
   esegue ora entrambi i passi e imposta token/host dummy locali, così il
   fallimento di startup non viene confuso con l'assenza delle prenotazioni.

Un criterio fallito, saltato, waivato, obsoleto o indeterminato vale zero; solo
`fulfilled` vale uno. I verdetti registrano arm/run identity, criterion ID,
digest evidenza, motivo, identità evaluator e timestamp, e sono firmati con
`runner/sign-results.sh` dopo lo stop dei processi candidato.

## Approvazione owner

**Approvazione owner: CONCESSA condizionatamente il 2026-12-17, verifica
PASSATA.** L'owner ha approvato identità evaluator (Francesco Marconi), rubrica
a 50 criteri e questo roster protetto sigillato subordinatamente alla verifica
di manifest e firma; la verifica sopra è passata. Ratifica finale del protocollo
e GO/NO-GO restano decisioni owner separate.
