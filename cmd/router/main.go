// Command router is the LLM gateway. This is a skeleton: it serves health and
// readiness endpoints and shuts down gracefully. The request path
// (/v1/chat/completions) is intentionally unimplemented; it belongs in the
// owner-written packages internal/proxy, internal/routing, internal/admission,
// internal/resilience and internal/ratelimit.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

type config struct {
	Addr            string
	Backends        []string
	ShutdownTimeout time.Duration
}

func loadConfig() config {
	var c config
	var backends string
	flag.StringVar(&c.Addr, "addr", envOr("ROUTER_ADDR", ":8080"), "listen address")
	flag.StringVar(&backends, "backends", envOr("ROUTER_BACKENDS", ""), "comma-separated backend base URLs")
	flag.DurationVar(&c.ShutdownTimeout, "shutdown-timeout", 30*time.Second, "graceful shutdown timeout")
	flag.Parse()
	for _, b := range strings.Split(backends, ",") {
		if b = strings.TrimSpace(b); b != "" {
			c.Backends = append(c.Backends, b)
		}
	}
	return c
}

func newMux(c config) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		// TODO(owner): readiness should reflect real backend health, not config.
		if len(c.Backends) == 0 {
			http.Error(w, "no backends configured", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /v1/chat/completions", func(w http.ResponseWriter, _ *http.Request) {
		// TODO(owner): wire internal/proxy here (Phase 1).
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		_, _ = w.Write([]byte(`{"error":{"message":"not implemented yet: see internal/proxy","type":"not_implemented"}}`))
	})
	return mux
}

func main() {
	c := loadConfig()
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	srv := &http.Server{
		Addr:              c.Addr,
		Handler:           newMux(c),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("router listening", "addr", c.Addr, "backends", c.Backends)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down", "timeout", c.ShutdownTimeout)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), c.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", "err", err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
