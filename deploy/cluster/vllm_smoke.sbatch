#!/usr/bin/env bash
# Test 1: does vLLM run on a GB10 node, and does its prefix cache register hits?
# Submit:  sbatch deploy/cluster/vllm_smoke.sbatch
# Or run inside an sinteractive session:  bash deploy/cluster/vllm_smoke.sbatch
#SBATCH --job-name=vllm-smoke
#SBATCH --account=scholar
#SBATCH --partition=spark-batch
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --cpus-per-task=10
#SBATCH --gres=gpu:1          # if rejected, use the GPU flag shown in the Scholar-Spark guide
#SBATCH --time=0-1:00:00
#SBATCH --output=vllm-smoke-%j.out
set -euo pipefail
cd "${SLURM_SUBMIT_DIR:-$(dirname "$0")/../..}"
source deploy/cluster/env.sh

echo "== node: $(hostname)  arch: $(uname -m)"
nvidia-smi --query-gpu=name,driver_version,memory.total --format=csv || true
nvidia-smi | grep -o 'CUDA Version: [0-9.]*' || true

[[ -f "$VLLM_SIF" ]] || { echo "error: $VLLM_SIF missing; run deploy/cluster/pull_image.sh first"; exit 1; }

BASE="http://127.0.0.1:$VLLM_PORT"
LOG="vllm-smoke-server-${SLURM_JOB_ID:-local}.log"

apptainer exec --nv "$VLLM_SIF" vllm serve "$MODEL" \
  --host 0.0.0.0 --port "$VLLM_PORT" --gpu-memory-utilization "$GPU_MEM_UTIL" \
  >"$LOG" 2>&1 &
VLLM_PID=$!
trap 'kill $VLLM_PID 2>/dev/null || true' EXIT

echo "== waiting for vLLM (log: $LOG)"
for i in $(seq 1 120); do
  curl -sf "$BASE/v1/models" >/dev/null && break
  kill -0 $VLLM_PID 2>/dev/null || { echo "FAIL: vLLM exited early"; tail -50 "$LOG"; exit 1; }
  sleep 5
done
curl -sf "$BASE/v1/models" >/dev/null || { echo "FAIL: vLLM not ready after 10 min"; tail -50 "$LOG"; exit 1; }
echo "== vLLM is serving"

hits() {
  curl -s "$BASE/metrics" | awk '/^vllm:prefix_cache_hits/ {s += $NF} END {print s + 0}'
}

# Long shared prefix: the cache works in token blocks, so short prompts may never hit.
PREFIX=$(printf 'The quick brown fox jumps over the lazy dog near the river bank. %.0s' $(seq 1 150))
BODY=$(printf '{"model":"%s","messages":[{"role":"system","content":"%s"},{"role":"user","content":"Say hi."}],"max_tokens":16}' "$MODEL" "$PREFIX")

before=$(hits)
for _ in 1 2; do
  curl -sf "$BASE/v1/chat/completions" -H 'Content-Type: application/json' -d "$BODY" >/dev/null
done
after=$(hits)

echo "== prefix-cache metrics:"
curl -s "$BASE/metrics" | grep -E '^vllm:prefix_cache' || echo "(no vllm:prefix_cache_* metrics found; check metric names in $LOG / /metrics)"

if awk -v a="$after" -v b="$before" 'BEGIN {exit !(a > b)}'; then
  echo "PASS: completions served and prefix-cache hits rose ($before -> $after)"
else
  echo "FAIL: prefix-cache hits did not rise ($before -> $after)"
  exit 1
fi
