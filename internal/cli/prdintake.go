package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

const maxIntakeTicketBytes = 64 << 10

var intakeRequirementToken = regexp.MustCompile(`\b(FR|NFR)-`)

type intakeTicket struct {
	Version  int    `json:"version"`
	Source   string `json:"source"`
	TicketID string `json:"ticket_id"`
	Revision string `json:"revision"`
	Title    string `json:"title"`
	Body     string `json:"body"`
}

// cmdPRDIntake imports one local JSON ticket into a single Markdown draft.
// The draft is untrusted input for the operator, not a lifecycle action.
func (c *command) cmdPRDIntake(args []string) int {
	var ticketPath, outDir string
	fs, ok := c.parseFlags("prd intake", "", args, func(fs *flag.FlagSet) {
		fs.StringVar(&ticketPath, "ticket", "", "versioned JSON local ticket file")
		fs.StringVar(&outDir, "out-dir", "", "existing private directory for the single Markdown draft")
	})
	if !ok {
		return ExitError
	}
	if ticketPath == "" || outDir == "" || fs.NArg() != 0 {
		return c.fail("prd intake requires --ticket FILE and --out-dir DIR")
	}
	raw, err := readIntakeTicket(ticketPath)
	if err != nil {
		return c.fail("prd intake: %v", err)
	}
	ticket, err := parseIntakeTicket(raw)
	if err != nil {
		return c.fail("prd intake: %v", err)
	}
	draft := renderIntakeDraft(ticket)
	name := intakeDraftName(ticket)
	target, err := publishIntakeDraft(outDir, name, draft)
	if err != nil {
		return c.fail("prd intake: %v", err)
	}
	if _, err := fmt.Fprintln(c.out, target); err != nil {
		return c.fail("prd intake: write path: %v", err)
	}
	return ExitOK
}

func readIntakeTicket(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("read ticket: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("read ticket: %s is not a regular file", path)
	}
	if info.Size() > maxIntakeTicketBytes {
		return nil, fmt.Errorf("read ticket: %s exceeds %d bytes", path, maxIntakeTicketBytes)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read ticket: %w", err)
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, maxIntakeTicketBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read ticket: %w", err)
	}
	if len(raw) > maxIntakeTicketBytes {
		return nil, fmt.Errorf("read ticket: %s exceeds %d bytes", path, maxIntakeTicketBytes)
	}
	return raw, nil
}

func parseIntakeTicket(raw []byte) (intakeTicket, error) {
	if err := contracts.ValidateJSONObject(raw); err != nil {
		return intakeTicket{}, fmt.Errorf("invalid ticket JSON: %w", err)
	}
	var ticket intakeTicket
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&ticket); err != nil {
		return intakeTicket{}, fmt.Errorf("invalid ticket JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return intakeTicket{}, errors.New("invalid ticket JSON: trailing data")
	}
	if ticket.Version != 1 {
		return intakeTicket{}, fmt.Errorf("unsupported ticket version %d (expected 1)", ticket.Version)
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"source", ticket.Source},
		{"ticket_id", ticket.TicketID},
		{"revision", ticket.Revision},
		{"title", ticket.Title},
		{"body", ticket.Body},
	} {
		if strings.TrimSpace(field.value) == "" {
			return intakeTicket{}, fmt.Errorf("ticket %s is required and cannot be empty", field.name)
		}
	}
	return ticket, nil
}

func intakeDraftName(ticket intakeTicket) string {
	identity, _ := json.Marshal([]string{ticket.Source, ticket.TicketID, ticket.Revision})
	sum := sha256.Sum256(identity)
	return "prd-draft-" + hex.EncodeToString(sum[:]) + ".md"
}

func renderIntakeDraft(ticket intakeTicket) []byte {
	var b strings.Builder
	b.WriteString("# PRD draft from ticket\n\n")
	b.WriteString("> Unreviewed local ticket intake. This file is untrusted source material,\n")
	b.WriteString("> not a validated PRD and not a plan. The operator must confirm provenance,\n")
	b.WriteString("> scope, requirements, acceptance criteria, expected proof and open questions\n")
	b.WriteString("> before preparing a curated PRD. Every ticket field below is literal text.\n\n")
	b.WriteString("## Provenance\n\n")
	b.WriteString("### Source\n\n")
	b.WriteString(literalIntakeBlock(ticket.Source))
	b.WriteString("\n### Ticket\n\n")
	b.WriteString(literalIntakeBlock(ticket.TicketID))
	b.WriteString("\n### Revision\n\n")
	b.WriteString(literalIntakeBlock(ticket.Revision))
	b.WriteString("\n## Title\n\n")
	b.WriteString(literalIntakeBlock(ticket.Title))
	b.WriteString("\n## Ticket body extract\n\n")
	b.WriteString(literalIntakeBlock(ticket.Body))
	b.WriteString("\n## Operator next steps\n\n")
	b.WriteString("- Confirm scope and out-of-scope with the owner.\n")
	b.WriteString("- Write requirements and acceptance criteria explicitly in a curated PRD.\n")
	b.WriteString("- Declare the expected proof for every requirement in an intent JSON sheet.\n")
	b.WriteString("- List open questions in the intent sheet and resolve them with the owner.\n")
	b.WriteString("- Run `vibe prd check --strict` and `vibe prd intent` on the curated files.\n")
	b.WriteString("- Plan approval remains separate and owner-only.\n")
	return []byte(b.String())
}

// literalIntakeBlock renders one ticket field as a fenced literal block. The
// fence is a run of backticks longer than every backtick run in the field, so
// embedded fences can never close the block early. Requirement-like tokens are
// escaped because the PRD parser scans IDs everywhere, including fenced text.
func literalIntakeBlock(value string) string {
	escaped := intakeRequirementToken.ReplaceAllString(value, `$1\-`)
	longest := longestBacktickRun(escaped)
	fence := strings.Repeat("`", longest+1)
	if !strings.HasSuffix(escaped, "\n") {
		escaped += "\n"
	}
	return fence + "\n" + escaped + fence + "\n"
}

func longestBacktickRun(value string) int {
	longest, current := 0, 0
	for i := 0; i < len(value); i++ {
		if value[i] == '`' {
			current++
			if current > longest {
				longest = current
			}
		} else {
			current = 0
		}
	}
	if longest < 2 {
		return 2
	}
	return longest
}

func publishIntakeDraft(outDir, name string, content []byte) (string, error) {
	info, err := os.Stat(outDir)
	if err != nil {
		return "", fmt.Errorf("output directory: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("output directory %s is not a directory", outDir)
	}
	target := filepath.Join(outDir, name)
	if _, err := os.Lstat(target); err == nil {
		return "", fmt.Errorf("draft already exists: %s", target)
	} else if !os.IsNotExist(err) {
		return "", err
	}
	tmp, err := os.CreateTemp(outDir, ".prd-intake-*.tmp")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Link(tmpName, target); err != nil {
		if errors.Is(err, os.ErrExist) {
			return "", fmt.Errorf("draft already exists: %s", target)
		}
		return "", err
	}
	return target, nil
}
