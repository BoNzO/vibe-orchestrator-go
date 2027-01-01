# ADR 0054 — Vibe project name

Use **Vibe** for the product and `vibe` for the executable and target
repository slug. The target module path on the current hosting account is
`github.com/BoNzO/vibe`.

The executable already uses the chosen name. The current remote slug is
`vibe-orchestrator-go` and the Go module is
`github.com/BoNzO/vibe-boilerplate-go`. Treat the remote rename and Go
module migration as one coordinated release operation. An owner with
repository administration access must verify slug availability, redirects,
CI, release links and consumers before changing the import path.

Keep the historical Git tree and its paths unchanged. Name migration applies
to the active tree, including import paths and linker flags. Compile and
verify the CLI and release builds before publishing the name change.
