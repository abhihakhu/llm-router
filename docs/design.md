# Design doc: llm-router

_One page. Fill in during Phase 0; update as ADRs are accepted._

## Goal

What question does this project answer, in one sentence?

## Non-goals

- Terraform, gossip membership, cloud fallback, autoscaling, token-based quota reconciliation (deferred)
- 

## Request lifecycle

States and transitions (queued → upstream pending → headers received → first token
forwarded → completed / canceled / failed). Which states allow retry? What is a
partial stream?

## Routing

Policies compared, affinity key, load signal, overflow rule.

## Failure handling

Admission limits, retry eligibility, breaker behavior, cancellation.

## Quotas

What is charged, where, and what happens when Redis is unavailable.

## Measurement

Metrics and exactly where each is measured (e.g. TTFT at first content token).
Workloads. Controls held constant between runs.

## Open questions

- 
