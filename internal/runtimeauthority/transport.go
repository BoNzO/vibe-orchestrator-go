package runtimeauthority

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

// HostSession is the owner-invoked SSH/stdin transport. The host keeps the
// authority file; the guest controller presents its binding and token on every
// authorized operation over the session stdin/stdout. A token delivered once
// would not observe later revocation; this protocol revalidates the host
// authority before each effect and fails when the session or generation is lost.
type HostSession struct {
	store   *Store
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	reader  *bufio.Scanner
	mu      sync.Mutex
	session string
	seq     uint64
}

// StartHostSession starts the already-configured trusted guest command. The
// command must speak newline-delimited JSON on stdin/stdout. No token is placed
// in argv or environment.
func StartHostSession(cmd *exec.Cmd, store *Store) (*HostSession, error) {
	if cmd == nil || store == nil {
		return nil, fmt.Errorf("runtimeauthority: session command and authority are required")
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, err
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return nil, err
	}
	var sid [16]byte
	if _, err := rand.Read(sid[:]); err != nil {
		_ = stdin.Close()
		_ = cmd.Process.Kill()
		return nil, err
	}
	return &HostSession{store: store, cmd: cmd, stdin: stdin, reader: bufio.NewScanner(stdout), session: hex.EncodeToString(sid[:])}, nil
}

type sessionMessage struct {
	Op      string `json:"op"`
	ID      string `json:"id"`
	Session string `json:"session"`
	Guest   Guest  `json:"guest"`
	OK      bool   `json:"ok,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

// Check revalidates the current generation and performs one round-trip before an
// authorized effect. Host authority loss, stale token/epoch, session loss or a
// guest refusal returns an error and no effect may proceed.
func (s *HostSession) Check(ctx context.Context, guest Guest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if err := s.store.ValidateGuest(guest); err != nil {
		return err
	}
	s.seq++
	msg := sessionMessage{Op: "check", ID: s.session + ":" + fmt.Sprintf("%d", s.seq), Session: s.session, Guest: guest}
	raw, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	if _, err := s.stdin.Write(append(raw, '\n')); err != nil {
		return fmt.Errorf("runtimeauthority: session write: %w", err)
	}
	if !s.reader.Scan() {
		if err := s.reader.Err(); err != nil {
			return fmt.Errorf("runtimeauthority: session read: %w", err)
		}
		return fmt.Errorf("runtimeauthority: session closed")
	}
	var reply sessionMessage
	if err := json.Unmarshal(s.reader.Bytes(), &reply); err != nil {
		return fmt.Errorf("runtimeauthority: invalid session reply: %w", err)
	}
	if reply.ID != msg.ID || reply.Session != s.session || reply.Op != "check" {
		return fmt.Errorf("runtimeauthority: stale or unrelated session reply")
	}
	if !reply.OK {
		return fmt.Errorf("runtimeauthority: guest refused: %s", reply.Reason)
	}
	return nil
}

// Close terminates the session and reaps the child.
func (s *HostSession) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.stdin.Close()
	if s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	return s.cmd.Wait()
}
