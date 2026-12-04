#!/usr/bin/env bash
# Test 2: can two Spark nodes reach each other on a custom port?
# Submit:  sbatch deploy/cluster/net_check.sbatch
#SBATCH --job-name=net-check
#SBATCH --account=scholar
#SBATCH --partition=spark-batch
#SBATCH --nodes=2
#SBATCH --ntasks-per-node=1
#SBATCH --cpus-per-task=2
#SBATCH --time=0-0:15:00
#SBATCH --output=net-check-%j.out
set -euo pipefail

PORT="${NET_CHECK_PORT:-18432}"
mapfile -t NODES < <(scontrol show hostnames "$SLURM_JOB_NODELIST")
A="${NODES[0]}"; B="${NODES[1]}"
echo "== node A: $A   node B: $B   port: $PORT"
echo "== A's IPs: $(srun --nodes=1 --ntasks=1 -w "$A" hostname -I)"

srun --nodes=1 --ntasks=1 -w "$A" python3 -m http.server "$PORT" --bind 0.0.0.0 >/dev/null 2>&1 &
SERVER=$!
trap 'kill $SERVER 2>/dev/null || true' EXIT
sleep 5

check() {
  local target=$1
  srun --nodes=1 --ntasks=1 -w "$B" curl -s -o /dev/null -m 5 \
    -w "http=%{http_code} connect=%{time_connect}s total=%{time_total}s\n" "http://$target:$PORT/" \
    || echo "curl failed (exit $?)"
}

echo "== B -> A by hostname:"; check "$A"
IP=$(srun --nodes=1 --ntasks=1 -w "$A" hostname -I | awk '{print $1}')
echo "== B -> A by IP ($IP):"; check "$IP"

cat <<'EOF'
== How to read this:
  http=200            -> works; note connect time as your network baseline
  connection refused  -> network fine; nothing listening on 0.0.0.0:PORT
  timeout (exit 28)   -> port likely blocked between nodes; ask RCAC
  hostname fails, IP works -> use IPs in router config
EOF
