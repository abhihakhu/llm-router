# Benchmarks

- `make bench-mock`: deterministic mock benchmark, run in CI.
- Real benchmarks run on `spark-batch` nodes. Each run gets `bench/results/<run-id>/`
  with a filled-in `manifest.yaml` (from `manifest.template.yaml`) and raw results.
- Cache-hit ratios come only from vLLM's own `/metrics`, never from router predictions.
