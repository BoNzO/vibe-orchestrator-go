# ADR 0008 — Release hardening: versions, signals, portable paths

**Status:** accepted · **Date:** 2026-11-20

## Context

E11 closes v1 with release readiness: reproducible binaries, a
stamped version, graceful interruption, Windows-safe path validation
and CI on both Ubuntu and Windows. No behavior change for the engine.

## Decision

- **Stamped versions.** `vibe version` prints the `ldflags`-stamped
  `CORE_VERSION` (`dev` unstamped). `make dist` cross-compiles
  linux/darwin/windows × amd64/arm64 with the stamp and writes
  `SHA256SUMS.txt`; the tag step stays manual and signed.
- **SIGINT/SIGTERM stop between tasks.** The `run` loop uses a
  signal-aware context; every attempt commits atomically, so
  interruption never leaves half-written state.
- **Host-independent path validation.** The storage path rejects
  drive letters, UNC prefixes and `..` on either separator on any
  host, so a config validated on Unix stays safe on Windows.
- **Windows CI runs build, vet and the full test suite.** Tests that
  need the sh quality-gate stub skip explicitly on Windows instead
  of failing; the mandatory gate itself is unchanged.
- **Release process is documented bilingually** (`RELEASE.md`,
  covered by the docs pairing contract) with the §14 checklist
  mapped to exact tests and commands.

## Consequences

- E11: `make dist` + `RELEASE.md` + ADR-0008 complete the v1 roadmap
  (E0–E11). Distribution remains a separate explicit human step.
