package phaseb

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

const syntheticTrialV1 = "trial-v1"

const trialPlanJSON = `{
  "schema_version":1,
  "requirements":[
    {"id":"FR-01","text":"Normalize names","acceptance_criteria":"Trim surrounding whitespace and return an empty string for whitespace-only input."},
    {"id":"FR-02","text":"Greet a person","acceptance_criteria":"Greet the normalized name or guest if normalization returns an empty string."}
  ],
  "tasks":[
    {"id":"T1","title":"Normalize names","description":"Implement NormalizeName in normalize.go.","depends_on":[],"requirement_ids":["FR-01"],"acceptance_criteria":["NormalizeName trims surrounding whitespace and returns an empty string for whitespace-only input."],"expected_files":["normalize.go"],"verification":["go test ./..."]},
    {"id":"T2","title":"Greet a person","description":"Implement Greeting in greeting.go using NormalizeName.","depends_on":["T1"],"requirement_ids":["FR-02"],"acceptance_criteria":["Greeting returns Hello, Ada! for a padded Ada and Hello, guest! for empty input."],"expected_files":["greeting.go"],"verification":["go test ./..."]}
  ],
  "risks":[],"open_questions":[]
}`

const normalizeTrialSource = `package greeting

import "strings"

func NormalizeName(name string) string {
	return strings.TrimSpace(name)
}
`

const greetingTrialSource = `package greeting

func Greeting(name string) string {
	name = NormalizeName(name)
	if name == "" {
		name = "guest"
	}
	return "Hello, " + name + "!"
}
`

type trialTask struct {
	requirement, file, symbol, proof, testName, source string
}

var trialNormalize = trialTask{"FR-01", "normalize.go", "NormalizeName", "trial-fr01", "TestNormalizeNameAcceptance", normalizeTrialSource}
var trialGreeting = trialTask{"FR-02", "greeting.go", "Greeting", "trial-fr02", "TestGreetingAcceptance", greetingTrialSource}

// VDE and VDI are the canonical task ID suffixes for T1 and T2.
var trialTaskHeader = regexp.MustCompile(`^(You are Developer Y\. Implement only task|You are Reviewer R\. Review the implementation of task|You are Architect X supervising task) (r[A-Za-z0-9_-]+\.v[1-9][0-9]*\.t(VDE|VDI)):`)

var errTrialRequest = errors.New("synthetic trial-v1: unexpected request")

func trialTaskForHeader(text string) (trialTask, string, string, bool) {
	match := trialTaskHeader.FindStringSubmatch(text)
	if match == nil {
		return trialTask{}, "", "", false
	}
	if match[3] == "VDE" {
		return trialNormalize, match[1], match[2], true
	}
	return trialGreeting, match[1], match[2], true
}

func validateTrialConfig(c Config) error {
	if c.realProvider() || c.CampaignID != "" || c.Plan != nil ||
		c.PlannerModel != "vibe-fixture/plan" || c.Model != "vibe-fixture/synthetic" ||
		c.ReviewerAgent != "plan" || c.ReviewerModel != "vibe-fixture/review" || c.Agent != "build" {
		return errors.New("phaseb: trial-v1 requires the standalone synthetic planner, developer and reviewer")
	}
	if !slices.Contains(c.Policy.RunOnlyProtectedPaths, "acceptance_test.go") ||
		!slices.Contains(c.Policy.ProtectedPaths, "acceptance_test.go") ||
		c.Policy.FunctionalBindingVersion != verification.FunctionalBindingVersion ||
		len(c.Policy.FunctionalBindings) != 2 {
		return errors.New("phaseb: trial-v1 requires two bindings and a run-only protected acceptance test")
	}
	for _, task := range []trialTask{trialNormalize, trialGreeting} {
		binding := verification.FunctionalBinding{
			RequirementID: task.requirement, CheckID: task.proof,
			TestFile: "acceptance_test.go", TestName: task.testName,
		}
		if !slices.Contains(c.Policy.FunctionalBindings, binding) {
			return fmt.Errorf("phaseb: trial-v1 requires the %s acceptance binding", task.requirement)
		}
		if !slices.ContainsFunc(c.Policy.Checks, func(check verification.Check) bool {
			return check.ID == task.proof && check.Mandatory && check.Scope == verification.ScopeRun &&
				slices.Contains(check.Covers, task.requirement)
		}) {
			return fmt.Errorf("phaseb: trial-v1 requires mandatory run check %s", task.proof)
		}
	}
	return nil
}

// Pass only the trusted task header to the synthetic reviewer. The full
// prompt and schema stay on the read-only mount as for other reviewers.
func trialReviewMessage(promptPath, message string) (string, error) {
	raw, err := os.ReadFile(promptPath)
	if err != nil {
		return "", err
	}
	header, _, _ := strings.Cut(string(raw), "\n")
	if _, role, _, ok := trialTaskForHeader(header); !ok || strings.HasPrefix(role, "You are Developer") {
		return "", errTrialRequest
	}
	return header + "\n" + message, nil
}

func trialResponse(req *http.Request, body syntheticRequestBody) (*http.Response, error) {
	role := strings.TrimPrefix(body.Model, "vibe-fixture/")
	if role != "plan" && role != "review" && role != "synthetic" {
		return nil, errTrialRequest
	}
	messages := body.Messages
	for len(messages) > 0 && messages[0].Role == "system" {
		messages = messages[1:]
	}
	if isTrialStreamedTitle(body, messages) {
		return streamResponse(req, textFinalStream("fixture turn")), nil
	}
	if len(messages) == 0 {
		return nil, errTrialRequest
	}
	prompt, ok := trialUserText(messages[0])
	if !ok {
		return nil, errTrialRequest
	}
	if !body.Stream {
		if len(body.Tools) == 0 && len(messages) == 1 {
			return jsonResponse(req, titleBody()), nil
		}
		return nil, errTrialRequest
	}
	if role == "plan" && len(messages) == 1 && strings.HasPrefix(prompt, "Read and follow the instructions in /workspace/.vibe-run/prompts/plan.md. ") {
		return streamResponse(req, textFinalStream(trialPlanJSON)), nil
	}
	task, header, taskID, ok := trialTaskForHeader(prompt)
	if !ok {
		return nil, errTrialRequest
	}
	isDeveloper := strings.HasPrefix(header, "You are Developer")
	if role == "review" && !isDeveloper && len(messages) == 1 &&
		strings.Contains(prompt, "\nRead and follow the instructions in /workspace/.vibe-review/instructions.md. ") {
		response, err := task.review(taskID)
		if err != nil {
			return nil, err
		}
		return streamResponse(req, textFinalStream(response)), nil
	}
	if role != "synthetic" || !isDeveloper || !strings.Contains(prompt, "\nModify only these expected files: "+task.file+".\n") {
		return nil, errTrialRequest
	}
	return task.develop(req, body.Tools, messages[1:])
}

// OpenCode 1.18.34 uses both scalar text and OpenAI-compatible text parts.
// The CLI can also wrap its argv prompt in a literal pair of double quotes,
// even when the prompt contains raw newlines.
func trialUserText(message syntheticMessage) (string, bool) {
	if message.Role != "user" || message.ToolCallID != "" || len(message.ToolCalls) != 0 {
		return "", false
	}
	var text string
	if err := json.Unmarshal(message.Content, &text); err == nil {
		return trialUnquote(text)
	}
	var parts []struct {
		Type string  `json:"type"`
		Text *string `json:"text"`
	}
	if err := json.Unmarshal(message.Content, &parts); err != nil || len(parts) == 0 {
		return "", false
	}
	var chunks []string
	for _, part := range parts {
		if part.Type != "text" || part.Text == nil {
			return "", false
		}
		chunk, ok := trialUnquote(*part.Text)
		if !ok {
			return "", false
		}
		chunks = append(chunks, chunk)
	}
	return strings.Join(chunks, "\n"), true
}

func trialUnquote(text string) (string, bool) {
	if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
		text = text[1 : len(text)-1]
	}
	return text, strings.TrimSpace(text) != ""
}

// The streamed title is an auxiliary turn with no tools. Only the pinned
// client's title prompt and message shape take this branch.
func isTrialStreamedTitle(body syntheticRequestBody, messages []syntheticMessage) bool {
	if !body.Stream || len(body.Tools) != 0 || len(messages) != 2 || len(body.Messages) != 3 {
		return false
	}
	system := body.Messages[0]
	var instruction string
	if system.Role != "system" || json.Unmarshal(system.Content, &instruction) != nil ||
		!strings.HasPrefix(instruction, "You are a title generator. You output ONLY a thread title. Nothing else.") {
		return false
	}
	title, ok := trialUserText(messages[0])
	if !ok || strings.TrimSpace(title) != "Generate a title for this conversation:" {
		return false
	}
	_, ok = trialUserText(messages[1])
	return ok
}

func (task trialTask) develop(req *http.Request, tools []json.RawMessage, history []syntheticMessage) (*http.Response, error) {
	callID := "call_vibe_trial_" + task.symbol
	if task.matchesWriteResult(history, callID) {
		return streamResponse(req, finalStream()), nil
	}
	if len(history) != 0 || !trialOffersWrite(tools) {
		return nil, errTrialRequest
	}
	args, err := json.Marshal(map[string]string{"filePath": "/workspace/" + task.file, "content": task.source})
	if err != nil {
		return nil, err
	}
	call, err := json.Marshal(map[string]any{
		"index": 0, "id": callID, "type": "function",
		"function": map[string]string{"name": "write", "arguments": string(args)},
	})
	if err != nil {
		return nil, err
	}
	return streamResponse(req, syntheticToolCalls(string(call))), nil
}

func (task trialTask) matchesWriteResult(history []syntheticMessage, callID string) bool {
	if len(history) != 2 || history[0].Role != "assistant" || len(history[0].ToolCalls) != 1 ||
		history[1].Role != "tool" || history[1].ToolCallID != callID {
		return false
	}
	call := history[0].ToolCalls[0]
	var args map[string]string
	return call.ID == callID && call.Type == "function" && call.Function.Name == "write" &&
		json.Unmarshal([]byte(call.Function.Arguments), &args) == nil && len(args) == 2 &&
		args["filePath"] == "/workspace/"+task.file && args["content"] == task.source
}

func trialOffersWrite(tools []json.RawMessage) bool {
	for _, raw := range tools {
		var tool struct {
			Type     string `json:"type"`
			Function struct {
				Name string `json:"name"`
			} `json:"function"`
		}
		if json.Unmarshal(raw, &tool) == nil && tool.Type == "function" && tool.Function.Name == "write" {
			return true
		}
	}
	return false
}

func (task trialTask) review(taskID string) (string, error) {
	// Test names are bound by the policy. The v1 claim has six fields.
	claim, err := json.Marshal(map[string]any{
		"version": 1, "interface": task.symbol, "implementation": task.file,
		"implementation_ref": "ref:" + task.file + "#" + task.symbol,
		"proof":              task.proof, "test_file": "acceptance_test.go",
	})
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(contracts.Review{
		SchemaVersion: 1, TaskID: taskID, Verdict: contracts.VerdictApprove, Findings: []contracts.Finding{},
		RequirementEvidence: map[string]string{task.requirement: string(claim)}, Rationale: "Trial claim for trusted verification.",
	})
	return string(raw), err
}
