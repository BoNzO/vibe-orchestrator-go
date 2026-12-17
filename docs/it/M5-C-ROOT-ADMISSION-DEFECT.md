# Difetto ammissione root storici arm C M5

Stato: scheda difetto e diagnosi registrate, 2026-12-17. La campagna misurata
`m5-measured` al commit `b332a0b7bcf58095c2a52da71a21e710de723d7d` resta chiusa
e immutabile. Questo documento non modifica slot, verdetti firmati, metriche,
baseline o rubrica di quella campagna.

## Perimetro del difetto

Quattordici slot arm C sono falliti dopo l'approvazione del piano durante
l'ammissione del worker con:

```text
admission historical effects: offline remote journal audit_idle:
runtimeauthority: guest is not authorized:
offline product verifier: artifact outside trusted roots
```

Slot e run interessati:

| Slot | Run ID | Progetto | Rep | Root fixture corrente |
|---:|---|---|---:|---|
| 5 | `s05-p2-r1-c` | P2 | 1 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s05-p2-r1-c/fixture` |
| 7 | `s07-p3-r1-c` | P3 | 1 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s07-p3-r1-c/fixture` |
| 12 | `s12-p4-r1-c` | P4 | 1 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s12-p4-r1-c/fixture` |
| 14 | `s14-p5-r1-c` | P5 | 1 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s14-p5-r1-c/fixture` |
| 18 | `s18-p3-r2-c` | P3 | 2 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s18-p3-r2-c/fixture` |
| 20 | `s20-p4-r2-c` | P4 | 2 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s20-p4-r2-c/fixture` |
| 22 | `s22-p5-r2-c` | P5 | 2 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s22-p5-r2-c/fixture` |
| 26 | `s26-p1-r2-c` | P1 | 2 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s26-p1-r2-c/fixture` |
| 28 | `s28-p2-r2-c` | P2 | 2 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s28-p2-r2-c/fixture` |
| 33 | `s33-p5-r3-c` | P5 | 3 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s33-p5-r3-c/fixture` |
| 34 | `s34-p1-r3-c` | P1 | 3 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s34-p1-r3-c/fixture` |
| 39 | `s39-p2-r3-c` | P2 | 3 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s39-p2-r3-c/fixture` |
| 41 | `s41-p3-r3-c` | P3 | 3 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s41-p3-r3-c/fixture` |
| 43 | `s43-p4-r3-c` | P4 | 3 | `~/AIorchestrator/m5-measured/20261217T114946Z/slots/s43-p4-r3-c/fixture` |

Tutti e quattordici condividono un solo database/journal SQLite di campagna.
In ogni caso il primo intento storico rifiutato è il primo intento C
`intent_tdjg4wyqrv2tmvdzr29g` (run `s03-p1-r1-c`, fase `settled`, esito
`aborted`), con workspace:

```text
~/AIorchestrator/m5-measured/20261217T114946Z/slots/s03-p1-r1-c/fixture/source
```

Le sue righe effetto storiche includono checkpoint, staging, output, container e
runtime sotto il root fixture `s03`; lo stesso rifiuto vale per gli altri intenti
ed effetti `s03` conservati. Lo slot corrente fidava solo i propri root
`fixture/stages` e `fixture` (e la mappatura guest `/fence` verso il proprio
fixture), quindi ogni path host storico di uno slot C precedente era fuori dai
root fidati correnti.

## Catena ricostruita per `s05-p2-r1-c`

1. `phaseb.ComposeWithCommand` costruisce `offline.NewProductVerifier(db,
   c.Proofs, c.Stages, c.Root)` per lo slot corrente e mappa `/fence` al root
   fixture `s05` corrente.
2. Il journal di host audit mappa ogni intento/effetto storico o pendente con
   `ProductVerifier.MapResource`, che accetta solo i root fidati correnti.
3. All'ammissione del worker il guest chiama il journal remoto `audit_idle`;
   `StorageJournal` dell'host delega a `discovery.Discovery.AuditIdle` tramite
   `hostAuditJournal.History`.
4. La mappatura del workspace del primo intento storico sotto
   `slots/s03-p1-r1-c/fixture` fallisce con
   `offline product verifier: artifact outside trusted roots`.
5. L'errore attraversa la sessione di autorità guest e interrompe `--run` prima
   dell'avvio del worker. Lo stesso percorso si ripete per gli altri tredici
   slot perché il journal condiviso conserva i root C precedenti mentre ogni
   nuovo slot fida solo il proprio fixture root.

Causa radice: un audit di effetti storici scoped alla campagna aveva solo root
fidati locali allo slot; il codice congelato non aveva un registry durevole
posseduto dal coordinatore che legasse ogni run/slot della campagna al proprio
root fixture canonico e alla propria identità fixture.

## Il primo slot C è separato

Lo slot 3, run `s03-p1-r1-c`, non fa parte del rifiuto dei root storici. Ha
superato check, piano, approvazione owner, cicli planner/reviewer e due
tentativi. I reviewer plan e build hanno restituito `REWORK` perché il candidato
registrava `--fail-on-duplicates` in `internal/cli/reconcile.go` ma non lo
consulta nelle decisioni di uscita (inclusi i path batch), quindi un input con
duplicati usciva comunque 0 nonostante l'exit code 4 documentato. Il task è stato
bloccato dopo `max_attempts: 2` con REWORK fondato del supervisore, non per
timeout. Il candidato era incompleto rispetto al requisito P1 e i controlli di
review/supervisione hanno funzionato come previsto; è un esito prodotto, non il
difetto del root registry. Nessuna rubrica, baseline o prompt P1 è stato
modificato.

## Snapshot di integrità delle evidenze preservate

La verifica read-only del 2026-12-17 ha confermato che nessun file originale
della campagna è stato modificato:

- `closure/manifest.sha256` verificato su 869 file; SHA-256 file
  `037476ac866d55d2fee83882edee0986194360950df73f6d7d1cf128d9dcbbf2`.
- `closure/protected-results.sha256` verificato su 90 file in `m5-protected`;
  SHA-256 file
  `a4500972bf8fc2fff8d62b2a2eb9eb0a51da9fefc7d3a5594b9f43827f7df93b`.
- `closure/slots-evidence.sha256` verificato su 37 file evidence; SHA-256 file
  `3dd6c65cbf7001907d7bfe06a3b97f09363cbaf37146edf7838ef5992a652737`.
- `state.db` SHA-256
  `7541dd50a6e755a1c806d8e52f532aa27adbf005702e78970639a7a2a917905f`.
- `report.md` SHA-256
  `ce0c923e70d74dd529e1421130d4d2aed5125f4a7e910a77bc43ffc907ca65cf`.
- 45/45 file risultato protetti firmati verificati con `ssh-keygen -Y verify`
  (`m5-protected`, signer `francesco`) e ogni raw result log corrisponde allo
  SHA-256 registrato.

I controlli grezzi sono preservati fuori dalla campagna in
`~/AIorchestrator/m5-remediation/20261217-campaign-roots/`.
