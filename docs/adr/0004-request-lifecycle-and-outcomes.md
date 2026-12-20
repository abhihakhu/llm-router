# ADR 0004: Request lifecycle, outcomes, and transition timestamps

- Status: proposed (accepted when merged)
- Date: 2026-12-19
- Checkpoint: 2 (lifecycle states; definitions of completed, failed, canceled, partial)

## Context

Retry eligibility, success rates, and benchmark inclusion all depend on knowing exactly
where a request was when it ended. A streaming response that starts with `200 OK` can
still fail halfway, so HTTP status alone cannot describe the outcome.

## Options

1. **A. Coarse outcomes** (`success`, `canceled`, `error`). Simple; partial streams look
   like successes.
2. **B. Detailed outcomes**, exactly one terminal outcome per request. Accurate and testable.
3. **C. B plus a timestamp at every state transition.** Also yields raw timing data for
   benchmarks.

## Decision

**C**, decided by the owner.

### States

```
received → admitted → queued (optional) → dispatched → upstream_responded → first_token_sent → terminal
```

- **received:** request read and validated (ADR 0003).
- **admitted:** passed quota and admission checks.
- **queued:** waiting for capacity in the bounded queue.
- **dispatched:** upstream request sent to a chosen backend.
- **upstream_responded:** the backend returned headers and its first SSE event.
- **first_token_sent:** the first content delta was forwarded to the client.

The router does **not** send response headers to the client until the backend's first
event arrives. Until then the client has received nothing, so a failed backend can still
be retried on another (within the retry rules decided under checkpoint 3).

### Terminal outcomes (exactly one per request)

| Outcome | Meaning | Counts as success? |
| --- | --- | --- |
| `completed` | Backend sent a final chunk with a `finish_reason` and the router forwarded it | Yes |
| `rejected` | Refused before dispatch: validation, quota, or overload (sub-reason recorded) | No (reported separately) |
| `failed_before_stream` | Backend failed before the client received any bytes; retry may have been attempted | No |
| `failed_mid_stream` | Stream ended without a `finish_reason` after content was sent (partial) | No |
| `canceled_before_stream` | Client disconnected before receiving any bytes | Excluded from success rate; counted |
| `canceled_mid_stream` | Client disconnected after content was sent | Excluded from success rate; counted |
| `timed_out` | A gateway deadline expired (which deadline is recorded) | No |

Definitions:

- A missing `[DONE]` after a valid `finish_reason` is logged as a protocol anomaly; the
  outcome is still `completed`.
- Partial streams (`failed_mid_stream`) count as failures in every success-rate number,
  even though they began with `200 OK`.
- On any cancel or failure, the upstream request is canceled and all counters and quota
  reservations are released.

### Transition timestamps

Every request records a monotonic timestamp when it enters each state it reaches, plus
the time of the last content token and the terminal time. Which derived metrics are
official (e.g. TTFT = first_token_sent − received) is decided under checkpoint 5.

## Consequences

- `internal/proxy` owns the state machine; each transition is a single place in code.
- Tests must cover every terminal outcome using the mock backend's failure modes.
- Metrics and benchmark records are labeled by terminal outcome.
- Holding client headers until the first upstream event adds no client-visible latency
  beyond what the backend already takes to produce it.
