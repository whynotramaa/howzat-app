# Decisions

Choices made where `BRIEF.md` is silent, and questions still open.

## Decided

| Topic | Choice | Why |
|---|---|---|
| Branch | All work goes on `main` | Owner's instruction |
| Go layout | One module for engine, server and speech | The engine is shared without version juggling |
| Generated types | tygo, pinned, run with `go run` | Generates from Go source and adds nothing to `go.mod` |
| Lint and format | Biome for `web` and `auth` | One dev tool covers both |
| Package manager | Bun for `web` and `auth` | Bun is already required by auth |
| Local ports | api 8080, auth 3001, speech 3002, Vite 5173 | Only api is public in production |
| Extra settings | `API_ADDR`, `WEB_DIR`, `AUTH_PORT`, `SPEECH_ADDR` | Optional overrides with working defaults |
| Partly configured feature | Stays off, and the missing variable names are logged | A half-set feature should not fail later at use |

## Proposed, not built yet

| Topic | Proposal |
|---|---|
| Batch voice notes | Skip under-18s without recorded consent |
| Auction undo | Add a `voided` event, because the log is append-only |
| Grounds | Store opening hours, which fixture scheduling needs |
| Events from an old scorer phone | Check `epoch` before `seq`, so they reach review instead of a 409 |
| WebAssembly delivery | Serve with Brotli. A minimal Go build with JSON is 1.21 MB gzipped and 0.90 MB with Brotli, against a 1.5 MB target |

## Open

- Can a solo player create matches? Section 3 says players cannot. Section 7 says an adult solo player can score straight away.
- Which always-on server will host real match days? Instabox starts with a 120-minute run limit.
