# Archivio storico

L'archivio è l'albero Git al commit
[`ef603b855a02759d420fe40964b0df80ec0116c4`](https://github.com/BoNzO/vibe-orchestrator-go/tree/ef603b855a02759d420fe40964b0df80ec0116c4).
L'[inventario SHA-256](../history/SHA256SUMS) elenca i file trasferiti con
i percorsi originali. Comprende report storici e artefatti di review dalla
radice, i pacchetti R24–R69 indipendenti, i vecchi test e due prototipi M0.
Git conserva i link e i permessi originali a quella revisione.

Recupera un singolo artefatto con `git show REVISION:PATH`. Per verificare
l'intero inventario da un clone completo, parti dalla radice del repository.

```sh
revision=$(cat docs/history/REVISION)
inventory="$PWD/docs/history/SHA256SUMS"
target=$(mktemp -d)
git archive "$revision" | tar -xf - -C "$target"
(cd "$target" && shasum -a 256 -c "$inventory")
```

Gli owner conservano anche una copia tar privata fuori dal worktree.
La CI usa l'oggetto Git fissato e l'inventario versionato, quindi i test
richiedono la cronologia Git completa e funzionano offline senza la copia
locale. Identità e digest attesi dei pacchetti sono in
[`m5-package-expectations.json`](../../tests/testdata/m5-package-expectations.json).
Prima del trasferimento sono stati fissati dalle costanti dei test precedenti
e dall'albero Git. I test li leggono indipendentemente dai moduli verificati.

I contratti T20 e gli altri file ancora letti dai test attivi o dagli script di
produzione restano nel worktree. T20 importa in particolare il renderer R69
congelato. Restano anche l'amministrazione delle campagne, l'evaluator,
le baseline e i controlli di sicurezza. I runner archiviati sono ispezionati
offline, senza avviare campagne. Per idoneità e governance consulta lo
[stato del rilascio M5](M5-RELEASE-STATUS.md).
