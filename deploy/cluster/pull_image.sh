#!/usr/bin/env bash
# Pull the vLLM container into a .sif file and record what was pulled.
# Run on a Spark node (aarch64), not the x86 front end.
set -euo pipefail
cd "$(dirname "$0")"
source ./env.sh

[[ "$(uname -m)" == "aarch64" ]] || { echo "error: run this on a Spark (aarch64) node"; exit 1; }

echo "Pulling $VLLM_IMAGE -> $VLLM_SIF"
apptainer pull --force "$VLLM_SIF" "$VLLM_IMAGE"

out="../../bench/results/image-$(date +%Y%m%d-%H%M%S).txt"
{
  echo "image: $VLLM_IMAGE"
  echo "sif: $VLLM_SIF"
  echo "sha256: $(sha256sum "$VLLM_SIF" | cut -d' ' -f1)"
  echo "--- apptainer inspect ---"
  apptainer inspect "$VLLM_SIF"
} > "$out"
echo "Recorded image details in $out"
