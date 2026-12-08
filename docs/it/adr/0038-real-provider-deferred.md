# ADR 0038 — Evidenza con provider reale differita a M3

Stato: accettato (2026-12-08)

## Contesto
M2 prova isolamento, budget e ciclo delle grant contro il provider sintetico,
senza rete. La prova con provider reale è bloccata da input owner-only (chiave,
evidenza budget 0 USD scoped alla key identity) non disponibili in questo
ambiente.

## Decisione
L'accettazione di M2 non richiede la prova con provider reale. È pianificata
come M3.5 con prerequisiti invariati: path della chiave owner-only, evidenza
budget 0 USD scoped alla key identity, nessuna chiamata fuori dal launcher
protetto.

## Conseguenze
- M2 resta veritiero: l'isolamento è attestato in mock; il gap reale è
  dichiarato, non ignorato.
- L'implementazione (budget guard, `NewRealProviderLauncher`, allowlist modelli)
  resta e ha copertura ermetica.
