# ADR 0003: Supported OpenAI-compatible API subset

- Status: proposed (accepted when merged)
- Date: 2026-12-19
- Checkpoint: 1 (public API shape, supported subset)

## Context

The gateway calls itself OpenAI-compatible, but that contract was undefined. Clients
send many optional fields (tools, response_format, logprobs, n > 1, ...) that backends
implement differently. Silently ignoring or blindly forwarding them makes gateway
behavior undefined.

## Options

1. **A. Strict minimum.** Accept only the core fields; reject everything else with 400.
   Fully defined; rejects common clients that send harmless extras.
2. **B. Pass-through.** Validate core fields and forward unknown ones unchanged. Most
   compatible; behavior for unknown fields is undefined.
3. **C. Strict minimum plus a vetted allowlist.** A plus a few extras typical clients send.
   Defined behavior with practical compatibility; slightly more validation code.

## Decision

**C**, decided by the owner. `POST /v1/chat/completions` accepts:

| Field | Rule |
| --- | --- |
| `model` | Required; must be on the API key's model allowlist |
| `messages` | Required; roles `system`, `user`, `assistant`; `content` must be a string |
| `stream` | Optional boolean |
| `max_tokens` | Optional positive integer; capped by a gateway maximum |
| `temperature`, `top_p` | Optional numbers in the OpenAI ranges |
| `stop` | Optional string or array of up to 4 strings |
| `seed` | Optional integer |
| `stream_options.include_usage` | Optional boolean |
| `n` | Optional; only `1` is accepted |
| `user` | Optional string; never logged |

Any other field, or an allowed field with an invalid value, gets a 400 naming the field,
in OpenAI's error format. Unknown fields are never silently dropped or forwarded.

Two related rules:

1. **Usage is always requested upstream.** The router sets `stream_options.include_usage`
   on every streaming request to the backend, so token counts are available for quotas
   and benchmarks. If the client did not ask for usage, the router strips the usage
   chunk before forwarding.
2. **Session identity comes from the `X-Session-ID` header**, not the body, so the
   request body stays standard. How the routing policy uses that key is decided
   separately (checkpoint 4). A missing header means "no session".

## Consequences

- `internal/api` owns validation and has table-driven tests for every rule above.
- Clients needing tools, structured output, logprobs, or multi-part content are out of
  scope; adding any of them requires a new ADR.
- Stripping the usage chunk is a small rewrite of the stream, so the proxy cannot be a
  pure byte pass-through for streams where the client didn't request usage.
