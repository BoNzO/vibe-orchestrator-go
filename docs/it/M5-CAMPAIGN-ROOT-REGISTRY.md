# Registry root autorizzati di campagna per arm C

Stato: implementato, 2026-12-17. Questa correzione modifica il codice prodotto
solo per campagne future; non riapre e non sostituisce `m5-measured`.

## Contratto

La migrazione `0025_campaign_authorized_roots.sql` aggiunge la tabella
immutabile `campaign_authorized_roots`. Ogni riga lega uno slot C ammesso a:

- `campaign_id`, `run_id`, `slot`;
- il `root` fixture canonico esatto;
- la `fixture_identity` del fixture (il `domain_ref` di autorità usato dal run);
- l'istante di creazione.

Il coordinatore di campagna scrive la riga nella stessa transazione che marca
lo slot `running` (`campaign.Ledger.AdmitRunWithRoot`). I trigger del database
rifiutano inserimenti se lo slot corrispondente non è `running`, e rifiutano
ogni update o delete. Il journal da solo non ha alcun percorso per aggiungere
un root fidato. L'ammissione CLI arm C risolve root canonico e fixture identity
dalla config (caricando il record autorità quando `domain_ref` è omesso dalla
config) prima di ammettere lo slot; l'ammissione A/B resta invariata.

`offline.ProductVerifier.WithCampaignRoots` lega il verifier a una campagna e a
un run corrente. Richiede una riga registrata esatta che corrisponda a root
canonico e fixture identity correnti. `MapRunResource` mappa una risorsa del
journal usando il root registrato per il run della risorsa stessa, inclusi i
path storici `/fence`; rifiuta run non registrato, root di un'altra campagna,
traversal, path malformati e ogni path fuori dal root esatto di quel run. I
controlli esistenti su identità filesystem canonica, hash output, identità
staging, commit/ref candidato, identità runtime ed effetti attesi restano
invariati. La discovery host verifica gli intenti storici tramite
`MapRunResource`; la verifica dello slot corrente mantiene i root locali e la
mappatura guest.

## Casi fail-closed coperti dai test

- Secondo slot C della stessa campagna, journal condiviso e root fixture
  distinti, con riavvio tra gli slot, arriva al worker dopo aver verificato il
  checkpoint storico del primo slot.
- Root di un'altra campagna, run/root non registrato, fixture identity errata,
  disallineamento mappatura guest, root symlink, pubblico/relativo/non pulito/
  mancante, traversal, fuga di path, identità malformata, artefatto symlink,
  artefatto mancante e tipo artefatto errato vengono rifiutati.
- Update/delete del registry e registrazione tardiva dopo lo stop dello slot
  vengono rifiutati.
- I test protetti esistenti fissano ancora mismatch hash output, mismatch
  ref/commit candidato, artefatti storici mancanti/alterati e proprietà
  discovery/root.

## Conseguenza operativa

Una futura campagna misurata dovrà essere congelata e approvata come nuovo
protocollo/commit con nuovo GO; i risultati storici `m5-measured` restano il
record originale del benchmark. Nessuna nuova chiamata live è autorizzata da
questo documento.
