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
| Academy addresses | `/academies/{academy}/...` for everything an academy owns | One place checks membership and role for every route |
| Student data for staff | Stats, form and notes from that academy only | A head coach sees their own academy only |
| Seasons | Calendar years in the academy's time zone | The brief names no season dates |
| Repeating sessions | Created 8 weeks ahead, topped up twice a day | Each date can then be moved or cancelled alone |
| Attendance | Opens 2 hours before a session | Stops marks for the wrong day |
| Session reminders | 2 hours before, or 19:00 the evening before for a start before 08:00 | The brief sets only the evening rule |
| Excel library | `excelize` | Maintained, BSD licence, reads and writes |
| `BETTER_AUTH_SECRET` | Required to start | Sign-in and internal calls depend on it |
| `TRUST_PROXY` | Reads the last `X-Forwarded-For` address when `true` | Rate limits need the visitor's address behind a host's proxy |
| `OTHER_APP_URLS` | More addresses people may sign in from, such as the one an installed Android app was built with | Moving to a shorter address must not lock out phones |
| `FRONT_SECRET` | Proves a request came through our own Vercel front, whose visitor address is then used | Without it every visitor would share one rate limit, or could name any address |
| Vercel | Forwards every page and call to the one server and keeps a copy of `/assets` | Two copies of the app could be on different versions, and link previews are written by the server |
| Unknown birth date | Treated as under 18 | Private by default |
| Last ball after a match ends | The scorer can undo it. Any other change needs a coach | A mistaken final wicket is common, and section 3 keeps corrections with coaches |
| Match result notice | Sent 2 minutes after the end | Gives time to undo a wrong last entry |
| Abandoned and walkover matches | Not counted in player stats | There is no result to count |
| Guests on public pages | First name and last initial | Their age is unknown |
| Under-18s without consent on public pages | Shown as "Player 7" | Section 20 bars a public listing |
| Season in stats | The calendar year of the match, in the academy's time zone | Matches the season rule above |
| Skills and phrases | Data files in `server/internal/tags/data`, and no `skill`, `skill_phrase` or `note_tag` table | They ship with the app, and a note has one tag, kept on its own row |
| Speech model folder | `SPEECH_MODEL_DIR`, by default `DATA_DIR/models/speech`, with a `SHA256SUMS` file | Any transducer model with the brief's four files works |
| Phrase boosting | On when the folder also has `hotwords.txt` and `bpe.vocab` | The list comes from `howzat phrases`, so it follows the tag data |
| Silent clip | Marked as failed with "We couldn't hear anything". The coach can still tag it | The clip is the real note |
| Report comment by voice | Transcribed at once, audio not kept | Only the text goes in the report |
| PDF library | `codeberg.org/go-pdf/fpdf` | MIT and still maintained. DM Sans is embedded from `/design/fonts` |
| QR library | `rsc.io/qr` | BSD licence, no dependencies. The format is finished, so is the library |
| Best XI for new players | Only the 20% attendance part counts | A new player should not pass proven ones on attendance alone |
| Best XI all-rounders | Runs plus 20 for each wicket | One number is needed to rank them |
| Best XI defenders and goalkeepers | Clean sheets | They have no form number in section 14 |
| Best XI bowling options | Bowlers and all-rounders | A batter's occasional overs should not fill the quota |
| Goal progress | Counts matches after the goal was set | A goal is about what comes next |
| Report email | Says a report is ready and links to it | Children's reports stay behind sign-in |
| First fee for a student | The first due date on or after both the plan's start and the day they joined | Nobody is charged for time before they came |
| Quarterly and yearly fees | Counted from the month the plan starts | No fixed financial year is given |
| Upcoming fees | Created 31 days ahead | Families can see the next one |
| Ending a fee | Keeps what is already due and drops unpaid future dues | Section 11 is silent |
| Part paid after the due day | Shown as overdue, with the amount left | The date matters more to the reader |
| Reversed payment | The receipt stays and says it is reversed | Receipt numbers are never reused |
| Fee amounts in text | Currency code, then the amount | Clear for every currency |
| Group draw | Seeds are dealt back and forth across the groups | Keeps groups even |
| Seeds | The order teams are listed in | The organiser already knows who is strongest |
| Player strength in team making | Recent form as a rank within the same role. Fewer than 3 matches counts as unrated | Same rule as Best XI |
| Auction tiers | Tiers come up in order, shuffled inside each. Everyone else follows | Tiers have no other use in the brief |
| Captains in an auction | Already in their team and outside the auction | They run the bidding table |
| Captain's pick timer | Counts down on screen and picks nobody by itself | A missed pick is for the organiser to settle |
| Cancelled tournament match | Counts as no result | The table needs an outcome |
| Changed knockout result | The next match is made again if it has not started. A match already under way keeps its teams | Scores are never thrown away |
| Player of the tournament | Suggested from runs + 20 a wicket + 10 a catch, goals x 3 + assists x 2 + clean sheets x 2, points + rebounds + assists, or points | The brief names no formula |
| Auction screen link | Shows under-18s by first name and initial | Anyone with the link can open it |
| Events from an old scorer phone | Check `epoch` before `seq` | They reach review instead of a 409 |
| Fees while away | Dates that fall between leaving and coming back are not billed | Section 11 is silent. Nobody trained in that time |
| Fees after leaving or changing plan | Unpaid dues that no longer apply are dropped, unless their date has passed | Families should not be chased for a plan they left |
| Reminder after a postponement | Sent again for the new time | The first one named the wrong time |
| Moved more than once | Every move is announced | Only the latest time is useful |
| Matches read for form | The latest 60 for each player, and a year's worth for Best XI | Form uses at most 25, and older ones only slow the squad list |
| Archiving a batch | Ends its weekly sessions, planned sessions and unpaid future fees. Its players stay in the academy without a batch | Nobody should be reminded of, or billed for, a batch that has closed |
| Player card | Landscape, like an ID card, with a small avatar at the left and stats at the right | The numbers are the point of the card, not the drawing |
| Long team names in a match title | Shown as initials, such as MCA v SVTW. Names are written out under the crests, up to three lines. Two teams with the same initials keep their names | The title should fit on one line of a phone |
| Match lists | Upcoming soonest first, past latest first | The next match is the one people look for |

### Where `/design` changes section 23

| Topic | `BRIEF.md` | `/design` |
|---|---|---|
| Default theme | Light for everyone | Light for coaches, scorers and admins. Dark for players and public pages |
| Fonts | DM Sans and Geist Mono | Matter for everything, chosen by the owner, with fixed-width figures for scores, clocks and money |
| Light and dark | Not described | The owner asked for paper: warm white, black ink, almost no colour. Dark is a soft grey instead of black. The first screen and onboarding are always paper |
| Main button | `accent` | `ink`. `accent` only means selected, focused or adjustable |
| Radius | 8 px controls, 12 px panels | Pill buttons, 16 px fields and scoring keys, 20 px cards, 28 px sheets |
| Gradients | Avoid gradient backgrounds | One glow at the top of a screen, coloured by its purpose |
| Glass | Avoid | Tab bar only |
| Motion | 120 to 200 ms | Set by how often it is seen, up to 700 ms for rare moments, longer for confetti |
| Scoring screen | Undo in the bottom bar, Wicket beside 4 and 6 | Undo beside the over, Wicket full width at the bottom |

- **Backups:** each copy is both databases in one archive, encrypted in chunks with HPKE to `BACKUP_PUBLIC_KEY`. The server never holds the private key, so a stolen server can't read old copies. Audio and logos are uploaded once each and kept 28 days after they are removed, which matches the oldest weekly copy.
- **Account deletion:** `DELETE /me` starts the 14 days and `POST /me/keep` cancels it. Fees, attendance marks and the audit log stay under "Former player". A coach's own recordings lose their audio, and players keep the text.
- **Export:** private coach notes are not part of a person's export. The brief hides them from players everywhere else.
- **Demo academy:** one per sport for each head coach. Every match is played ball by ball or minute by minute through the engine from a fixed seed. Only a demo's event logs can be deleted, and the database enforces it.
- **Admin commands:** `howzat backup-keys`, `push-keys`, `restore` and `rebuild`, in `server/cmd/howzat`.

- **Browser tests:** Bun's own `Bun.WebView` drives the end-to-end tests, so there is no test browser library to keep up to date.
- **Sign-in service:** Better Auth is compiled into one Bun binary. A small supervisor script starts it beside the API and stops both if either ends.
- **Queries:** every SQL statement is prepared once at start. A statement that no longer matches the tables stops the server from starting.
- **Compression:** the API compresses its own answers, so it does not depend on the proxy in front.
- **Unsent work:** the first time something waits to be sent, the app asks the browser to protect its storage from being cleared.

- **Android app:** the owner asked for an installable app, which `BRIEF.md` lists as not in this build. `/android` is a small shell in plain Java with no libraries. It serves the web screens from inside the app and sends only `/api` to the server, so there is one set of screens. Phone sharing, saving, screen wake and the back button go through `web/src/lib/phone.ts`. Google sign-in and push do not work inside it: Google refuses embedded browsers, and push would need Firebase.
- **Logo:** the owner chose a round badge from drafts based on their references: a solid band, an H with a Z cut through it, and the name in lower-case Matter, black on bright green.
- **Codes, not links:** the owner does not want anyone sent out of the app to finish a step. Sign-up and password reset use a six-digit code by email. `BRIEF.md` section 7 describes links for guardians and coaches. Those still work, and each now comes with a code that can be typed in the app. A guardian's code approves the account on the player's phone, for 7 days and five tries.
- **Voice notes wait:** the owner put voice off to a later release. `VOICE_NOTES=true` brings it back. Until then there is no Record tab, no feedback section for coaches, no reminder that a player has had no feedback, and Settings lists it as coming soon. Phones show four tabs: Today, Squad, Matches and Inbox for a coach, with Academy in place of Inbox for a head coach. Players keep the notes they already have.
- **Coach and player views:** each page belongs to a side, listed in `web/src/app/sides.ts`. Ghost, own notes, own reports and own fees are for players. Squad, people, plans and report cards are for staff. Academy pages are for the head coach. Someone who is both is switched to the right side, and anyone else goes home. The server still checks every request.
- **An email that already has an account:** sign-up sends a code either way, so nobody can test which emails exist. Once the code proves the address is theirs, the app says the account is already there and takes them to sign in with it filled in.
- **Substitutes:** a change needs the player going off to be on, and a player who has been taken off stays off, except in basketball and in volleyball where the rules allow a return.
  - Cricket: one planned change a side by default, at the end of an over, at a wicket or between innings, plus any number for injury between balls. The new player can bat and bowl. An innings still ends after the usual number of wickets. An injury replacement carries on with the overs the injured player had left and takes over their place in the batting order.
  - Football keeps its limit of changes. Volleyball counts six a set, and a starter can only swap back with the same player.
- **Avatars:** masculine portraits only for now, at the owner's request.
- **Drawn avatars:** the owner replaced Inkfolk with our own caricatures of well-known players. Cricket has 20 batters, 20 bowlers, 20 all-rounders and 10 keepers. Football has 20 for each of its four roles. The person's ID picks one from their role, so it is the same on every phone. Someone with no role gets one from the whole sport. The owner chose to keep Inkfolk for basketball and volleyball. It also covers pages opened without signing in. The likenesses need the players' permission before a public launch.
- **Type sizes:** the owner found the text too large, so each size in `/design` dropped one step. Text a person types into stays at 16px so phones do not zoom.
- **Keeping a free server awake:** health calls run in the daytime only. Calling all night would make Instabox rest the server for longer.

## Open

- Which always-on server will host real match days? The first server is on Instabox's free plan, which rests for a few minutes after eight hours.

## How each screen is judged

Every page was checked as a coach and as a player against these questions. A new page has to pass them too.

| Question | What was wrong | What it is now |
|---|---|---|
| Does it say what it is for? | Titles stood alone | Each page has one line of help under a smaller title, beside the back button |
| Is anything said twice? | Today listed one player once for every alert, 60 rows in all | One row for each player with every reason, five at a time |
| Can each button be told apart? | Four matching white buttons under a voice note | One main button that names who hears it, and quiet ones for the rest |
| Does an icon need guessing? | Squad and Schedule had bare icons in the corner | Words, or an icon with its name under it |
| Does a list row say what is behind it? | Academy and Settings were lists of single words | Each row has a short line, and Academy is in four groups |
| Does an empty page give the next step? | Best XI and Report cards stopped at "none yet" | The button is there |
| Does anything cover the main button? | The bottom bar sat over Save | The bar leaves while a form is open |
| Are the numbers honest? | Compare drew a full bar against a missing number | No bar unless both have one |

No sparkles or magic wand icon is used anywhere.

Crests follow the app badge: a solid rim, an even keyline, a flat field and one bold symbol, in ten three-colour sets. A crest saved earlier keeps its shape, symbol and colours and is drawn the new way.

## Scoring pads

- The toss lives in one box. The coin slides to the winner, confetti falls, then the winner's
  badge settles on the left with the result beside it. A redo button in the same box changes it.
- When both sides share a first colour, the away side's keys use its second colour. Goal and
  point keys always carry the team name.
- Pickers keep players who can't be chosen in place, faded, with the engine's reason below.
- Substitutes sit in Scoring tools for cricket and in the bottom row for the other sports. A
  full side asks who makes way when someone is moved in from the substitutes.
- Matter turns "(3)" into a circled digit. That one ligature is removed from the web font so
  balls faced read as written.

## Icons and photos

- Icons have no card, circle or square behind them, in icon buttons, list rows and match timelines.
- Sport cards use openly licensed photos of known players and events. Credits are in Settings, About.

## Cricket keypad

- Every run from 0 to 6, each extra with its own "+ runs" key, the six usual wickets and a row for
  misfields, retiring, substitutes and rain are on the pad. Nothing needs a long press.
- A misfield is its own entry about the last ball: dropped catch, missed run out, missed stumping
  or misfield. It never changes the score.
- The rain key takes the target and overs the umpires give. The app does not work out DLS itself,
  as the brief says.
- Asking where the ball went is on by default, because the shot maps need it. The scorer can turn
  it off from the question itself.

## Charts

- What a chart says is worked out in `/engine` from the same counts as the stats. The app only draws.
- Innings stages follow the length of the match: about the first 30% and last 25% of overs, or 20%
  each for 40 overs and up.
- No chart is drawn from nothing. Each has a one-line answer above it.
- The charts are drawn in the app with the design tokens, so no chart library was added.

## Analysis

- Bowling workload is listed in the brief as not in this build. The owner approved it for 0.4.0.
  It warns about a sharp rise in balls bowled. It is a prompt for the coach, not medical advice.
- Players see their own numbers against their own past. The age group, squad table and match plan
  are for coaches only, because players never see ranks.
- Pressure compares a player with their own calm balls at the same stage of an innings. It says
  "below usual" or "above usual" only when the gap is larger than luck explains.
- Win chance is an estimate from balls, wickets and runs left. It treats both sides as equally good.
- Below the minimum number of balls, stands or sessions a chart says so and gives no verdict.
- A pitch mark is one of six lengths, one of three lines and the exact spot inside that box. A mark
  made from the keyboard has no exact spot and is drawn in the middle of its box.
- The pitch question is on by default. One switch on the scorer's phone turns it off.
- Nets are kept apart from match balls in every number and chart.
- The pitch map uses a blue to red heat scale by the owner's choice. Every box also carries its
  count, so colour is never the only way to read it.

## Commentary, sharing and the timetable

- Commentary is built from recorded facts: length, line, zone, runs and dismissal. The shot name is
  inferred, so a short ball hit to the leg side reads as a pull. Nothing typed by a person is used.
- The commentary lines are our own, written after reading how well-known commentators work: few words,
  warmth, one image at a time. No one's famous line is copied. A ball always gets the same line,
  because the choice comes from its ID, and the plain entry stays beside it in the record.
- Spoken commentary is Michael, a Kokoro 82M voice (Apache 2.0), chosen by the owner after hearing
  ten. The speech service makes each line on our own server through sherpa-onnx, so names never reach
  another company. Only the last 12 calls of a match can be asked for, each is made once and shared,
  and clips are deleted after two days. Without the voice installed, phones use their own.
- Four, six, wicket and extras each have their own colour in the over line, with the figure or letter
  still written on it.
- A share link is `/m/` and an 8-character code. Links made earlier, long or with team names, still
  open and show the same picture.
- A share link's preview picture is drawn on the server in Go from the design's own shapes and
  letters. A private or missing match shows the plain Howzat card and says nothing else.
- The timetable shows only the hours in use and folds longer gaps. Matches are drawn as two hours,
  because no end time is stored.
- The demo academy carries no strip across the top, by the owner's choice, though the brief asks for
  a mark on every screen. The academy page still names it as a demo, with reset and remove.

## Scoring screen

- The picker shows the ball or the shot line under the finger, follows a drag and enters it on
  lifting. The point a shot reached is kept with the ball as `reach_x` and `reach_y`.
- Misfield, retire, substitute and new target are in the scoring menu, so the run keys get the room.

## Voice notes

- By the owner's choice, and unlike the brief, only someone with the coach role can record, only
  about players, and only from 15 minutes before a session of that player's batch until 30 minutes
  after it. The server checks this against the time of recording, so a note made offline still
  arrives. Report comments are typed. Waiting notes can be reviewed at any time.
- The speech model is NVIDIA Parakeet TDT 0.6B v2 (CC BY 4.0), not VoxNexus. VoxNexus can only be
  downloaded after its owner's form is signed in the academy's own name. The service takes either.
- Measured on 176 generated English clips, a quarter of them with noise: 152 got the right skill and
  direction, 12 more offered it as a choice, 12 needed a tag by hand and none got a wrong skill.
  These were computer voices, not coaches at a ground.
- `e2e/voice.test.ts` runs the whole path when `SPEECH_MODEL_DIR` points at the model, and is skipped
  otherwise because the model is 660 MB. Its clip was made with the VCTK VITS voices (CC BY 4.0).
