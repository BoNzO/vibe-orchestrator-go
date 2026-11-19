# Commit and docs sync

Conventional Commits: `feat|fix|refactor|docs|test|chore` plus scope.
Example: `docs(manual): qualities and style`. Never rewrite published history.

After changing commands, tools, or mechanics: update the touched docs
(`README.md` with a "Last updated" date, command `description` fields) and
commit. Never leave docs behind the actual behavior.
Never commit secrets/tokens: before every `git add`, verify `.gitignore`
(always exclude files holding tokens and secrets).
