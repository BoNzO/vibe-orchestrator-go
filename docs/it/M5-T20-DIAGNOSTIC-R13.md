# M5-T20-DIAGNOSTIC-R13

R13 usa una campagna indipendente e preserva R8, R9, R10, R11 e R12. Il launcher launchd usa QoS Standard affinché i check verifier e la VM Podman non siano rallentati dal throttling background; timeout 600 s, quarantena e profilo sicurezza container restano invariati. Misure offline p1-go-test sul candidato R12: 94-129 s con margine 4,65x e check baseline P1-P5 23-114 s. Nessun riavvio automatico della campagna.

[Protocol](../en/M5-PROTOCOL-T20-DIAGNOSTIC-R13.md) · [R12](M5-T20-DIAGNOSTIC-R12.md)
