package runtimeauthority

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestProcessTransportHelper(t *testing.T) {
	if os.Getenv("GO_WANT_PROCESS_TRANSPORT_HELPER") != "1" {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		_, _ = os.Stdout.WriteString("echo:" + scanner.Text() + "\n")
	}
	_, _ = os.Stderr.Write(bytes.Repeat([]byte("x"), defaultStderrLimit+4096))
}

func processHelper(t *testing.T) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=TestProcessTransportHelper")
	cmd.Env = append(os.Environ(), "GO_WANT_PROCESS_TRANSPORT_HELPER=1")
	return cmd
}

func TestProcessTransportEchoAndBoundedStderr(t *testing.T) {
	transport, err := StartProcessTransport(processHelper(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := transport.Write([]byte("hello\n")); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(transport).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(line) != "echo:hello" {
		t.Fatalf("echo = %q", line)
	}
	if err := transport.Wait(); err != nil {
		t.Fatalf("wait: %v", err)
	}
	if stderr := transport.Stderr(); len(stderr) > defaultStderrLimit+len("\n[stderr truncated]") || !strings.Contains(stderr, "[stderr truncated]") {
		t.Fatalf("stderr not bounded: %d %q", len(stderr), stderr)
	}
	if err := transport.Close(); err != nil && !strings.Contains(err.Error(), "process already finished") {
		t.Logf("close after exit: %v", err)
	}
	if err := transport.Close(); err != nil && !strings.Contains(err.Error(), "process already finished") {
		t.Logf("second close: %v", err)
	}
}

func TestProcessTransportCloseInterruptsRead(t *testing.T) {
	transport, err := StartProcessTransport(processHelper(t))
	if err != nil {
		t.Fatal(err)
	}
	read := make(chan error, 1)
	go func() {
		_, err := transport.Read(make([]byte, 32))
		read <- err
	}()
	time.Sleep(50 * time.Millisecond)
	if err := transport.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-read:
		if err == nil {
			t.Fatal("blocked Read returned success after Close")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close did not interrupt a blocked Read")
	}
	if err := transport.Wait(); err != nil {
		t.Logf("wait after interrupt: %v", err)
	}
}

func TestStartHostAuthoritySessionRejectsMissingAuthority(t *testing.T) {
	session, err := StartHostAuthoritySession(context.Background(), processHelper(t), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = session.Close()
	if err := session.Wait(); err == nil {
		t.Fatal("missing host authority was accepted")
	}
	_ = session.Stderr()
}

var _ io.ReadWriteCloser = (*ProcessTransport)(nil)
