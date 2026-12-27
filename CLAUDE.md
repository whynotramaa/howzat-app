# Howzat rules

- BRIEF.md is the specification. If code and brief disagree, ask.
- Events are append-only. Never update or delete a match, auction, fee or audit event.
- Stats are rebuilt from events. Never increment a stored total.
- Sport rules live only in /engine. Never reimplement them in TypeScript.
- /engine has no clock, randomness, I/O or network.
- Every academy query filters by academy_id. Every endpoint checks permission on the server.
- No voice note reaches a player before a coach confirms it.
- Offline work is never dropped silently.
- Money is stored as whole minor units.
- Icons: Rune Icons only (runeicons.com). No other icon set, no emoji as icons.
  Never a sparkles or magic wand icon.
- Avatars: our own drawings in `design/avatars`, picked by person ID, sport and playing role.
  Inkfolk (folk style) for every sport except cricket and football. Never initials. Render locally.
- No Firebase, Redis, Postgres, UI kit or LLM. Ask before adding a dependency.
- A scoring bug fix starts with a failing golden match.
- Never claim a test passed without running it.
- No em dashes in interface text.

## Design

`/design` is the base rule for everything a user sees: `README.md`, `interaction.md`,
`tokens.json` and `components.css`.

- It wins over BRIEF.md section 23 on look, layout and motion. BRIEF.md still decides
  what the product does. Known differences are in docs/decisions.md.
- Build only from its tokens and `hz-` classes. No loose colours, sizes, shadows, radii or
  timings in app code.
- If a screen needs something it lacks, combine what exists first. If that fails, add it to
  `/design` in both themes, then use it.

## Working

- Commits are authored by whynotramaa only. No co-author lines, tool credits or session links.
- Work on `main` or a `feature/` branch.
- Push after every finished feature.
- No code comments. Names and structure carry the meaning.
