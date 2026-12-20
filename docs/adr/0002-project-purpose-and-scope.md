# ADR 0002: Project purpose and scope

- Status: proposed (accepted when merged)
- Date: 2026-12-19
- Checkpoint: 11 (changes what the project is for and what counts as done)

## Context

Production LLM routers already exist; vLLM ships its own router with consistent-hash
and cache-aware policies. A gateway built here is not novel by itself, and an
interviewer will reasonably ask why it was built instead of configuring an existing one.

## Options

1. **A. Controlled routing study.** Use the router as an instrument to measure when
   cache affinity helps or hurts real serving (5 workloads, fixed controls, ablation,
   vLLM's router as baseline). Solid and finishable; less novel.
2. **B. A + backend-informed routing.** Add a policy that routes on cache/queue state
   reported by workers and compare it with hash-based guessing. More novel; adds state
   synchronization and staleness problems (~1–2 extra weeks).
3. **C. A + GB10 memory-pressure focus.** Study how cache eviction under unified memory
   changes the result. Hardware-specific; generalizes less.

## Decision

**A is the core project. B is a stretch goal, started only after the Phase 3 scope
freeze and only if the Phase 3 results are credible.** Decided by the owner.

The contribution is the evidence, not the gateway: a reproducible answer to "when does
cache affinity help on real hardware, when does it hurt, and why", including negative
results. The router is built by hand because it is the instrument and because its hard
parts (streaming, cancellation, failure semantics, distributed quotas) are the skills
the project exists to build.

## Consequences

- vLLM's router is a baseline in every Phase 3 comparison, not a competitor.
- Cache-hit numbers come only from backend metrics; router predictions are never reported as hits.
- Phase 3 results must include workloads where affinity is expected to lose.
- B gets its own ADR (signal source, staleness handling, comparison design) if started.
- We'd know this was wrong if the Phase 0 go/no-go fails (real cache hits can't be
  measured on two workers), in which case the study design is revisited first.
