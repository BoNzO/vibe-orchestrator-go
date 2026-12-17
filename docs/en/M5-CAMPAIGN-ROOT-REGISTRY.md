# Campaign authorized-root registry for arm C

Status: implemented, 2026-12-17. This remediation changes the product code for
future campaigns only; it does not reopen or replace `m5-measured`.

## Contract

Migration `0025_campaign_authorized_roots.sql` adds the immutable
`campaign_authorized_roots` table. Each row binds one admitted C slot to:

- `campaign_id`, `run_id`, `slot`;
- the exact canonical fixture `root`;
- the fixture `fixture_identity` (the authority `domain_ref` used by the run);
- creation time.

The campaign coordinator writes the row inside the same transaction that marks
the slot `running` (`campaign.Ledger.AdmitRunWithRoot`). The database triggers
refuse inserts unless the matching slot is currently `running`, and refuse
every update or delete. The journal alone has no path to add a trusted root.
Arm C CLI admission resolves the config's canonical root and fixture identity
(loading the authority record when `domain_ref` is omitted from the config)
before admitting the slot; A/B admission remains unchanged.

`offline.ProductVerifier.WithCampaignRoots` binds a verifier to one campaign
and one current run. It requires an exact registered row matching the current
canonical root and fixture identity. `MapRunResource` maps a journaled resource
using the root registered for that resource's own run, including historical
`/fence` paths; it rejects an unregistered run, a root from another campaign,
traversal, malformed paths and any path outside that run's exact root. The
existing checks on canonical filesystem identity, output hash, staging
identity, candidate commit/ref, runtime identity and expected effects remain
unchanged. Host discovery audits historical intents through
`MapRunResource`; the current slot's own verification keeps its slot-local
roots and guest mapping.

## Fail-closed cases covered by tests

- Second C slot in the same campaign, shared journal and distinct fixture
  roots, with a restart between slots, reaches its worker after auditing the
  first slot's historical checkpoint.
- Foreign-campaign root, unregistered run/root, wrong fixture identity, guest
  mapping mismatch, symlink root, public/relative/unclean/missing root,
  traversal, path escapes, malformed identity, symlink artifact, missing
  artifact and wrong artifact type are refused.
- Registry update/delete and late registration after the slot stopped are
  refused.
- Existing protected tests still pin output hash mismatch, candidate ref/commit
  mismatch, missing/altered historical artifacts and discovery/root ownership.

## Operational consequence

A future measured campaign must be frozen and approved as a new protocol/commit
with a new GO; the historical `m5-measured` results remain the original
benchmark record. No new live calls are authorized by this document.
