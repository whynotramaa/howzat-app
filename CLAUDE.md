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
- Avatars: Inkfolk only (ink-folk.vercel.app/docs), folk or ink style, seeded by
  person ID. Never initials. Render locally.
- No Firebase, Redis, Postgres, UI kit or LLM. Ask before adding a dependency.
- A scoring bug fix starts with a failing golden match.
- Never claim a test passed without running it.
- No em dashes in interface text.
