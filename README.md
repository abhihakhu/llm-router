# llm-router

A distributed, OpenAI-compatible LLM gateway in Go, and a controlled study of when
cache-aware routing actually helps real model serving (vLLM on two GB10 GPU nodes).

> Status: **Phase 0 (scaffold)**. The router serves health checks only; the request
> path is not implemented yet.

## Layout

```
cmd/router/          gateway binary (skeleton)
cmd/mockbackend/     configurable mock LLM backend (working; logic in internal/mockllm)
cmd/loadgen/         workload generator (stub; schema is owner-defined)
internal/            proxy, routing, admission, resilience, ratelimit (owner-written),
                     api, backends, metrics, telemetry
test/e2e/            end-to-end harness: real router process + in-process mocks
deploy/compose/      local stack: router, 2 mocks, Redis, Prometheus
deploy/cluster/      Scholar-Spark scripts: image pull, vLLM smoke test, network check
deploy/k8s/          minimal kind demo (Phase 5)
bench/               manifests and results
docs/                design doc and ADRs
```

## Quick start (local)

```bash
make test           # unit tests with the race detector
make lint           # go vet + golangci-lint
make build          # binaries in bin/

# run a mock backend and stream from it
./bin/mockbackend -addr :9000 &
curl -N localhost:9000/v1/chat/completions -H 'Content-Type: application/json' \
  -d '{"model":"mock-model","stream":true,"max_tokens":5}'

make up             # full local stack (needs Docker)
```

### Mock backend knobs

| Flag | Effect |
| --- | --- |
| `-first-token-delay`, `-token-interval`, `-tokens` | Timing and length |
| `-failure-rate`, `-failure-status` | Fail before any output |
| `-disconnect-after N` | Abort the stream after N tokens |
| `-malformed` | Emit one malformed SSE event mid-stream |
| `-omit-done` | Skip the terminal `[DONE]` |

Mock numbers test correctness only. They are never cache or performance results.

## Cluster (Scholar-Spark)

See [deploy/cluster/README.md](deploy/cluster/README.md) for the Phase 0 go/no-go checks.

## Working with AI agents

See [CLAUDE.md](CLAUDE.md): decision checkpoints, protected paths, and conventions.
Decisions are recorded in [docs/adr/](docs/adr/).
