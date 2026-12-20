// Package mockllm is a configurable OpenAI-compatible mock LLM server for router
// correctness tests and CI. It can be slow, fail, stream slowly, send malformed
// SSE, omit [DONE], or disconnect mid-stream. Its numbers are never cache or
// performance results.
package mockllm

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Config controls how the mock backend behaves. Every knob exists to exercise a
// specific failure or timing path in the router; none of it simulates real
// KV-cache behavior, so never report mock numbers as cache results.
type Config struct {
	Model           string
	FirstTokenDelay time.Duration // delay before the first content token
	TokenInterval   time.Duration // delay between tokens
	Tokens          int           // default number of content tokens per response
	FailureRate     float64       // 0..1, chance a request fails before any output
	FailureStatus   int           // HTTP status used for injected failures
	DisconnectAfter int           // abort the stream after N tokens (0 = never)
	Malformed       bool          // emit one malformed SSE event mid-stream
	OmitDone        bool          // skip the terminal "data: [DONE]" event
	Seed            int64
}

// Server is an OpenAI-compatible mock for /v1/chat/completions.
type Server struct {
	cfg Config

	mu  sync.Mutex // guards rng
	rng *rand.Rand

	inflight atomic.Int64
	total    atomic.Int64
	canceled atomic.Int64
	failed   atomic.Int64
	aborted  atomic.Int64
}

func NewServer(cfg Config) *Server {
	if cfg.Model == "" {
		cfg.Model = "mock-model"
	}
	if cfg.Tokens <= 0 {
		cfg.Tokens = 32
	}
	if cfg.FailureStatus == 0 {
		cfg.FailureStatus = http.StatusServiceUnavailable
	}
	return &Server{cfg: cfg, rng: rand.New(rand.NewSource(cfg.Seed))}
}

// Stats is a point-in-time snapshot of the server's request counters.
type Stats struct {
	Total    int64 // chat requests received
	Inflight int64 // chat requests currently being served
	Canceled int64 // requests whose client went away mid-request
	Failed   int64 // requests failed by injection
	Aborted  int64 // streams aborted by disconnect injection
}

// Stats returns the current counters. Safe for concurrent use.
func (s *Server) Stats() Stats {
	return Stats{
		Total:    s.total.Load(),
		Inflight: s.inflight.Load(),
		Canceled: s.canceled.Load(),
		Failed:   s.failed.Load(),
		Aborted:  s.aborted.Load(),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /v1/models", s.handleModels)
	mux.HandleFunc("POST /v1/chat/completions", s.handleChat)
	mux.HandleFunc("GET /metrics", s.handleMetrics)
	return mux
}

type chatRequest struct {
	Model     string `json:"model"`
	Stream    bool   `json:"stream"`
	MaxTokens int    `json:"max_tokens"`
}

func (s *Server) shouldFail() bool {
	if s.cfg.FailureRate <= 0 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rng.Float64() < s.cfg.FailureRate
}

func (s *Server) handleModels(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"object": "list",
		"data":   []map[string]any{{"id": s.cfg.Model, "object": "model", "owned_by": "mock"}},
	})
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	s.total.Add(1)
	s.inflight.Add(1)
	defer s.inflight.Add(-1)

	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if s.shouldFail() {
		s.failed.Add(1)
		writeError(w, s.cfg.FailureStatus, "injected failure")
		return
	}

	n := s.cfg.Tokens
	if req.MaxTokens > 0 && req.MaxTokens < n {
		n = req.MaxTokens
	}

	ctx := r.Context()
	if !sleepCtx(ctx.Done(), s.cfg.FirstTokenDelay) {
		s.canceled.Add(1)
		return
	}

	id := fmt.Sprintf("chatcmpl-mock-%d", s.total.Load())
	if !req.Stream {
		writeJSON(w, http.StatusOK, map[string]any{
			"id": id, "object": "chat.completion", "model": s.cfg.Model,
			"choices": []map[string]any{{
				"index":         0,
				"message":       map[string]string{"role": "assistant", "content": tokens(n)},
				"finish_reason": "stop",
			}},
			"usage": map[string]int{"prompt_tokens": 0, "completion_tokens": n, "total_tokens": n},
		})
		return
	}

	s.stream(w, r, id, n)
}

func (s *Server) stream(w http.ResponseWriter, r *http.Request, id string, n int) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)

	send := func(payload string) {
		// Write errors mean the client went away; the context check catches that.
		_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
		flusher.Flush()
	}
	chunk := func(delta map[string]string, finish any) string {
		b, _ := json.Marshal(map[string]any{
			"id": id, "object": "chat.completion.chunk", "model": s.cfg.Model,
			"choices": []map[string]any{{"index": 0, "delta": delta, "finish_reason": finish}},
		})
		return string(b)
	}

	// Real servers often send a role-only delta first; it is NOT a content token,
	// which is why TTFT must be measured at the first content delta.
	send(chunk(map[string]string{"role": "assistant"}, nil))

	done := r.Context().Done()
	for i := 0; i < n; i++ {
		if i > 0 && !sleepCtx(done, s.cfg.TokenInterval) {
			s.canceled.Add(1)
			return
		}
		if s.cfg.DisconnectAfter > 0 && i == s.cfg.DisconnectAfter {
			s.aborted.Add(1)
			// Abort the connection mid-stream without a clean end of response.
			panic(http.ErrAbortHandler)
		}
		if s.cfg.Malformed && i == n/2 {
			send(`{"broken": `)
		}
		send(chunk(map[string]string{"content": fmt.Sprintf("tok%d ", i)}, nil))
	}
	send(chunk(map[string]string{}, "stop"))
	if !s.cfg.OmitDone {
		send("[DONE]")
	}
}

func (s *Server) handleMetrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	metrics := []struct {
		name, typ, help string
		val             int64
	}{
		{"mock_requests_total", "counter", "Chat requests received.", s.total.Load()},
		{"mock_requests_inflight", "gauge", "Chat requests currently being served.", s.inflight.Load()},
		{"mock_requests_canceled_total", "counter", "Requests whose client went away mid-request.", s.canceled.Load()},
		{"mock_requests_failed_total", "counter", "Requests failed by injection.", s.failed.Load()},
		{"mock_streams_aborted_total", "counter", "Streams aborted by disconnect injection.", s.aborted.Load()},
	}
	var b strings.Builder
	for _, m := range metrics {
		fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s %s\n%s %d\n", m.name, m.help, m.name, m.typ, m.name, m.val)
	}
	_, _ = w.Write([]byte(b.String()))
}

// sleepCtx waits for d or until done closes. It returns false if done closed first.
func sleepCtx(done <-chan struct{}, d time.Duration) bool {
	if d <= 0 {
		select {
		case <-done:
			return false
		default:
			return true
		}
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-done:
		return false
	case <-t.C:
		return true
	}
}

func tokens(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "tok%d ", i)
	}
	return b.String()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": map[string]any{"message": msg, "type": "mock_error"}})
}
