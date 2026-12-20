#!/usr/bin/env bash
# Phase 0 go/no-go: two vLLM workers on two nodes, each with its own prefix cache.
# Passes when: both workers serve, a repeated prefix produces hits on the worker that
# saw it, and the OTHER worker's hits do not move (caches are independent).
# Multi-node job (CLAUDE.md checkpoint 8): 2 exclusive nodes, ~30 min max.
# Submit:  sbatch deploy/cluster/two_worker_check.sbatch
#SBATCH --job-name=two-worker-check
#SBATCH --account=scholar
#SBATCH --partition=spark-batch
#SBATCH --nodes=2
#SBATCH --ntasks-per-node=1
#SBATCH --cpus-per-task=10
#SBATCH --gres=gpu:1          # if rejected, use the GPU flag shown in the Scholar-Spark guide
#SBATCH --time=0-0:30:00
#SBATCH --output=two-worker-check-%j.out
set -euo pipefail
cd "${SLURM_SUBMIT_DIR:-$(dirname "$0")/../..}"
source deploy/cluster/env.sh

[[ -f "$VLLM_SIF" ]] || { echo "error: $VLLM_SIF missing; run deploy/cluster/pull_image.sh first"; exit 1; }

mapfile -t NODES < <(scontrol show hostnames "$SLURM_JOB_NODELIST")
A="${NODES[0]}"; B="${NODES[1]}"
echo "== worker A: $A   worker B: $B   port: $VLLM_PORT   model: $MODEL"

start_worker() {
  local node=$1 log=$2
  srun --nodes=1 --ntasks=1 --exact -w "$node" \
    apptainer exec --nv "$VLLM_SIF" vllm serve "$MODEL" \
      --host 0.0.0.0 --port "$VLLM_PORT" --gpu-memory-utilization "$GPU_MEM_UTIL" \
    >"$log" 2>&1 &
  echo $!
}
LOG_A="two-worker-A-${SLURM_JOB_ID}.log"; LOG_B="two-worker-B-${SLURM_JOB_ID}.log"
PID_A=$(start_worker "$A" "$LOG_A")
PID_B=$(start_worker "$B" "$LOG_B")
trap 'kill $PID_A $PID_B 2>/dev/null || true' EXIT

wait_ready() {
  local host=$1 log=$2
  for _ in $(seq 1 120); do
    curl -sf "http://$host:$VLLM_PORT/v1/models" >/dev/null && return 0
    sleep 5
  done
  echo "FAIL: worker on $host not ready after 10 min"; tail -50 "$log"; exit 1
}
echo "== waiting for both workers"
wait_ready "$A" "$LOG_A"
wait_ready "$B" "$LOG_B"
echo "== both workers serving"

hits() {
  curl -s "http://$1:$VLLM_PORT/metrics" | awk '/^vllm:prefix_cache_hits/ {s += $NF} END {print s + 0}'
}
send() {
  curl -sf "http://$1:$VLLM_PORT/v1/chat/completions" -H 'Content-Type: application/json' -d "$2" >/dev/null
}
body() {
  local prefix
  prefix=$(printf "$1 %.0s" $(seq 1 150))
  printf '{"model":"%s","messages":[{"role":"system","content":"%s"},{"role":"user","content":"Say hi."}],"max_tokens":16}' "$MODEL" "$prefix"
}
BODY_A=$(body "Worker A shared prefix: the quick brown fox jumps over the lazy dog.")
BODY_B=$(body "Worker B shared prefix: pack my box with five dozen liquor jugs.")

fail=0
check_rose() {  # name before after
  if awk -v a="$3" -v b="$2" 'BEGIN {exit !(a > b)}'; then
    echo "  ok: $1 hits rose ($2 -> $3)"
  else
    echo "  FAIL: $1 hits did not rise ($2 -> $3)"; fail=1
  fi
}
check_flat() {
  if [[ "$2" == "$3" ]]; then
    echo "  ok: $1 hits unchanged ($2)"
  else
    echo "  FAIL: $1 hits moved ($2 -> $3) from traffic it never saw"; fail=1
  fi
}

echo "== step 1: prefix A sent twice to worker A only"
a0=$(hits "$A"); b0=$(hits "$B")
send "$A" "$BODY_A"; send "$A" "$BODY_A"
a1=$(hits "$A"); b1=$(hits "$B")
check_rose "worker A" "$a0" "$a1"
check_flat "worker B" "$b0" "$b1"

echo "== step 2: prefix B sent twice to worker B only"
send "$B" "$BODY_B"; send "$B" "$BODY_B"
a2=$(hits "$A"); b2=$(hits "$B")
check_rose "worker B" "$b1" "$b2"
check_flat "worker A" "$a1" "$a2"

echo "== prefix-cache metrics"
for n in "$A" "$B"; do
  echo "-- $n"; curl -s "http://$n:$VLLM_PORT/metrics" | grep -E '^vllm:prefix_cache' || echo "(none found)"
done

if [[ $fail -eq 0 ]]; then
  echo "PASS: two independent workers, each with measurable prefix-cache hits (go)"
else
  echo "FAIL: see checks above (no-go until fixed)"
  exit 1
fi
