#!/usr/bin/env bash
set -euo pipefail

version="$1"
root="${HOWZAT_ROOT:-/opt/howzat}"
data="${HOWZAT_DATA:-/data}"
units="${HOWZAT_UNITS:-/etc/systemd/system}"
address="${HOWZAT_ADDRESS:-http://127.0.0.1:8080}"

command -v ffmpeg >/dev/null || { echo "Install ffmpeg first." >&2; exit 1; }
id howzat >/dev/null 2>&1 || useradd --system --home-dir "$data" --shell /usr/sbin/nologin howzat
install -d -o howzat -g howzat -m 750 "$data"
if [ ! -f "$data/howzat.env" ]; then
  (umask 077 && sed "s/^BETTER_AUTH_SECRET=.*/BETTER_AUTH_SECRET=$(openssl rand -hex 32)/; s#^DATA_DIR=.*#DATA_DIR=$data#" \
    "$root/$version/.env.example" >"$data/howzat.env")
  chown howzat "$data/howzat.env"
  echo "Wrote $data/howzat.env. Set APP_URL in it, then run this again:"
  echo "  sudo HOWZAT_DATA=$data $root/$version/deploy/activate.sh $version"
  exit 0
fi

switch() {
  ln -sfn "$root/$1" "$root/next"
  mv -T "$root/next" "$root/current"
  for unit in howzat.service howzat-awake.service howzat-awake.timer; do
    sed "s#/data#$data#g; s#/opt/howzat#$root#g" "$root/current/deploy/$unit" >"$units/$unit"
  done
  systemctl daemon-reload
  systemctl enable --quiet howzat
  systemctl restart howzat
  if grep -q '^KEEP_AWAKE=true' "$data/howzat.env"; then
    systemctl enable --quiet --now howzat-awake.timer
  else
    systemctl disable --quiet --now howzat-awake.timer 2>/dev/null || true
  fi
}

ready() {
  for _ in $(seq 60); do
    curl -fsS -o /dev/null "$address/readyz" 2>/dev/null && return 0
    sleep 0.5
  done
  return 1
}

before="$(basename "$(readlink "$root/current" || true)")"
switch "$version"
if ! ready; then
  echo "$version did not become ready." >&2
  curl -sS "$address/readyz" >&2 || true
  if [ -n "$before" ] && [ "$before" != "$version" ]; then
    switch "$before"
    echo "Went back to $before." >&2
  fi
  exit 1
fi
echo "$version is live."
find "$root" -mindepth 1 -maxdepth 1 -type d ! -name "$version" ! -name "${before:-none}" -exec rm -rf {} +
