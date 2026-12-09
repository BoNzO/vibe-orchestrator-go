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
