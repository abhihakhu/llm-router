// Package proxy forwards OpenAI-compatible requests to a chosen backend and
// streams SSE responses back to the client.
//
// PROTECTED: owner-written (see CLAUDE.md). Agents may write tests here.
//
// Open design questions (decision checkpoints 1 and 2):
//   - Request-lifecycle states: queued, upstream pending, headers received,
//     first token forwarded, completed, canceled, failed. Which transitions exist?
//   - What counts as completed vs failed vs partial (missing [DONE], aborted stream)?
//   - How is client disconnect propagated upstream, and what gets released?
//   - Where exactly is TTFT measured (first content delta, not first byte)?
//   - httputil.ReverseProxy vs a custom forwarding loop: where is custom behavior needed?
package proxy
