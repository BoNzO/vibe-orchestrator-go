# Agent Requirement Document — Template opzionale

**Stato: opzionale, mai un formato obbligatorio.** Aggiungere queste sezioni a
una PRD migliora il contesto del task; ometterle non cambia nulla e ogni PRD
esistente resta valida. Le sezioni mappano campi già letti dalla piattaforma:
qui non nasce alcuna nuova macchina a stati né alcun nuovo servizio.

## Sezioni (tutte opzionali)

```markdown
## Problema di business e impatto
Cosa cambia se funziona; l'esito misurabile.

## Stato attuale
Come si fa il lavoro oggi, passo per passo, inclusi i sistemi usati.

## Scope proposto dell'agente
Cosa fa l'agente, cosa resta umano e cosa è esplicitamente fuori scope.

## Guardrail e revisione umana
- azioni solo umane: ...
- azioni irreversibili: mai / richiedono approvazione
- percorso di escalation: ...

## Valutazione e criteri di successo
- criteri di accettazione per riga requisito (tabella `| ID | priorità | requisito | acceptance |`)
- varianti difficili e casi limite noti
- tolleranza all'errore per severità (critical / medium / low)

## Diritti di accesso
- lettura: ...
- scrittura: ...
- solo umano: ...

## Sicurezza e governance
Sensibilità dei dati, gestione credenziali, gate obbligatori.

## Ruoli, rischi e tempi
Owner della decisione, revisori e rischi che possono bloccare la consegna.
```

## Passi deterministici e agentici

Classificare ogni passo prima del piano (il planner registra la suddivisione):

| Tipo di passo | Owner | Regola |
|---|---|---|
| Trasformazione a regole fisse, controlli di formato/schema, aritmetica | **codice** | mai un agente |
| Gate, accettazione, decisioni di rilascio | **verifica trusted** | già deterministico |
| Interpretazione, ambiguità, riparazione multi-step | **agente (Y)** | dentro l'isolamento |
| Giudizio residuo su azione irreversibile | agente + checkpoint umano | guardrail di questo documento |

Un passo marcato deterministico che solo un agente può soddisfare è un finding
di review, non un errore a runtime: si corregge il piano, non la definizione.

## Come lo usa la piattaforma

- La readiness (`vibe prd check --strict`, `execution.require_acceptance_criteria`)
  può richiedere un valore di acceptance su ogni riga requisito; non riscrive
  mai la PRD.
- I diritti di accesso mappano su mount e capability dei ruoli; i guardrail sul
  confine di tool policy; la tolleranza all'errore sui pesi di valutazione.
- Nulla in questo template è imposto interpretando prosa: solo la tabella dei
  requisiti è letta dalla macchina.
