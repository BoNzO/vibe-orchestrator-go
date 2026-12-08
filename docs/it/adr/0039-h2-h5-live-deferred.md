# ADR 0039 — Matrici live H.2–H.5 differite a M3

Stato: accettato (2026-12-08)

## Contesto
H.1 è PASS con attestazioni live. H.2–H.5 richiedono matrici di probe live
complete (filesystem/credenziali, rete/registries, limiti/lifecycle, ingress e
ambiente pinnato). La copertura ermetica di worker, gate, sottoinsieme rete e
ingress esiste già.

## Decisione
I criteri di uscita M2 sono ri-scopati: le matrici live H.2–H.5 passano a M3
come debito esplicito, nell'ordine M3.1 H.2, M3.2 H.3, M3.3 H.4, M3.4 H.5,
M3.5 real-provider, M3.6 GO completo. Nulla è rimosso dal contratto: cambia solo
la tempistica dell'evidenza, dichiarata.

## Conseguenze
- Nessuna invariante indebolita.
- Il lavoro differito è pianificato e visibile in ACCEPTED-RISKS.
