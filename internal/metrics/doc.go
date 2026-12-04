// Package metrics exposes Prometheus metrics for the router.
//
// Metric definitions (what is measured and where, e.g. TTFT at the first content
// token) will live in definitions.go, which is PROTECTED and owner-written
// (decision checkpoint 5). Naming: router_<subsystem>_<name>_<unit>.
//
// Note: adding a Prometheus client library is a new dependency (decision
// checkpoint 7); decide before implementing.
package metrics
