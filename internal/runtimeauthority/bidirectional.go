package runtimeauthority

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ProtocolVersion identifies the trusted host/guest session protocol. V1.1
// only validates the session binding; admission and effect authorization are
// deliberately outside this protocol.
const ProtocolVersion = 1

const (
	opValidateSession = "validate_session"
	opJournalCall     = "journal_call"
	maxSessionFrame   = 64 << 10
	maxSessionID      = 128
)

var (
	ErrProtocol         = errors.New("runtimeauthority: session protocol error")
	ErrSessionClosed    = errors.New("runtimeauthority: session closed")
	ErrLoopChecksFailed = errors.New("runtimeauthority: loop verification checks failed")
)

type wireRequest struct {
	Version          int             `json:"version"`
	ID               string          `json:"id"`
	Op               string          `json:"op"`
	Guest            Guest           `json:"guest"`
	IntentID         string          `json:"intent_id,omitempty"`
	Revision         int64           `json:"revision,omitempty"`
	Kind             string          `json:"kind,omitempty"`
	Resource         string          `json:"resource,omitempty"`
	ExpectedIdentity string          `json:"expected_identity,omitempty"`
	Identity         string          `json:"identity,omitempty"`
	Outcome          string          `json:"outcome,omitempty"`
	Evidence         string          `json:"evidence,omitempty"`
	Method           string          `json:"method,omitempty"`
	Payload          json.RawMessage `json:"payload,omitempty"`
}

type wireResponse struct {
	Version  int             `json:"version"`
	ID       string          `json:"id"`
	Op       string          `json:"op"`
	OK       bool            `json:"ok"`
	Error    string          `json:"error,omitempty"`
	Code     string          `json:"code,omitempty"`
	Revision int64           `json:"revision,omitempty"`
	Payload  json.RawMessage `json:"payload,omitempty"`
}

// GuestClient sends correlated session-validation requests to the trusted host
// authority. It intentionally exposes no operation that authorizes an effect:
// a successful ValidateSession only proves the session binding.
type GuestClient struct {
	transport io.ReadWriteCloser
	reader    *bufio.Reader
	sem       chan struct{}
	prefix    string
	seq       uint64
	closed    atomic.Bool
	closedCh  chan struct{}
	closeOnce sync.Once
	closeErr  error
}

// NewGuestClient creates a client over an exclusive bidirectional transport.
// A nil transport is rejected; the caller must not share the transport with
// another client because responses are correlated by request ID, not stream.
// The transport contract is explicit: Close must interrupt blocked Read and
// Write calls. The net.Pipe transport pins that contract in tests; it is not
// inferred for arbitrary io.ReadWriteCloser implementations.
func NewGuestClient(transport io.ReadWriteCloser) (*GuestClient, error) {
	if transport == nil {
		return nil, fmt.Errorf("%w: transport is required", ErrProtocol)
	}
	// Transports may advertise deadlines but fail to apply them (exec pipes
	// on some platforms). Cancellation then falls back to closing the client
	// and the controller exits; a deadline failure is never treated as proof
	// of interruption.
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, err
	}
	sem := make(chan struct{}, 1)
	sem <- struct{}{}
	return &GuestClient{
		transport: transport,
		reader:    bufio.NewReader(transport),
		sem:       sem,
		prefix:    hex.EncodeToString(nonce[:]),
		closedCh:  make(chan struct{}),
	}, nil
}

// ValidateSession asks the host authority to validate the guest binding. It
// returns nil only for a correlated successful response. Timeouts and transport
// failures close the client, so a later request cannot reuse a stale success.
func (c *GuestClient) ValidateSession(ctx context.Context, guest Guest) error {
	response, err := c.roundTrip(ctx, func(id string) wireRequest {
		return wireRequest{Version: ProtocolVersion, ID: id, Op: opValidateSession, Guest: guest}
	})
	if err != nil {
		return err
	}
	return responseOK(response)
}

// JournalCall invokes one whitelisted typed journal operation on the host
// authority. The payload is opaque to the transport but is decoded strictly by
// the host dispatcher; no SQL or database handle crosses the session.
func (c *GuestClient) JournalCall(ctx context.Context, guest Guest, method string, request, response any) error {
	if method == "" {
		return fmt.Errorf("%w: journal method is required", ErrProtocol)
	}
	raw, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("%w: encode journal request: %v", ErrProtocol, err)
	}
	if len(raw) > maxSessionFrame {
		return fmt.Errorf("%w: journal request exceeds frame limit", ErrProtocol)
	}
	result, err := c.roundTrip(ctx, func(id string) wireRequest {
		return wireRequest{Version: ProtocolVersion, ID: id, Op: opJournalCall, Guest: guest, Method: method, Payload: raw}
	})
	if err != nil {
		return err
	}
	if err := responseOK(result); err != nil {
		return err
	}
	if response == nil {
		return nil
	}
	if len(result.Payload) == 0 {
		return fmt.Errorf("%w: empty journal response", ErrProtocol)
	}
	if err := decodeStrict(result.Payload, response); err != nil {
		return fmt.Errorf("%w: decode journal response: %v", ErrProtocol, err)
	}
	return nil
}

func (c *GuestClient) acquire(ctx context.Context) error {
	select {
	case <-c.sem:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-c.closedCh:
		return ErrSessionClosed
	}
}

func (c *GuestClient) release() {
	select {
	case c.sem <- struct{}{}:
	default:
	}
}

// transportDeadlines is implemented by transports that can interrupt blocked
// I/O with a deadline (os.File pipes, net.Conn). When present, cancellation
// is effective without closing the peer or leaking a reader goroutine.
type transportDeadlines interface {
	SetReadDeadline(time.Time) error
	SetWriteDeadline(time.Time) error
}

func (c *GuestClient) roundTrip(ctx context.Context, build func(string) wireRequest) (wireResponse, error) {
	if c == nil || c.transport == nil {
		return wireResponse{}, fmt.Errorf("%w: client is not initialized", ErrProtocol)
	}
	if ctx == nil {
		return wireResponse{}, fmt.Errorf("%w: context is required", ErrProtocol)
	}
	if err := c.acquire(ctx); err != nil {
		return wireResponse{}, err
	}
	defer c.release()
	if c.closed.Load() {
		return wireResponse{}, ErrSessionClosed
	}
	if err := ctx.Err(); err != nil {
		_ = c.close()
		return wireResponse{}, err
	}
	c.seq++
	request := build(fmt.Sprintf("%s:%d", c.prefix, c.seq))
	raw, err := json.Marshal(request)
	if err != nil {
		return wireResponse{}, fmt.Errorf("%w: encode request: %v", ErrProtocol, err)
	}
	if len(raw) > maxSessionFrame {
		_ = c.close()
		return wireResponse{}, fmt.Errorf("%w: request exceeds frame limit", ErrProtocol)
	}

	done := make(chan struct{})
	watcherDone := make(chan struct{})
	deadlines, hasDeadlines := c.transport.(transportDeadlines)
	go func() {
		defer close(watcherDone)
		select {
		case <-ctx.Done():
			if hasDeadlines {
				_ = deadlines.SetReadDeadline(time.Now())
				_ = deadlines.SetWriteDeadline(time.Now())
			}
			_ = c.close()
		case <-done:
		}
	}()
	if hasDeadlines {
		if deadline, ok := ctx.Deadline(); ok {
			_ = deadlines.SetReadDeadline(deadline)
			_ = deadlines.SetWriteDeadline(deadline)
		}
		defer func() {
			_ = deadlines.SetReadDeadline(time.Time{})
			_ = deadlines.SetWriteDeadline(time.Time{})
		}()
	}
	defer func() {
		close(done)
		<-watcherDone
	}()

	type writeResult struct{ err error }
	writeCh := make(chan writeResult, 1)
	go func() {
		writeCh <- writeResult{err: writeFrame(c.transport, append(raw, '\n'))}
	}()
	select {
	case <-ctx.Done():
		_ = c.close()
		return wireResponse{}, ctx.Err()
	case wr := <-writeCh:
		if wr.err != nil {
			_ = c.close()
			if ctxErr := ctx.Err(); ctxErr != nil {
				return wireResponse{}, ctxErr
			}
			// A transport timeout caused by the caller's own deadline is a
			// cancellation, not a protocol failure.
			if _, ok := ctx.Deadline(); ok && errors.Is(wr.err, os.ErrDeadlineExceeded) {
				return wireResponse{}, context.DeadlineExceeded
			}
			if dl, ok := ctx.Deadline(); ok && !time.Now().Before(dl) {
				return wireResponse{}, context.DeadlineExceeded
			}
			return wireResponse{}, fmt.Errorf("%w: write request: %v", ErrSessionClosed, wr.err)
		}
	}
	// The read runs in its own goroutine so a peer that never answers cannot
	// hold the controller past the caller's cancellation. The abandoned
	// reader finishes at EOF or when the peer closes; the caller is bounded.
	type readResult struct {
		frame []byte
		err   error
	}
	readCh := make(chan readResult, 1)
	go func() {
		frame, err := readFrame(c.reader)
		readCh <- readResult{frame: frame, err: err}
	}()
	var frame []byte
	select {
	case <-ctx.Done():
		_ = c.close()
		return wireResponse{}, ctx.Err()
	case rr := <-readCh:
		frame, err = rr.frame, rr.err
	}
	if err != nil {
		_ = c.close()
		if ctxErr := ctx.Err(); ctxErr != nil {
			return wireResponse{}, ctxErr
		}
		if _, ok := ctx.Deadline(); ok && errors.Is(err, os.ErrDeadlineExceeded) {
			return wireResponse{}, context.DeadlineExceeded
		}
		if dl, ok := ctx.Deadline(); ok && !time.Now().Before(dl) {
			return wireResponse{}, context.DeadlineExceeded
		}
		return wireResponse{}, fmt.Errorf("%w: read response: %v", ErrSessionClosed, err)
	}
	var response wireResponse
	if err := decodeStrict(frame, &response); err != nil {
		_ = c.close()
		return wireResponse{}, fmt.Errorf("%w: decode response: %v", ErrProtocol, err)
	}
	if response.Version != ProtocolVersion || response.ID != request.ID || response.Op != request.Op {
		_ = c.close()
		return wireResponse{}, fmt.Errorf("%w: uncorrelated response", ErrProtocol)
	}
	if response.OK && response.Error != "" {
		_ = c.close()
		return wireResponse{}, fmt.Errorf("%w: contradictory response", ErrProtocol)
	}
	if !response.OK && response.Error == "" {
		_ = c.close()
		return wireResponse{}, fmt.Errorf("%w: denied without reason", ErrProtocol)
	}
	if err := ctx.Err(); err != nil {
		_ = c.close()
		return wireResponse{}, err
	}
	if c.closed.Load() {
		return wireResponse{}, ErrSessionClosed
	}
	return response, nil
}

func responseOK(response wireResponse) error {
	if response.OK {
		return nil
	}
	switch response.Code {
	case "m2_conflict":
		return fmt.Errorf("%w: %s", ErrM2Conflict, response.Error)
	case "m2_uncertain":
		return fmt.Errorf("%w: %s", ErrM2Uncertain, response.Error)
	case "m2_quarantined":
		return fmt.Errorf("%w: %s", ErrM2Quarantined, response.Error)
	case "m2_unavailable":
		return fmt.Errorf("%w: %s", ErrM2Unavailable, response.Error)
	case "loop_checks_failed":
		return fmt.Errorf("%w: %s", ErrLoopChecksFailed, response.Error)
	default:
		return fmt.Errorf("%w: %s", ErrUnauthorized, response.Error)
	}
}

// Close closes the trusted transport and interrupts a blocked request. It is
// safe to call more than once.
func (c *GuestClient) Close() error {
	if c == nil {
		return nil
	}
	return c.close()
}

func (c *GuestClient) close() error {
	c.closed.Store(true)
	c.closeOnce.Do(func() {
		close(c.closedCh)
		c.closeErr = c.transport.Close()
	})
	return c.closeErr
}

// ServeHostAuthority dispatches guest requests against the existing host
// authority. V1.2 callers use ServeHostAuthorityWithJournal to authorize
// durable intent/effect operations; this compatibility entry point exposes
// session validation only.
func ServeHostAuthority(ctx context.Context, transport io.ReadWriteCloser, store *Store) error {
	return ServeHostAuthorityWithJournal(ctx, transport, store, nil)
}

func writeFrame(w io.Writer, frame []byte) error {
	for len(frame) > 0 {
		n, err := w.Write(frame)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		frame = frame[n:]
	}
	return nil
}

func readFrame(reader *bufio.Reader) ([]byte, error) {
	frame := make([]byte, 0, 4096)
	for {
		chunk, err := reader.ReadSlice('\n')
		if len(frame)+len(chunk) > maxSessionFrame {
			return nil, fmt.Errorf("%w: response exceeds frame limit", ErrProtocol)
		}
		frame = append(frame, chunk...)
		switch {
		case err == nil:
			return bytes.TrimSuffix(frame, []byte{'\n'}), nil
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		default:
			return nil, err
		}
	}
}

// decodeStrict rejects duplicate object keys, unknown fields and trailing
// values before decoding the frame into dst.
func decodeStrict(raw []byte, dst any) error {
	if len(raw) == 0 || len(raw) > maxSessionFrame {
		return fmt.Errorf("%w: invalid frame length", ErrProtocol)
	}
	if err := rejectDuplicateKeys(raw); err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("%w: trailing value", ErrProtocol)
		}
		return err
	}
	return nil
}

func rejectDuplicateKeys(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value func() error
	value = func() error {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		delim, ok := token.(json.Delim)
		if !ok {
			return nil
		}
		switch delim {
		case '{':
			keys := map[string]struct{}{}
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return err
				}
				key, ok := keyToken.(string)
				if !ok {
					return fmt.Errorf("%w: object key is not a string", ErrProtocol)
				}
				normalized := strings.ToLower(key)
				if _, duplicate := keys[normalized]; duplicate {
					return fmt.Errorf("%w: duplicate key %q", ErrProtocol, key)
				}
				keys[normalized] = struct{}{}
				if err := value(); err != nil {
					return err
				}
			}
			end, err := decoder.Token()
			if err != nil {
				return err
			}
			if end != json.Delim('}') {
				return fmt.Errorf("%w: malformed object", ErrProtocol)
			}
		case '[':
			for decoder.More() {
				if err := value(); err != nil {
					return err
				}
			}
			end, err := decoder.Token()
			if err != nil {
				return err
			}
			if end != json.Delim(']') {
				return fmt.Errorf("%w: malformed array", ErrProtocol)
			}
		default:
			return fmt.Errorf("%w: unexpected delimiter %q", ErrProtocol, delim)
		}
		return nil
	}
	if err := value(); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return fmt.Errorf("%w: trailing value", ErrProtocol)
		}
		return err
	}
	return nil
}
