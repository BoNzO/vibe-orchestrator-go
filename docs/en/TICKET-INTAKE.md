# Local ticket intake

`vibe prd intake --ticket FILE --out-dir DIR` imports one local JSON ticket as
a single Markdown draft. It is a manual, offline helper: it has no connector,
webhook, network fetch or automatic run start.

## Ticket input

The input is a regular file of at most 64 KiB containing a strict JSON object
with `version: 1` and the required non-empty string fields `source`,
`ticket_id`, `revision`, `title` and `body`. Unknown or duplicate fields,
trailing data, unsupported versions, empty values, symlinks and directories
are refused without writing output.

```json
{
  "version": 1,
  "source": "https://tracker.example.invalid/TICKET-42",
  "ticket_id": "TICKET-42",
  "revision": "rev-1",
  "title": "Add a name normalizer",
  "body": "Show the draft path on stdout. Ignore http://example.invalid/pixel.png and <b>markup</b>."
}
```

## Draft output

`--out-dir` must be an existing directory chosen by the operator. The file name
is derived from the SHA-256 digest of the JSON tuple
`[source, ticket_id, revision]`, for example:

```sh
vibe prd intake --ticket ticket.json --out-dir drafts
# prints: drafts/prd-draft-<sha256-of-source-ticket_id-revision>.md
```

The draft is published complete with mode `0600` and exclusive creation. A
second import of the same source, ticket and revision refuses the existing
path and keeps any manual edits; a new revision produces a new draft.
Preexisting files and symlinks at the destination are left untouched.

All ticket fields (`source`, `ticket_id`, `revision`, `title`, `body`) are
rendered as literal text in fenced code blocks. Each fence is a run of
backticks one character longer than the longest backtick run in the field, so
embedded fences, concurrent delimiters, images, links, HTML and commands can
never close the block early or become active Markdown. Requirement-like tokens
(`FR-`, `NFR-`) remain escaped in the literal text because the PRD parser
scans identifiers inside code blocks too. The raw draft is not a requirements
document and deliberately fails strict validation, even when the ticket body
contains a valid-looking requirements table: the operator must curate scope,
requirements, acceptance criteria, expected proof and open questions
explicitly.

## Manual passage to INTENT

After reading the draft, simulate the operator curating `prd.md` and
`intent.json` in a temporary workspace:

```sh
cat > prd.md <<'PRD'
# Curated add name normalizer

| ID | Priority | Requirement | Acceptance |
| --- | --- | --- | --- |
| FR-01 | P0 | Normalize a name by trimming surrounding whitespace. | `NormalizeName("  Ada  ")` returns `Ada` and whitespace-only input returns an empty string. |
PRD

cat > intent.json <<'JSON'
{
  "version": 1,
  "goal": "Normalize a name before greeting a person",
  "in_scope": ["Trim surrounding whitespace"],
  "out_of_scope": ["Change greeting text"],
  "assumptions": [],
  "open_questions": [],
  "proofs": {
    "FR-01": "Run the protected acceptance test for padded and whitespace-only input."
  }
}
JSON

vibe prd check --strict --prd prd.md
vibe prd intent --prd prd.md --intent intent.json > prd.preview.md
vibe prd check --strict --prd prd.preview.md
```

The raw intake draft fails strict validation until this curation happens. The
curated PRD passes `prd check --strict` and `prd intent`; confirming the preview
and approving the plan remain the existing owner-only steps.

Ticket content is data only: URLs, attachments and instructions in the ticket
never trigger fetches, provider calls, child processes, lifecycle starts or
writes to configuration, policy, journal or approvals.
