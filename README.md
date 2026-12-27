# Howzat

Mobile-first app for sports academies. The specification is in [BRIEF.md](BRIEF.md), and choices made along the way are in [docs/decisions.md](docs/decisions.md).

Needs Go 1.27, Bun 1.4, ffmpeg, and Chrome or Chromium for the browser tests.

```sh
make dev                      # start everything with demo data
make check                    # format, lint, types, tests with the race detector, build
make check-e2e                # drive the built app in a browser
make types                    # regenerate TypeScript types from Go
make deploy HOST=user@server  # build, upload, switch, roll back if it is not healthy
```

`make dev` prints the address and the demo sign-in. Copy `.env.example` to `.env` to change settings. Every external service is optional.

| Folder | Holds |
|---|---|
| `engine` | The rules of all four sports. Pure Go, also compiled to WebAssembly for the phone |
| `server` | The API, one package per feature, and the `howzat` operator command |
| `auth` | Sign-in |
| `speech` | Voice notes to text |
| `web` | The installable app |
| `design` | The design rules, tokens and components |
| `migrations` | The database schema |
| `e2e` | Browser tests |
| `deploy` | Scripts for running, deploying and restoring |

[docs/runbook.md](docs/runbook.md) covers operations.
