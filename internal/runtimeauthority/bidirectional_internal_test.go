package runtimeauthority

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type authorityHarness struct {
	conn  net.Conn
	done  chan error
	once  sync.Once
	final error
}

func (h *authorityHarness) wait(t *testing.T, timeout time.Duration) error {
	t.Helper()
	h.once.Do(func() {
		select {
		case h.final = <-h.done:
		case <-time.After(timeout):
			h.final = errors.New("host dispatcher did not stop")
		}
	})
	return h.final
}

func startAuthorityDispatcher(t *testing.T, store *Store) *authorityHarness {
	t.Helper()
	client, server := net.Pipe()
	h := &authorityHarness{conn: client, done: make(chan error, 1)}
	go func() { h.done <- ServeHostAuthority(context.Background(), server, store) }()
	t.Cleanup(func() {
		_ = client.Close()
		_ = h.wait(t, time.Second)
	})
	return h
}

func validGuest(req CreateRequest, r Record, token string) Guest {
	return Guest{
		DomainRoot: req.DomainRoot,
		Journal:    req.Journal,
		VMName:     req.VMName,
		MachineID:  req.MachineID,
		InstanceID: req.InstanceID,
		Epoch:      r.Epoch,
		Token:      token,
	}
}

func readWireResponse(t *testing.T, conn net.Conn) wireResponse {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	var response wireResponse
	if err := json.Unmarshal(line, &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return response
}

func writeRaw(t *testing.T, conn net.Conn, raw string) {
	t.Helper()
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(conn, raw+"\n"); err != nil {
		t.Fatalf("write raw frame: %v", err)
	}
}

func waitGoroutines(t *testing.T, max int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > max && time.Now().Before(deadline) {
		runtime.Gosched()
		time.Sleep(10 * time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > max {
		t.Fatalf("goroutine leak: got %d, want <= %d", got, max)
	}
}

func TestGuestDispatcherRoundTrip(t *testing.T) {
	store, req, record, token := sessionStore(t)
	h := startAuthorityDispatcher(t, store)
	client, err := NewGuestClient(h.conn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()

	if err := client.ValidateSession(context.Background(), validGuest(req, record, token)); err != nil {
		t.Fatalf("valid session rejected: %v", err)
	}
}

func TestGuestDispatcherRejectsInvalidBinding(t *testing.T) {
	store, req, record, token := sessionStore(t)
	h := startAuthorityDispatcher(t, store)
	client, err := NewGuestClient(h.conn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()

	cases := map[string]func(*Guest){
		"missing":  func(g *Guest) { *g = Guest{} },
		"epoch":    func(g *Guest) { g.Epoch++ },
		"token":    func(g *Guest) { g.Token = "wrong" },
		"vm":       func(g *Guest) { g.VMName = "other-vm" },
		"machine":  func(g *Guest) { g.MachineID = "other-machine" },
		"instance": func(g *Guest) { g.InstanceID = "other-instance" },
		"domain":   func(g *Guest) { g.DomainRoot = "/tmp/other-domain" },
		"journal":  func(g *Guest) { g.Journal = "/tmp/other-journal" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			guest := validGuest(req, record, token)
			mutate(&guest)
			if err := client.ValidateSession(context.Background(), guest); err == nil {
				t.Fatal("invalid session authorized")
			}
		})
	}

	if _, err := store.RequestFence(record.Epoch, "test"); err != nil {
		t.Fatal(err)
	}
	if err := client.ValidateSession(context.Background(), validGuest(req, record, token)); err == nil {
		t.Fatal("retired session authorized")
	}
}

func TestGuestDispatcherRejectsMalformedAndUnknownOperation(t *testing.T) {
	byID := func(req wireRequest) string {
		raw, _ := json.Marshal(req)
		return string(raw)
	}

	t.Run("unknown operation", func(t *testing.T) {
		store, req, record, token := sessionStore(t)
		h := startAuthorityDispatcher(t, store)
		request := wireRequest{Version: ProtocolVersion, ID: "raw:1", Op: "execute_effect", Guest: validGuest(req, record, token)}
		writeRaw(t, h.conn, byID(request))
		response := readWireResponse(t, h.conn)
		if response.OK || response.ID != request.ID || response.Error != "unknown_operation" {
			t.Fatalf("unexpected response: %+v", response)
		}
	})

	malformed := map[string]string{
		"empty object":    `{}`,
		"duplicate id":    `{"version":1,"id":"a","id":"b","op":"validate_session"}`,
		"case duplicate":  `{"version":1,"id":"a","ID":"b","op":"validate_session","guest":{}}`,
		"guest duplicate": `{"version":1,"id":"a","op":"validate_session","guest":{"Token":"x","token":"y"}}`,
		"unknown field":   `{"version":1,"id":"a","op":"validate_session","guest":{},"extra":true}`,
		"trailing value":  `{"version":1,"id":"a","op":"validate_session","guest":{}} true`,
		"invalid version": `{"version":2,"id":"a","op":"validate_session","guest":{}}`,
	}
	for name, raw := range malformed {
		t.Run(name, func(t *testing.T) {
			store, _, _, _ := sessionStore(t)
			h := startAuthorityDispatcher(t, store)
			defer func() { _ = h.conn.Close() }()
			if _, err := io.WriteString(h.conn, raw+"\n"); err != nil {
				t.Fatalf("write malformed frame: %v", err)
			}
			_ = h.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			_, err := bufio.NewReader(h.conn).ReadBytes('\n')
			if err == nil {
				t.Fatal("malformed request received a response instead of rejection")
			}
			if err := h.wait(t, 2*time.Second); err == nil {
				t.Fatal("dispatcher accepted malformed request")
			}
		})
	}
}

func TestGuestDispatcherRejectsOversizedFrame(t *testing.T) {
	store, _, _, _ := sessionStore(t)
	h := startAuthorityDispatcher(t, store)
	defer func() { _ = h.conn.Close() }()
	_ = h.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, _ = io.WriteString(h.conn, strings.Repeat("x", maxSessionFrame+1)+"\n")
	_ = h.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, _ = bufio.NewReader(h.conn).ReadBytes('\n')
	if err := h.wait(t, 2*time.Second); err == nil {
		t.Fatal("oversized frame accepted")
	}
}

func TestGuestClientRejectsContradictoryOrUncorrelatedResponses(t *testing.T) {
	cases := map[string]func(string) string{
		"wrong id": func(string) string {
			return `{"version":1,"id":"other","op":"validate_session","ok":true}`
		},
		"wrong op": func(id string) string {
			return fmt.Sprintf(`{"version":1,"id":%q,"op":"other","ok":true}`, id)
		},
		"ok with error": func(id string) string {
			return fmt.Sprintf(`{"version":1,"id":%q,"op":"validate_session","ok":true,"error":"denied"}`, id)
		},
		"denied without error": func(id string) string {
			return fmt.Sprintf(`{"version":1,"id":%q,"op":"validate_session","ok":false}`, id)
		},
		"unknown response field": func(id string) string {
			return fmt.Sprintf(`{"version":1,"id":%q,"op":"validate_session","ok":true,"extra":true}`, id)
		},
		"duplicate response field": func(id string) string {
			return fmt.Sprintf(`{"version":1,"id":%q,"op":"validate_session","ok":true,"ok":false,"error":"denied"}`, id)
		},
		"case duplicate response field": func(id string) string {
			return fmt.Sprintf(`{"version":1,"id":%q,"op":"validate_session","ok":true,"OK":false,"error":"denied"}`, id)
		},
	}
	for name, respond := range cases {
		t.Run(name, func(t *testing.T) {
			clientConn, serverConn := net.Pipe()
			defer func() { _ = serverConn.Close() }()
			go func() {
				line, err := bufio.NewReader(serverConn).ReadBytes('\n')
				if err != nil {
					return
				}
				var request wireRequest
				_ = json.Unmarshal(line, &request)
				_, _ = io.WriteString(serverConn, respond(request.ID)+"\n")
			}()
			client, err := NewGuestClient(clientConn)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = client.Close() }()
			if err := client.ValidateSession(context.Background(), Guest{}); err == nil {
				t.Fatal("contradictory response authorized")
			}
		})
	}
}

func TestGuestClientRejectsOversizedResponse(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer func() { _ = serverConn.Close() }()
	go func() {
		_, _ = bufio.NewReader(serverConn).ReadBytes('\n')
		_, _ = io.WriteString(serverConn, strings.Repeat("x", maxSessionFrame+1)+"\n")
	}()
	client, err := NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	if err := client.ValidateSession(context.Background(), Guest{}); err == nil {
		t.Fatal("oversized response authorized")
	}
}

func TestGuestClientUsesUniqueCorrelatedRequestIDs(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer func() { _ = serverConn.Close() }()
	ids := make(chan string, 2)
	go func() {
		reader := bufio.NewReader(serverConn)
		for i := 0; i < 2; i++ {
			line, err := reader.ReadBytes('\n')
			if err != nil {
				return
			}
			var request wireRequest
			if json.Unmarshal(line, &request) != nil {
				return
			}
			ids <- request.ID
			response, _ := json.Marshal(wireResponse{Version: ProtocolVersion, ID: request.ID, Op: request.Op, OK: true})
			_, _ = serverConn.Write(append(response, '\n'))
		}
	}()
	client, err := NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	for i := 0; i < 2; i++ {
		if err := client.ValidateSession(context.Background(), Guest{}); err != nil {
			t.Fatal(err)
		}
	}
	first, second := <-ids, <-ids
	if first == "" || second == "" || first == second {
		t.Fatalf("request IDs are not unique: %q %q", first, second)
	}
}

func TestGuestClientSecondCallerHonorsItsDeadline(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer func() { _ = serverConn.Close() }()
	client, err := NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	firstDone := make(chan error, 1)
	go func() { firstDone <- client.ValidateSession(context.Background(), Guest{}) }()
	deadline := time.Now().Add(time.Second)
	for len(client.sem) != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if len(client.sem) != 0 {
		t.Fatal("first request did not acquire the client")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	if err := client.ValidateSession(ctx, Guest{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second caller exceeded its deadline: %v", err)
	}
	_ = client.Close()
	select {
	case err := <-firstDone:
		if err == nil {
			t.Fatal("first request succeeded after close")
		}
	case <-time.After(time.Second):
		t.Fatal("first request did not stop after close")
	}
}

func TestSessionTransportCloseInterruptsBlockedIO(t *testing.T) {
	t.Run("read", func(t *testing.T) {
		client, server := net.Pipe()
		defer func() { _ = server.Close() }()
		done := make(chan error, 1)
		go func() {
			_, err := client.Read(make([]byte, 1))
			done <- err
		}()
		time.Sleep(10 * time.Millisecond)
		if err := client.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("read survived transport close")
			}
		case <-time.After(time.Second):
			t.Fatal("transport close did not interrupt blocked read")
		}
	})

	t.Run("write", func(t *testing.T) {
		client, server := net.Pipe()
		defer func() { _ = server.Close() }()
		done := make(chan error, 1)
		go func() {
			_, err := client.Write([]byte("blocked"))
			done <- err
		}()
		time.Sleep(10 * time.Millisecond)
		if err := client.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("write survived transport close")
			}
		case <-time.After(time.Second):
			t.Fatal("transport close did not interrupt blocked write")
		}
	})
}

func TestGuestClientDoesNotReturnSuccessAfterCancellation(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer func() { _ = serverConn.Close() }()
	requestRead := make(chan struct{})
	release := make(chan struct{})
	go func() {
		reader := bufio.NewReader(serverConn)
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return
		}
		var request wireRequest
		if json.Unmarshal(line, &request) != nil {
			return
		}
		close(requestRead)
		<-release
		response, _ := json.Marshal(wireResponse{Version: ProtocolVersion, ID: request.ID, Op: request.Op, OK: true})
		_, _ = serverConn.Write(append(response, '\n'))
	}()
	client, err := NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- client.ValidateSession(ctx, Guest{}) }()
	select {
	case <-requestRead:
	case <-time.After(time.Second):
		t.Fatal("request was not sent")
	}
	cancel()
	close(release)
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled request returned success or wrong error: %v", err)
	}
}

func TestGuestClientTimeoutAndLossFailClosed(t *testing.T) {
	t.Run("timeout", func(t *testing.T) {
		clientConn, serverConn := net.Pipe()
		defer func() { _ = serverConn.Close() }()
		before := runtime.NumGoroutine()
		client, err := NewGuestClient(clientConn)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		if err := client.ValidateSession(ctx, Guest{}); err == nil {
			t.Fatal("timeout treated as authorization")
		}
		if err := client.ValidateSession(context.Background(), Guest{}); err == nil {
			t.Fatal("closed client authorized a later request")
		}
		if err := client.Close(); err != nil {
			t.Fatal(err)
		}
		waitGoroutines(t, before+1)
	})

	t.Run("transport loss", func(t *testing.T) {
		clientConn, serverConn := net.Pipe()
		client, err := NewGuestClient(clientConn)
		if err != nil {
			t.Fatal(err)
		}
		_ = serverConn.Close()
		if err := client.ValidateSession(context.Background(), Guest{}); err == nil {
			t.Fatal("lost transport treated as authorization")
		}
		if err := client.ValidateSession(context.Background(), Guest{}); err == nil {
			t.Fatal("lost client authorized a later request")
		}
		if err := client.Close(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestHostDispatcherCancellationInterruptsBlockedRead(t *testing.T) {
	store, _, _, _ := sessionStore(t)
	clientConn, serverConn := net.Pipe()
	defer func() { _ = clientConn.Close() }()
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- ServeHostAuthority(ctx, serverConn, store) }()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("dispatcher cancellation: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("dispatcher blocked read did not observe cancellation")
	}
	waitGoroutines(t, before+1)
}
