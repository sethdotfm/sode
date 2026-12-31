#!/usr/bin/env bash
# start.sh <base port> [<source tree>]: builds Sode and the simulator, and starts one clean world for each tester.
# It uses the six ports from <base port> on. Logs and data are in $COLD_DIR/<base port>.
. "$(dirname "$0")/common.sh"
TREE=$(cd "${2:-/tmp/claude-0/s/261107480840/scratchpad/wt/int}" && pwd)
for p in $(seq "$BASE" $((BASE + 5))); do
  [[ $p != 8080 && $p != 8910 ]] || { echo "Port $p is in the range and is never used here: choose a different base port." >&2; exit 2; }
done
"$HERE/stop.sh" "$BASE" >/dev/null
for p in $(seq "$BASE" $((BASE + 5))); do
  ! (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null || { echo "Port $p is in use: choose a different base port." >&2; exit 1; }
done
rm -rf "$DIR"
mkdir -p "$DIR/bin"
(cd "$TREE" && go build -buildvcs=false -o "$DIR/bin/" ./cmd/sode ./cmd/swp08sim)
trap 'echo "The start failed. The logs are in $DIR" >&2; "$HERE/stop.sh" "$BASE" >&2' ERR
# No SODE_* or SIM_* of the caller gets in.
export COLD_PIN=$(shuf -i 100000-999999 -n 1)
clean=(env -i "PATH=$PATH" "HOME=$DIR" "TZ=${TZ:-UTC}")
answers() { for _ in $(seq 100); do (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null && return; sleep 0.1; done; return 1; }
node "$HERE/world.mjs" names >"$DIR/names.txt"
for i in 0 1 2; do
  w=${WORLDS[i]} sim=$(sim_port "$i") sode=$(sode_port "$i")
  mkdir -p "$DIR/$w"
  "${clean[@]}" SIM_PORT="$sim" SIM_SOURCES=40 SIM_DESTS=40 SIM_LEVELS=4 SIM_PROTECTS=12:0:0 SIM_NAMES_FILE="$DIR/names.txt" \
    setsid "$DIR/bin/swp08sim" >"$DIR/$w/sim.log" 2>&1 </dev/null &
  echo $! >>"$DIR/pids"
  answers "$sim"
  node "$HERE/world.mjs" routes "$sim"
  "${clean[@]}" SODE_LISTEN="127.0.0.1:$sode" SODE_CONFIG="$DIR/$w/config.yaml" SODE_HISTORY="$DIR/$w/history.jsonl" \
    SODE_COMMLOG="$DIR/$w/sent.jsonl" SODE_UPTIME="$DIR/$w/uptime.jsonl" SODE_SETTINGS_SAVES="$DIR/$w/settings-saves.jsonl" \
    SODE_ROUTER="127.0.0.1:$sim" SODE_NAME_LEN=16 SODE_LEVEL_COUNT=4 \
    setsid "$DIR/bin/sode" >"$DIR/$w/sode.log" 2>&1 </dev/null &
  echo $! >>"$DIR/pids"
  answers "$sode"
  node "$HERE/world.mjs" seed "$sim" "$sode" "$w"
done
cat <<END
Builder:  http://127.0.0.1:$(sode_port 0)/   user "Robin Vale", PIN $COLD_PIN
Producer: http://127.0.0.1:$(sode_port 1)/panels/mv3   no sign-in
Sally:    http://127.0.0.1:$(sode_port 2)/panels/mv3   no sign-in
Check:    $HERE/state.sh $BASE
Stop:     $HERE/stop.sh $BASE
END
