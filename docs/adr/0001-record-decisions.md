# ADR 0001: Record architecture decisions

- Status: accepted
- Date: 2026-12-03
- Checkpoint: n/a

## Context

AI agents help build this project. High-level decisions must be made by the owner
and must persist across sessions so agents don't re-decide them.

## Decision

Every answered decision checkpoint in `CLAUDE.md` becomes an ADR in `docs/adr/`,
numbered sequentially, using `0000-template.md`. Agents draft; the owner accepts.

## Consequences

Agents read accepted ADRs before proposing changes. Changing an accepted decision
requires a new ADR that supersedes it.
