# M5 T20 diagnostico R3 (sintesi IT)

Stato: package prospettico **offline verificato; non autorizzato live**. R2 è
chiuso con `T20_R2_FAILED_MANDATORY_PROMPT_BUDGET`; root/DB/journal/evidenze/
package/lock/GO R2 restano preservati e non riutilizzati. R3 è una nuova
identità indipendente; non serve un nuovo rehearsal Podman perché
l'infrastruttura VM è invariata (rehearsal R2 PASS resta evidenza).

- Nuovo Campaign ID indipendente: `m5-t20-diagnostic-r3`
- Nuovo candidato produttivo: `d953a792994a3dcd1a816f4cebcf2b3e8061e21d`
- Package: `~/AIorchestrator/m5-t20-package-r3`
- Package manifest: `60f16dc4d0b016014ba163fad27c07ce90bb42975f144daae85899d23c2322cb`
- Protocollo R3: `430a7c152960d47fe89449a54d7425a67c572075fe5754a63aa26ec715e9cda1`
- Runner: `711ea08e80458de6e1ced0e64598c232b891b7fd1854f2a6da496f972d677800`
- Policy: `c52424b1553a134c72bc702ce131622a48c175cddd62b3412096a981b6ccf860`
- Configs manifest: `07dd356ab4878ffed1906e8990078377302f1582951a3b087824b61b8d10af39`
- Nuovi root/DB/journal/nomi VM (`vibe-m5t20-r3-sXX`) e nuovo lock R3 futuro.

Correzione strutturale: budget prompt misurato in byte UTF-8/caratteri
Unicode/stima token per sezione, composizione condivisa deterministica e
deduplicazione significance-aware, istruzioni globali developer ridotte alle
sole regole trasversali con regole stack in `go-general`/ricette, budget
motivati da report deterministico P1–P5/generico, errore strutturato su
overflow mandatory, validazione fattibilità prompt nei piani e validazione
prompt prima di `BeginTaskAttempt` (nessuno stato running/effetto residuo su
errore pre-lancio). GO R3 resta DRAFT — NOT APPROVED: serve nuovo GO owner
esplicito per l'esecuzione live.
