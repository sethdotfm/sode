#!/usr/bin/env bash
# stop.sh <base port>: stops only the processes that start.sh with this base port started, by pid.
. "$(dirname "$0")/common.sh"
[[ -f $DIR/pids ]] || { echo "Nothing was started on $BASE."; exit 0; }
# A pid counts only while it still runs a binary of this copy, since the system can give a pid to a different process.
ours() { [[ $(readlink "/proc/$1/exe" 2>/dev/null) == "$DIR/bin/"* ]]; }
while read -r pid; do ours "$pid" && kill "$pid" || true; done <"$DIR/pids"
for _ in $(seq 50); do
  left=0
  while read -r pid; do ours "$pid" && left=1; done <"$DIR/pids" || true
  ((left)) || break
  sleep 0.2
done
while read -r pid; do ours "$pid" && kill -9 "$pid" || true; done <"$DIR/pids"
rm -f "$DIR/pids"
echo "Stopped the copy on $BASE."
