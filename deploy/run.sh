#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.."

set -a
. "${HOWZAT_ENV:-/data/howzat.env}"
set +a

keep_alive() {
  local child wait=1 began
  trap 'kill "$child" 2>/dev/null; wait "$child"; exit 0' TERM
  while true; do
    began=$SECONDS
    "$1" &
    child=$!
    wait "$child"
    echo "{\"level\":\"ERROR\",\"msg\":\"process stopped\",\"process\":\"$1\",\"code\":$?}" >&2
    ((SECONDS - began > 60)) && wait=1
    sleep "$wait" &
    child=$!
    wait "$child"
    wait=$((wait < 30 ? wait * 2 : 30))
  done
}

keepers=()
processes=(auth api)
[ "${VOICE_NOTES:-}" = true ] && processes+=(speech)
for process in "${processes[@]}"; do
  keep_alive "bin/$process" &
  keepers+=($!)
done
trap 'kill "${keepers[@]}" 2>/dev/null' TERM INT
wait
wait
