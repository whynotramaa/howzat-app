# Howzat: build brief for Claude Code

Howzat is a mobile-first app for sports academies. Players see how they are doing, coaches record feedback by speaking, and scores from real matches feed both. It also runs tournaments, including player auctions.

"Howzat" is a working name. Keep it in one config value, `APP_NAME`.

This is a new codebase. The older Howzat (TypeScript, cricket only) is a reference for ideas, not a source to copy from.

## 1. How to use this document

- This is the complete specification. Everything in it is in scope unless section 24 says otherwise.
- Where it gives a rule or number, follow it. Where it is silent, choose the simplest option that fits section 2 and record it in `docs/decisions.md`.
- If two parts conflict, ask. Do not pick one silently.
- Section 25 lists facts to check against current documentation before relying on them.
- Copy section 26 into `CLAUDE.md` at the repository root.

## 2. Principles

1. **The log is the truth.** Matches and auctions are lists of events. Scores, stats and standings are calculated from them and can be deleted and rebuilt.
2. **The ground has bad internet.** Scoring, attendance and voice notes work with no signal.
3. **Coaches do not type.** Any coaching action during a session takes one hand and no keyboard.
4. **Never show a number we cannot support.** With too little data, say so.
5. **Never lose input.** A rejected or late write is kept and shown to a person, not dropped.
6. **Private by default.** Many users are children.
7. **Few moving parts.** One small server, near-zero running cost.

## 3. People and access

| Role | Who | Scope |
|---|---|---|
| Player | Student, or someone playing solo | Own data |
| Coach | Teaches one or more batches | Assigned batches |
| Head coach | Runs the academy | Whole academy |
| Scorer | Anyone given scoring for a match | One match |
| Tournament organiser | Head coach, or a coach they appoint | One tournament |
| Platform admin | Us | Support tools, section 19 |
| Visitor | Anyone with a public link | Public match and tournament pages |

One account can hold several roles in several academies. The app shows an academy and role switcher only when there is more than one.

### Permissions

| Action | Player | Coach | Head coach |
|---|---|---|---|
| See own stats, notes, attendance, reports | Yes | n/a | n/a |
| See a student's stats and notes | No | Own batches | All |
| See private coach notes | No | Own batches | All |
| Record notes and attendance | No | Own batches | All |
| Create a match and assign a scorer | No | Own batches | All |
| Score a match | If assigned | If assigned | If assigned |
| Correct a finished match | No | Own batches | All |
| Publish a report card | No | Own batches | All |
| Create a tournament | No | If allowed | Yes |
| Students, batches, coaches, grounds | No | View own batches | Manage |
| Fees | Own only | No | Manage |
| Announcements | Read | Own batches | All |
| Export data | Own only | No | Yes |

The server enforces every row. Hiding a button is not access control.

## 4. Sports

| Sport | Engine | Selectable in onboarding |
|---|---|---|
| Cricket | Yes | Yes |
| Football | Yes | Yes |
| Basketball | Yes | No, shown as "Coming soon" |
| Volleyball | Yes | No, shown as "Coming soon" |

- Availability is the `ENABLED_SPORTS` config value, not a code change.
- An academy picks one sport for now. Store `sport` on the **batch** as well, so multi-sport academies need no migration.
- A solo player also picks one sport, and can add another from the profile later.

## 5. Architecture

```
 PHONE (installable web app)
 +--------------------------------------------+
 | React UI                                   |
 | rules engine (Go compiled to WebAssembly)  |
 | IndexedDB: cached data + outbox            |
 | service worker: offline shell, push        |
 +---------------------+----------------------+
                       | HTTPS, one origin
 INSTABOX VM           v
 +--------------------------------------------+
 | api (Go)                                   |
 |  static files, REST, live streams, jobs    |
 |  /api/auth/* --> auth (Bun, Better Auth)   |
 |  voice jobs  --> speech (Go, sherpa-onnx)  |
 |                                            |
 | /data/app.db   /data/auth.db               |
 | /data/audio/   /data/models/               |
 +--------------------------------------------+
        |               |              |
     Resend         Web Push      off-site backup
```

Three processes. Only `api` is public. `auth` and `speech` listen on localhost.

### Stack

| Part | Choice |
|---|---|
| Backend | Go, latest stable, standard library router |
| Database | SQLite in WAL mode, `sqlc` for typed queries, plain SQL migrations |
| Auth | Better Auth on Bun, own SQLite file |
| Speech | VoxNexus ASR English 24M, offline INT8, through sherpa-onnx |
| Frontend | Vite, React, TypeScript strict, Tailwind v4 |
| Client data | TanStack Router, TanStack Query, Dexie for IndexedDB |
| Live updates | Server-sent events |
| Email | Resend |
| Push | Web Push with our own VAPID keys, no Firebase project |
| Icons | Rune Icons (`runeicons-react`), outline style |
| Avatars | Our own drawings in `design/avatars`, by sport and role. Inkfolk (`inkfolk` npm package) for every sport except cricket and football |
| Excel, QR, PDF | Go libraries, chosen for active maintenance and a permissive licence |

Do not add Redis, Postgres, a message queue, Docker orchestration, a UI component kit or an LLM.

### One rules engine

The sport rules live once, in the Go package `engine`. The server imports it. The phone runs the same package compiled to WebAssembly. Never write a second version of the rules in TypeScript.

```go
type Sport interface {
    Init(cfg Config, lineups Lineups) (State, error)
    Validate(s State, e Event) error
    Apply(s State, e Event) (State, error)
    Result(s State) Result
    Stats(s State) []PlayerLine
}
```

The package is pure: no clock, no randomness, no database, no network. The same events always produce the same state.

Load the WebAssembly file only on scoring and live match screens, and cache it for offline use. Target under 1.5 MB compressed. If it is larger, reduce dependencies before considering TinyGo.

### Repository

```
/engine        sport rules, shared by server and phone
/engine/testdata   golden matches
/server        api: http, jobs, push, email, store
/speech        transcription service
/auth          Better Auth service
/web           React app
/web/wasm      WebAssembly wrapper around engine
/migrations    SQL
/deploy        process files, backup and restore scripts
/docs          decisions.md, runbook.md
CLAUDE.md
```

## 6. Accounts and identity

**Better Auth handles identity only:** sign-up, sign-in, sessions, email verification, password reset and account deletion hooks. Academies, roles, invites and join codes live in the Go database, because students can exist without an account and coach access depends on batches. Do not enable the organization plugin.

- Google sign-in is the main button. Email and password is second.
- No SMS. No emailed login codes.
- The JWT plugin issues short-lived tokens. Its payload contains the user ID only. Go verifies them against the JWKS endpoint, caches the keys, checks issuer and audience, and refetches on an unknown key ID.
- The browser holds the access token in memory. Sessions use secure, HTTP-only cookies.
- When a token expires offline, local work continues and the outbox drains after the next refresh.

### A person is not an account

`person` is the athlete. `user` is a login. They are linked, not merged.

- A head coach can add 60 students from Excel before any of them sign up.
- Each unclaimed student has a one-time claim code, valid for 30 days, which can be reissued.
- Claiming links the login to that person and keeps all history.
- If a player already has a solo profile, claiming offers to merge. The head coach confirms, and the merge can be undone for 30 days.
- When a student leaves, the membership ends. The player keeps personal stats, attendance, shared notes and published reports. Private coach notes stay with the academy.

## 7. Onboarding

```
 sign in
    |
 name, date of birth
    |
 pick sport
    |
 "I play"  /  "I coach"
    |              |
 role details   create academy / join as coach
    |              |
 join academy   name, city, logo, first batch
 or play solo      |
    |           invite coaches, add students
    v              v
   home          today
```

- **Cricket player:** batting hand, bowling style or none, main role, keeps wicket yes or no.
- **Football player:** strong foot, main position, second position.
- **Under 18:** guardian name and email, then consent, section 20.
- **Join:** six-character academy code or a QR. This creates a request that a coach of that batch or the head coach approves.
- **Coach invite:** a link by email or copied into any chat app. Links expire after 7 days and work once.
- Each step saves as it goes. Closing the app resumes at the same step.
- An adult solo player reaches home in under 90 seconds and can score a match straight away. An under-18 waits on a clear "Ask your guardian to approve" screen, with a resend button, until consent is recorded.
- Offer "Try a demo academy" on the head coach path, section 19.

## 8. Player features

**Home:** next session or match with "I'm in" and "I'm out", the latest coach note, the living card, and one form line such as "Last 5: 34, 12, 51*, 8, 27".

**Living card**

- Shows avatar, name, role, academy, and four headline stats for the sport.
- Updates after every official match. A changed stat shows its old and new value.
- Before 3 official matches it shows raw totals and "3 matches to unlock your card". No invented overall rating.
- Can be shared as an image created on the phone. The shared image omits date of birth, academy and surname for under-18s.

**Ghost mode:** compares progress with the player's own past.

| Sport | Compared as |
|---|---|
| Cricket | Runs by balls faced, this innings against a chosen past innings |
| Football | Goals plus assists by match number, this season against a chosen past season |
| Basketball | Points by minutes elapsed, against a chosen past match |
| Volleyball | Points won by set, against a chosen past match |

It works live when a match is being scored and afterwards from history. The default ghost is the best performance of the last 10. With no history, explain what will appear here.

**Also**

- Career, season and tournament stats, with filters
- Notes: play the clip, read the text, see the tag, mark as understood
- Goals set by a coach, with progress
- Published report cards, viewable and downloadable as PDF
- Schedule for sessions and matches
- Attendance as a monthly view and a percentage
- Personal bests, and badges earned from real events only
- Fee status

## 9. Coach features

**Today:** sessions and matches in time order, expected attendance, and anything not synced yet. This is the coach's first screen.

**Squad list:** sort by name, form, attendance or most frequent tag. Filter by batch and role.

**Player page:** stats, form, tag trend, attendance, notes, goals and reports. Compare two players of the same sport side by side.

**Attendance:** everyone starts as present. Tap once for absent, twice for late, three times to return to present. Save with one button. Editable for 7 days, after which only the head coach can change it. Attendance is a record of a session, so a session with none taken counts for nobody.

**Alerts**

| Alert | Rule |
|---|---|
| Form dip | Section 14 |
| Absence | Missed 3 sessions in a row |
| No feedback | No confirmed note in 21 days while attending |

An alert appears once, can be dismissed, and returns only if it clears and happens again.

**Private notes** are marked clearly, never reach the player's phone, and never enter a report card.

**Session plan:** a title, a list of drills with minutes, and an optional tag per drill. Plans can be copied.

**Best XI:** section 15. **Report cards:** section 16.

## 10. Voice notes

### Flow

```
 tap player (or batch) > hold, speak, release
        |
 clip saved on phone     [works offline]
        |
 upload when online
        |
 convert > transcribe > match tag
        |
 "Footwork / Needs work"
   [OK]  [change]  [private]  [delete]
        |
 confirmed > player can hear and read it
```

- Hold to talk. Slide up to lock recording for hands-free use.
- Aim for 5 to 15 seconds. Hard stop at 30 seconds, with a warning at 25.
- Prompt on screen: "Say the skill, then what to fix."
- The person is chosen by tapping, never guessed from speech.
- The coach can carry on to the next player immediately. Processing never blocks.
- Unconfirmed notes gather in a "Review" list. **Nothing reaches a player until a coach confirms it.**
- A batch note goes to every current member of that batch.
- The clip is the real note. If transcription fails, the coach picks a tag by hand and the clip still works.
- An edited transcript keeps the original beside it.

### Status

`recorded > uploaded > transcribing > needs_review > confirmed`

Failure states are `upload_failed` and `transcription_failed`. Both keep the clip and offer a retry.

### Transcription service

- Record with whatever audio format the browser supports. Convert on the server to 16 kHz mono 16-bit WAV with ffmpeg.
- Use the model's offline INT8 files: `encoder.onnx`, `decoder.onnx`, `joiner.onnx`, `tokens.txt`. Verify checksums at startup.
- One worker, one clip at a time, with a durable job in SQLite. Retry 3 times, then mark as failed.
- Reject silence before transcribing: no speech means "We couldn't hear anything", not an empty note.
- Keep the engine behind an interface, `Transcribe(ctx, wavPath) (Text, error)`, so the model can be replaced through config.
- Transcription runs on the server. Running it on the phone is not part of this build, because the browser path is unconfirmed.
- Show "Powered by VoxNexus" on the About screen. The licence requires registration before commercial use.

### Tags

A tag has two parts: a **skill** and a **direction**. Directions are `needs_work`, `improving` and `good`.

**Cricket skills**

| Group | Skills |
|---|---|
| Batting | Footwork, balance, head position, timing, shot selection, defence, playing spin, playing pace, running between wickets, backlift |
| Bowling | Line, length, pace, run-up, bowling action, follow-through, spin, variation, yorker, no-balls |
| Fielding | Catching, ground fielding, throwing, positioning, wicketkeeping |
| General | Fitness, focus, effort, communication, decision making |

**Football skills**

| Group | Skills |
|---|---|
| On the ball | First touch, passing, dribbling, shooting, crossing, heading, weak foot, ball control |
| Off the ball | Positioning, movement, pressing, marking, tackling, tracking back, spacing |
| Goalkeeping | Handling, diving, distribution, goalkeeper positioning |
| General | Fitness, speed, focus, effort, communication, decision making |

**Basketball skills:** shooting, free throws, layups, dribbling, passing, rebounding, defence, footwork, spacing, screens, fitness, focus, effort, communication, decision making.

**Volleyball skills:** serve, serve receive, setting, spiking, blocking, digging, rotation, court coverage, footwork, timing, fitness, focus, effort, communication, decision making.

Each skill has a phrase list stored as data. Example: `footwork` matches "footwork", "front foot", "back foot", "feet not moving", "planted".

### Tag matcher

1. Lowercase, remove punctuation, normalise common speech errors from a per-sport list.
2. Find skill phrases. Longer phrases beat shorter ones. Allow one-letter differences only in words of 5 letters or more.
3. Find direction from the words near the skill. Check negations and changes **before** single words.
4. Return up to 3 candidates with scores.
5. Preselect the top candidate only when it matches a full phrase, leads the second clearly, and a direction was found. Otherwise show 3 choices.

These cases must pass:

| Transcript | Result |
|---|---|
| "late on the front foot" | Footwork, needs work |
| "not late on the front foot anymore" | Footwork, improving |
| "much better with his passing" | Passing, improving |
| "passing is not good today" | Passing, needs work |
| "really good yorkers" | Yorker, good |
| "first touch is good but passing is poor" | Offer both, preselect neither |
| "come to the other side" | No tag, coach picks |

A coach correction is saved as a suggested phrase for that academy. It becomes active after the same correction happens 3 times.

## 11. Head coach features

- **Batches:** name, sport, age range, days and times, ground, coaches, capacity
- **Students:** add, edit, move batch, archive, restore
- **Excel import:** download a template, upload, preview every row, fix problems on screen, then import. Flag likely duplicates by name plus date of birth. Importing the same file twice creates nothing new. An import can be undone within 24 hours.
- **Coaches:** invite, assign batches, remove. Removal ends access at once and keeps their past notes.
- **Grounds and nets:** name, location, number of parallel slots
- **Schedule:** repeating sessions, one-off changes, holidays, cancellation with a notice to those affected
- **Announcements:** to one batch, several, or everyone, with a count of who has seen it
- **Overview:** active students, attendance this month, fees due, upcoming matches, notes per coach
- **Branding:** name, logo, one accent colour. Reject or adjust an accent that fails contrast rules.
- **Export:** students, attendance, fees and stats to Excel

### Fees

This records fees. It does not take payments.

- A fee plan has an amount, currency, cycle and due day. Assign it to a batch or student.
- Store money as whole minor units, never as a decimal number.
- Each due item is paid, part paid, due, overdue or waived. Status comes from the amounts and dates, not a stored label.
- Record a payment with date, method and reference. Corrections are reversing entries, not edits.
- Create a numbered receipt as a PDF. Numbers are never reused.
- Send reminders 3 days before, on the due day, and 7 days after. The head coach can turn these off.

## 12. Matches and scoring

### Types

| Type | Counts in stats |
|---|---|
| Official | Yes |
| Practice | Kept separately |
| Tournament | Yes, and in the tournament |

Set the type before the match starts. Changing it later needs a coach and is recorded.

### Life of a match

`draft > ready > live > (paused) > finished > confirmed`

It can also end as `abandoned`, `walkover` or `cancelled`. Finished matches can be corrected. Confirmed matches need a coach or head coach to reopen.

### Before the start

Choose format and rules, both squads, lineup, and toss or kick-off side. Guest players need only a name. A guest can later be linked to a person, which moves the stats across.

### Event envelope

```json
{
  "id": "client-made UUIDv7",
  "match_id": "...",
  "seq": 42,
  "epoch": 1,
  "type": "cricket.ball",
  "version": 1,
  "payload": {},
  "occurred_at": "2026-12-22T10:15:03Z",
  "device_id": "..."
}
```

- Events are append-only. `(match_id, seq)` and `id` are both unique.
- Sending the same `id` twice returns the first result and changes nothing.
- A wrong `seq` returns 409 with the server's current `seq`.
- The server validates every event with the engine before storing it.

### Undo and correction

- **Undo** adds `core.void`, which targets the last active event.
- **Correct** adds `core.amend`, which replaces an older event at its original position.
- State is rebuilt from the effective log. If a correction makes a later event impossible, reject it and show which event breaks.
- The history screen shows who changed what and when.

### One scorer

- A match has one scoring lock with an `epoch` number. The lock does not expire on a timer.
- **Handover:** the scorer shows a QR and the new phone scans it. The old phone must have synced first.
- **Takeover:** a coach can force it when a phone is lost. This raises `epoch`.
- Events from an older `epoch` go to a review list. They are never merged silently and never deleted.

### Offline

- Apply the event on the phone, show it, write it to the outbox, then send in order.
- Show one clear state: "All saved", "12 not synced yet", or "Needs attention".
- A phone restart mid-match loses nothing.
- Warn before signing out or clearing data with unsynced work.

### Live viewing

- Score writes use normal HTTP requests. Viewers get server-sent events.
- Each message is a full match snapshot with its `seq`. Viewers ignore anything older than what they have.
- On reconnect, send the latest snapshot first.
- Public pages need no login, use an unguessable link, load without the engine, and can be turned off.
- For under-18s, public pages show first name and last initial.

## 13. Sport rules

Every rule below is configurable per match format. The listed value is the default.

### Cricket

**Format:** overs 20, balls per over 6, players per side 11, maximum overs per bowler one fifth of the innings, wide 1 run, no-ball 1 run, free hit on.

**Events:** `toss`, `innings_start`, `ball`, `bowler_change`, `retire`, `batter_in`, `penalty_runs`, `revised_target`, `innings_end`, `super_over_start`.

**A ball records:** striker, non-striker, bowler, runs off the bat, extras by type, whether it hit the boundary, wicket details, and optional shot zone.

**Rules**

- Wides and no-balls are not legal balls and do not count towards the over.
- Strike changes on odd completed runs, then again at the end of the over. The scorer can override it.
- The bowler concedes bat runs, wides and no-balls. Byes and leg byes are not charged to the bowler.
- Dismissals: bowled, caught, lbw, run out, stumped, hit wicket, hit the ball twice, obstructing the field, timed out. Retired out counts as a dismissal. Retired hurt does not.
- The bowler gets credit for bowled, caught, lbw, stumped and hit wicket only.
- On a no-ball or a free hit, only run out, hit the ball twice and obstructing the field are allowed.
- On a wide, only run out, stumped, hit wicket and obstructing the field are allowed.
- A run out can dismiss either batter and records completed runs.
- A bowler cannot bowl consecutive overs or exceed the limit. Mid-over replacement is allowed for injury.
- An innings ends when all out, when overs are complete, when the target is reached, or on declaration if the format allows it.
- A tied knockout goes to a super over, repeated until decided.
- For rain, the scorer enters a revised target and overs by hand. Do not implement or claim DLS.

**Stats**

- Batting average = runs / dismissals. With no dismissals, show a dash.
- Strike rate = runs / balls faced x 100. Wides are not balls faced. No-balls are.
- Economy = runs conceded / overs bowled, using balls / 6 and never the "3.4" notation as a decimal.
- Also: boundary %, dot ball %, partnerships, fall of wickets, dismissal types, catches, run outs, stumpings.

### Football

**Format:** 11 a side, two 45-minute halves, 5 substitutions, no re-entry. Presets for 5, 7 and 9 a side with rolling substitutions.

**Events:** `period_start`, `period_end`, `clock_pause`, `clock_resume`, `goal`, `shot`, `save`, `corner`, `foul`, `offside`, `card`, `substitution`, `penalty_kick`, `shootout_kick`.

**Rules**

- A goal records scorer, optional assist, and kind: open play, penalty, free kick or own goal.
- An own goal counts for the other team and is never added to the player's goals.
- A second yellow becomes a red. A sent-off player cannot return or be replaced.
- The clock uses event timestamps, not a running timer, so a locked phone does not lose time.
- Stoppage time shows as 45+2.
- Knockouts can use extra time, then a shootout: best of 5, then sudden death. Shootout goals do not count in player stats.

**Stats:** appearances, starts, minutes, goals, assists, shots, shots on target, cards, clean sheets and saves. A clean sheet requires at least 60 minutes, or 2/3 of a shorter match, with no goal conceded while on the field.

### Basketball

**Format:** four 10-minute quarters, 5 on court, 5 personal fouls, team bonus from the 5th foul in a quarter, 5-minute overtime.

**Events:** `period_start`, `period_end`, `clock_pause`, `clock_resume`, `shot`, `free_throw`, `rebound`, `assist`, `steal`, `block`, `turnover`, `foul`, `timeout`, `substitution`.

**Rules:** shots are worth 2 or 3, free throws 1. An assist must link to a made shot. A fouled-out player must be replaced. A tie goes to overtime until decided.

**Stats:** points, FG%, 3P%, FT%, rebounds by type, assists, steals, blocks, turnovers, fouls, minutes.

### Volleyball

**Format:** best of 5 sets, 25 points, 15 in the deciding set, win by 2 with no cap, 6 substitutions per set.

**Events:** `set_start`, `rally`, `substitution`, `libero_swap`, `timeout`, `set_end`.

**Rules**

- Every rally gives one point.
- When the receiving team wins the rally, it rotates and serves. The app rotates automatically.
- A rally can record how it ended (ace, kill, block, opponent error) and by whom.
- The libero does not count as a substitution and cannot be recorded with a block.
- Switch sides at 8 points in the deciding set.

**Stats:** kills, attack errors, attack %, aces, serve errors, blocks, digs, points. Attack % = (kills - errors) / attempts, shown only when attempts were recorded.

## 14. Stats and form

- Stats are rebuilt from official and tournament matches. Never add to a stored total.
- After a match changes, rebuild every person, team and tournament it touches in one job.
- Keep a `stats_version`. When a formula changes, raise it and rebuild everything.

### Form dip

Measure one number per match:

| Sport | Number |
|---|---|
| Cricket batter | Runs |
| Cricket bowler | Economy, where higher is worse |
| Football | Goals plus assists, for attackers and midfielders only |
| Basketball | Points |
| Volleyball | Points won |

- Need at least 10 official matches in which the player batted, bowled or played.
- Compare the average of the last 5 with the average of all earlier matches, up to 20.
- Raise a dip when the last 5 are at least 25% worse.
- If the earlier average is 0, do not calculate it.
- Defenders and goalkeepers get no automatic dip alert. Say "Not measured for this position".
- With fewer matches, show "Not enough matches yet (6 of 10)".
- Show the coach the matches behind the alert. Never notify the player that they are in a dip.

Keep the 10, 5 and 25% values in config. They are starting guesses to tune with real coaches.

## 15. Best XI

A suggestion the coach can edit, with a reason for every pick.

1. Take available players: active, and not marked "I'm out".
2. Score each within their role, from 0 to 100: recent form 50%, season record 30%, attendance over the last 30 days 20%. Convert each part to a rank among players in that role.
3. Fill the required roles first, then the best remaining players.
4. Break ties by attendance, then by fewer recent appearances.

| Sport | Required |
|---|---|
| Cricket | 1 wicketkeeper, at least 5 bowling options, at least 5 batters including all-rounders |
| Football | 1 goalkeeper, then the chosen formation, default 4-3-3 |
| Basketball | 5 players, at least 1 guard and 1 centre or forward |
| Volleyball | 6 plus libero, at least 1 setter |

- A player with under 3 matches is marked "New" and uses attendance only.
- If a role cannot be filled, say which one and leave the slot empty.
- Reasons are plain facts: "Keeper. 42 average over the last 5."
- Pins and removals stay when the suggestion is recalculated.
- Players do not see scores, ranks or why they were left out. They see the final team once it is published.

## 16. Report cards

- The coach picks a player or whole batch and a date range.
- Pre-filled with attendance, stats against the previous period, tag trends, goals, and matches played.
- Tag trends read as facts: "Footwork: needs work 6 times in October, once in December."
- The coach rates up to 8 skills from 1 to 5, and adds an overall comment by voice or text.
- Private notes and unconfirmed notes are never included.
- Draft, then preview, then publish. A published report is a frozen copy. Later changes create a new version and keep the old one.
- Export as PDF with academy branding. Publishing notifies the player.

## 17. Tournaments

### Setup

- Name, sport, format, dates, grounds, team count, squad size, rules and points
- Formats: league, knockout, groups then knockout
- Teams inside one academy, or guest teams from outside
- States: `draft > teams > scheduled > live > finished`

### Making teams

| Method | How it works |
|---|---|
| Auction | See below |
| Captains' pick | Snake order: 1-2-3-3-2-1. Optional timer per pick |
| Auto-balance | Spread required roles first, then place players strongest to weakest into the team with the lowest total. Show the totals. Allow swaps |
| Manual | Drag, or tap to assign |

Unrated players use the middle score for auto-balance and are marked.

### Fixtures

- League uses the circle method, single or double round.
- Knockout supports any number of teams, with byes for the top seeds.
- Scheduling respects ground slots, opening hours, minimum rest between a team's matches, and no person in two matches at once.
- If it cannot fit, say which limit blocks it. Never create a clash quietly.
- Moving a match checks the same rules and notifies both teams.

### Standings

Defaults are below, and all are configurable before the first match.

| Sport | Points | Tiebreakers in order |
|---|---|---|
| Cricket | Win 2, tie or no result 1, loss 0 | Net run rate, head to head, wins |
| Football | Win 3, draw 1, loss 0 | Goal difference, goals scored, head to head |
| Basketball | Win 2, loss 1, forfeit 0 | Head to head, point difference, points scored |
| Volleyball | 3-0 or 3-1 win 3, 3-2 win 2, 2-3 loss 1, other losses 0 | Wins, set ratio, point ratio |

- Net run rate = runs scored / overs faced - runs conceded / overs bowled, across the tournament.
- A side bowled out counts as facing its full quota of overs.
- Abandoned matches with no result do not affect net run rate.
- If all tiebreakers are equal, the organiser records a draw of lots.

### Public page and awards

- Fixtures, live scores, standings, bracket, squads and top performers, with no login
- A QR poster to print
- Player of the tournament is suggested from the stats and chosen by the organiser

### Auction

- The organiser sets the purse per team, one base price, exactly 3 bid increments, minimum and maximum squad size, optional tiers, and a player list.
- **Settings lock when the auction starts.** To change them, duplicate the auction.
- One auctioneer holds control. Everyone else watches live.
- The auctioneer enters bids for teams called out in the room.
- Players come up in random order. The order is made once, stored and never recalculated.
- Events: `started`, `lot_opened`, `bid`, `sold`, `unsold`, `lot_reopened`, `paused`, `resumed`, `finished`.
- Refuse a bid if the team is full, already leads, or could not then afford its minimum squad. The most it may bid is `purse left - base price x (players still required after this one)`.
- Undo works on the latest action only.
- Unsold players return in a re-auction round.
- Finishing moves the squads into the tournament.
- Provide a big-screen view for a TV or projector: current player, price, leading team, purses left.
- An auction needs a connection. If it drops, bidding pauses and resumes from the stored log.

## 18. Notifications

### Our own engine

- Every notification is first a row in the inbox. Push and email are ways to deliver it.
- Write the notification in the same database transaction as the thing that caused it.
- A worker sends, retries with growing delays, and removes dead push subscriptions.
- A unique key per event and person prevents duplicates.

| Event | Inbox | Push | Email |
|---|---|---|---|
| Session or match reminder | Yes | Yes | No |
| Time changed or cancelled | Yes | Yes | No |
| New coach note | Yes | Yes | No |
| Join request or approval | Yes | Yes | No |
| Report card published | Yes | Yes | Yes |
| Fee due or overdue | Yes | Yes | No |
| Match result | Yes | Yes | No |
| Coach invite, guardian consent | No | No | Yes |
| Verify email, reset password | No | No | Yes |

- Users can mute each type except account security and cancellations.
- Quiet hours are 21:00 to 07:00 local time. Reminders for a session before 08:00 go out the evening before.
- Combine several notes to one player within 10 minutes.
- Ask for push permission after the user does something that benefits from it, never on first load.
- Lock-screen text for under-18s never includes the content of a note.
- On iPhone, explain that the app must be added to the Home Screen first.

### Email limits

The free Resend plan was 100 emails a day and 3,000 a month when checked. Queue by importance: account security, consent, invites, then reports. If the limit is reached, hold the rest for the next day and show that to the head coach.

### The sleeping server

Reminders are stored in the database with a due time. An external cron calls `POST /internal/tick` with a secret, every few minutes around scheduled times, to wake the server and run due jobs. The call is safe to repeat. A reminder that is late but still useful is sent. One for a session that has already started is dropped and logged.

## 19. Platform admin and demo

**Admin panel**, on a separate route, for listed accounts only:

- Academies: size, activity, storage, last sync
- Suspend or restore an academy, with a reason
- Failed jobs, with retry
- Problem reports
- View as a user, read-only, with a reason, a time limit and a log entry

**Demo academy**, created with one tap:

- 60 invented students, 3 coaches, 4 batches, a season of matches, notes, attendance, fees, one finished tournament and one ready to start
- Generated from a fixed seed by feeding real events through the engine, so every stat is honest
- Marked as demo on every screen, never sends email or push, and can be reset or deleted
- Works for cricket and football

**Problem report:** a button in settings that sends a message with app version, device and sync state. Never attach notes or audio automatically.

## 20. Privacy, safety and records

- Profiles are private. No public search for people.
- Coaches see only students in their batches. The head coach sees their own academy only.
- There is no direct messaging between users.
- **Under 18:** a guardian confirms consent through an emailed link, or the head coach records a signed paper form with its date and who recorded it. Until then the student can be on the roster for attendance, but there is no login access, public listing or audio note. Consent can be withdrawn.
- Voice clips contain coaches talking about children. Serve them only through permission-checked requests, never a public link.
- Delete audio after 180 days by default. Keep the text and tag. The academy can shorten this.
- **Export:** a person can download their data as JSON and Excel.
- **Delete account:** 14 days to change their mind, then personal data and audio are removed. Match history stays with "Former player" in place of the name, so other people's scores remain correct.
- **Audit log:** score corrections, fee changes, report publishing, role changes, consent, exports, admin access. Append-only, readable by the head coach.
- Provide privacy policy and terms pages with clear placeholders. A lawyer must review them. Do not claim legal compliance in the app.

## 21. Data model

Use UUIDv7 text IDs, UTC timestamps, and an IANA time zone on each academy. Every academy-owned table has `academy_id` and every query filters on it.

| Area | Tables |
|---|---|
| Identity | `person`, `user_link`, `guardian_consent`, `claim_code` |
| Academy | `academy`, `membership`, `batch`, `batch_member`, `batch_coach`, `ground`, `invite`, `join_request` |
| Schedule | `session_series`, `session`, `availability`, `attendance`, `session_plan`, `plan_drill` |
| Matches | `match`, `match_team`, `match_player`, `match_event`, `match_event_review`, `match_snapshot` |
| Stats | `player_match_stats`, `player_totals`, `personal_best`, `badge` |
| Notes | `voice_note`, `note_recipient`, `note_tag`, `skill`, `skill_phrase`, `phrase_suggestion` |
| Progress | `goal`, `alert`, `report_card`, `report_card_version` |
| Tournaments | `tournament`, `tournament_team`, `squad_member`, `fixture`, `standing` |
| Auction | `auction`, `auction_event`, `auction_snapshot` |
| Fees | `fee_plan`, `fee_assignment`, `fee_due`, `fee_entry`, `receipt` |
| Messages | `announcement`, `notification`, `push_subscription`, `notification_setting`, `email_queue` |
| System | `job`, `audit_log`, `problem_report`, `idempotency_key`, `import_batch` |

- `match_event`, `auction_event`, `fee_entry` and `audit_log` never receive an update or delete, except for the account deletion process.
- `match_snapshot`, `standing`, `player_match_stats` and `player_totals` can be dropped and rebuilt. Provide a command that does it and compares the result.
- Turn on foreign keys, WAL and a busy timeout. Send writes through one connection.

## 22. API

- REST with JSON under `/api/v1`. Timestamps in RFC 3339.
- Errors: `{ "error": { "code": "seq_conflict", "message": "...", "details": {} } }`
- Every create or change accepts an `Idempotency-Key` header.
- Lists use cursor pagination.
- Generate TypeScript types from the Go definitions. Do not write them by hand.

| Area | Main endpoints |
|---|---|
| Me | `GET /me`, `PATCH /me`, `POST /me/export`, `DELETE /me` |
| Academies | `/academies`, `/academies/{id}/members`, `/batches`, `/grounds`, `/join-requests`, `/invites` |
| Students | `/people`, `/people/{id}/stats`, `/people/{id}/ghost`, `/imports` |
| Schedule | `/sessions`, `/sessions/{id}/attendance`, `/sessions/{id}/availability` |
| Notes | `POST /notes`, `PUT /notes/{id}/audio`, `POST /notes/{id}/confirm`, `GET /notes/{id}/audio` |
| Matches | `/matches`, `POST /matches/{id}/events`, `/matches/{id}/lock`, `/matches/{id}/stream` |
| Tournaments | `/tournaments`, `/teams`, `/fixtures`, `/standings` |
| Auctions | `/auctions/{id}`, `POST /auctions/{id}/events`, `/auctions/{id}/stream` |
| Reports, fees | `/reports`, `/fees`, `/receipts` |
| Public | `/public/matches/{token}`, `/public/tournaments/{token}`, and their streams |
| System | `/healthz`, `/readyz`, `/internal/tick` |

`POST /matches/{id}/events` accepts up to 100 events in order. It stores all valid events up to the first bad one, then returns the last stored `seq` and the reason it stopped.

The browser's built-in `EventSource` cannot send an auth header, so private streams use `fetch` with a streamed response. Send a keep-alive comment every 20 seconds.

**Limits:** per user and per IP, stricter on sign-in, join codes, claim codes and public pages. Audio uploads up to 2 MB. Check file type by content.

## 23. Design

### Direction

It should feel like a well-kept scorebook: ink on clean paper, strong numbers, little decoration. Coaches use it outdoors in bright sun with one hand, so contrast and size come first.

- Mobile first, designed at 360 to 430 px wide. Head coach tables and the auction screen also get real desktop layouts.
- Light theme by default for daylight. Dark theme available. The big-screen auction view is always dark.
- **DM Sans** for the interface. **Geist Mono** for scores, overs, clocks and money. Self-host both.
- Use tabular figures so numbers do not jump.

| Token | Light | Use |
|---|---|---|
| `paper` | `#FFFFFF` | Background |
| `surface` | `#F3F5F7` | Panels |
| `ink` | `#14181F` | Text |
| `muted` | `#556070` | Secondary text |
| `line` | `#D5DBE2` | Dividers |
| `accent` | `#1F4FD8` | Main action |
| `live` | `#C62828` | Live match, wicket |
| `good` | `#1B7A43` | Improving, paid |
| `warn` | `#8A5A00` | Due, needs work |

- Radius: 8 px for controls, 12 px for panels. One subtle shadow, for floating layers only.
- Main tap targets are at least 48 px. Scoring buttons are at least 64 px.
- Text contrast is at least 4.5:1. Colour is never the only signal.
- Motion is 120 to 200 ms and explains a change. Respect reduced motion.

### Avoid

Gradient backgrounds, glass effects, emoji as icons, a grid of identical cards, tiny grey text, decorative charts, and a large number with nothing to compare it to.

### Navigation

| Role | Bottom tabs |
|---|---|
| Player | Home, Matches, Progress, Inbox |
| Coach | Today, Squad, Record, Matches, Inbox |
| Head coach | Today, Squad, Record, Matches, Academy |

**Record** is the central button and opens voice notes. The head coach's inbox sits in the top bar.

### Scoring screen

```
 +------------------------------+
 | Tigers 84/3   (11.2)   Saved |
 | need 62 from 52              |
 +------------------------------+
 | * Rahul 41 (30)   Dev 12 (9) |
 | Arjun  2.2-0-14-1            |
 | this over:  1  4             |
 +------------------------------+
 |   0     1     2     3        |
 |   4     6     WICKET         |
 |  Wide  No-ball  Bye  Leg bye |
 +------------------------------+
 |  Undo          More          |
 +------------------------------+
```

- Everyday events take one tap. A wicket takes at most 4.
- Undo is always visible and says what it will undo.
- Keep the screen awake while scoring. Give a short vibration on each entry where supported.

### Every screen needs

Loading, empty, offline, error, no permission, and long-name states. Empty states say what will appear and offer the action that fills it.

### Words

Plain, short and in sentence case. Say "Not synced yet", not "Sync pending". Say "Couldn't save. Your entry is still on this phone.", not "Error 500". Keep all text in one file per language, ready for translation. Ship English only.

## 24. Not in this build

Video, camera features, workload tracking, lineup simulation, fair play meter, trial days, animated replay, what-if replay, a parent app, lessons, chat, online payments, an LLM, native iOS or Android code, and on-phone transcription.

The web app will later be wrapped for the Play Store. Keep that possible: a valid manifest, installable, correct icons, and no feature that depends on a browser address bar.

## 25. Check before relying on it

Checked on 22 December 2026 unless noted. Read the current documentation first.

| Topic | What we understand |
|---|---|
| Instabox free plan | 4 vCPU, 8 GiB RAM, 20 GiB persistent disk at `/data`. Pauses after 30 idle minutes |
| Instabox run limit | Starts at 120 minutes and can grow to 480 with use. A pause at the limit starts a cooldown: 5 to 20 minutes at first, up to about 2 hours when repeated |
| Instabox wake | A request to a public port wakes a machine that paused itself. It may return 503 with `Retry-After`. During a cooldown it returns 409 |
| Better Auth JWT | Token at `/api/auth/token`, keys at `/api/auth/jwks`, EdDSA, 15 minutes by default |
| VoxNexus | Offline INT8 is about 30 MB. Commercial use needs registration and a visible credit |
| Rune Icons | `runeicons-react`, Apache 2.0 |
| Inkfolk | `inkfolk` on npm, MIT. Render locally, do not call the hosted API |

**Unknown, needs testing**

- Accuracy of the speech model on noisy grounds and sports terms
- Speed of the speech model on Instabox
- Whether sherpa-onnx phrase boosting works with this model. Use it if so
- Compressed size of the Go WebAssembly file, and its speed on a cheap Android phone
- Push delivery on phones with aggressive battery saving

**The app must handle a server that is asleep or cooling down.** The installed app opens from its cache, shows the last synced data and its time, keeps recording work, and retries using `Retry-After`. This hosting suits demos. A public launch needs an always-on server, so nothing may depend on Instabox-specific features.

## 26. Rules for CLAUDE.md

```md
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
- Avatars: our own drawings in `design/avatars`, picked by person ID, sport and playing role.
  Inkfolk (folk style) for every sport except cricket and football. Never initials. Render locally.
- No Firebase, Redis, Postgres, UI kit or LLM. Ask before adding a dependency.
- A scoring bug fix starts with a failing golden match.
- Never claim a test passed without running it.
- No em dashes in interface text.
```

## 27. Configuration

| Variable | Purpose |
|---|---|
| `APP_NAME`, `APP_URL` | Name and public address |
| `ENABLED_SPORTS` | `cricket,football` |
| `DATA_DIR` | `/data` |
| `AUTH_URL`, `SPEECH_URL` | Local service addresses |
| `BETTER_AUTH_SECRET` | Auth secret |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Google sign-in |
| `RESEND_API_KEY`, `EMAIL_FROM` | Email |
| `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY`, `VAPID_SUBJECT` | Push |
| `TICK_SECRET` | Protects `/internal/tick` |
| `BACKUP_ENDPOINT`, `BACKUP_BUCKET`, `BACKUP_ACCESS_KEY`, `BACKUP_SECRET_KEY`, `BACKUP_PUBLIC_KEY` | Encrypted off-site backup |
| `AUDIO_RETENTION_DAYS` | 180 |
| `ADMIN_USER_IDS` | Platform admins |

Commit an `.env.example`. Never commit secrets. The app starts without Google, Resend, push or backup settings, disables only those features, and says so in the admin panel.

## 28. Operations

- One command starts everything locally with demo data. One command deploys.
- Processes restart by themselves after a crash or a machine resume.
- **Backup** once a day, and after a tournament finishes: a consistent copy of both databases plus new audio, encrypted, sent to any S3-compatible storage. Keep 7 daily and 4 weekly copies.
- **Restore** is a script, and a test proves it works.
- Because the server sleeps, run any overdue backup soon after it wakes.
- Logs are structured and never contain tokens, transcripts, audio, or names of children.
- `docs/runbook.md` covers deploy, restore, rotating secrets, a full disk, and what to do before a live demo: wake the server 5 minutes ahead, check `/readyz`, open the demo academy, and keep a laptop copy running as a fallback.

## 29. Quality

### Targets

| Item | Target |
|---|---|
| Score entry visible on the phone | Under 100 ms |
| Update reaches a live viewer | Under 2 seconds with a working connection |
| Home on a mid-range Android over 4G, first visit | Under 3 seconds |
| First load, compressed JavaScript | Under 250 KB, excluding the engine |
| Rebuild a 40-over match | Under 200 ms on the server |
| Voice note to suggested tag | Under 10 seconds for a 10-second clip, server awake |

### Tests

- **Engine:** golden matches for every sport, stored as event files with expected results. Cover free hits, run outs on wides, strike after odd extras, super overs, own goals, second yellow cards, shootouts, foul-outs, deciding sets and libero swaps.
- **Engine properties:** replay gives the same state every time. Undoing the last event restores the previous state. Server and WebAssembly results are identical for every golden match.
- **Tag matcher:** every example in section 10, plus at least 100 written phrases per enabled sport.
- **Permissions:** each row of the table in section 3, including attempts to reach another academy's data.
- **Offline:** score 5 overs offline, close the app, reopen it, reconnect, and finish with the correct score and no duplicates.
- **Conflict:** force a takeover while the first phone is offline. Its events appear for review.
- **Money:** part payments, reversals, waivers and receipt numbering.
- **Tournaments:** standings and tiebreakers, 5 to 16 teams, byes, impossible schedules.
- **Auction:** purse limits, full squads, a dropped connection mid-lot, undo, re-auction.
- **Restore:** back up, wipe, restore, and compare.
- **Accessibility:** keyboard use, screen reader names, contrast, and 200% text size on main screens.

### Done means

A person can do all of this on a real Android phone:

1. Create a cricket academy, import 60 students from Excel, and set up two batches.
2. Take attendance and record five voice notes in airplane mode, reconnect, then confirm the tags.
3. Open a student's account and hear the note.
4. Score a full match, hand scoring to a second phone midway, and correct an earlier ball.
5. Watch the match live in a browser with no login.
6. See the player's card, stats and ghost comparison change afterwards.
7. Get a suggested XI with reasons, change it, and publish it.
8. Run an auction, generate fixtures, and see standings update after a match.
9. Publish a report card and download the PDF.
10. Repeat the scoring steps for a football academy.
11. Restart the server during a live match and lose nothing.

All tests pass, no type or lint errors remain, and `docs/decisions.md` lists every choice made where this brief was silent.
