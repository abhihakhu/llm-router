package e2e

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/abhihakhu/llm-router/internal/mockllm"
)

func TestMain(m *testing.M) {
	path, cleanup, err := BuildRouter()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	RouterBinary = path
	code := m.Run()
	cleanup()
	os.Exit(code)
}

// These tests check the harness itself, not router behavior. Router invariants
// (ADRs 0003 and 0004) go in their own test files.

func TestHarnessStartsRouterAndBackends(t *testing.T) {
	env := Start(t, Options{})
	ctx := context.Background()

	for _, path := range []string{"/healthz", "/readyz"} {
		resp := env.Get(ctx, t, path)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", path, resp.StatusCode)
		}
	}
	if len(env.Backends) != 2 {
		t.Fatalf("backends = %d, want 2", len(env.Backends))
	}
	for i, b := range env.Backends {
		if got := b.Stats(); got != (mockllm.Stats{}) {
			t.Fatalf("backend %d stats = %+v, want zero", i, got)
		}
	}
}

func TestHarnessSSEHelpersAgainstBackend(t *testing.T) {
	env := Start(t, Options{Backends: []mockllm.Config{{Tokens: 4}}})
	b := env.Backends[0]

	resp := Post(context.Background(), t, b.URL+"/v1/chat/completions",
		ChatBody(t, map[string]any{"stream": true}), nil)
	defer resp.Body.Close()
	events, err := ReadSSE(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(ContentEvents(events)); got != 4 {
		t.Fatalf("content events = %d, want 4", got)
	}
	if FinishReason(events) != "stop" || !HasDone(events) {
		t.Fatalf("finish=%q done=%v, want stop/true", FinishReason(events), HasDone(events))
	}
	Eventually(t, time.Second, func() bool { return b.Stats().Inflight == 0 }, "backend inflight back to 0")
	if got := b.Stats().Total; got != 1 {
		t.Fatalf("backend total = %d, want 1", got)
	}
}

func TestHarnessSeesAbortedStream(t *testing.T) {
	env := Start(t, Options{Backends: []mockllm.Config{{Tokens: 10, DisconnectAfter: 3}}})
	b := env.Backends[0]

	resp := Post(context.Background(), t, b.URL+"/v1/chat/completions",
		ChatBody(t, map[string]any{"stream": true}), nil)
	defer resp.Body.Close()
	events, err := ReadSSE(resp.Body)
	if err == nil {
		t.Fatal("expected a read error from an aborted stream")
	}
	if got := len(ContentEvents(events)); got != 3 || FinishReason(events) != "" || HasDone(events) {
		t.Fatalf("content=%d finish=%q done=%v, want 3/\"\"/false", got, FinishReason(events), HasDone(events))
	}
}
