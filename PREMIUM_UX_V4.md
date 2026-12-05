# Premium UX v4 — release notes

Base: Vibe Orchestrator Run Inspector v3 (Go server + static HTML/CSS/vanilla JavaScript).

## Changes

- Skeleton loaders for run metrics and table, with `aria-busy` and reduced-motion support.
- Distinct first-run, no-match, and network-failure states with relevant actions.
- Empty task and approval states; event console shows a deliberate idle state.
- Accessible non-blocking toasts for common operational outcomes/errors; visible pending treatment for manual refresh.
- Refined interactions and surface hierarchy: hover, active, focus-visible, input focus, buttons, cards, shadows.
- `/` focuses the run search when not typing; Escape blurs search.
- Creation input restoration when the run fails before being persisted.

No external UI library, CDN, or backend/API route change.

## Verification

- `node --check internal/web/static/app.js` succeeds.
- No duplicate HTML ids found.
- Go package tests could not complete in this environment due to unavailable network access to Go dependencies.
- Not validated with interactive browser end-to-end tests.
