# ADR 0005: Metric definitions and measurement layers

- Status: proposed (accepted when merged)
- Date: 2026-12-19
- Checkpoint: 5 (metric definitions, which requests count)

## Context

The project's contribution is measured evidence (ADR 0002), so vague metric definitions
would undermine the results. A policy can look faster by measuring at a convenient
boundary or by excluding failed requests.

## Options

1. **A. Router-only measurement.** Simple; misses what clients experience.
2. **B. Client-only measurement.** Shows user experience; can't explain causes.
3. **C. Three layers with fixed roles.** Explains causes as well as results; three sources
   to align per run.

## Decision

**C**, decided by the owner.

### Layers and their roles

| Layer | Source | Role |
| --- | --- | --- |
| Client | Load generator | **Official headline numbers** |
| Router | Transition timestamps (ADR 0004) | Breakdown: queue wait, routing overhead, backend time |
| Backend | vLLM `/metrics` | **Only** source for cache hits and engine queueing |

Roles are fixed: a number is never taken from a different layer because it looks better.

### Definitions (client layer unless noted)

- **TTFT:** request sent → first *content* delta received. Not the role-only chunk, not
  the first byte.
- **TPOT:** (last content token time − first content token time) ÷ (output tokens − 1).
- **Inter-token latency (ITL):** full distribution of gaps between content tokens.
- **End-to-end latency:** request sent → final chunk received.
- **Goodput:** completed requests per second meeting both a TTFT target and a TPOT target.
  Target values are set under checkpoint 9 from measured baselines.
- **Cache hit ratio (backend layer):** Δ prefix-cache hits ÷ Δ prefix-cache queries over
  the measurement window, summed across all workers. Router predictions never count.

### Which requests count

- Latency percentiles (p50/p95/p99) use `completed` requests only (ADR 0004).
- They are always reported alongside the rates of `rejected`, `failed_before_stream`,
  `failed_mid_stream`, and `timed_out`.
- Goodput counts every non-completed request as zero.
- Each run starts with a warm-up window excluded from results and reported separately.
- Cold-cache runs are a separate experiment, never mixed with steady-state runs.

## Consequences

- `internal/metrics/definitions.go` (owner-written) encodes these definitions once;
  router metrics and benchmark reports both use it.
- The load generator must timestamp the first content delta, not the first byte.
- Every benchmark report includes the failure/rejection table next to the latency table.
- Changing any definition requires a new ADR, and results from before and after the
  change are not compared directly.
