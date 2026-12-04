// Package admission bounds how much work the router accepts.
//
// PROTECTED: owner-written (see CLAUDE.md). Agents may write tests here.
//
// Open design questions (decision checkpoint 3):
//   - Global concurrency limit and bounded wait queue: sizes and max wait time.
//   - Overload response: 429 vs 503, and when each applies.
//   - Cancellation while queued and cleanup of abandoned requests.
package admission
