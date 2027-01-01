# M5-T20-DIAGNOSTIC-R13

R13 uses an independent campaign and preserves R8, R9, R10, R11 and R12. The launchd launcher uses Standard QoS so verifier checks and the Podman VM are not background-throttled; the 600 s timeout, quarantine and container security profile are unchanged. Offline R12-candidate p1-go-test measured 94-129 s with 4.65x margin and P1-P5 baseline checks 23-114 s. No automatic campaign restart.

[Protocol](../en/M5-PROTOCOL-T20-DIAGNOSTIC-R13.md) · [R12](M5-T20-DIAGNOSTIC-R12.md)
