#!/usr/bin/env bash
set -euo pipefail

root="${HOWZAT_ROOT:-/opt/howzat}"
data="${HOWZAT_DATA:-/data}"
copy="${1:-}"
kept="$data/before-restore-$(date -u +%Y%m%d%H%M%S)"
fresh="$data/restoring"

if [ -z "${BACKUP_PRIVATE_KEY:-}" ]; then
  read -rsp "Private backup key: " BACKUP_PRIVATE_KEY
  echo
  export BACKUP_PRIVATE_KEY
fi
set -a
. "$data/howzat.env"
set +a

rm -rf "$fresh"
"$root/current/bin/howzat" restore -to "$fresh" ${copy:+-copy "$copy"}

systemctl stop howzat
mkdir -p "$kept"
for name in app.db app.db-wal app.db-shm auth.db auth.db-wal auth.db-shm audio logos; do
  [ ! -e "$data/$name" ] || mv "$data/$name" "$kept/"
done
mv "$fresh"/* "$data/"
rmdir "$fresh"
chown -R howzat "$data"
DATA_DIR="$data" "$root/current/bin/howzat" rebuild
chown -R howzat "$data"
systemctl start howzat
echo "Restored. The old data is in $kept."
