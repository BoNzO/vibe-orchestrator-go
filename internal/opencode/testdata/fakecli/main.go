// Command fakecli is a hermetic stand-in for `opencode run --format
// json`. It is compiled from the repo toolchain into a temp dir by tests
// (never installed, never on PATH) and emits canned JSONL streams:
//
//	FAKECLI_MODE=ok|tool|invalid|malformedjson|empty|hang|big|nonzero|crash|error-event
//	FAKECLI_SESSION overrides the session id, FAKECLI_TEXT the text chunk.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("9.9.9-fake")
		return
	}
	session := os.Getenv("FAKECLI_SESSION")
	if session == "" {
		session = "ses_fake_test"
	}
	text := os.Getenv("FAKECLI_TEXT")
	if text == "" {
		text = `{"schema_version": 1}`
	}
	ts := time.Now().UnixMilli()
	emit := func(format string, args ...any) {
		fmt.Printf(format+"\n", args...)
	}
	// E2E mode dispatches on the prompt filename so one binary can play
	// every role of a full run: plan.md answers the plan, task-*.md
	// implements one task (writing FAKECLI_WRITE), review-*.md answers
	// the review. Texts come from FAKECLI_PLAN / FAKECLI_REVIEW so tests
	// control the documents without touching the code.
	if os.Getenv("FAKECLI_E2E") == "1" && e2eRun(emit, session, ts) {
		return
	}
	stepStart := fmt.Sprintf(`{"type":"step_start","timestamp":%d,"sessionID":%q,"part":{"id":"prt_1","sessionID":%q,"messageID":"msg_1","type":"step-start"}}`, ts, session, session)
	finish := func(reason string) string {
		return fmt.Sprintf(`{"type":"step_finish","timestamp":%d,"sessionID":%q,"part":{"id":"prt_9","sessionID":%q,"messageID":"msg_2","type":"step-finish","reason":%q,"cost":0.002,"tokens":{"input":10,"output":5,"reasoning":0,"cache":{"read":0,"write":0}}}}`, ts, session, session, reason)
	}
	textEv := fmt.Sprintf(`{"type":"text","timestamp":%d,"sessionID":%q,"part":{"id":"prt_3","sessionID":%q,"messageID":"msg_2","type":"text","text":%q}}`, ts, session, session, text)

	switch os.Getenv("FAKECLI_MODE") {
	case "tool":
		emit("%s", stepStart)
		emit(`{"type":"tool_use","timestamp":%d,"sessionID":%q,"part":{"id":"prt_2","sessionID":%q,"messageID":"msg_1","type":"tool","callID":"call_1","tool":"bash","state":{"status":"completed","input":{"command":"go test ./..."},"output":"ok","title":"t","metadata":{"exit":0},"time":{"start":1,"end":2}}}}`, ts, session, session)
		emit("%s", textEv)
		emit("%s", finish("stop"))
	case "invalid":
		fmt.Println("this is not json")
		fmt.Println()
		emit("%s", stepStart)
		emit("%s", textEv)
		emit(`{"type":"future_kind","timestamp":%d,"sessionID":%q}`, ts, session)
		emit("%s", finish("stop"))
	case "malformedjson":
		emit("%s", stepStart)
		fmt.Println(`{"type":"step_start"`)
		emit("%s", finish("stop"))
	case "empty":
		// No output at all.
	case "hang":
		time.Sleep(120 * time.Second)
	case "big":
		chunk := strings.Repeat("x", 64*1024)
		for range 48 {
			fmt.Println(chunk)
		}
		emit("%s", finish("stop"))
	case "nonzero":
		fmt.Fprintln(os.Stderr, "fake: bad model name")
		os.Exit(3)
	case "crash":
		emit("%s", stepStart)
		fmt.Printf(`{"type":"text","timestamp":%d,"sessionID":%q,"part":{"id":"prt_3","type":"tex`, ts, session)
		os.Exit(1)
	case "error-event":
		emit("%s", stepStart)
		emit(`{"type":"error","timestamp":%d,"sessionID":%q,"error":{"name":"ProviderError","data":{"message":"no auth"}}}`, ts, session)
		os.Exit(1)
	case "grandchild":
		// A tool grandchild inherits stdout and outlives the direct child.
		// It re-execs this same binary so the test stays hermetic (no
		// external sleep needed): on Unix it detaches into its own
		// process group, so the runner's group kill cannot reap it and
		// the drain grace period is what saves the run from hanging.
		self, serr := os.Executable()
		if serr != nil {
			fmt.Fprintln(os.Stderr, "fake: no executable:", serr)
			os.Exit(2)
		}
		grandchild := exec.Command(self)
		grandchild.Env = append(os.Environ(), "FAKECLI_MODE=grandchild-child")
		grandchild.Stdout = os.Stdout
		grandchild.Stderr = os.Stderr
		detach(grandchild)
		if serr := grandchild.Start(); serr != nil {
			fmt.Fprintln(os.Stderr, "fake: spawn:", serr)
			os.Exit(2)
		}
		// Exit promptly with a complete stream while the grandchild
		// keeps the pipe open.
		emit("%s", stepStart)
		emit("%s", textEv)
		emit("%s", finish("stop"))
	case "grandchild-child":
		// Hold inherited stdout/stderr open past the parent's exit.
		time.Sleep(30 * time.Second)
	case "write":
		// The developer writes exactly one file in the working directory.
		task := os.Getenv("FAKECLI_TASK")
		if task == "" {
			task = "t1"
		}
		if err := os.WriteFile("y.txt", []byte("hello\n"), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "fake: write:", err)
			os.Exit(1)
		}
		emit("%s", stepStart)
		emit(`{"type":"text","timestamp":%d,"sessionID":%q,"part":{"id":"prt_3","sessionID":%q,"messageID":"msg_2","type":"text","text":%q}}`,
			ts, session, session, `{"schema_version":1,"task_id":`+strconv.Quote(task)+`,"summary":"wrote y","changed_files":["y.txt"],"tests_claimed":["TestY"],"open_issues":[],"session_id":`+strconv.Quote(session)+`}`)
		emit("%s", finish("stop"))
	default: // ok
		emit("%s", stepStart)
		emit("%s", textEv)
		emit("%s", finish("stop"))
	}
}

// e2ePrompt extracts the prompt filename from the CLI message argv. The
// orchestrator passes "Read and follow the instructions in <path> ...",
// so the path is the argv token ending in .md.
func e2ePrompt() string {
	for _, a := range os.Args {
		for _, tok := range strings.Fields(a) {
			tok = strings.TrimRight(tok, ".,;:")
			if strings.HasSuffix(tok, ".md") {
				if i := strings.LastIndex(tok, "/"); i >= 0 {
					return tok[i+1:]
				}
				return tok
			}
		}
	}
	return ""
}

// e2eTaskID parses task-<id>-<n>.md and review-<id>-<n>.md filenames.
// Namespaced ids never contain dots, so the last dash-separated number
// is the attempt counter.
func e2eTaskID(base, prefix string) (id, n string, ok bool) {
	rest, ok := strings.CutPrefix(base, prefix)
	if !ok || !strings.HasSuffix(rest, ".md") {
		return "", "", false
	}
	rest = strings.TrimSuffix(rest, ".md")
	i := strings.LastIndex(rest, "-")
	if i < 0 {
		return "", "", false
	}
	for _, c := range rest[i+1:] {
		if c < '0' || c > '9' {
			return "", "", false
		}
	}
	return rest[:i], rest[i+1:], true
}

// e2eReviewName parses review-<id>-<n>-<agent>.md. The attempt counter
// is the first numeric segment; the reviewer slug may itself contain
// dashes (code-reviewer), so it cannot be counted from the right.
func e2eReviewName(base string) (id string, ok bool) {
	rest, ok := strings.CutPrefix(base, "review-")
	if !ok || !strings.HasSuffix(rest, ".md") {
		return "", false
	}
	parts := strings.Split(strings.TrimSuffix(rest, ".md"), "-")
	for i := 1; i < len(parts)-1; i++ {
		numeric := parts[i] != ""
		for _, c := range parts[i] {
			if c < '0' || c > '9' {
				numeric = false
				break
			}
		}
		if numeric {
			return strings.Join(parts[:i], "-"), true
		}
	}
	return "", false
}

// e2eRun answers one agent call of a hermetic end-to-end run. It
// reports whether it handled the invocation.
func e2eRun(emit func(string, ...any), session string, ts int64) bool {
	base := e2ePrompt()
	if base == "" {
		return false
	}
	stepStart := func() string {
		return `{"type":"step_start","timestamp":` + strconv.FormatInt(ts, 10) +
			`,"sessionID":` + strconv.Quote(session) + `,"part":{"id":"prt_1","sessionID":` +
			strconv.Quote(session) + `,"messageID":"msg_1","type":"step-start"}}`
	}
	finish := `{"type":"step_finish","timestamp":` + strconv.FormatInt(ts, 10) +
		`,"sessionID":` + strconv.Quote(session) + `,"part":{"id":"prt_9","sessionID":` +
		strconv.Quote(session) + `,"messageID":"msg_2","type":"step-finish","reason":"stop",` +
		`"cost":0.002,"tokens":{"input":10,"output":5,"reasoning":0,"cache":{"read":0,"write":0}}}}`
	textEv := func(text string) string {
		return `{"type":"text","timestamp":` + strconv.FormatInt(ts, 10) +
			`,"sessionID":` + strconv.Quote(session) + `,"part":{"id":"prt_3","sessionID":` +
			strconv.Quote(session) + `,"messageID":"msg_2","type":"text","text":` +
			strconv.Quote(text) + `}}`
	}
	switch {
	case base == "plan.md":
		emit("%s", stepStart())
		emit("%s", textEv(os.Getenv("FAKECLI_PLAN")))
		emit("%s", finish)
		return true
	case strings.HasPrefix(base, "review-"):
		task, ok := e2eReviewName(base)
		if !ok {
			return false
		}
		// The verdict and the requirement evidence come from the
		// environment, but the task id comes from the prompt filename:
		// static text could never match namespaced runtime task ids.
		verdict := os.Getenv("FAKECLI_REVIEW_VERDICT")
		if verdict == "" {
			verdict = "APPROVE"
		}
		evidence := os.Getenv("FAKECLI_REVIEW_EVIDENCE")
		if evidence == "" {
			evidence = "{}"
		}
		doc := `{"schema_version":1,"task_id":` + strconv.Quote(task) +
			`,"verdict":` + strconv.Quote(verdict) + `,"findings":[],` +
			`"requirement_evidence":` + evidence +
			`,"rationale":"e2e ` + verdict + `"}`
		emit("%s", stepStart())
		emit("%s", textEv(doc))
		emit("%s", finish)
		return true
	case strings.HasPrefix(base, "task-"):
		task, n, ok := e2eTaskID(base, "task-")
		if !ok {
			return false
		}
		file := os.Getenv("FAKECLI_WRITE")
		if file == "" {
			file = "e2e.txt"
		}
		// Content varies per attempt so a retry produces a worktree
		// diff instead of an empty change set.
		if err := os.WriteFile(file, []byte("e2e attempt "+n+"\n"), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "fake: write:", err)
			os.Exit(1)
		}
		doc := `{"schema_version":1,"task_id":` + strconv.Quote(task) +
			`,"summary":"e2e wrote file","changed_files":[` + strconv.Quote(file) +
			`],"tests_claimed":[],"open_issues":[],"session_id":` + strconv.Quote(session) + `}`
		emit("%s", stepStart())
		emit("%s", textEv(doc))
		emit("%s", finish)
		return true
	default:
		return false
	}
}
