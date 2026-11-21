// Package live pins the contract with the real OpenCode CLI. It is not
// part of the hermetic gate: it needs the `opencode` binary (and network
// only for the provider package cache) and is skipped unless VIBE_LIVE=1.
// Run it with `make check-live`.
package live
