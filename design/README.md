Howzat is where a sports academy keeps score: of matches, of attendance, and of how each player is coming along. It should feel like a well-kept paper scorebook. Big honest numbers, very little decoration, and light only where the game is.

## Five ideas that make it Howzat

1. **The sky tells you where you are.** A glow falls from the top edge of a screen. Ember is live, green is tournaments, blue is progress, plum is awards, gold is the auction. Admin has none. See `Sky`.
2. **Marks before colours.** A four is ringed, a six is solid, a wicket is a block. The same marks run through scoring, form and history. See `EventMarks`.
3. **Ink does the work.** The main button is solid `ink`. `accent` blue only means selected, focused or adjustable.
4. **No number stands alone.** Every stat arrives with its comparison, or says how many matches are still needed.
5. **Things have weight.** Sheets follow the finger, coins roll, tickets tear, and anything can be caught mid-flight.

## Choosing a theme

- **Paper** (light) is one sheet of warm white with a faint grain and black ink. It is the default for coaches and scorers, and it is always used for the opening, the first screen, sign-in and onboarding, which stay monochrome.
- **Graphite** (dark) is a soft grey, never black, so it is easy on the eyes at night. It is the default for players, public pages, awards and the auction.
- Anyone can switch, and the choice is remembered on that phone.
- The auction board is always dark.
- The glow in either theme is only a tint. If you notice the colour before the content, it is too strong.

## Colour

- Grounds, low to high: `paper`, `surface`, `raised`, `float`. Wells use `sunken`. Move one step at a time.
- Text: `ink` first, `muted` second, `faint` for placeholders. All three reach 4.5 to 1 on every ground. Text sitting directly on a glow uses `ink` or `sky-muted`.
- `line` divides. It is too faint to outline a control, so use `line-strong` for that.
- `good`, `warn` and `live` always come with an icon or a word. On a tint, pair each with its `-soft` ground.
- `live-fill` is for live badges, wickets and destructive fills. Nothing else on a screen is solid red.
- Charts use `chart-1` to `chart-4` in that order. A team keeps its colour when others are filtered out. Chart text is `ink` or `muted`, never the series colour.
- An academy's own accent paints its header, crest, living card and PDFs. It never recolours buttons or status.

## Type

Everything is set in **Matter**. One family, so size and weight do the work.

- Figures that move or line up (scores, overs, clocks, money, tables, codes) use fixed-width digits: `hz-num`, `hz-mono` or a `type-figure` size.
- One `score-hero` per screen. Then drop at least two sizes, so the eye knows where to land.
- Tighten large sizes, leave reading sizes alone. Nothing under 13px except tab labels.
- Weights are 400, 500 and 600. Bold 700 is only for figures struck into badges and crests.

## Space and shape

- Work in fours. 16px at the screen edge, 12px between cards, 32px between sections.
- Touch: 48px at least, 64px for scoring keys, 8px between keys.
- Buttons and chips are pills. Cards are 20px, feature cards and sheets 28px. Nested corners are concentric: inner radius is outer radius minus the padding.
- Three shapes are ours. The **ticket** is for something with your name on it, the **notch** is for the one match that matters now, and the **stack** is for a folded day.

## Light and depth

- Light comes from above. Every surface has `edge` all round and `sheen` along the top.
- **As few shadows as possible.** There is one, `shadow-float`, for menus and toasts. Cards, the live pill, buttons, thumbs, the tab bar, sheets and dialogs have none: use `edge`, `line` or a change of surface.
- Only the tab bar is see-through.
- **Dashed means not settled**: a draft, a self-scored match, an entry not synced, an open place.

## Icons, crests and faces

- Rune Icons, outline, 2px. `SportIcons` fills the gaps Rune has, drawn on the same grid.
- An icon stands on its own. Never put a card, circle or square behind it. An icon button keeps a 48 px touch area that can't be seen.
- Selected icons get a light fill. The shape does not change.
- People are Inkfolk portraits seeded by person ID, masculine ones only for now. Never initials, never a photo of a child.
- Teams and academies get a crest from `CrestMaker`. The sample teams here are invented.
- No emoji anywhere.

## Logo

- **The badge** is a solid band over a ring, an H with a Z cut through its bar, and the name in the opening of the band. It holds no ball, bat or goal, so it belongs to every sport.
- The name is always lower case, drawn from Matter. Use the drawn shape and never type it.
- Three ways to set it: the badge at 96px and larger, the H beside the name for headers and PDFs (28px H, 14px name), the H alone where space is tight.
- **Clear space:** a quarter of the badge's width on every side, and more is better. On the app icon the badge is 62% of the width, centred, which leaves 19% on all four sides.
- One flat ground and one ink. `brand-mark` on `brand-ground` for the app icon, `brand-ink` on `brand-paper` for the opening. Inside the app it takes the text colour. Never outline it, tilt it or shade it.
- The gaps between the name and both rings are equal. If the name is redrawn, measure them again.
- The opening plays once each time the app starts, never on a shared link. The H settles, the band swings into place, the name follows, and it clears into the first screen in 280ms.
- The bowler is a cricket picture for posters and wins. It is never the logo, never an icon, and never on a football screen.

## Words

Short, plain, sentence case. Say what happened and what to do.

| Say | Not |
|---|---|
| Not synced yet | Sync pending |
| Couldn't save. Your entry is still on this phone. | Error 500 |
| Not enough to compare yet (6 of 10) | Insufficient data |
| Share with Rahul | Submit |
| Last 5: 46.2 runs a match | Out of form |

- Talk to the player as "you". Name the person when a coach is acting on someone.
- No exclamation marks, no blame, and no judging a player's form.

## The system is the only source

- Build every screen from these tokens and components. No loose colours, sizes, shadows, radii or timings in app code.
- When a screen needs something new, first try combining what exists. If that fails, add the component here, in both themes with all its states, then use it.
- When the app and this system disagree, one of them is a bug. Fix it the same day.

## Added for the app

Built from the same tokens, in both themes.

| Class | Use |
|---|---|
| `hz-shell`, `hz-dock`, `hz-side` | The app frame: tab bar on phones, sidebar from 1024 px |
| `hz-host`, `hz-toaster` | Top layer for sheets and dialogs, and for toasts |
| `hz-desk` | Scoring screen, one column with its own sky |
| `hz-who`, `hz-hoops`, `hz-order` | Player keys, shot keys and a numbered order in scoring |
| `hz-duo` | Two people side by side at the top of a comparison |
| `hz-squad`, `hz-token` | A team and its players, which can be dragged between teams |
| `hz-lot`, `hz-lot big` | Auction control, and the same lot on a projector |
| `hz-way`, `hz-steps`, `hz-lead` | One question at a time: a progress bar, a title, one line saying why we ask. Going on slides in from the right, going back from the left |
| `hz-start` | The first screen, black on paper |
| `hz-sports` | Sport choice: a faded black and white photo under the name. The chosen one gets its colour back and a tick |
| `hz-toss` | The toss in one box. The coin slides to the winner, then their badge settles on the left beside the result |
| `hz-ground` | A cricket ground seen from above. Longer, brighter petals mean more runs. Gold for a batter, red for a bowler being hit |
| `hz-balls` | One ball for each score, sized by how often it came, with the count right under it |
| `hz-award` | A badge. No two kinds share the same shape, metal, enamel and picture. Built in layers: a thick edge, a bevelled rim, sunk enamel, raised art and a shine |
| `hz-around`, `hz-split`, `hz-key-list` | Donuts, rings and dials beside their key |
| `hz-glow`, `hz-pt`, `hz-from`, `hz-to` | A smooth line with a fading fill, for form and rates |
| `hz-strip`, `hz-heatkey` | A pitch from the bowler's end with a heat map of where balls landed, the count in each box, and the key under it. The same pitch takes taps for new marks |
| `hz-web`, `hz-facts` | Skill web against a dashed ring, and the figures for the chosen skill |
| `hz-lanes`, `hz-lane`, `hz-ends` | A change from the usual level with the band it most likely sits in |
| `hz-duel`, `hz-beads` | One batter against one bowler, a bead for each ball |
| `hz-pairs` | Batting partners around a player. A thicker line means more runs a stand |
| `hz-load`, `hz-scale`, `hz-weeks` | Balls bowled by day and by week |
| `hz-calls`, `hz-overtold`, `hz-overline` | Ball by ball commentary, grouped by over. Each over opens with one line and a divider: number, runs, score |
| `hz-moment`, `hz-dither` | A four, six, wicket, fifty, injury, goal or card. Dotted edge, a faded wash of its colour, and the number or letter in dither at the right. Quiet balls stay plain rows |
| `hz-told` | Every entry of a match, newest first |
| `hz-burst` | Four, six, wicket or goal on the live score. Never covers the score |
| `hz-crease` | The two batters at the wicket, one under the other. The one facing is in ink, the other is muted |
| `aim`, `hz-shot` | A pitch or ground being touched: the line and spot follow the finger until it lifts |
| `hz-grid`, `hz-month`, `hz-span`, `hz-filter` | Week and month timetable, its dates and batch filter |
| `hz-butterfly` | Room to improve on the left, training on the right |
| `hz-race`, `hz-turns`, `hz-swing`, `hz-toward` | Win chance, the overs that turned it and who moved it |
| `hz-tile` | Holds the icon that starts a row or a choice. No ground of its own |
| `hz-actions` | Two or more actions on one item. They sit under its text in two equal columns, full size, and an odd last one fills its row. Never beside the text |
| `hz-lcard` | The player card: a landscape ID card, small avatar left, name, role and four stats right. Never a large avatar |
| `hz-stats`, `hz-scroll`, `hz-fold` | A grid of numbers, sideways overflow, and a section that opens |
| `hz-code`, `hz-qr`, `hz-meter` | Join codes, QR codes and the microphone level |
| `hz-count`, `hz-demo`, `hz-link`, `hz-prose` | Unread count, demo and view-as strip, text link, legal text |

## Avatars

- `avatars/cricket.py` and `avatars/football.py` describe each face. `face.py`, `hair.py`, `brush.py` and `palette.py` draw it. `art/` holds the finished pictures the app loads.
- After a change, run `bun web/scripts/faces.ts`. It needs Python 3 and Chrome.
- Big head, facing forward, soft shading, no outlines, dark blue ground. No logos, sponsors or badges.
- Add new faces at the end of a role. Adding or removing one changes who gets which face.

## Using it in code

- Load `tokens.css`, `components/bundle.css` and `components/bundle.js`, then call `Howzat.init()`.
- Style with the `hz-` classes. Add behaviour with `data-hz="name"` and settings as JSON in `data-opts`. Each preview is a working example to copy.
- Components announce changes with an `hz-change`, `hz-confirm`, `hz-open` or `hz-close` event.
- These are reference builds. In the React app, wrap the same classes and motion in components, and import icons one at a time from `runeicons-react`.
- Sample names, scores and money are invented.
