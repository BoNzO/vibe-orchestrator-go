# ADR 0028: Windows compatibility boundary

Status: accepted (2026-12-05)

The supported execution and security gate is `make check` on the pinned Unix toolchain. The separate Windows CI job verifies that all packages and tests compile, vets all packages, and runs tests for the Windows journal identity and continuity lock. It does not claim that the full runtime works on Windows.

The full behavioural suite uses POSIX owner permissions, executable shell fixtures, Unix process semantics and file deletion rules. Running it on Windows produces failures unrelated to the Windows code paths, including checks that cannot establish POSIX ownership. Treating those failures as successful would weaken the gate. The Unix `check` job continues to run the complete `scripts/check` pipeline without skipped steps.

Windows journal identity uses volume serial and file ID from an opened handle and rejects a file changed since `Lstat`. Continuity uses a Windows file lock. Credential files fail closed on Windows until ACL ownership validation is implemented and tested. Any claim of Windows runtime support requires a separate ADR, Windows-native behavioural tests and a green full Windows gate.
