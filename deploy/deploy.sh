#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

host="${1:-${HOWZAT_HOST:-}}"
if [ -z "$host" ]; then
  echo "Usage: deploy/deploy.sh user@server" >&2
  exit 1
fi

make release
version="$(date -u +%Y%m%d%H%M%S)-$(git rev-parse --short HEAD)"
tar -C release -czf - . | ssh "$host" "sudo mkdir -p /opt/howzat/$version && sudo tar -C /opt/howzat/$version -xzf -"
ssh "$host" "sudo /opt/howzat/$version/deploy/activate.sh $version"
