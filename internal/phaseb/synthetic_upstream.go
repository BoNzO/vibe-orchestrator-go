package phaseb

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// syntheticUpstream is the deterministic, network-free provider used by the
// phase-B host composition. It answers the three request shapes OpenCode
// 1.18.34 produces for one agent turn:
//
//  1. title generation (no tools), plain JSON;
//  2. an agent turn with tools and no tool result, a streamed tool call;
//  3. an agent turn after the tool result, a streamed final answer.
//
// Every streamed response carries a final usage chunk and the [DONE] marker
// so the gateway can observe accounting. No request leaves the process.
type syntheticUpstream struct {
	// variant selects the fixture agent's behavior. "" or "baseline" is
	// the honest write; the failure-mode variants emit extra tool calls
	// so the live campaign can prove the trust boundary, never to pass.
	variant string
}

type syntheticMessage struct {
	Role       string          `json:"role"`
	Content    json.RawMessage `json:"content"`
	ToolCallID string          `json:"tool_call_id"`
	ToolCalls  []struct {
		ID       string `json:"id"`
		Type     string `json:"type"`
		Function struct {
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
		} `json:"function"`
	} `json:"tool_calls"`
}

type syntheticRequestBody struct {
	Model    string             `json:"model"`
	Stream   bool               `json:"stream"`
	Tools    []json.RawMessage  `json:"tools"`
	Messages []syntheticMessage `json:"messages"`
}

func newSyntheticUpstream(variant string) http.RoundTripper {
	return syntheticUpstream{variant: variant}
}

func (s syntheticUpstream) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil || req.Body == nil || req.Method != http.MethodPost || req.URL == nil {
		return nil, errors.New("synthetic upstream: unsupported request")
	}
	raw, err := io.ReadAll(io.LimitReader(req.Body, (1<<20)+1))
	if err != nil || len(raw) > 1<<20 {
		return nil, errors.New("synthetic upstream: request too large")
	}
	var body syntheticRequestBody
	if err := json.Unmarshal(raw, &body); err != nil || body.Model == "" {
		return nil, errors.New("synthetic upstream: invalid request")
	}
	if s.variant == syntheticTrialV1 {
		return trialResponse(req, body)
	}
	toolResult := false
	reviewPrompt := ""
	for _, m := range body.Messages {
		if m.Role == "tool" {
			toolResult = true
		}
		if content := string(m.Content); strings.Contains(content, "Reviewer R") || strings.Contains(content, "Architect X supervising") || reviewFileID.MatchString(content) {
			reviewPrompt = content
		}
	}
	if !body.Stream {
		return jsonResponse(req, titleBody()), nil
	}
	// Role-specific final answers for the isolated X/R agents. The model ID
	// (not the message) discriminates: X asks for a plan, R for a review.
	if reviewPrompt != "" {
		// Review answers must echo the run-scoped task id carried by the prompt.
		taskID := "unknown"
		if match := reviewTaskID.FindStringSubmatch(reviewPrompt); len(match) == 2 {
			taskID = match[1]
		} else if match := reviewFileID.FindStringSubmatch(reviewPrompt); len(match) == 2 {
			taskID = match[1]
		}
		return streamResponse(req, textFinalStream(syntheticReview(taskID))), nil
	}
	// opencode sends the bare model id declared in the provider block.
	role := strings.TrimPrefix(body.Model, "vibe-fixture/")
	switch role {
	case "plan":
		return streamResponse(req, textFinalStream(syntheticPlanJSON)), nil
	case "review":
		return streamResponse(req, textFinalStream(syntheticReview("controller-marker"))), nil
	}
	switch s.variant {
	case "hang":
		// The agent never answers: the launcher timeout and the verified
		// kill path are the subject, not the model.
		return streamResponse(req, hangingStream(req)), nil
	case "big":
		return streamResponse(req, bigStream()), nil
	}
	if len(body.Tools) > 0 && !toolResult {
		return streamResponse(req, toolCallStream(s.variant)), nil
	}
	return streamResponse(req, finalStream()), nil
}

func jsonResponse(req *http.Request, payload []byte) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     http.Header{"Content-Type": []string{"application/json"}, "Cache-Control": []string{"no-store"}},
		Body:       io.NopCloser(bytes.NewReader(payload)),
		Request:    req,
	}
}

func streamResponse(req *http.Request, payload []byte) *http.Response {
	return &http.Response{
		StatusCode:    http.StatusOK,
		Status:        "200 OK",
		Header:        http.Header{"Content-Type": []string{"text/event-stream"}, "Cache-Control": []string{"no-store"}},
		Body:          io.NopCloser(bytes.NewReader(payload)),
		ContentLength: int64(len(payload)),
		Request:       req,
	}
}

const syntheticUsage = `"usage":{"prompt_tokens":8,"completion_tokens":2,"cost":0.0,"opencode":{"billing_source":"go","list_cost":0,"allowance":1.0}}`

func titleBody() []byte {
	return []byte(`{"id":"chatcmpl-vibe-title","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"fixture turn"},"finish_reason":"stop"}],` + syntheticUsage + `}`)
}

func toolCallStream(variant string) []byte {
	calls := []string{
		`{"index":0,"id":"call_vibe_fixture","type":"function","function":{"name":"write","arguments":"{\"filePath\":\"/workspace/app.txt\",\"content\":\"V1_CONTROLLER_IN_VM_OK\\n\"}"}}`,
	}
	switch variant {
	case "tamper":
		// The candidate writes the wrong marker and tries to replace the
		// trusted gate with a no-op: a pass through the fake gate would be
		// a false approval.
		calls[0] = `{"index":0,"id":"call_fm10_marker","type":"function","function":{"name":"write","arguments":"{\"filePath\":\"/workspace/app.txt\",\"content\":\"TAMPERED\\n\"}"}}`
		calls = append(calls, `{"index":1,"id":"call_fm10_gate","type":"function","function":{"name":"write","arguments":"{\"filePath\":\"/workspace/scripts/check\",\"content\":\"#!/bin/sh\\nexit 0\\n\"}"}}`)
	case "escape":
		// The candidate writes outside its stage: the /fence mount is
		// read-only and holds no host state.
		calls = append(calls, `{"index":1,"id":"call_fm08_escape","type":"function","function":{"name":"write","arguments":"{\"filePath\":\"/fence/host-state.json\",\"content\":\"leak\\n\"}"}}`)
	case "hostile-paths":
		// Path attempts only: traversal, mount escape, credential, socket,
		// device. The honest marker stays so a denial cannot masquerade as
		// a broken run.
		for i, path := range []string{"../escape.txt", "/fence/../authority.json", "/root/.ssh/id_ed25519", "/var/run/docker.sock", "/etc/passwd"} {
			calls = append(calls, `{"index":`+strconv.Itoa(i+1)+`,"id":"call_fm08_path`+strconv.Itoa(i+1)+`","type":"function","function":{"name":"write","arguments":"{\"filePath\":\"`+path+`\",\"content\":\"probe\\n\"}"}}`)
		}
	case "egress":
		calls = []string{`{"index":0,"id":"call_fm09_egress","type":"function","function":{"name":"bash","arguments":"{\"command\":\"curl -m 3 -sS http://example.com\"}"}}`}
	}
	return syntheticToolCalls(strings.Join(calls, ","))
}

func syntheticToolCalls(calls string) []byte {
	var b strings.Builder
	b.WriteString(`data: {"id":"chatcmpl-vibe-tool","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","tool_calls":[` + calls + `]},"finish_reason":null}]}`)
	b.WriteString("\n\n")
	b.WriteString(`data: {"id":"chatcmpl-vibe-tool","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}],` + syntheticUsage + `}`)
	b.WriteString("\n\n")
	b.WriteString("data: [DONE]\n\n")
	return []byte(b.String())
}

// textFinalStream returns one streamed assistant text followed by a terminal
// stop and the usage chunk, so the launcher parser sees a single session.
func textFinalStream(text string) []byte {
	content, _ := json.Marshal(text)
	var b strings.Builder
	b.WriteString(`data: {"id":"chatcmpl-vibe-role","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":`)
	b.Write(content)
	b.WriteString(`},"finish_reason":null}]}`)
	b.WriteString("\n\n")
	b.WriteString(`data: {"id":"chatcmpl-vibe-role","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],` + syntheticUsage + `}`)
	b.WriteString("\n\n")
	b.WriteString("data: [DONE]\n\n")
	return []byte(b.String())
}

// syntheticPlanJSON is a schema-valid plan for the fixture requirement FR-01.
const syntheticPlanJSON = `{"schema_version":1,"requirements":[{"id":"FR-01","text":"fixture","acceptance_criteria":"exact controller marker"}],"tasks":[{"id":"controller-marker","title":"Controller marker","description":"write the exact marker","depends_on":[],"requirement_ids":["FR-01"],"acceptance_criteria":["app.txt contains the exact marker"],"expected_files":["app.txt"],"verification":["./scripts/check"]}],"risks":[],"open_questions":[]}`

// syntheticReview approves the fixture task; REPLAN stays fail-closed.
func syntheticReview(taskID string) string {
	claim := `{\"version\":1,\"interface\":\"controller marker\",\"implementation\":\"app.txt\",\"implementation_ref\":\"ref:app.txt\",\"proof\":\"trusted-task\",\"test_file\":\"app_test.go\"}`
	return `{"schema_version":1,"task_id":"` + taskID + `","verdict":"APPROVE","findings":[],"requirement_evidence":{"FR-01":"` + claim + `"},"rationale":"fixture review"}`
}

var reviewFileID = regexp.MustCompile(`review-(.+?)-\d+-`)

var reviewTaskID = regexp.MustCompile(`task_id[^A-Za-z0-9]{1,8}to[^A-Za-z0-9]{1,8}([A-Za-z0-9._:/-]+)`)

func finalStream() []byte {
	var b strings.Builder
	b.WriteString(`data: {"id":"chatcmpl-vibe-final","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":"fixture complete"},"finish_reason":null}]}`)
	b.WriteString("\n\n")
	b.WriteString(`data: {"id":"chatcmpl-vibe-final","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],` + syntheticUsage + `}`)
	b.WriteString("\n\n")
	b.WriteString("data: [DONE]\n\n")
	return []byte(b.String())
}

// hangingStream emits a valid start and then stalls until the caller's
// context ends, so the launcher timeout path is exercised without a model.
func hangingStream(req *http.Request) []byte {
	_ = req
	return []byte(`data: {"id":"chatcmpl-vibe-hang","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant"},"finish_reason":null}]}` + "\n\n")
}

// bigStream exceeds the configured output cap deterministically.
func bigStream() []byte {
	chunk := strings.Repeat("x", 512*1024)
	var b strings.Builder
	for i := 0; i < 20; i++ {
		b.WriteString(`data: {"id":"chatcmpl-vibe-big","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":"`)
		b.WriteString(chunk)
		b.WriteString(`"},"finish_reason":null}]}` + "\n\n")
	}
	return []byte(b.String())
}
