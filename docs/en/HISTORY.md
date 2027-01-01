# Historical archive

The archive is the Git tree at
[`ef603b855a02759d420fe40964b0df80ec0116c4`](https://github.com/BoNzO/vibe-orchestrator-go/tree/ef603b855a02759d420fe40964b0df80ec0116c4).
The [SHA-256 inventory](../history/SHA256SUMS) lists the transferred files at
their original paths. It covers historical root reports and review artifacts,
the standalone R24–R69 packages, their old tests and two M0 prototypes.
Git retains the original links and file modes at that revision.

Recover a single artifact with `git show REVISION:PATH`. To verify the entire
inventory from a full clone, run these commands from the repository root.

```sh
revision=$(cat docs/history/REVISION)
inventory="$PWD/docs/history/SHA256SUMS"
target=$(mktemp -d)
git archive "$revision" | tar -xf - -C "$target"
(cd "$target" && shasum -a 256 -c "$inventory")
```

The owners also hold a private local tar snapshot outside the worktree.
CI uses the pinned Git object and the committed inventory, so the tests need
the full Git history and can run offline without that local archive.
The expected package identities and digests live in
[`m5-package-expectations.json`](../../tests/testdata/m5-package-expectations.json).
They were fixed before the move from the prior test literals and the pinned
tree. The tests read them independently of the campaign modules under test.

T20 contracts and other files still read by active tests or production scripts
remain in the working tree. In particular T20 imports the frozen R69 renderer.
Current campaign administration, the evaluator, the baselines and safety
controls stay in place. Archived runners are inspected offline, without
executing their campaign entry points. See the [M5 release status](M5-RELEASE-STATUS.md)
for eligibility and governance.
