# ADR 0028: confine di compatibilità Windows

Stato: accettato (2026-12-05)

Il gate di esecuzione e sicurezza supportato è `make check` con la toolchain Unix pinned. Il job CI Windows separato verifica la compilazione di tutti i package e dei test, esegue `go vet` e prova l'identità journal e il lock di continuità specifici di Windows. Non dichiara che l'intero runtime funzioni su Windows.

La suite comportamentale completa usa permessi POSIX del proprietario, fixture shell eseguibili, semantica dei processi Unix e regole di cancellazione dei file. Su Windows produce errori non legati ai percorsi di codice Windows, inclusi controlli che non possono stabilire la ownership POSIX. Considerare tali errori come successo indebolirebbe il gate. Il job Unix `check` continua a eseguire l'intera pipeline `scripts/check` senza salti.

L'identità journal Windows usa seriale del volume e file ID da un handle aperto e rifiuta un file cambiato dopo `Lstat`. La continuità usa un lock Windows. I file credenziale falliscono chiusi su Windows finché la verifica ACL del proprietario non sarà implementata e testata. Qualsiasi dichiarazione di supporto runtime Windows richiede un ADR separato, test comportamentali Windows nativi e un gate Windows completo verde.
