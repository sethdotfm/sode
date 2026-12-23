#!/bin/bash
# EXPERIMENT. Starts a simulator, Sode and the latency proxies. up.sh <dir> <sodeBinary> <simBinary> <sodePort> <sources> <dests>
# Sode on P. Proxies on P+1 (plain 0 ms), P+2 (plain 20), P+3 (plain 100), P+4 (tls 0), P+5 (tls 20), P+6 (tls 100).
set -e
D=$1 S=$2 SIM=$3 P=$4; H=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$D"
SIM_PORT=$((P+900)) SIM_SOURCES=$5 SIM_DESTS=$6 "$SIM" >"$D/sim.log" 2>&1 & echo $! >"$D/pids"
export SODE_CONFIG=$D/config.yaml SODE_HISTORY=$D/history.jsonl SODE_COMMLOG=$D/sent.jsonl SODE_UPTIME=$D/uptime.jsonl SODE_SETTINGS_SAVES=$D/saves.jsonl
if [ ! -f "$D/config.yaml" ]; then
  printf 'format: 2\nrouters:\n  - address: 127.0.0.1:%s\n' $((P+900)) >"$D/config.yaml"
  echo 1234 | "$S" -make-administrator Ana
fi
SODE_LISTEN=127.0.0.1:$P "$S" >"$D/sode.log" 2>&1 & echo $! >>"$D/pids"
i=1; for m in plain tls; do for r in 0 20 100; do node "$H/net.mjs" $P $((P+i)) $r $m & echo $! >>"$D/pids"; i=$((i+1)); done; done >"$D/net.log" 2>&1
sleep ${WAIT:-6}
[ -f "$D/seed.json" ] || node "$H/seed.mjs" "http://127.0.0.1:$P" >"$D/seed.json"
cat "$D/seed.json"
