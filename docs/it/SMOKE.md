# Smoke test con agente reale (manuale, una run)

La suite ermetica usa una fake CLI e ignora i prompt: prova l'orchestrazione,
non il contratto prompt → schema → agente → output. Solo un agente reale
verifica quel contratto. Il dispatcher di prodotto rifiuta gli ingressi
generali (`vibe plan`, `vibe run`, …) per design; il percorso reale
**supportato** è il lifecycle offline:

```
vibe offline run-plan   # un piano deterministico approvato dall'owner, isolato
vibe offline resume / recover-result
```

Eseguilo prima di una release e dopo ogni modifica a prompt, schemi, config
degli agenti o adapter.

## Prerequisiti

- Toolchain Go allineata alla CI (`go version`).
- Immagine OpenCode Linux arm64 pinned e relay costruito da questo albero
  (`GOOS=linux GOARCH=arm64 go build -o dist/vibe-m2-relay ./cmd/vibe-m2-relay`),
  con il suo SHA-256.
- Podman rootless raggiungibile tramite una connessione dedicata.
- **Provider reale**: key file owner-only (assoluto, canonico, 0600, senza
  symlink, 1..4096 byte stampabili) e i cap che autorizzi; vedi
  `docs/it/M3-5-REAL-PROVIDER-RUNBOOK.md`. Rehearsal a costo zero: punta
  `--m2-provider-upstream` a un server sintetico loopback (non-loopback è
  rifiutato).

## Procedura (provider reale)

1. Crea un repo git usa-e-getta con `./scripts/check` verde e una tabella
   requisiti con `FR-01` → `greeting.txt` (una riga `hello`).
2. Scrivi il piano JSON deterministico (un task, `expected_files:
   ["greeting.txt"]`, verifica `./scripts/check`) e una run dir privata.
3. Esegui la pipeline isolata con approvazione esplicita e cap:

   ```bash
   vibe offline run-plan \
     --db <state.db> --control <control> --stages <stages> \
     --records <records> --proofs <proofs> \
     --connection <dedicata> --podman "$(command -v podman)" \
     --image-id sha256:<immagine-opencode-pinned> \
     --m2-real-provider --m2-provider-key-file <key-owner> \
     --m2-real-ack owner-authorized-real-provider \
     --m2-max-requests 4 --m2-max-cost-usd 0.50 \
     --m2-relay-binary <relay> --m2-relay-sha256 <sha256> \
     --run smoke-1 --run-dir <run-dir> --plan plan.json --prd prd.md \
     --approve-plan --workspace <repo> --baseline <commit> \
     --agent build --model vibe-gateway/glm-5.3 --message "<task bounded>"
   ```

4. Atteso: exit 0, intent settled, result verificato e file atteso nello stage;
   il comando si ferma a `verifying` (review e gate sono passi separati).
   Ispeziona `state.db` per ledger del gateway e revoca grant.
5. `git status` non deve mostrare artefatti di runtime; lo state DB vive fuori
   dal worktree.

## Triage

| Sintomo | Causa probabile |
|---|---|
| `isolation unavailable` | ingresso rifiutato (`vibe plan`/`run`): usa `offline run-plan` |
| `provider usage preflight refused the run` | meter non pronto/rate-limited; niente retry cieco |
| `invalid request` nel log gateway | forma richiesta fuori allowlist engine |
| incidente `launch_uncertain` | qualsiasi errore del launcher: quarantena by design; riconciliare prima del retry |
| `invalid event stream` | eventi JSON malformati (il rumore CLI è ignorato; i difetti JSON sono fatali) |

## Fixture sintetica Evidence per Mission Control

Usa questa fixture per provare il server reale `/v2` senza provider, Podman
o journal dell’operatore. Il test applica le migrazioni incluse nel candidato
ed esporta journal SQLite nuovi solo se riceve un percorso di output.

```sh
proof_root=$(mktemp -d)
VIBE_BROWSER_FIXTURE_OUT="$proof_root/fixtures" \
  GOTOOLCHAIN=local GOPROXY=off \
  go test ./internal/web -run '^TestBrowserEvidenceFixtures$' -count=1 -v
GOTOOLCHAIN=local GOPROXY=off go build -o "$proof_root/vibe" ./cmd/vibe
```

Ogni directory di scenario contiene `vibe.yaml`, `state.db` e `scenario.json`.
I journal contengono solo dati sintetici. Per ispezionare uno scenario
esegui dalla radice del repository con una porta locale libera.

```sh
(
  cd "$proof_root/fixtures/current" || exit
  export VIBE_AUTH_TOKEN="$(python3 -c 'import secrets; print(secrets.token_hex(32))')"
  "$proof_root/vibe" serve --config vibe.yaml --bind 127.0.0.1 --port 8789
)
```

Apri `http://127.0.0.1:8789/v2`, seleziona `run-e2e` e usa il pannello
Evidence. Confronta candidato, digest di verifica e applicabilità con
`scenario.json`. La fixture `current` è completata e ha un manifest run-scope
pienamente applicabile dal test Go di accettazione protetto. Confronta
SHA-256 e copertura funzionale del suo `delivery-manifest.json` nella
directory della fixture. La dashboard mostra il riepilogo di verifica.
Ferma il server locale con Ctrl-C prima di cambiare fixture.

Servi `historical` allo stesso modo. La run sta verificando un candidato
più recente. Il precedente manifest verde resta visibile come storico
e inapplicabile, con motivo `candidate_changed`. Questa fixture non ha un
manifest di consegna. Il test browser deve trattare i badge dei criteri
passati come evidenza storica. Leggi ID e digest nei file generati per
l’export specifico. Una rigenerazione produce journal e ID di manifest di verifica nuovi.
L’ID della run resta `run-e2e` in ciascun journal.

Il test della fixture funziona senza un browser installato. Predisponi
Playwright, Chromium e il supporto video/trace per l’harness browser separato
quando le relative versioni saranno fissate.

## Prova browser facoltativa di Mission Control (`make check-browser`)

`make check-browser` è una prova browser riproducibile sulla vera dashboard
`vibe serve` (`/v2`) e sulle fixture sintetiche della Fase 2A. È
deliberatamente fuori da `make check` e dalla CI; un prerequisito mancante
fallisce con diagnosi ed exit nonzero, mai uno skip.

Provisioning una volta sull’host (Node 22 e Go 1.27.5 fissati da questo
repository; Playwright 1.66.1 è fissato da `tests/browser/package-lock.json`):

```sh
cd tests/browser
npm ci
npx playwright install chromium   # Chromium, headless shell e ffmpeg associati
cd ../..
export PATH="$HOME/sdk/go1.27.5/bin:$HOME/go/bin:$PATH"
```

Esecuzione esplicita (un solo worker, zero retry, timeout dichiarati; solo
loopback; nessun provider, credenziale, VM o bundle pilot promosso):

```sh
make check-browser
# opzionale altrove, directory nuova assoluta fuori dal checkout:
VIBE_BROWSER_PROOF_OUT="$TMPDIR/vibe-browser-proof/manual-1" make check-browser
```

Cosa fa: costruisce `./cmd/vibe` dal checkout in prova, rigenera journal nuovi
con `TestBrowserEvidenceFixtures`, avvia `vibe serve` su `127.0.0.1` con porta
libera e token sintetico solo nel processo server, apre un contesto Chromium
nuovo per scenario (nessun profilo personale), limita le richieste della pagina
all’origine della fixture e ferma browser e server anche in caso di errore.
Percorso `/v2` -> `run-e2e` -> Evidence:

- `current` tre volte con journal/profilo nuovi: `completed`, commit candidato
  esatto, digest del manifest di verifica, applicabilità piena e `FR-01`
  soddisfatto; lato runner `delivery-manifest.json` per SHA-256, candidato e
  legame della prova coerenti con `scenario.json`.
- `historical`: `verifying`, candidato nuovo, avviso esplicito di evidenza
  storica e `no (candidate_changed)`; nessun delivery manifest presente. Un
  eventuale badge verde storico viene osservato, non trattato come prova
  attuale.
- negativo intenzionale: il harness riesegue `current` con un digest atteso
  errato; il figlio esce nonzero sull’asserzione prevista `verification
  manifest digest` e conserva il trace locale.

La directory privata di output contiene `result.json` (revisione Vibe, SHA-256
del binario, scenari, verdetto), un video positivo (`video.webm` da contesto
browser chiuso) e il `trace.zip` del negativo; entrambi validati offline
(firma WebM/EBML e integrità ZIP). Nessun artefatto browser nel checkout e
nessuna nuova API di download dashboard.
