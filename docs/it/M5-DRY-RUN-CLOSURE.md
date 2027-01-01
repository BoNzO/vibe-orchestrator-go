# Registro evidenze dry-run M5 e decisione NO-GO

Stato: fase dry-run chiusa dal proprietario il 2026-12-17. R9 è l'ultimo
dry-run non conteggiato; nessun R10 è programmato. Questo record non modifica i
digest congelati di protocollo, freeze o ratifica in `M5-PROTOCOL.md`,
`M5-FREEZE.md` e `M5-RATIFICATION.md`.

## Decisione del proprietario

**NO-GO per i 45 run misurati allo stato attuale (2026-12-17).** La fase
dry-run non conteggiata è chiusa con R9 come ultima voce. Questa decisione non
autorizza alcuno slot misurato e non sostituisce i restanti gate del protocollo
congelato.

Per riaprire questa fase servono:

1. una revisione mirata dell'evidenza FR-01; e
2. il consolidamento dei delta runtime in un commit riproducibile.

Non occorre programmare altri dry-run ora. Una futura campagna misurata richiede
comunque i restanti prerequisiti del protocollo congelato e un nuovo record
owner.

## Verificato

- Gli arm A e B sono completati sotto cap e contabilità congelati. La
  contabilità USD mantiene espliciti importi osservati, unknown e reservati; un
  costo unknown non è mai riportato come zero. In R9 tutte le 201 chiamate sono
  `observed`/`measured` (`0` unknown, `0` expected), il costo di campagna è
  `0,428299 USD` e cap campagna (`10,70 USD`), cap per-run (`3,21 USD`) e
  budget provider esplicito (`100` richieste / `3,21 USD` per run) sono stati
  rispettati.
- L'arm C ha attraversato verifica, review e un secondo tentativo. Un REWORK
  fondato ha bloccato l'approvazione invece di produrre una falsa approvazione;
  nessun delivery manifest o `run.completed` è stato emesso per una run
  bloccata.
- Test ermetici verificano il percorso positivo da review a delivery (commit
  `4d9b844`), la propagazione della deadline del coordinatore e il comportamento
  della deadline durante la seconda review (commit `9bcb81b`), e i casi di
  cap/recovery della campagna. Test nominati: `TestHermeticPositiveReviewApprovalDeliveryCompletion`,
  `TestCommandDeadlinePolicy`,
  `TestComposeGuestCommandCarriesCoordinatorDeadline`,
  `TestGuestMainHonorsSuppliedDeadline`,
  `TestCampaignDeadlineDuringSecondReviewRecordsUnknownAndPreservesCandidate`,
  `TestM5ArmCPropagatesCoordinatorDeadline`,
  `TestCampaignPerCallAccountingAndCaps`,
  `TestCampaignGlobalCapAndConcurrency` e `TestCampaignDeadlineTransition`.

## Non dimostrato live

- Il completamento e la delivery dell'arm C non sono stati osservati live.
- L'esecuzione dell'arm C oltre i 15 minuti non è stata osservata live. Nell'ultimo
  dry-run R9 lo slot C è durato da `2026-12-17T09:02:25Z` a
  `2026-12-17T09:15:42Z` (`13m17s`, `797,45s`). Dopo `max_attempts: 2` si è
  chiuso con un REWORK fondato al secondo tentativo, prima del vecchio confine
  di 15 minuti; non c'è stato timeout o context kill. Questo è un limite, non
  un successo. La continuazione oltre i 15 minuti è supportata solo dai test
  ermetici.

## Registro evidenze R2–R9

Radice evidenze: `~/AIorchestrator/m5-dry-run` (privata, fuori dal repository).
Lo stato `open` del report di campagna è lo stato della
campagna non conteggiata `m5-dryrun`; non è un risultato di campagna misurata.

| Run | Directory evidenza | Esito | Chiamate observed/unknown | Costo USD (reserved) provenance |
|---|---|---|---|---|
| R2 | `evidence-20261216T191736Z` | A/B completati; C fallito su gate registrati rossi (assenza righe gate legacy) | 114 / 0 | 0.141192 (0.000000) `measured` |
| R3 | `evidence-r3-20261216T204322Z` | A completato; B fallito su upstream 503, una chiamata unknown; C pending | 67 / 1 | 0.148499 (0.250000) `unknown` |
| R4 | `evidence-r4-20261216T211555Z` | A/B completati; C fallito su path host dello schema reviewer | 110 / 0 | 0.130779 (0.000000) `measured` |
| R5 | `evidence-r5-20261216T214608Z` | A fallito su upstream 503, una chiamata unknown; B/C pending | 42 / 1 | 0.078473 (0.250000) `unknown` |
| R6 | `evidence-r6-20261216T224117Z` | A/B completati; C ha raggiunto verifica/review; REWORK fondato bloccato a `max_attempts: 1` | 136 / 0 | 0.204329 (0.000000) `measured` |
| R7 | `evidence-r7-20261216T231614Z` | A/B completati; C tentativo 1 REWORK fondato, tentativo 2 bloccato prima del worker da effetto storico del checkpoint | 123 / 0 | 0.153666 (0.000000) `measured` |
| R8 | `evidence-r8-20261217T001340Z` | A/B completati; C tentativo 2 con worker completato e review avviata, poi ucciso dal contesto guest hardcoded di 15 minuti; una chiamata in volo unknown | 202 / 1 | 0.579486 (0.294912) `unknown` |
| R9 | `evidence-r9-20261217T083932Z` | A/B completati; C tentativo 1 approval gate fallito per evidenza FR-01 mancante, tentativo 2 R/X REWORK fondato e task bloccato; 13m17s, nessun timeout, nessuna delivery | 201 / 0 | 0.428299 (0.000000) `measured` |

### Digest di report e log

| Run | SHA-256 report | SHA-256 log |
|---|---|---|
| R2 | `94023a0b11c4b40a05858c77e830965285e90f4da45398285afa6abf440781a2` | `8130ef9df40dd41b4f68e5718d89581254c3f8ef55e80a6bcb54cc3cb7899f22` |
| R3 | `13038d192ef33cd7b5bb52fa0e50a9fb95a3ab5e60dccffccdb1eb07e5593306` | `3ad12a1dc96d8e48c1129944d5f552b58fc850152e6093ce9d6998fd38113033` |
| R4 | `f7edcd238b62c0afdeaa149b728d231c37cfc9d3ad501e9ba4219d15f0c24a0e` | `514104182b526a169b713fa91fbf13e2c588168c1350a977fe99289e22a0e412` |
| R5 | `b330de87947ab3065d9547a77d4ca8842c2bf755826065c62aa5656be3843636` | `54fbb7e73db261c6bbf291b9120ccdb30c77890468bc5ebdf2108a1373b41c5b` |
| R6 | `a598714b75d24b150d741ac610d0165200ca6bf122fe6de5adf01905f18ad774` | `16dec201819583374308c75d7b371b96594a7e7a3576c4dd0bd95835fe73d9a8` |
| R7 | `dd3df948dabb069b7bbd03eb73c6461f735488f0551e0e1e458c2e3b84bcd2a1` | `9999138fd8b069e5320d8dbddd531a43e8717800e17a4c22db109e91b65bfcf7` |
| R8 | `0aeea1e123a5a99d569c437f12688c2b38e72b1c3e82dd09e1b43bbcb30edf0e` | `7be5832b689ac01695ed6edae40e11c74d4ab371c3fd2014a11a8935acad7d01` |
| R9 | `d643824ff7158326ebfaf459aba0e22248514653037532b576a8d0520f062e17` | `a329b4aa5a70dd55d6c6cf0bf7913ea3843d9b9f804de1b147408a8ee3e7adfb` |

Ogni directory di evidenza conserva anche la propria verification summary e,
dove applicabile, il record classification/config-change. Lo SHA-256 del
database di stato R9 è
`f16478e056332d66b8f55482862b608c3e9d9bc361c9256abb1088d10e7f8f7d`.

## Provenienza e limiti R9

- OpenCode CLI congelato `1.18.34`:
  `~/AIorchestrator/m5-runtime/opencode-1.18.34/node_modules/.bin/opencode`,
  SHA-256 `7b63b34fafabded7d9231f6a9032755d0cdeaf8b9d2b70df8e25535471469eea`.
- SHA-256 controller guest
  `a189c15ec9be0b5d5f753cd4c65f56127a380568e2fad6c2ca2cf26d411418f0`;
  host `vibe`
  `61c021935233987981284f7acc220e195c0dd4996d573f0755b8c1c99e40794a`;
  relay
  `83b35b5f844f8398d5460e48a23b2c6ec295e7a737abcde2414b4dbae21ec612`.
- Il controller R9 è stato ricostruito dal working tree gate-verde a `9bcb81b`
  più i delta runtime già presenti e gate-verdi usati da R8 (richiesti dalla
  configurazione arm C congelata, inclusi budget provider esplicito e modifiche
  output cap); il solo commit isolato non contiene quei delta. Lo SHA-256
  effettivo di `git diff HEAD --binary` alla chiusura e verifica R9 era
  `2474be7972fa895a8090dce3578aad9174bb47db47ef7ff4c9a00dd840451d3a`.
  Il `config-change.txt` R9 conserva lo stesso record con il refuso di
  trascrizione `2474be7972fa895a8090d807d3578aad9174bb47db47ef7ff4c9a00dd840451d3a`;
  il file originale è rimasto invariato.
- R9 ha usato fixture e VM nuovi; nessuno stato R7/R8 è stato riusato. Le
  directory di evidenza R7 e R8 sono state preservate invariate.
