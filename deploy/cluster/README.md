# Scholar-Spark scripts

Phase 0 checks on Purdue's Scholar-Spark nodes (aarch64, one GB10 GPU, 128 GB unified memory).

| Step | Command | Pass means |
| --- | --- | --- |
| 1. Pull the image (on a Spark node) | `bash deploy/cluster/pull_image.sh` | `.sif` exists; details saved in `bench/results/` |
| 2. vLLM + prefix cache | `sbatch deploy/cluster/vllm_smoke.sbatch` | Output ends in `PASS` |
| 3. Node-to-node networking | `sbatch deploy/cluster/net_check.sbatch` | `http=200` from node B to node A |
| 4. Go/no-go: two workers | `sbatch deploy/cluster/two_worker_check.sbatch` | Output ends in `PASS`: each worker gets hits, the other stays flat |

Notes:

- Get a node for step 1 with `sinteractive -A scholar -p spark-interactive ...` (same options as the guide's example).
- Check `nvidia-smi` for the CUDA version first, and set `VLLM_IMAGE` to the newest NVIDIA vLLM tag whose CUDA version is at or below it.
- If the model download hangs, the compute node may lack internet: run `huggingface-cli download "$MODEL"` on the front end with the same `HF_HOME`.
- The `#SBATCH --gres=gpu:1` line may need to match the guide's GPU flag exactly.
- Benchmarks run on `spark-batch` (exclusive). Release interactive nodes when idle.
