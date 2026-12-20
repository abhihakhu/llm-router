# ADR 0006: Prometheus Go client for router metrics

- Status: proposed (accepted when merged)
- Date: 2026-12-19
- Checkpoint: 7 (new dependency)

## Context

The router needs a `/metrics` endpoint for Prometheus (router-layer breakdown under
ADR 0005). This is the project's first third-party Go dependency.

## Options

1. **A. Hand-written exposition format.** No dependencies; concurrent histograms are easy
   to get subtly wrong.
2. **B. `github.com/prometheus/client_golang`.** Standard, correct, thread-safe histograms;
   a handful of indirect dependencies.
3. **C. OpenTelemetry metrics SDK with a Prometheus exporter.** Unifies with Phase 5
   tracing; heavier and its API changes more often.

## Decision

**B**, decided by the owner. The router uses `prometheus/client_golang` with its own
registry (no global default registry, per the no-global-state convention).

## Consequences

- Metric names follow `router_<subsystem>_<name>_<unit>`, labeled by terminal outcome
  (ADR 0004) where relevant.
- Prometheus histogram percentiles are bucket approximations. **Headline results never
  come from them.** The load generator writes raw per-request timestamps to files and
  computes exact percentiles from those (ADR 0005).
- OpenTelemetry may still be added for tracing in Phase 5 under its own ADR, without
  changing metrics.
- The mock backend keeps its hand-written `/metrics` (it only exposes plain counters).
