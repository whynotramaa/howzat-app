# Decisions

Choices made where `BRIEF.md` is silent, and questions still open.

## Decided

| Topic | Choice | Why |
|---|---|---|
| Branch | `main`, or a `feature/` branch | Owner's instruction |
| Go layout | One module for engine, server and speech | The engine is shared without version juggling |
| Generated types | tygo, pinned, run with `go run` | Generates from Go source and adds nothing to `go.mod` |
| Lint and format | Biome for `web` and `auth` | One dev tool covers both |
| Package manager | Bun for `web` and `auth` | Bun is already required by auth |
| Local ports | api 8080, auth 3001, speech 3002, Vite 5173 | Only api is public in production |
| Extra settings | `API_ADDR`, `WEB_DIR`, `AUTH_PORT`, `SPEECH_ADDR` | Optional overrides with working defaults |
| Partly configured feature | Stays off, and the missing variable names are logged | A half-set feature should not fail later at use |

| Look, layout and motion | `/design` wins over `BRIEF.md` section 23 | Owner's instruction |
| Solo matches | An adult without an academy can create, score and correct their own matches | Section 7 promises it, and section 3 describes academy roles |
| SQLite driver | `modernc.org/sqlite` | Pure Go, so the server builds without a C toolchain |
| Migrations | A small runner in `store` | Plain SQL files need no library |
| Web Push, tokens and backup encryption | Go standard library | Avoids three dependencies |
| Batch voice notes | Skip under-18s without recorded consent | Section 20 bars audio notes before consent |
| Auction undo | A `voided` event | The log is append-only |
| Grounds | Store opening hours | Fixture scheduling needs them |
| Events from an old scorer phone | Check `epoch` before `seq` | They reach review instead of a 409 |

### Where `/design` changes section 23

| Topic | `BRIEF.md` | `/design` |
|---|---|---|
| Default theme | Light for everyone | Light for coaches, scorers and admins. Dark for players and public pages |
| Fonts | DM Sans and Geist Mono | Adds Stack Sans Headline for titles and big scores, Stack Sans Notch for the wordmark |
| Big scores | Geist Mono | Stack Sans Headline. Geist Mono keeps overs, clocks, money and tables |
| Main button | `accent` | `ink`. `accent` only means selected, focused or adjustable |
| Radius | 8 px controls, 12 px panels | Pill buttons, 16 px fields and scoring keys, 20 px cards, 28 px sheets |
| Gradients | Avoid gradient backgrounds | One glow at the top of a screen, coloured by its purpose |
| Glass | Avoid | Tab bar only |
| Motion | 120 to 200 ms | Set by how often it is seen, up to 700 ms for rare moments, longer for confetti |
| Scoring screen | Undo in the bottom bar, Wicket beside 4 and 6 | Undo beside the over, Wicket full width at the bottom |

## Open

- Which always-on server will host real match days? Instabox starts with a 120-minute run limit.
