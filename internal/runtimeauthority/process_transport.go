package runtimeauthority

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"sync/atomic"
)

// defaultStderrLimit bounds process diagnostics kept for error reporting. It is
// deliberately small: the authority channel is stdout and must never carry
// unbounded guest output.
const defaultStderrLimit = 64 << 10

// boundedBuffer keeps at most limit bytes and reports whether it truncated.
type boundedBuffer struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.limit <= 0 {
		b.limit = defaultStderrLimit
	}
	remaining := b.limit - b.buf.Len()
	if remaining <= 0 {
		b.truncated = true
		return len(p), nil
	}
	if len(p) > remaining {
		b.truncated = true
		p = p[:remaining]
	}
	_, _ = b.buf.Write(p)
	return len(p), nil
}

func (b *boundedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.truncated {
		return b.buf.String() + "\n[stderr truncated]"
	}
	return b.buf.String()
}

// ProcessTransport exposes one child process stdin/stdout as the exclusive
// io.ReadWriteCloser required by the authority protocol. Close is interruptive:
// it closes both pipes and kills the process so a blocked Read or Write returns.
// Wait reaps the child exactly once. Stderr is bounded and never mixed with the
// authority stream.
type ProcessTransport struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	stderr  *boundedBuffer
	closed  atomic.Bool
	close   sync.Once
	closeEr error
	wait    sync.Once
	waitErr error
}

// StartProcessTransport starts cmd and binds its stdin/stdout/stderr. The caller
// owns the returned transport and must Wait for the child after the authority
// protocol has stopped.
func StartProcessTransport(cmd *exec.Cmd) (*ProcessTransport, error) {
	if cmd == nil {
		return nil, fmt.Errorf("%w: process command is required", ErrProtocol)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("%w: guest stdin: %v", ErrProtocol, err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("%w: guest stdout: %v", ErrProtocol, err)
	}
	stderr := &boundedBuffer{limit: defaultStderrLimit}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		return nil, fmt.Errorf("%w: start guest: %v", ErrProtocol, err)
	}
	return &ProcessTransport{cmd: cmd, stdin: stdin, stdout: stdout, stderr: stderr}, nil
}

func (p *ProcessTransport) Read(b []byte) (int, error) {
	if p == nil || p.stdout == nil {
		return 0, io.EOF
	}
	return p.stdout.Read(b)
}

func (p *ProcessTransport) Write(b []byte) (int, error) {
	if p == nil || p.stdin == nil {
		return 0, fmt.Errorf("%w: transport is closed", ErrSessionClosed)
	}
	return p.stdin.Write(b)
}

// Close interrupts the process and both pipes. It is idempotent.
func (p *ProcessTransport) Close() error {
	if p == nil {
		return nil
	}
	p.close.Do(func() {
		p.closed.Store(true)
		var errs []error
		if p.stdin != nil {
			errs = append(errs, p.stdin.Close())
		}
		if p.cmd != nil && p.cmd.Process != nil {
			errs = append(errs, p.cmd.Process.Kill())
		}
		if p.stdout != nil {
			errs = append(errs, p.stdout.Close())
		}
		p.closeEr = errors.Join(errs...)
	})
	return p.closeEr
}

// Wait reaps the child and reports its exit. It is safe to call more than once.
func (p *ProcessTransport) Wait() error {
	if p == nil || p.cmd == nil {
		return nil
	}
	p.wait.Do(func() { p.waitErr = p.cmd.Wait() })
	return p.waitErr
}

// Stderr returns the bounded captured diagnostics.
func (p *ProcessTransport) Stderr() string {
	if p == nil || p.stderr == nil {
		return ""
	}
	return p.stderr.String()
}

// HostAuthoritySession owns one guest process and the dispatcher serving the
// trusted authority over its stdio. It never uses the legacy HostSession.Check
// channel on the same stream.
type HostAuthoritySession struct {
	transport   *ProcessTransport
	done        chan error
	cancel      context.CancelFunc
	waitOnce    sync.Once
	waitErr     error
	interrupted atomic.Bool
}

// StartHostAuthoritySession starts cmd and serves ServeHostAuthorityWithJournal
// on its process transport. The returned session is ready to Wait.
func StartHostAuthoritySession(ctx context.Context, cmd *exec.Cmd, store *Store, journal EffectJournal) (*HostAuthoritySession, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: context is required", ErrProtocol)
	}
	transport, err := StartProcessTransport(cmd)
	if err != nil {
		return nil, err
	}
	serveCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- ServeHostAuthorityWithJournal(serveCtx, transport, store, journal)
	}()
	return &HostAuthoritySession{transport: transport, done: done, cancel: cancel}, nil
}

// Wait stops the dispatcher, reaps the child and returns the first failure.
func (s *HostAuthoritySession) Wait() error {
	if s == nil {
		return nil
	}
	s.waitOnce.Do(func() {
		serveErr := <-s.done
		waitErr := s.transport.Wait()
		// A normal guest exit closes stdout; the dispatcher then returns nil.
		// A killed process after an explicit interruption returns a signal
		// error, which is expected and not a protocol failure.
		if errors.Is(serveErr, context.Canceled) {
			serveErr = nil
		}
		if waitErr != nil && s.interrupted.Load() {
			waitErr = nil
		}
		s.waitErr = errors.Join(serveErr, waitErr)
	})
	return s.waitErr
}

// Close interrupts the session without waiting.
func (s *HostAuthoritySession) Close() error {
	if s == nil {
		return nil
	}
	s.interrupted.Store(true)
	s.cancel()
	return s.transport.Close()
}

// Stderr exposes the bounded guest diagnostics for host-side error context.
func (s *HostAuthoritySession) Stderr() string {
	if s == nil {
		return ""
	}
	return s.transport.Stderr()
}
