// Package ratelimit enforces per-key quotas shared across router replicas via Redis.
//
// PROTECTED: owner-written (see CLAUDE.md). Agents may write tests here.
//
// Planned model (Phase 4): requests per minute, max concurrent requests, and a
// fixed estimated token charge, admitted atomically with a Lua script.
//
// Open design questions (decision checkpoint 6):
//   - Reservation TTLs when a router crashes; documented maximum overshoot.
//   - Redis down: reject new quota-controlled requests (503) while admitted streams finish?
package ratelimit
