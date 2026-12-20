# CLAUDE.md — LLM Inference Router

Distributed, OpenAI-compatible LLM gateway in Go, plus a controlled study of when
cache-aware routing helps real model serving (vLLM on two GB10 GPU nodes of Purdue's
Scholar-Spark cluster). This is a learning/portfolio project: the owner must understand
and be able to defend every core design decision and every benchmark claim.

## How to work with me

- **Plan before code.** For any task larger than a small fix, propose a plan (files,
  approach, tests) and wait for approval before implementing.
- **Small PRs.** One logical change per branch/PR. Keep diffs reviewable (< ~400 lines
  where possible).
- **Explain non-obvious code.** For concurrency, streaming, hashing, retries, and quota
  logic, add a short comment explaining *why*, not just *what*.
- **Never claim something works without running it.** Run the relevant tests/commands
  and report the actual output.
- **Never present a predicted cache hit as a real one.** Cache-hit numbers come only from
  the backend's own metrics.

## STOP AND ASK: decision checkpoints

Do **not** decide these yourself. Stop, present 2–3 options with tradeoffs and a
recommendation, and wait for my answer. After I decide, draft an ADR in `docs/adr/`.

1. Public API shape, the supported OpenAI-compatible subset, or the routing/backend interfaces
2. Request-lifecycle states and the definitions of completed, failed, canceled, and partial
3. Retry eligibility, timeouts, circuit-breaker thresholds, retry budgets, queue limits
4. Routing policy details: affinity key, hash scheme, load signal, overflow rule
5. Workload distributions, metric definitions (e.g. where TTFT is measured), benchmark
   controls, or anything that changes how results are calculated or which requests count
6. Quota accounting (what is charged, reservations, TTLs) and behavior when Redis is down
7. Adding any new dependency, framework, or service
8. Long or multi-node cluster jobs, or anything that costs money (state resources,
   duration, and teardown plan)
9. SLO targets and which metrics are "official"
10. Any change under a protected path (below) or that contradicts an accepted ADR
11. Anything else that would be hard to reverse or changes the architecture diagram

If unsure whether something is a checkpoint, ask.

## Protected paths (owner writes the core logic)

Do not write or substantially change code here unless explicitly asked. You may
review, suggest diffs in chat, and write tests against these packages.

- `internal/proxy/`      — SSE forwarding, request lifecycle, cancellation
- `internal/routing/`    — routing policies, rendezvous hashing, overflow
- `internal/admission/`  — concurrency limits, bounded queue
- `internal/resilience/` — retry eligibility, retry budgets, circuit breakers
- `internal/ratelimit/`  — quota logic and the Redis Lua scripts
- `cmd/loadgen/` workload definitions and `internal/metrics/definitions.go` — workload
  schema and metric definitions (you may build CLI/reporting around them)

## Repo layout

```
cmd/router/            router binary
cmd/mockbackend/       mock LLM backend (latency, failures, slow tokens, malformed SSE, disconnects)
cmd/loadgen/           seeded, replayable workload/trace generator
internal/mockllm/      mock backend logic (used by cmd/mockbackend and test/e2e)
internal/api/          request parsing, supported-subset validation, auth (hashed keys)
internal/proxy/        (protected)
internal/routing/      (protected)
internal/admission/    (protected)
internal/resilience/   (protected)
internal/ratelimit/    (protected)
internal/backends/     backend clients, readiness/liveness, membership
internal/metrics/      Prometheus metrics; definitions.go is protected
internal/telemetry/    OpenTelemetry tracing
test/e2e/              end-to-end harness (router process + in-process mocks)
deploy/compose/        Docker Compose for local dev (mock backends)
deploy/k8s/            minimal fixed-replica kind demo
deploy/cluster/        Slurm + Apptainer job scripts for Scholar-Spark
bench/                 scenarios, manifests, raw results, analysis
docs/adr/              architecture decision records
docs/design.md         design doc
AI_NOTES.md            log of agent mistakes and how they were caught
```

## Commands

```bash
make build          # go build ./...
make build-arm64    # GOOS=linux GOARCH=arm64 go build ./... (for Scholar-Spark)
make test           # go test -race ./...
make lint           # go vet ./... && golangci-lint run
make bench-mock     # deterministic mock benchmark (used in CI)
make up / make down # docker compose up/down for local stack
```

Run `make lint test` before declaring any task done.

## Cluster (Scholar-Spark) rules

- Nodes are aarch64 with one GB10 GPU and 128 GB unified memory. Everything must be
  arm64; x86 modules and images will not run. Load `modtree/spark` first.
- Use Apptainer, not Docker. Pin the vLLM image by digest and the model by revision.
- Develop on `spark-interactive` (shared). Run benchmarks only on `spark-batch`
  (exclusive) nodes.
- Run router, Redis, and load generator inside the job, next to the workers.
- Release nodes when idle. Ask before submitting long or multi-node jobs.

## Conventions

- Go 1.22+ standard library first; `net/http`, `httputil.ReverseProxy` where it fits,
  `log/slog` for logging.
- Pass `context.Context` through every request path; client disconnects must cancel
  upstream work and release all counters and reservations.
- Retry only before the first byte is sent to the client. Never retry 4xx or 429.
- No unbounded queues, goroutines, or buffers.
- No global mutable state; inject dependencies via constructors.
- Errors: wrap with `fmt.Errorf("...: %w", err)`; no panics in request paths.
- Never log prompts, responses, or raw API keys.
- Metrics names: `router_<subsystem>_<name>_<unit>` (e.g. `router_request_ttft_seconds`).
  TTFT is measured at the first content token, not the first byte.
- Config via env vars + a YAML file; no hard-coded backend addresses.

## Testing

- Table-driven unit tests; property-based tests for routing and quota invariants.
- Concurrency changes need a `-race` test; distributed behavior needs a multi-process
  integration test (`-race` alone is not proof).
- Integration tests use `cmd/mockbackend`, never real paid APIs.
- CI runs only deterministic mock benchmarks. Real GB10 benchmarks run on `spark-batch`
  and record a manifest (image digest, model revision, seed, commands) plus raw results
  to `bench/results/`.

## Logging mistakes

When I point out a bug or bad design you produced, add a one-line entry to
`AI_NOTES.md`: date, what was wrong, how it was caught.
