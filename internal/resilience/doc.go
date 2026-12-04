// Package resilience holds retry eligibility, retry budgets and circuit breakers.
//
// PROTECTED: owner-written (see CLAUDE.md). Agents may write tests here.
//
// Fixed rules: retry only before the first byte reaches the client; never retry
// 4xx or 429.
//
// Open design questions (decision checkpoint 3):
//   - Which failures count toward a breaker (timeouts, resets, 5xx) and which never do.
//   - Sliding window size, minimum samples, open duration, half-open probe concurrency.
//   - Per-request retry limit and per-router retry budget; backoff and jitter.
package resilience
