#!/usr/bin/env bash
set -euo pipefail

set -a
. "${HOWZAT_DATA:-/data}/howzat.env"
set +a
exec "$(dirname "$0")/../bin/howzat" "$@"
