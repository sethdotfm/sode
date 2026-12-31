# Shared by start.sh, stop.sh and state.sh.
set -euo pipefail
HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ROOT=${COLD_DIR:-/tmp/claude-0/s/261107480840/scratchpad/cold}
BASE=${1:-}
[[ $BASE =~ ^[0-9]{4,5}$ ]] && ((BASE >= 1024 && BASE <= 65530)) || { echo "usage: $(basename "$0") <base port, 1024 to 65530> ..." >&2; exit 2; }
DIR=$ROOT/$BASE
WORLDS=(builder producer sally)
sim_port() { echo $((BASE + 2 * $1)); }
sode_port() { echo $((BASE + 2 * $1 + 1)); }
