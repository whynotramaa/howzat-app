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
| Look, layout and motion | The [Howzat design system](https://claude.ai/code/artifact/ff0ec4fb-adae-4ad8-aaa2-ffde9d5f3f9d) wins over `BRIEF.md` section 23 | Owner's instruction |

### Where the design system changes section 23

| Topic | `BRIEF.md` | Design system |
|---|---|---|
| Default theme | Light for everyone | Light for coaches, scorers and admins. Dark for players and public pages |
| Fonts | DM Sans and Geist Mono | Adds Stack Sans Headline for titles and big scores, Stack Sans Notch for the wordmark |
| Big scores | Geist Mono | Stack Sans Headline. Geist Mono keeps overs, clocks, money and tables |
| Main button | `accent` | `ink`. `accent` only means selected, focused or adjustable |
| Radius | 8 px controls, 12 px panels | Pill buttons, 16 px fields and scoring keys, 20 px cards, 28 px sheets |
| Gradients | Avoid gradient backgrounds | One `Sky` glow at the top of a screen, coloured by its purpose |
| Glass | Avoid | Tab bar only |
| Motion | 120 to 200 ms | Set by how often it is seen, up to 700 ms for rare moments, longer for confetti |
| Scoring screen | Undo in the bottom bar, Wicket beside 4 and 6 | Undo beside the over, Wicket full width at the bottom |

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
