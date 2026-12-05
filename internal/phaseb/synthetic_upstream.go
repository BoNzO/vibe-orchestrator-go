package phaseb

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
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
type syntheticUpstream struct{}

func newSyntheticUpstream() http.RoundTripper { return syntheticUpstream{} }

func (syntheticUpstream) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil || req.Body == nil || req.Method != http.MethodPost || req.URL == nil {
		return nil, errors.New("synthetic upstream: unsupported request")
	}
	raw, err := io.ReadAll(io.LimitReader(req.Body, (1<<20)+1))
	if err != nil || len(raw) > 1<<20 {
		return nil, errors.New("synthetic upstream: request too large")
	}
	var body struct {
		Model    string            `json:"model"`
		Stream   bool              `json:"stream"`
		Tools    []json.RawMessage `json:"tools"`
		Messages []struct {
			Role string `json:"role"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.Model == "" {
		return nil, errors.New("synthetic upstream: invalid request")
	}
	toolResult := false
	for _, m := range body.Messages {
		if m.Role == "tool" {
			toolResult = true
			break
		}
	}
	if !body.Stream {
		return jsonResponse(req, titleBody()), nil
	}
	if len(body.Tools) > 0 && !toolResult {
		return streamResponse(req, toolCallStream()), nil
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

const syntheticUsage = `"usage":{"prompt_tokens":8,"completion_tokens":2,"cost":0.0,"opencode":{"billing_source":"go","allowance":1.0}}`

func titleBody() []byte {
	return []byte(`{"id":"chatcmpl-vibe-title","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"fixture turn"},"finish_reason":"stop"}],` + syntheticUsage + `}`)
}

func toolCallStream() []byte {
	var b strings.Builder
	b.WriteString(`data: {"id":"chatcmpl-vibe-tool","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","tool_calls":[{"index":0,"id":"call_vibe_fixture","type":"function","function":{"name":"write","arguments":"{\"filePath\":\"/workspace/app.txt\",\"content\":\"V1_CONTROLLER_IN_VM_OK\\n\"}"}}]},"finish_reason":null}]}`)
	b.WriteString("\n\n")
	b.WriteString(`data: {"id":"chatcmpl-vibe-tool","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}],` + syntheticUsage + `}`)
	b.WriteString("\n\n")
	b.WriteString("data: [DONE]\n\n")
	return []byte(b.String())
}

func finalStream() []byte {
	var b strings.Builder
	b.WriteString(`data: {"id":"chatcmpl-vibe-final","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":"fixture complete"},"finish_reason":null}]}`)
	b.WriteString("\n\n")
	b.WriteString(`data: {"id":"chatcmpl-vibe-final","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],` + syntheticUsage + `}`)
	b.WriteString("\n\n")
	b.WriteString("data: [DONE]\n\n")
	return []byte(b.String())
}
