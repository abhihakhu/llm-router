# Source this on Scholar-Spark before running anything:  source deploy/cluster/env.sh
# Every value can be overridden by exporting it first.

module load modtree/spark 2>/dev/null || echo "warn: could not load modtree/spark"

export APPTAINER_CACHEDIR="${APPTAINER_CACHEDIR:-$SCRATCH/apptainer-cache}"
export HF_HOME="${HF_HOME:-$SCRATCH/hf}"
export XDG_CACHE_HOME="${XDG_CACHE_HOME:-$SCRATCH/cache}"

# NVIDIA's vLLM container. Pick the newest tag whose CUDA version is <= the
# "CUDA Version" shown by nvidia-smi on a Spark node (25.12 = CUDA 13.1).
export VLLM_IMAGE="${VLLM_IMAGE:-docker://nvcr.io/nvidia/vllm:25.12-py3}"
export VLLM_SIF="${VLLM_SIF:-$SCRATCH/vllm.sif}"

export MODEL="${MODEL:-Qwen/Qwen2.5-0.5B-Instruct}"
export VLLM_PORT="${VLLM_PORT:-18431}"
export GPU_MEM_UTIL="${GPU_MEM_UTIL:-0.3}"   # keep low: memory is unified and nodes may be shared

mkdir -p "$APPTAINER_CACHEDIR" "$HF_HOME" "$XDG_CACHE_HOME"
