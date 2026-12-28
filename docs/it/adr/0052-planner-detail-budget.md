# ADR 0052 — Ripartire lo spazio dei dettagli entro il limite del task

Implementata il 28 dicembre 2026. Si applica ai futuri piani secondo I190, I196 e I254.

R18 si è fermata alla terza risposta del primo blocco di dettagli. L'ultimo
errore indica 443 caratteri contro 400. Entrambi i prompt di retry chiedevano
campi nominati ma ripetevano le indicazioni per la lista originale. Mancano
prove che le risposte precedenti superassero 400 o che l'ultimo task rientrasse
nel limite totale.

La descrizione ammette 512 punti di codice Unicode nei due formati e nel
piano assemblato. Al massimo restano 388 caratteri sui 900 totali per i
criteri, da uno a quattro con massimo 160 ciascuno. Gli obiettivi suggeriti
sono 240 per la descrizione e 100 per criterio. Restano due retry con
campi nominati e feedback sanificato. Nessun troncamento o requisito scartato.

Il limite di 512 offre margine sul caso osservato. Non è un percentile
misurato. Poiché Unicode può richiedere più byte per carattere, i controlli
in byte prima di approvazione e lancio restano obbligatori. I verdetti
storici restano invariati. Le regressioni usano testo sintetico di pari lunghezza.
