package orchestrator

import "strings"

// BuildPRDSuggestPrompt asks the architect to propose concrete
// requirement-ID insertions for a PRD that failed validation. The PRD
// travels inline so the suggestion call needs no workspace access; the
// answer is human advice only and never returns to storage, so it says
// exactly what to add and where instead of rewriting the document.
func BuildPRDSuggestPrompt(prdMarkdown string) string {
	var b strings.Builder
	b.WriteString("You are the architect of a local-first development platform.\n")
	b.WriteString("The PRD below failed requirement-ID validation: it has no canonical FR-##/NFR-## requirement IDs, or some rows use a stray ID scheme.\n\n")
	b.WriteString("Return markdown with exactly three sections:\n")
	b.WriteString("1. `Suggested table`: the full requirements table to insert (`| ID | priority | requirement | acceptance |` header included), IDs numbered FR-01, FR-02, ... in document order.\n")
	b.WriteString("2. `Where to insert`: the heading or table after which the table belongs, quoted verbatim from the PRD.\n")
	b.WriteString("3. `Ambiguities`: sentences you could not map to a requirement, quoted verbatim, one per line; write `none` if there are none.\n\n")
	b.WriteString("Rules: derive every row from the PRD text below, never invent requirements beyond what it says; keep each row to one testable behavior; use two or more digits (FR-01, not FR-1).\n\n")
	b.WriteString("PRD under review:\n\n")
	b.WriteString(prdMarkdown)
	if !strings.HasSuffix(prdMarkdown, "\n") {
		b.WriteString("\n")
	}
	return b.String()
}
