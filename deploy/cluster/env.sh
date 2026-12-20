# Source this on Scholar-Spark before running anything:  source deploy/cluster/env.sh
# Every value can be overridden by exporting it first.

module load modtree/spark 2>/dev/null || echo "warn: could not load modtree/spark"

export APPTAINER_CACHEDIR="${APPTAINER_CACHEDIR:-$SCRATCH/apptainer-cache}"
export HF_HOME="${HF_HOME:-$SCRATCH/hf}"
export XDG_CACHE_HOME="${XDG_CACHE_HOME:-$SCRATCH/cache}"
# Home directories have a small quota. Keep every tool's cache and temp space on
# scratch, since Apptainer binds $HOME into the container by default.
export APPTAINER_TMPDIR="${APPTAINER_TMPDIR:-$SCRATCH/apptainer-tmp}"
export VLLM_CACHE_ROOT="${VLLM_CACHE_ROOT:-$SCRATCH/cache/vllm}"
export TRITON_CACHE_DIR="${TRITON_CACHE_DIR:-$SCRATCH/cache/triton}"
export TORCHINDUCTOR_CACHE_DIR="${TORCHINDUCTOR_CACHE_DIR:-$SCRATCH/cache/torchinductor}"
export CUDA_CACHE_PATH="${CUDA_CACHE_PATH:-$SCRATCH/cache/nv}"
export APPTAINERENV_VLLM_CACHE_ROOT="$VLLM_CACHE_ROOT"
export APPTAINERENV_TRITON_CACHE_DIR="$TRITON_CACHE_DIR"
export APPTAINERENV_TORCHINDUCTOR_CACHE_DIR="$TORCHINDUCTOR_CACHE_DIR"
export APPTAINERENV_CUDA_CACHE_PATH="$CUDA_CACHE_PATH"
export APPTAINERENV_HF_HOME="$HF_HOME"
export APPTAINERENV_XDG_CACHE_HOME="$XDG_CACHE_HOME"

# NVIDIA's vLLM container. Pick the newest tag whose CUDA version is <= the
# "CUDA Version" shown by nvidia-smi on a Spark node (25.12 = CUDA 13.1).
export VLLM_IMAGE="${VLLM_IMAGE:-docker://nvcr.io/nvidia/vllm:25.12-py3}"
export VLLM_SIF="${VLLM_SIF:-$SCRATCH/vllm.sif}"

export MODEL="${MODEL:-Qwen/Qwen2.5-0.5B-Instruct}"
export VLLM_PORT="${VLLM_PORT:-18431}"
export GPU_MEM_UTIL="${GPU_MEM_UTIL:-0.3}"   # keep low: memory is unified and nodes may be shared

mkdir -p "$APPTAINER_CACHEDIR" "$APPTAINER_TMPDIR" "$HF_HOME" "$XDG_CACHE_HOME" \
  "$VLLM_CACHE_ROOT" "$TRITON_CACHE_DIR" "$TORCHINDUCTOR_CACHE_DIR" "$CUDA_CACHE_PATH"
