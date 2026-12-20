// Command mockbackend is a configurable OpenAI-compatible mock LLM server used for
// router correctness tests and CI. It can be slow, fail, stream slowly, send
// malformed SSE, omit [DONE], or disconnect mid-stream.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abhihakhu/llm-router/internal/mockllm"
)

func main() {
	var cfg mockllm.Config
	addr := flag.String("addr", envOr("MOCK_ADDR", ":9000"), "listen address")
	flag.StringVar(&cfg.Model, "model", envOr("MOCK_MODEL", "mock-model"), "model id to report")
	flag.DurationVar(&cfg.FirstTokenDelay, "first-token-delay", 100*time.Millisecond, "delay before first content token")
	flag.DurationVar(&cfg.TokenInterval, "token-interval", 20*time.Millisecond, "delay between tokens")
	flag.IntVar(&cfg.Tokens, "tokens", 32, "default content tokens per response")
	flag.Float64Var(&cfg.FailureRate, "failure-rate", 0, "probability (0..1) a request fails before output")
	flag.IntVar(&cfg.FailureStatus, "failure-status", http.StatusServiceUnavailable, "HTTP status for injected failures")
	flag.IntVar(&cfg.DisconnectAfter, "disconnect-after", 0, "abort stream after N tokens (0 = never)")
	flag.BoolVar(&cfg.Malformed, "malformed", false, "emit one malformed SSE event mid-stream")
	flag.BoolVar(&cfg.OmitDone, "omit-done", false, "skip the terminal [DONE] event")
	flag.Int64Var(&cfg.Seed, "seed", 1, "random seed for failure injection")
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	srv := &http.Server{
		Addr:              *addr,
		Handler:           mockllm.NewServer(cfg).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("mockbackend listening", "addr", *addr, "config", cfg)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
