# Howzat

Mobile-first app for sports academies. The specification is in [BRIEF.md](BRIEF.md), and choices made along the way are in [docs/decisions.md](docs/decisions.md).

Needs Go 1.27, Bun 1.4 and Node 22.

```sh
make dev      # install if needed, then start api, auth, speech and web
make check    # format, lint, types, tests and build
make types    # regenerate TypeScript types from Go
```

The app opens at http://localhost:5173. Copy `.env.example` to `.env` to change settings. Every external service is optional locally.
