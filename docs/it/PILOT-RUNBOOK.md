# Runbook del pilot privato mono-host

Usa il bundle Darwin ARM64 su un Mac con una macchina Podman ARM64 dedicata.
Esegui una run alla volta. Separa prefisso di installazione, stato, chiave di
firma e destinazione dei backup. La dashboard resta su loopback.

1. Compila dal commit pulito di rilascio con Go 1.27.5. Imposta
   `VIBE_PILOT_SIGNING_KEY` alla chiave privata già controllata dall’owner e
   `PILOT_IMAGES_FILE` a un inventario di due righe, una per ruolo (`developer`,
   `verifier`), nel formato `ruolo=registry/repo@sha256:<digest>,sha256:<image-id>`.
   Il tag prima di `@sha256:` è facoltativo e resta nell’inventario firmato.
   Podman scarica e ispeziona l’immagine per digest. Registra entrambi i digest
   delle effettive immagini Linux ARM64. Esegui `make pilot-dist`.
2. Da una copia fidata di `vibe-pilot`, esegui
   `vibe-pilot verify --bundle "$bundle" --trusted-key "$pub"` e
   `vibe-pilot install --bundle "$bundle" --prefix "$prefix" --trusted-key "$pub"`.
   Ottieni la chiave pubblica separatamente dal bundle. Tieni la chiave privata
   fuori dall’installazione e dalla share. Se serve una chiave nuova, esegui
   una volta `vibe-pilot keygen --out "$keys"` e fissa il `pilot-key.pub` prodotto.
3. Esegui `vibe-pilot setup --request setup.json --trusted-key "$pub"`. Usa un
   percorso assoluto a un repo locale, il commit di baseline completo, nuova
   destinazione e ID, il bundle verificato e installato, i test protetti e i
   criteri, e campi `phaseb.Config` per macchina dedicata e profilo sintetico o
   personale. Usa una VM dedicata configurata per montare la `share`
   restituita su `/fence`. Un riavvio mantiene la sorgente di mount configurata.
   Se punta a un’altra directory, prepara una macchina con nome nuovo e mount
   corretto prima di finalizzare. Conserva macchine e stato esistenti.
   Esegui `vibe-pilot finalize --state-root "$state"`. Per il
   profilo reale prepara prima il file credenziali sull’host, fuori dalla share
   e con permessi `0600`. Setup e finalizzazione non chiamano il provider.
4. Prepara una richiesta di preflight privata con `config_path`, `bundle_dir`
   e `min_free_bytes` positivo. Usa la configurazione lifecycle finalizzata.
   Se mancano le immagini e le registry sono autorizzate, esegui
   `vibe-pilot provision-images --request preflight.json --trusted-key "$pub"`,
   che usa la stessa storage guest di lifecycle. Poi esegui
   `vibe-pilot preflight --request preflight.json --trusted-key "$pub"`.
   Il preflight completo è per una fixture nuova. `vibe lifecycle --check`
   valida la configurazione separatamente dalla verifica VM.
5. Dopo GO esplicito, usa il `vibe` installato con
   `lifecycle --config "$state/lifecycle.json" --plan --authorize-provider`
   per il profilo personale. Per il sintetico ometti l’autorizzazione.
   Controlla il piano e usa `vibe approve` con l’ID di approvazione esplicito
   e `storage.path: state.db` dallo YAML generato. Poi avvia
   `lifecycle --config "$state/lifecycle.json" --run`. Entrambe le azioni
   reali richiedono il preflight quota integrato. Controlla il legame del
   manifest di consegna al candidato finale e il journal prima di una nuova run.
6. Ferma il lifecycle e attendi la risoluzione degli effetti prima del backup.
   Esegui `vibe-pilot backup --state-root "$state" --dest "$checkpoint"` e
   registra a parte il digest del manifest. Esegui
   `verify-backup --dir "$checkpoint"` e confronta il digest col valore
   registrato. Usa `resume-admissions` solo sullo stato originale e dopo aver
   controllato il journal. `restore --backup "$checkpoint" --dest "$restore"`
   crea un archivio da ispezionare e verificare. I file di configurazione
   conservano i percorsi originali come evidenza. Lo stato ripristinato non
   può riprendere inferenza o riusare l’identità originale.
7. Per tornare a un binario compatibile, mantieni sospeso lo stato corrente e
   passa chiave fissata, prefisso, versione precedente e `--state-root` a
   `rollback`. Seleziona il binario dalla directory restituita. Se lo schema
   è diverso o ci sono effetti incerti, conserva stato originale e checkpoint.
   Il ritorno a uno stato eseguibile dopo una modifica dello schema richiede
   una procedura qualificata separata.

In caso di incidente ferma il lifecycle, revoca la credenziale presso il
provider e conserva stato, journal ed evidenze. Mantieni sospese le ammissioni
finché ci sono effetti irrisolti. Non rieseguire richieste da un backup.
