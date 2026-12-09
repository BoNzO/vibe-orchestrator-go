package gateway

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// FixedRelay connects an internal-only worker network to one trusted gateway
// listener. The worker cannot select an upstream host, port, path or query.
type FixedRelay struct {
	upstream *url.URL
	intent   string
	client   *http.Client
}

// intentIDPattern bounds the pinned intent to a safe identifier.
var intentIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func NewFixedRelay(rawURL string, transport http.RoundTripper) (*FixedRelay, error) {
	return NewFixedRelayForIntent(rawURL, transport, "")
}

// NewFixedRelayForIntent pins the intent at the trusted relay instead of
// trusting a client header. The relay container is created per intent, so a
// harness that cannot set headers (FreeHand) still reaches the gateway while
// the agent cannot choose or substitute another intent.
func NewFixedRelayForIntent(rawURL string, transport http.RoundTripper, intent string) (*FixedRelay, error) {
	if intent != "" && !intentIDPattern.MatchString(intent) {
		return nil, errors.New("gateway relay: invalid pinned intent")
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.Port() == "" {
		return nil, errors.New("gateway relay: invalid trusted listener")
	}
	fixture := (u.Hostname() == "127.0.0.1" || u.Hostname() == "::1") && transport != nil
	production := u.Hostname() == "host.containers.internal" && transport == nil
	if !fixture && !production {
		return nil, errors.New("gateway relay: unsupported listener")
	}
	if transport == nil {
		transport = &http.Transport{Proxy: nil}
	}
	return &FixedRelay{upstream: u, intent: intent, client: &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (relay *FixedRelay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if relay.intent != "" {
		// The pinned intent wins over anything the worker sent.
		r.Header.Set("X-Vibe-Intent", relay.intent)
	}
	if r.Method != http.MethodPost || r.URL.Host != "" || r.URL.RawQuery != "" || (r.URL.Path != "/v1/chat/completions" && r.URL.Path != "/openai/v1/chat/completions" && r.URL.Path != "/openai/v1/responses") || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Authorization") == "" || r.Header.Get("X-Vibe-Intent") == "" {
		log.Print("gateway relay: denied request")
		http.Error(w, "gateway relay: denied", http.StatusForbidden)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()
	upstream := *relay.upstream
	upstream.Path = r.URL.Path
	body, err := io.ReadAll(io.LimitReader(r.Body, (1<<20)+1))
	if err != nil || len(body) > 1<<20 {
		http.Error(w, "gateway relay: request too large", http.StatusRequestEntityTooLarge)
		return
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, upstream.String(), bytes.NewReader(body))
	if err != nil {
		http.Error(w, "gateway relay: denied", http.StatusBadGateway)
		return
	}
	for _, name := range []string{"Content-Type", "Authorization", "X-Vibe-Intent", "X-Opencode-Session"} {
		if value := r.Header.Get(name); value != "" {
			request.Header.Set(name, value)
		}
	}
	response, err := relay.client.Do(request)
	if err != nil {
		log.Print("gateway relay: trusted listener unavailable")
		http.Error(w, "gateway relay: unavailable", http.StatusBadGateway)
		return
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode >= 400 {
		log.Printf("gateway relay: trusted listener status %d route %s", response.StatusCode, r.URL.Path)
	}
	if response.StatusCode >= 300 && response.StatusCode < 400 {
		http.Error(w, "gateway relay: redirect denied", http.StatusBadGateway)
		return
	}
	contentType := response.Header.Get("Content-Type")
	mediaType := strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0])
	if mediaType != "text/event-stream" && mediaType != "application/json" {
		http.Error(w, "gateway relay: invalid response", http.StatusBadGateway)
		return
	}
	if mediaType == "application/json" {
		body, err := io.ReadAll(io.LimitReader(response.Body, (8<<20)+1))
		if err != nil || len(body) > 8<<20 {
			http.Error(w, "gateway relay: incomplete response", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(response.StatusCode)
		_, _ = w.Write(body)
		return
	}
	if response.ContentLength > 8<<20 {
		http.Error(w, "gateway relay: response too large", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(response.StatusCode)
	flush, ok := w.(http.Flusher)
	if !ok {
		panic(http.ErrAbortHandler)
	}
	flush.Flush()
	buf := make([]byte, 32<<10)
	var total int64
	var tail []byte
	for {
		n, readErr := response.Body.Read(buf)
		if n > 0 {
			total += int64(n)
			if total > 8<<20 {
				panic(http.ErrAbortHandler)
			}
			if _, writeErr := w.Write(buf[:n]); writeErr != nil {
				return // worker disconnected; request context cancels the upstream
			}
			flush.Flush()
			tail = append(tail, buf[:n]...)
			if len(tail) > 4096 {
				tail = append([]byte(nil), tail[len(tail)-4096:]...)
			}
		}
		if readErr == io.EOF {
			if ctx.Err() != nil || !relayStreamComplete(r.URL.Path, tail) {
				panic(http.ErrAbortHandler)
			}
			return
		}
		if readErr != nil {
			panic(http.ErrAbortHandler)
		}
	}
}

func relayStreamComplete(path string, tail []byte) bool {
	if path == "/openai/v1/responses" {
		return bytes.Contains(tail, []byte("event: response.completed"))
	}
	return bytes.HasSuffix(bytes.TrimSpace(tail), []byte("data: [DONE]"))
}
