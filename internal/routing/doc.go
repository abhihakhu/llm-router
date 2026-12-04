// Package routing chooses a backend for each request.
//
// PROTECTED: owner-written (see CLAUDE.md). Agents may write tests here.
//
// Planned policies (Phase 3): random, round-robin, least-loaded, session
// affinity via rendezvous hashing, and affinity plus load-aware overflow.
//
// Open design questions (decision checkpoint 4):
//   - Affinity key: session ID, prefix hash, or both? Scoped by tenant and model?
//   - Load signal: in-flight requests, queue depth, estimated token work?
//   - Overflow rule and its soft bound; how replicas with local views disagree.
//   - A routing hash is a hint, never a cache hit: real hits come from backend metrics.
package routing
