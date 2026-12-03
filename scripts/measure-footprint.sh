#!/usr/bin/env bash
# measure-footprint.sh — measure a real running dimd: cold start and idle footprint.
#
# Usage: scripts/measure-footprint.sh <dimd-binary> <route-config.yaml> [runs=3] [idle-seconds=30]
#
# For each run it:
#   1. copies the route config into a fresh work directory, rewriting relative
#      sink paths (./output/...) to that directory so runs do not share output;
#   2. starts `dimd start <copy>` from the repo root (dimd loads
#      schemas/route.schema.json relative to its working directory);
#   3. polls the HTTP listener until a TCP connection is accepted (ready_ms),
#      sending no message, so the next step is the only message sent;
#   4. POSTs one real message (X-Route: route-2, amount 150) and polls the output
#      sink until it lands (first_msg_ms = process start to first message handled);
#   5. waits idle-seconds with no traffic, then samples VmRSS and thread count
#      from /proc and CPU ticks over the idle window (idle RSS kB, idle CPU %).
# Every wait is bounded; a failed run prints the daemon log and exits non-zero.

set -euo pipefail

BIN=$(readlink -f "${1:?dimd binary}")
CONFIG=$(readlink -f "${2:?route config}")
RUNS=${3:-3}
IDLE=${4:-30}
PORT=${DIM_HTTP_PORT:-8080}
REPO_ROOT=$(cd "$(dirname "$0")/.." && pwd)
CLK_TCK=$(getconf CLK_TCK)
MAX_WAIT_TICKS=2000   # 2000 * 0.01s = 20s bound on each readiness wait

now_ms() { date +%s%3N; }

fail() {
  echo "run $1: $2" >&2
  [[ -n "${3:-}" && -f "$3" ]] && tail -20 "$3" >&2
  [[ -n "${4:-}" ]] && kill "$4" 2>/dev/null || true
  exit 1
}

results=()
for run in $(seq 1 "$RUNS"); do
  work=$(mktemp -d "${TMPDIR:-/tmp}/dim-measure.XXXXXX")
  mkdir -p "$work/output"
  sed "s|\./output/|$work/output/|g" "$CONFIG" > "$work/config.yaml"

  t0=$(now_ms)
  ( cd "$REPO_ROOT" && DIM_HTTP_PORT="$PORT" exec "$BIN" start "$work/config.yaml" >"$work/dimd.log" 2>&1 ) &
  pid=$!

  # Readiness is read from the kernel's socket table (LISTEN state, state 0A), not by
  # connecting: on WSL2 a refused TCP connect blocks for seconds, so a connect probe
  # measures the probe, not the daemon.
  port_hex=$(printf '%04X' "$PORT")
  ready_ms=""
  for _ in $(seq 1 $MAX_WAIT_TICKS); do
    if awk -v p="$port_hex" '$4 == "0A" && toupper(substr($2, length($2) - 3)) == p { found = 1 } END { exit !found }' \
         /proc/net/tcp /proc/net/tcp6 2>/dev/null; then
      ready_ms=$(( $(now_ms) - t0 )); break
    fi
    sleep 0.005
  done
  [[ -n "$ready_ms" ]] || fail "$run" "listener never accepted a connection" "$work/dimd.log" "$pid"

  curl -s -o /dev/null -X POST -H 'Content-Type: application/json' -H 'X-Route: route-2' \
    --data '{"amount":150}' "http://127.0.0.1:$PORT/ingest"
  first_msg_ms=""
  for _ in $(seq 1 $MAX_WAIT_TICKS); do
    if [[ -s "$work/output/messages.jsonl" ]]; then first_msg_ms=$(( $(now_ms) - t0 )); break; fi
    sleep 0.01
  done
  [[ -n "$first_msg_ms" ]] || fail "$run" "message did not reach the sink" "$work/dimd.log" "$pid"

  sleep 2
  ticks_a=$(awk '{print $14+$15}' "/proc/$pid/stat")
  sleep "$IDLE"
  ticks_b=$(awk '{print $14+$15}' "/proc/$pid/stat")
  rss_kb=$(awk '/^VmRSS:/{print $2}' "/proc/$pid/status")
  threads=$(awk '/^Threads:/{print $2}' "/proc/$pid/status")
  cpu_pct=$(awk -v a="$ticks_a" -v b="$ticks_b" -v t="$CLK_TCK" -v s="$IDLE" 'BEGIN{printf "%.3f", (b-a)/t/s*100}')

  kill "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
  echo "run=$run ready_ms=$ready_ms first_msg_ms=$first_msg_ms idle_rss_kb=$rss_kb idle_threads=$threads idle_cpu_pct=$cpu_pct"
  results+=("$ready_ms $first_msg_ms $rss_kb $threads $cpu_pct")
  sleep 1
done

printf '%s\n' "${results[@]}" | awk '
  function med(a, n,   i, j, tmp, b) {
    for (i = 1; i <= n; i++) b[i] = a[i]
    for (i = 1; i <= n; i++) for (j = i + 1; j <= n; j++) if (b[j] < b[i]) { tmp = b[i]; b[i] = b[j]; b[j] = tmp }
    return b[int((n + 1) / 2)]
  }
  { r[NR] = $1; f[NR] = $2; m[NR] = $3; t[NR] = $4; c[NR] = $5 }
  END {
    printf "summary runs=%d ready_ms(median)=%s first_msg_ms(median)=%s idle_rss_kb(median)=%s idle_threads(median)=%s idle_cpu_pct(median)=%s\n", NR, med(r, NR), med(f, NR), med(m, NR), med(t, NR), med(c, NR)
  }'
