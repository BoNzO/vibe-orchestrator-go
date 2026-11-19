// Command fakecli is a hermetic stand-in for `opencode run --format
// json`. It is compiled from the repo toolchain into a temp dir by tests
// (never installed, never on PATH) and emits canned JSONL streams:
//
//	FAKECLI_MODE=ok|tool|invalid|empty|hang|big|nonzero|crash|error-event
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
