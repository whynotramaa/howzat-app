#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [ -f .env ]; then
  set -a
  . ./.env
  set +a
fi
export DATA_DIR="${DATA_DIR:-.data}"

[ -d web/node_modules ] && [ -d auth/node_modules ] || make install
go build -o bin/ ./server/cmd/api ./speech/cmd/speech

pids=()
stop() {
  trap - EXIT INT TERM
  kill "${pids[@]}" 2>/dev/null || true
  wait
}
trap stop EXIT
trap 'exit 0' INT TERM

bun auth/src/index.ts & pids+=($!)
./bin/speech & pids+=($!)
./bin/api & pids+=($!)
(cd web && exec node_modules/.bin/vite) & pids+=($!)

wait -n
echo "A process stopped, shutting down." >&2
exit 1
