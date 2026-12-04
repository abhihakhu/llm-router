// Package api parses and validates OpenAI-compatible requests and handles auth.
//
// Planned: a documented supported subset of /v1/chat/completions (unsupported
// parameters rejected, not ignored), gateway-issued API keys stored hashed, and
// a per-key model allowlist. The supported subset is decision checkpoint 1.
package api
