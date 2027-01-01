package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

const prePlanIntentHeading = "## Pre-plan intent"

type prePlanIntent struct {
	Version       int               `json:"version"`
	Goal          string            `json:"goal"`
	InScope       []string          `json:"in_scope"`
	OutOfScope    []string          `json:"out_of_scope"`
	Assumptions   []string          `json:"assumptions"`
	OpenQuestions []string          `json:"open_questions"`
	Proofs        map[string]string `json:"proofs"`
}

// cmdPRDIntent prints a reviewable PRD draft. The resulting document goes
// through the same plan and approval flow as a hand-written PRD.
func (c *command) cmdPRDIntent(args []string) int {
	var prdPath, intentPath string
	fs, ok := c.parseFlags("prd intent", "", args, func(fs *flag.FlagSet) {
		fs.StringVar(&prdPath, "prd", "", "source PRD Markdown file")
		fs.StringVar(&intentPath, "intent", "", "versioned JSON intent sheet")
	})
	if !ok {
		return ExitError
	}
	if prdPath == "" || intentPath == "" || fs.NArg() != 0 {
		return c.fail("prd intent requires --prd FILE and --intent FILE")
	}
	prd, err := readIntentInput(prdPath)
	if err != nil {
		return c.fail("prd intent: read PRD: %v", err)
	}
	sheet, err := readIntentInput(intentPath)
	if err != nil {
		return c.fail("prd intent: read intent sheet: %v", err)
	}
	draft, err := renderPrePlanIntent(string(prd), sheet)
	if err != nil {
		return c.fail("prd intent: %v", err)
	}
	if _, err := fmt.Fprint(c.out, draft); err != nil {
		return c.fail("prd intent: write draft: %v", err)
	}
	return ExitOK
}

func readIntentInput(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	return os.ReadFile(path)
}

func renderPrePlanIntent(prd string, sheet []byte) (string, error) {
	for line := range strings.SplitSeq(prd, "\n") {
		if strings.TrimSpace(line) == prePlanIntentHeading {
			return "", errors.New("PRD already contains a pre-plan intent")
		}
	}
	readiness := contracts.CheckReadiness(prd, true)
	if !readiness.OK() {
		return "", fmt.Errorf("PRD failed strict readiness: %s", strings.Join(readiness.Blocking, ", "))
	}
	if len(contracts.ExtractRequirements(prd)) != len(readiness.IDs) {
		return "", errors.New("each requirement ID must have a row in the PRD requirements table")
	}

	var intent prePlanIntent
	if err := contracts.ValidateJSONObject(sheet); err != nil {
		return "", fmt.Errorf("invalid JSON intent sheet: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(sheet))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&intent); err != nil {
		return "", fmt.Errorf("invalid JSON intent sheet: %w", err)
	}
	if err := intent.validate(readiness.IDs); err != nil {
		return "", err
	}
	rendered, err := json.MarshalIndent(intent, "", "  ")
	if err != nil {
		return "", err
	}
	if !slices.Equal(contracts.ExtractRequirementIDs(prd+"\n"+string(rendered)), readiness.IDs) {
		return "", errors.New("the intent sheet must not introduce new requirement IDs")
	}

	var draft strings.Builder
	fmt.Fprintf(&draft, "%s\n\n%s\n\n```json\n%s\n```\n\n```mermaid\nflowchart TD\n  intent[Intent]\n", prd, prePlanIntentHeading, rendered)
	for _, id := range readiness.IDs {
		fmt.Fprintf(&draft, "  intent --> %s[%s]\n", strings.ReplaceAll(id, "-", "_"), id)
	}
	draft.WriteString("```\n")
	return draft.String(), nil
}

func (intent prePlanIntent) validate(ids []string) error {
	if intent.Version != 1 {
		return errors.New("intent version must be 1")
	}
	if strings.TrimSpace(intent.Goal) == "" || len(intent.InScope) == 0 {
		return errors.New("goal and at least one in_scope item are required")
	}
	if intent.OutOfScope == nil || intent.Assumptions == nil || intent.OpenQuestions == nil {
		return errors.New("out_of_scope, assumptions and open_questions must be explicit arrays")
	}
	if len(intent.OpenQuestions) != 0 {
		return errors.New("resolve the open questions before preparing the final PRD")
	}
	for _, items := range [][]string{intent.InScope, intent.OutOfScope, intent.Assumptions} {
		if slices.ContainsFunc(items, func(item string) bool { return strings.TrimSpace(item) == "" }) {
			return errors.New("intent scope and assumptions cannot contain blank items")
		}
	}
	if len(intent.Proofs) != len(ids) {
		return errors.New("provide exactly one proof expectation per PRD requirement")
	}
	for _, id := range ids {
		if strings.TrimSpace(intent.Proofs[id]) == "" {
			return fmt.Errorf("missing proof expectation for %s", id)
		}
	}
	return nil
}
