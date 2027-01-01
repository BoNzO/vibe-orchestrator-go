# ADR 0045 — Safe baseline symlinks in workspace export and import

Status: accepted (2026-12-15) — implementation with I137

## Context

M1.4 and M1.6C4 excluded all Git symlinks from baseline export and candidate import. Real benchmark baselines contain safe relative directory links, for example `.agents/skills -> ../skills/.agents`. Rejecting every link blocks legitimate repositories without protecting a trust boundary: an absolute, escaping, dangling or metadata-targeted link is the unsafe case.

## Decision

- A baseline may contain Git mode `120000` entries. The target must be a non-empty relative path of at most 4096 bytes using the portable path subset, with no NUL, newline or backslash; it must resolve lexically inside the repository, contain no `.git` or reserved component, resolve to an existing baseline file or directory (not another symlink), and not be dangling.
- Baseline export materializes the exact symlink and counts its target bytes toward existing limits. Candidate import preserves baseline symlinks; an explicit deletion or replacement by a regular agent file is still authorized by the change list. Agent-created symlinks, hardlinks, special files and device crossings remain rejected.
- Verification snapshots preserve and hash symlink entries without following them or changing their permissions. Gitlinks/submodules remain rejected.

## Tests and invariant

- `TestCandidateBaselineSymlinkPolicy`, `TestExportBaselineSafeSymlink`, `TestTransportVerifierUsesMappedSnapshot` (I137).

## Consequences

- Existing symlink rejection tests are narrowed to unsafe targets and candidate-created links.
- No symlink chain support; a link to another symlink is refused.
