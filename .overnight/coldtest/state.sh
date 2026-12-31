#!/usr/bin/env bash
# state.sh <base port> [builder|producer|sally]: the source of each window of MV 3, as the simulator itself answers.
. "$(dirname "$0")/common.sh"
for i in 0 1 2; do
  [[ -z ${2:-} || ${2:-} == "${WORLDS[i]}" ]] || continue
  echo "${WORLDS[i]}:"
  node "$HERE/world.mjs" state "$(sim_port "$i")"
done
