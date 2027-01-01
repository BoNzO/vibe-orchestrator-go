# Confirm intent before planning

Use this template when a ticket leaves scope, assumptions, or expected proof
implicit. Create the PRD and intent sheet locally. The owner reviews the
preview before it becomes the PRD used for planning.

## Templates

```markdown
# Show evidence for a completed run

| ID | Priority | Requirement | Acceptance |
| --- | --- | --- | --- |
| FR-01 | P0 | Show the candidate for a completed run | The Evidence view shows the expected candidate commit. |
```

Save the following as `intent.json` and adapt the values.

```json
{
  "version": 1,
  "goal": "Show an operator which candidate was verified",
  "in_scope": ["Read evidence for a completed run"],
  "out_of_scope": ["Start, approve or modify a run from this view"],
  "assumptions": ["The local journal contains a completed synthetic run"],
  "open_questions": [],
  "proofs": {
    "FR-01": "Open the completed run and compare the displayed commit with the fixture."
  }
}
```

Each requirement ID in the PRD needs a requirements-table row with acceptance
criteria and exactly one proof expectation in the sheet. Include the
`out_of_scope`, `assumptions` and `open_questions` arrays. An empty array means
there are no entries. Resolve any open question with the owner before preparing
the final preview. Proof expectations describe what to test. The verification
policy and observed evidence still determine delivery.

## Preview and confirm

Use a fresh destination for the preview.

```sh
vibe prd intent --prd prd.md --intent intent.json > prd.preview.md
vibe prd check --strict --prd prd.preview.md
```

The helper prints the original PRD followed by the intent and a Mermaid view
of its requirements. It reads two local files and writes only to stdout on
success. Rendering a diagram is optional.

After the owner confirms the preview, use those exact Markdown contents for
the lifecycle JSON `prd` field, or pass the confirmed file as `prd_file` to
pilot setup when preparing a new fixture. Then use the usual lifecycle plan and
explicit plan approval before execution. Existing PRDs can still be planned
directly through the usual workflow.
