# ADR 0026 — Incertezza del runtime remoto e fencing

**Stato:** Accettato

**Decisioni correlate:** D5, D8, D29, D36, D37, D40, D45, D47, D50.

## Contesto

Un'operazione Podman remota può proseguire dopo che il client locale è scaduto, si è disconnesso o è terminato.

Una richiesta di inventario riuscita, anche con inventario vuoto, non dimostra da sola che le operazioni di modifica inviate in precedenza siano terminate.

## Decisione

1. Registrare durevolmente l'effetto esterno atteso prima di inviare qualsiasi operazione runtime che modifichi lo stato.

2. Trattare un esito ambiguo di un'operazione remota come un incidente d'integrità.

3. Porre in quarantena persistente il dominio di esecuzione interessato.

4. Negare tutte le nuove ammissioni di esecuzione nel dominio in quarantena, anche dopo il riavvio del controller.

5. Non ripetere mai automaticamente un'operazione il cui esito resta incerto.

6. Non accettare il tempo trascorso, inventari vuoti ripetuti, stringhe di evidenza arbitrarie o la sola conferma dell'owner come prova della quiescenza del runtime.

7. Risolvere la quarantena soltanto tramite una procedura trusted che stabilisca in modo indipendente che le operazioni runtime precedenti non possano produrre altri writer, verifichi la quiescenza del runtime, riconcili gli effetti conservati e registri evidenze durevoli.

8. Se non esiste un meccanismo di fencing verificato, la quarantena resta irrisolta a tempo indefinito. Il comportamento fail-closed è obbligatorio.

9. Conservare tutte le modifiche interrotte, i checkpoint, gli output e la cronologia di audit. Le azioni di recovery distruttive richiedono l'autorizzazione esplicita dell'owner.

10. M1 può dimostrare il contenimento sicuro delle operazioni remote ambigue senza fornire il recupero automatico per tali operazioni. Questo non esenta da alcun requisito futuro di release acceptance.

## Conseguenze

La disponibilità può ridursi dopo errori remoti ambigui.

Per M1 non è obbligatoria ulteriore infrastruttura distribuita.

Le normali esecuzioni offline e gli scenari di crash recuperabili devono continuare a soddisfare i criteri di accettazione originali.

La fattibilità del fencing del runtime resta un blocker tracciato per la release ovunque non sia possibile dimostrare il recupero o i requisiti di accettazione obbligatori.

Non sono consentiti isolamento indebolito, cancellazione automatica della quarantena o fallback all'esecuzione sull'host.
