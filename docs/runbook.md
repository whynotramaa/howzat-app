# Runbook

Everything runs on one Linux server as three processes: `api`, `auth` and `speech`. Data lives in `/data`, releases in `/opt/howzat`.

## First deploy

The server needs `ffmpeg`, `curl`, `openssl`, systemd, and a sign-in over SSH that may use `sudo`. Nothing else is installed on it.

1. From a checkout: `make deploy HOST=user@server`. The first run writes `/data/howzat.env` with a new secret and stops.
2. On the server, set `APP_URL` to the public HTTPS address in `/data/howzat.env`, and `TRUST_PROXY=true` when a proxy sits in front.
3. Run the `activate.sh` command that the first run printed.
4. Put a proxy with HTTPS in front of port 8080. With Caddy: `example.com { reverse_proxy 127.0.0.1:8080 }`. The proxy must append the caller to `X-Forwarded-For` and must not buffer `text/event-stream`. Block port 8080 from outside.
5. Sign up, find your ID with `select id, email from user` in `/data/auth.db`, put it in `ADMIN_USER_IDS`, and restart with `sudo systemctl restart howzat`.

The admin panel lists every optional feature that is off and why.

| Feature | Settings |
|---|---|
| Google sign-in | `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`. Redirect address: `APP_URL/api/auth/callback/google` |
| Email | `RESEND_API_KEY`, `EMAIL_FROM` |
| Push | `/opt/howzat/current/bin/howzat push-keys`, then `VAPID_SUBJECT=mailto:you@example.com` |
| Backup | `/opt/howzat/current/bin/howzat backup-keys`. Keep the private key off the server |
| Voice to tags | Model files in `/data/models/speech`. Without them notes still work and coaches choose tags by hand |

## From a published release

For 64-bit Intel or AMD Linux with glibc 2.34 or newer, such as Ubuntu 22.04 or Debian 12. No checkout or build tools needed.

```sh
sha256sum -c howzat-v0.1.0-linux-amd64.tar.gz.sha256
sudo mkdir -p /opt/howzat
sudo tar -C /opt/howzat -xzf howzat-v0.1.0-linux-amd64.tar.gz
sudo /opt/howzat/v0.1.0/deploy/activate.sh v0.1.0
```

Then continue from step 2 above.

## Every later deploy

`make deploy HOST=user@server`

It builds, uploads, switches and waits for `/readyz`. If the new version is not ready within 30 seconds it goes back to the previous one by itself. The database moves forward only, so take a copy first when a release changes it: `sudo /opt/howzat/current/deploy/howzat.sh backup`.

## Is it healthy

- `curl -s https://example.com/readyz` names the part that is down.
- `journalctl -u howzat -n 200` has the logs. They never hold names, transcripts, audio or tokens.
- The admin panel shows failed jobs, the last backup, disk use and problem reports.

A process that stops is started again within seconds. A phone that is scoring keeps working through a restart and sends what it holds afterwards.

## Before a live demo

1. Five minutes ahead, open the site to wake the server, and check `/readyz`.
2. Open the demo academy. Reset it from the academy screen if somebody changed it.
3. Open the match to be scored on the scoring phone once, while online.
4. Keep a laptop copy running with `make dev` as a fallback. It starts with demo data and needs no network.

## A server that sleeps

Set `TICK_SECRET` and have an outside scheduler send this every five minutes around training times. It wakes the server and runs whatever is due, and repeating it is safe.

```sh
curl -fsS -X POST -H "X-Tick-Secret: $TICK_SECRET" https://example.com/internal/tick
```

## Backup and restore

A sealed copy goes off site daily and after each finished tournament. Seven daily and four weekly copies are kept.

To restore the newest copy, or a named one:

```sh
sudo /opt/howzat/current/deploy/restore.sh
sudo /opt/howzat/current/deploy/restore.sh 20261227T001121Z
```

It asks for the private key, downloads and checks the copy before touching anything, swaps the data in, rebuilds every stat from its events, and starts again. The replaced data stays in `/data/before-restore-*`. Delete that folder once you are sure.

On a new server, deploy first, copy the `BACKUP_` settings into `/data/howzat.env`, then restore. Practise this once a term.

## Rotating secrets

Change the value in `/data/howzat.env`, then `sudo systemctl restart howzat`.

| Secret | What happens |
|---|---|
| `BETTER_AUTH_SECRET` | Everyone signs in again. First delete the rows in `jwks` in `/data/auth.db`, which the old secret sealed |
| `VAPID_*` | Phones must allow notifications again |
| `BACKUP_PUBLIC_KEY` | New copies use the new key. Keep the old private key until the old copies are gone |
| `TICK_SECRET` | Update the outside scheduler too |
| Google, Resend, bucket keys | Nothing visible |

## Full disk

1. `df -h /data` and `du -sh /data/*`.
2. Delete old `/data/before-restore-*` folders.
3. Lower the days each academy keeps voice clips, under Name and crest. Old clips go on the next daily clean-up.
4. If it is still full, grow the disk. Never delete `app.db`, `auth.db` or their `-wal` files.

Phones hold on to unsent work while the server cannot save.

## Stats look wrong

`sudo /opt/howzat/current/deploy/howzat.sh rebuild` replays every match and prints what differed. Zero differences means the numbers follow from the recorded events, so look for a wrong entry in the match history instead.
