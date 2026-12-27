#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [ -f .env ]; then
  set -a
  . ./.env
  set +a
fi
export DATA_DIR="${DATA_DIR:-.data}"
mkdir -p "$DATA_DIR"
if [ -z "${BETTER_AUTH_SECRET:-}" ]; then
  [ -f "$DATA_DIR/dev-secret" ] || (umask 077 && openssl rand -hex 32 >"$DATA_DIR/dev-secret")
  BETTER_AUTH_SECRET="$(cat "$DATA_DIR/dev-secret")"
  export BETTER_AUTH_SECRET
fi

[ -d web/node_modules ] && [ -d auth/node_modules ] || make install
[ -f web/src/engine/engine.wasm ] || make engine
go build -o bin/ ./server/cmd/api ./server/cmd/howzat ./speech/cmd/speech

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
bun deploy/demo.ts || true

wait -n
echo "A process stopped, shutting down." >&2
exit 1
