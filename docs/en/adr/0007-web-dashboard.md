# ADR 0007 — Embedded web UI and authenticated HTTP

**Status:** accepted · **Date:** 2026-11-20

## Context

E9 gave the platform a CLI but no dashboard: runs could only be
watched from the terminal. E10 adds the local web UI and the v1 HTTP
API over loopback, without introducing cookies, CORS trust, a CDN, or
a JavaScript framework.

## Decision

- **Stdlib server on loopback only.** `vibe serve` binds the validated
  config address (loopback enforced at startup and on flag override)
  and serves the API plus embedded static files. `serve` on a
  non-loopback address is refused, not warned about. IPv6 loopback uses
  the bracketed host:port form.
- **Bearer auth plus same-origin for every mutation.** Reads stay
  public on localhost; POST routes require `Authorization: Bearer`
  with a constant-time comparison against `VIBE_AUTH_TOKEN`, and a
  present `Origin` must exactly match the request host. No CORS
  headers are ever emitted; the token lives in session storage,
  never in a cookie.
- **The token never lives in YAML.** Config validation already
  forbids secrets in config files; the server fails closed when
  auth is required but no token is configured.
- **Events stream with polling fallback.** The event console tails
  `GET .../events/stream` (SSE, resumable via `Last-Event-ID`) and
  falls back to polling the plain events endpoint when
  `EventSource` is unavailable. Both endpoints query by event ID and
  expose the same lower-case JSON fields; SSE uses default message events
  for the dashboard listener.
- **The UI renders only persisted state** (reports, events, pending
  approvals) and drives the same guarded orchestrator paths as the
  CLI: plan approvals, skip decisions, pause and resume. Run creation
  applies the CLI's path and symlink guard before starting planning.
- **Run actions follow the current route.** Navigation clears stale run
  state and disables controls until the selected run loads. Late HTTP
  and event responses from an earlier route are ignored.

## Consequences

- E10 loop: `vibe serve` → overview → run detail (tasks, evidence,
  budget, approvals, event console) → decide without the terminal.
- Remaining: E11 hardening, packaging and release E2E.
