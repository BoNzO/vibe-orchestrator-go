package orchestrator

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
)

// BuildPRDConvertPrompt asks the converter to rewrite an unoptimized PRD
// into the platform's requirements format. The document travels inline so
// the call needs no workspace access; the answer is a complete PRD that
// the caller validates before writing.
func BuildPRDConvertPrompt(prdMarkdown string) string {
	var b strings.Builder
	b.WriteString("You are the PRD converter of a local-first development platform.\n")
	b.WriteString("Rewrite the PRD below into the platform's required format. Output the COMPLETE document, not a fragment.\n\n")
	b.WriteString("Rules:\n")
	b.WriteString("- Preserve the author's intent and wording; never invent requirements, features or constraints the document does not state.\n")
	b.WriteString("- The requirements table is normative: `| ID | Priority | Requirement | Acceptance |`.\n")
	b.WriteString("- One row per atomic, testable behavior. Use `FR-##` for functional and `NFR-##` for non-functional requirements, with two or more digits (FR-01, never FR-1). Never mix in another scheme.\n")
	b.WriteString("- The Acceptance cell must be concrete and checkable, not a restatement of the requirement.\n")
	b.WriteString("- Keep the document's title and context. Put sentences you could not map into an `## Open questions` section, quoted verbatim; write `None.` if there are none.\n")
	b.WriteString("- Output ONLY the Markdown document: no code fences around it, no preamble, no commentary after it.\n\n")
	b.WriteString("PRD to convert:\n\n")
	b.WriteString(prdMarkdown)
	if !strings.HasSuffix(prdMarkdown, "\n") {
		b.WriteString("\n")
	}
	return b.String()
}

// ConvertPRDRequest is everything one conversion needs. The model runs in
// a temp dir with the PRD inline, so a misconfigured agent can never touch
// the workspace.
type ConvertPRDRequest struct {
	Markdown       string
	Executable     string
	Agent          string
	Model          string
	CLIVersion     string
	Timeout        time.Duration
	MaxOutputBytes int64
	Env            []string
	// OnActivity receives every decoded tool call, text chunk and step
	// boundary while the converter runs. Nil disables live logging; the
	// dashboard sets it to stream the conversion into the job log.
	OnActivity func(opencode.Activity)
}

// ConvertPRDResult is a converted, validated PRD. The caller decides
// whether and where to write it: this function never touches the
// workspace or the input file.
type ConvertPRDResult struct {
	Markdown     string
	Requirements []string
	SessionID    string
}

// ConvertPRD runs the converter and refuses any answer that does not pass
// the same ID rule the planner enforces. A rejected answer is an error,
// never a returned document: callers must not write an invalid PRD.
func ConvertPRD(ctx context.Context, runner AgentRunner, req ConvertPRDRequest) (ConvertPRDResult, error) {
	var out ConvertPRDResult
	if strings.TrimSpace(req.Markdown) == "" {
		return out, fmt.Errorf("orchestrator: empty PRD")
	}
	if req.Executable == "" || req.Agent == "" {
		return out, fmt.Errorf("orchestrator: opencode executable and agent are required")
	}
	timeout := req.Timeout
	if timeout <= 0 {
		timeout = DefaultPlannerTimeout
	}
	tmp, err := os.MkdirTemp("", "vibe-prd-convert-")
	if err != nil {
		return out, fmt.Errorf("orchestrator: temp dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	promptPath, _, err := opencode.WritePromptFile(tmp, "prd-convert.md", []byte(BuildPRDConvertPrompt(req.Markdown)))
	if err != nil {
		return out, err
	}
	outcome, err := runner.Run(ctx, opencode.RunConfig{
		Executable:     req.Executable,
		Agent:          req.Agent,
		Model:          req.Model,
		WorkDir:        tmp,
		Message:        "Read and follow the instructions in " + promptPath + ". Answer with the markdown document only.",
		Timeout:        timeout,
		MaxOutputBytes: req.MaxOutputBytes,
		Env:            req.Env,
		CLIVersion:     req.CLIVersion,
		OnActivity:     req.OnActivity,
	})
	if err != nil {
		return out, err
	}
	if outcome.Result.TerminalReason != "stop" {
		return out, fmt.Errorf("orchestrator: converter run has no terminal step")
	}
	md := stripMarkdownFence(outcome.Result.Text())
	if strings.TrimSpace(md) == "" {
		return out, fmt.Errorf("orchestrator: converter returned an empty document")
	}
	ids, err := contracts.CheckRequirementIDs(md)
	if err != nil {
		// Keep the rejected text on the result: the caller may persist it
		// for inspection, but it must never be written as a PRD.
		out.Markdown = md
		return out, fmt.Errorf("orchestrator: converted PRD rejected: %w", err)
	}
	out.Markdown = md
	out.Requirements = ids
	out.SessionID = outcome.Result.SessionID
	return out, nil
}

// stripMarkdownFence removes one fence that wraps the WHOLE document. A
// fence inside the document (an example block) is left alone: only a
// leading opening fence and a trailing closing fence are stripped.
func stripMarkdownFence(s string) string {
	t := strings.TrimSpace(s)
	if !strings.HasPrefix(t, "```") {
		return s
	}
	nl := strings.IndexByte(t, '\n')
	if nl < 0 {
		return s
	}
	body := strings.TrimRight(t[nl+1:], " \t\n")
	if !strings.HasSuffix(body, "```") {
		return s
	}
	return strings.TrimSpace(strings.TrimSuffix(body, "```")) + "\n"
}
