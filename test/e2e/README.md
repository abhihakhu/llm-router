# End-to-end test harness

Each test gets a **real router process** (built once per `go test` run) pointed at
**in-process mock backends** (`internal/mockllm`) whose counters the test reads directly.
The harness uses only the router's flags and HTTP API, so it doesn't constrain how
`internal/proxy` is designed.

```bash
go test -race ./test/e2e/...
```

## Helpers

| Helper | Use |
| --- | --- |
| `Start(t, Options{...})` | Start mocks + router; cleanup is automatic; router log printed on failure |
| `env.Chat(ctx, t, body, header)` | `POST /v1/chat/completions` to the router |
| `env.Get(ctx, t, "/healthz")` | GET a router path |
| `Post(ctx, t, url, body, header)` | POST to any URL, e.g. a backend directly |
| `ChatBody(t, overrides)` | Minimal valid body plus overrides (`nil` deletes a field) |
| `ReadSSE(resp.Body)` | Events with receive timestamps; returns partial events on abort |
| `ContentEvents`, `FinishReason`, `HasDone`, `HasUsage` | Inspect a stream |
| `ErrorMessage(t, resp)` | Message from an OpenAI-style error body |
| `env.Backends[i].Stats()` | Mock counters: total, in-flight, canceled, failed, aborted |
| `Eventually(t, timeout, cond, msg)` | Poll until a condition holds |

## Shape of an invariant test

```go
func TestUnknownFieldRejected(t *testing.T) {          // ADR 0003
    env := Start(t, Options{})
    resp := env.Chat(context.Background(), t,
        ChatBody(t, map[string]any{"tools": []any{}}), nil)
    defer resp.Body.Close()
    // assert 400 and that ErrorMessage(t, resp) names "tools"
    // assert env.Backends[0].Stats().Total == 0 (never forwarded)
}
```

Mock backend failure modes (`mockllm.Config`): `FirstTokenDelay`, `TokenInterval`,
`Tokens`, `FailureRate`/`FailureStatus`, `DisconnectAfter`, `Malformed`, `OmitDone`.
