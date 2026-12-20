// Package e2e is an end-to-end test harness for the router.
//
// Each test gets a real router process (built once per test run) pointed at
// in-process mock backends whose counters the test can read directly. The
// harness depends only on the router's command-line flags and HTTP API, never
// on internal package interfaces, so the owner can design internal/proxy freely.
//
// This file holds helpers only. Invariant tests belong in *_test.go files.
package e2e

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/abhihakhu/llm-router/internal/mockllm"
)

// RouterBinary is the path of the router binary under test. TestMain sets it
// via BuildRouter.
var RouterBinary string

// BuildRouter compiles ./cmd/router into a temp dir and returns its path and a
// cleanup function. Call it once from TestMain.
func BuildRouter() (path string, cleanup func(), err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "go", "env", "GOMOD").Output()
	if err != nil {
		return "", nil, fmt.Errorf("go env GOMOD: %w", err)
	}
	root := filepath.Dir(strings.TrimSpace(string(out)))

	dir, err := os.MkdirTemp("", "llm-router-e2e-")
	if err != nil {
		return "", nil, fmt.Errorf("temp dir: %w", err)
	}
	path = filepath.Join(dir, "router")
	build := exec.CommandContext(ctx, "go", "build", "-o", path, "./cmd/router")
	build.Dir = root
	if msg, err := build.CombinedOutput(); err != nil {
		_ = os.RemoveAll(dir)
		return "", nil, fmt.Errorf("go build ./cmd/router: %w\n%s", err, msg)
	}
	return path, func() { _ = os.RemoveAll(dir) }, nil
}

// Options configures one test environment.
type Options struct {
	// Backends lists one mock configuration per backend. Defaults to two
	// backends with default settings.
	Backends []mockllm.Config
	// RouterArgs are extra command-line flags for the router.
	RouterArgs []string
	// RouterEnv are extra KEY=VALUE environment variables for the router.
	RouterEnv []string
}

// Backend is one in-process mock backend.
type Backend struct {
	URL    string
	Server *mockllm.Server
}

// Stats returns the backend's current request counters.
func (b *Backend) Stats() mockllm.Stats { return b.Server.Stats() }

// Env is a running router plus its mock backends.
type Env struct {
	RouterURL string
	Backends  []*Backend

	mu     sync.Mutex
	logBuf bytes.Buffer // router stdout+stderr
}

// Start launches mock backends and a router process, waits until the router's
// /healthz responds, and registers cleanup with t. On test failure the router's
// log is printed.
func Start(t testing.TB, opts Options) *Env {
	t.Helper()
	if RouterBinary == "" {
		t.Fatal("e2e: RouterBinary not set; call BuildRouter from TestMain")
	}
	if len(opts.Backends) == 0 {
		opts.Backends = []mockllm.Config{{}, {}}
	}

	env := &Env{}
	urls := make([]string, 0, len(opts.Backends))
	for _, cfg := range opts.Backends {
		srv := mockllm.NewServer(cfg)
		ts := httptest.NewServer(srv.Handler())
		t.Cleanup(ts.Close)
		env.Backends = append(env.Backends, &Backend{URL: ts.URL, Server: srv})
		urls = append(urls, ts.URL)
	}

	addr := "127.0.0.1:" + freePort(t)
	env.RouterURL = "http://" + addr

	args := append([]string{
		"-addr", addr,
		"-backends", strings.Join(urls, ","),
		"-shutdown-timeout", "5s",
	}, opts.RouterArgs...)
	// Background context: the router's lifetime is managed by the cleanup below.
	cmd := exec.CommandContext(context.Background(), RouterBinary, args...)
	cmd.Env = append(os.Environ(), opts.RouterEnv...)
	cmd.Stdout = (*lockedWriter)(env)
	cmd.Stderr = (*lockedWriter)(env)
	if err := cmd.Start(); err != nil {
		t.Fatalf("e2e: start router: %v", err)
	}

	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()

	t.Cleanup(func() {
		// Graceful first (SIGTERM), so shutdown behavior is exercised; kill if it hangs.
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-exited:
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill()
			<-exited
		}
		if t.Failed() {
			t.Logf("router log:\n%s", env.RouterLog())
		}
	})

	deadline := time.Now().Add(10 * time.Second)
	for {
		select {
		case <-exited:
			t.Fatalf("e2e: router exited during startup; log:\n%s", env.RouterLog())
		default:
		}
		if ok := healthy(env.RouterURL); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("e2e: router not healthy after 10s; log:\n%s", env.RouterLog())
		}
		time.Sleep(25 * time.Millisecond)
	}
	return env
}

// RouterLog returns everything the router has written to stdout and stderr.
func (e *Env) RouterLog() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.logBuf.String()
}

type lockedWriter Env

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.logBuf.Write(p)
}

// Chat sends a POST /v1/chat/completions to the router.
func (e *Env) Chat(ctx context.Context, t testing.TB, body string, header http.Header) *http.Response {
	t.Helper()
	return Post(ctx, t, e.RouterURL+"/v1/chat/completions", body, header)
}

// Get sends a GET to a router path such as "/healthz".
func (e *Env) Get(ctx context.Context, t testing.TB, path string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.RouterURL+path, nil)
	if err != nil {
		t.Fatalf("e2e: new request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("e2e: GET %s: %v", path, err)
	}
	return resp
}

// Post sends a JSON POST to any URL (router or backend). The caller closes the body.
func Post(ctx context.Context, t testing.TB, url, body string, header http.Header) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("e2e: new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, vs := range header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("e2e: POST %s: %v", url, err)
	}
	return resp
}

// ChatBody builds a request body. It starts from a minimal valid request
// (model "mock-model", one user message) and applies overrides; an override
// with a nil value deletes that field.
func ChatBody(t testing.TB, overrides map[string]any) string {
	t.Helper()
	body := map[string]any{
		"model":    "mock-model",
		"messages": []map[string]string{{"role": "user", "content": "hi"}},
	}
	for k, v := range overrides {
		if v == nil {
			delete(body, k)
			continue
		}
		body[k] = v
	}
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("e2e: marshal body: %v", err)
	}
	return string(b)
}

// Event is one SSE event with the time the client received it.
type Event struct {
	Data     string
	Received time.Time
}

// ReadSSE reads SSE events until EOF or a read error. It returns the events
// received so far even when err != nil (e.g. an aborted stream).
func ReadSSE(r io.Reader) ([]Event, error) {
	var (
		events []Event
		data   []string
	)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	flush := func() {
		if len(data) > 0 {
			events = append(events, Event{Data: strings.Join(data, "\n"), Received: time.Now()})
			data = nil
		}
	}
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "":
			flush()
		case strings.HasPrefix(line, "data:"):
			data = append(data, strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
		}
	}
	flush()
	return events, sc.Err()
}

type chunk struct {
	Choices []struct {
		Delta struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *json.RawMessage `json:"usage"`
}

func parseChunk(e Event) (chunk, bool) {
	var c chunk
	if e.Data == "[DONE]" || json.Unmarshal([]byte(e.Data), &c) != nil {
		return chunk{}, false
	}
	return c, true
}

// ContentEvents returns only events carrying non-empty content deltas
// (not role-only chunks, not malformed events, not [DONE]).
func ContentEvents(events []Event) []Event {
	var out []Event
	for _, e := range events {
		if c, ok := parseChunk(e); ok && len(c.Choices) > 0 && c.Choices[0].Delta.Content != "" {
			out = append(out, e)
		}
	}
	return out
}

// FinishReason returns the last finish_reason seen, or "" if none.
func FinishReason(events []Event) string {
	reason := ""
	for _, e := range events {
		if c, ok := parseChunk(e); ok && len(c.Choices) > 0 && c.Choices[0].FinishReason != nil {
			reason = *c.Choices[0].FinishReason
		}
	}
	return reason
}

// HasDone reports whether the stream ended with a [DONE] event.
func HasDone(events []Event) bool {
	return len(events) > 0 && events[len(events)-1].Data == "[DONE]"
}

// HasUsage reports whether any chunk carried a usage object.
func HasUsage(events []Event) bool {
	for _, e := range events {
		if c, ok := parseChunk(e); ok && c.Usage != nil {
			return true
		}
	}
	return false
}

// ErrorMessage decodes an OpenAI-style error body and returns its message.
func ErrorMessage(t testing.TB, resp *http.Response) string {
	t.Helper()
	var body struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("e2e: decode error body: %v", err)
	}
	return body.Error.Message
}

// Eventually polls cond every 10ms until it returns true or timeout passes.
func Eventually(t testing.TB, timeout time.Duration, cond func() bool, format string, args ...any) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("e2e: condition not met within %s: %s", timeout, fmt.Sprintf(format, args...))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func healthy(base string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/healthz", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// freePort asks the OS for an unused port. There is a small window before the
// router binds it; acceptable for tests.
func freePort(t testing.TB) string {
	t.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("e2e: free port: %v", err)
	}
	defer func() { _ = l.Close() }()
	addr, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("e2e: unexpected addr type %T", l.Addr())
	}
	return fmt.Sprint(addr.Port)
}
