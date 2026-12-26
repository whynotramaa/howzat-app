CREATE TABLE person (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  birth_date TEXT NOT NULL DEFAULT '',
  guardian_name TEXT NOT NULL DEFAULT '',
  guardian_email TEXT NOT NULL DEFAULT '',
  merged_into TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  deleted_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE person_sport (
  person_id TEXT NOT NULL REFERENCES person(id),
  sport TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT '',
  attributes TEXT NOT NULL DEFAULT '{}',
  PRIMARY KEY (person_id, sport)
) WITHOUT ROWID;

CREATE TABLE user_link (
  user_id TEXT PRIMARY KEY,
  person_id TEXT NOT NULL UNIQUE REFERENCES person(id),
  email TEXT NOT NULL DEFAULT '',
  onboarding TEXT NOT NULL DEFAULT '{}',
  onboarded_at TEXT NOT NULL DEFAULT '',
  theme TEXT NOT NULL DEFAULT '',
  delete_after TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
) WITHOUT ROWID;

CREATE TABLE guardian_consent (
  id TEXT PRIMARY KEY,
  person_id TEXT NOT NULL REFERENCES person(id),
  academy_id TEXT NOT NULL DEFAULT '',
  method TEXT NOT NULL CHECK (method IN ('email', 'paper')),
  status TEXT NOT NULL CHECK (status IN ('pending', 'granted', 'withdrawn')),
  token_hash TEXT NOT NULL DEFAULT '',
  guardian_name TEXT NOT NULL,
  signed_on TEXT NOT NULL DEFAULT '',
  recorded_by TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  decided_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX guardian_consent_person ON guardian_consent(person_id, created_at);
CREATE INDEX guardian_consent_token ON guardian_consent(token_hash);

CREATE TABLE academy (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  city TEXT NOT NULL,
  sport TEXT NOT NULL,
  timezone TEXT NOT NULL,
  currency TEXT NOT NULL,
  join_code TEXT NOT NULL UNIQUE,
  accent TEXT NOT NULL DEFAULT '',
  crest TEXT NOT NULL DEFAULT '{}',
  logo_type TEXT NOT NULL DEFAULT '',
  audio_days INTEGER NOT NULL,
  fee_reminders INTEGER NOT NULL DEFAULT 1,
  is_demo INTEGER NOT NULL DEFAULT 0,
  suspended_at TEXT NOT NULL DEFAULT '',
  suspended_reason TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL REFERENCES person(id),
  created_at TEXT NOT NULL
);

CREATE TABLE claim_code (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  code_hash TEXT NOT NULL UNIQUE,
  expires_at TEXT NOT NULL,
  used_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE INDEX claim_code_person ON claim_code(person_id);

CREATE TABLE person_merge (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  from_person TEXT NOT NULL REFERENCES person(id),
  into_person TEXT NOT NULL REFERENCES person(id),
  status TEXT NOT NULL CHECK (status IN ('requested', 'confirmed', 'declined', 'undone')),
  moved TEXT NOT NULL DEFAULT '{}',
  created_at TEXT NOT NULL,
  decided_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE membership (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  role TEXT NOT NULL CHECK (role IN ('player', 'coach', 'head')),
  status TEXT NOT NULL CHECK (status IN ('active', 'archived', 'left')),
  runs_tournaments INTEGER NOT NULL DEFAULT 0,
  joined_at TEXT NOT NULL,
  ended_at TEXT NOT NULL DEFAULT '',
  UNIQUE (academy_id, person_id, role)
);
CREATE INDEX membership_person ON membership(person_id, status);

CREATE TABLE ground (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  name TEXT NOT NULL,
  location TEXT NOT NULL DEFAULT '',
  slots INTEGER NOT NULL DEFAULT 1 CHECK (slots > 0),
  opens TEXT NOT NULL DEFAULT '06:00',
  closes TEXT NOT NULL DEFAULT '22:00',
  archived_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX ground_academy ON ground(academy_id);

CREATE TABLE batch (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  name TEXT NOT NULL,
  sport TEXT NOT NULL,
  min_age INTEGER NOT NULL DEFAULT 0,
  max_age INTEGER NOT NULL DEFAULT 0,
  ground_id TEXT NOT NULL DEFAULT '',
  capacity INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  archived_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX batch_academy ON batch(academy_id);

CREATE TABLE batch_member (
  batch_id TEXT NOT NULL REFERENCES batch(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  academy_id TEXT NOT NULL REFERENCES academy(id),
  joined_at TEXT NOT NULL,
  left_at TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (batch_id, person_id)
) WITHOUT ROWID;
CREATE INDEX batch_member_person ON batch_member(person_id, left_at);

CREATE TABLE batch_coach (
  batch_id TEXT NOT NULL REFERENCES batch(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  academy_id TEXT NOT NULL REFERENCES academy(id),
  PRIMARY KEY (batch_id, person_id)
) WITHOUT ROWID;
CREATE INDEX batch_coach_person ON batch_coach(person_id);

CREATE TABLE invite (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  email TEXT NOT NULL DEFAULT '',
  token_hash TEXT NOT NULL UNIQUE,
  batch_ids TEXT NOT NULL DEFAULT '[]',
  created_by TEXT NOT NULL,
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  used_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX invite_academy ON invite(academy_id);

CREATE TABLE join_request (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  batch_id TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'declined')),
  created_at TEXT NOT NULL,
  decided_by TEXT NOT NULL DEFAULT '',
  decided_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX join_request_academy ON join_request(academy_id, status);
CREATE INDEX join_request_person ON join_request(person_id);

CREATE TABLE holiday (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  day TEXT NOT NULL,
  name TEXT NOT NULL,
  UNIQUE (academy_id, day)
);

CREATE TABLE session_plan (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  title TEXT NOT NULL,
  created_by TEXT NOT NULL,
  created_at TEXT NOT NULL,
  archived_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX session_plan_academy ON session_plan(academy_id);

CREATE TABLE plan_drill (
  plan_id TEXT NOT NULL REFERENCES session_plan(id),
  position INTEGER NOT NULL,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  title TEXT NOT NULL,
  minutes INTEGER NOT NULL,
  skill TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (plan_id, position)
) WITHOUT ROWID;

CREATE TABLE session_series (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  batch_id TEXT NOT NULL REFERENCES batch(id),
  ground_id TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL,
  weekday INTEGER NOT NULL CHECK (weekday BETWEEN 0 AND 6),
  start_time TEXT NOT NULL,
  end_time TEXT NOT NULL,
  starts_on TEXT NOT NULL,
  ends_on TEXT NOT NULL DEFAULT ''
);
CREATE INDEX session_series_academy ON session_series(academy_id);

CREATE TABLE session (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  batch_id TEXT NOT NULL REFERENCES batch(id),
  series_id TEXT REFERENCES session_series(id),
  series_day TEXT NOT NULL DEFAULT '',
  ground_id TEXT NOT NULL DEFAULT '',
  plan_id TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL,
  starts_at TEXT NOT NULL,
  ends_at TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'cancelled')),
  cancel_reason TEXT NOT NULL DEFAULT '',
  attendance_at TEXT NOT NULL DEFAULT '',
  reminded_at TEXT NOT NULL DEFAULT '',
  UNIQUE (series_id, series_day)
);
CREATE INDEX session_academy ON session(academy_id, starts_at);
CREATE INDEX session_batch ON session(batch_id, starts_at);

CREATE TABLE availability (
  subject_id TEXT NOT NULL,
  person_id TEXT NOT NULL REFERENCES person(id),
  academy_id TEXT NOT NULL DEFAULT '',
  answer TEXT NOT NULL CHECK (answer IN ('in', 'out')),
  updated_at TEXT NOT NULL,
  PRIMARY KEY (subject_id, person_id)
) WITHOUT ROWID;

CREATE TABLE attendance (
  session_id TEXT NOT NULL REFERENCES session(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  academy_id TEXT NOT NULL REFERENCES academy(id),
  status TEXT NOT NULL CHECK (status IN ('present', 'absent', 'late')),
  recorded_by TEXT NOT NULL,
  recorded_at TEXT NOT NULL,
  PRIMARY KEY (session_id, person_id)
) WITHOUT ROWID;
CREATE INDEX attendance_person ON attendance(person_id, academy_id);

CREATE TABLE match (
  id TEXT PRIMARY KEY,
  academy_id TEXT REFERENCES academy(id),
  batch_id TEXT NOT NULL DEFAULT '',
  tournament_id TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL REFERENCES person(id),
  sport TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('official', 'practice', 'tournament')),
  status TEXT NOT NULL CHECK (status IN ('draft', 'ready', 'live', 'paused', 'finished', 'confirmed', 'abandoned', 'walkover', 'cancelled')),
  title TEXT NOT NULL,
  config TEXT NOT NULL,
  ground_id TEXT NOT NULL DEFAULT '',
  starts_at TEXT NOT NULL,
  epoch INTEGER NOT NULL DEFAULT 1,
  scorer TEXT NOT NULL DEFAULT '',
  scorer_device TEXT NOT NULL DEFAULT '',
  handover_hash TEXT NOT NULL DEFAULT '',
  handover_expires TEXT NOT NULL DEFAULT '',
  public_token TEXT NOT NULL UNIQUE,
  is_public INTEGER NOT NULL DEFAULT 0,
  winner TEXT NOT NULL DEFAULT '',
  summary TEXT NOT NULL DEFAULT '',
  seq INTEGER NOT NULL DEFAULT 0,
  finished_at TEXT NOT NULL DEFAULT '',
  reminded_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE INDEX match_academy ON match(academy_id, starts_at);
CREATE INDEX match_tournament ON match(tournament_id);
CREATE INDEX match_creator ON match(created_by);

CREATE TABLE match_team (
  id TEXT PRIMARY KEY,
  match_id TEXT NOT NULL REFERENCES match(id),
  side INTEGER NOT NULL CHECK (side IN (0, 1)),
  tournament_team_id TEXT NOT NULL DEFAULT '',
  name TEXT NOT NULL,
  crest TEXT NOT NULL DEFAULT '{}',
  UNIQUE (match_id, side)
);

CREATE TABLE match_player (
  id TEXT PRIMARY KEY,
  match_id TEXT NOT NULL REFERENCES match(id),
  team_id TEXT NOT NULL REFERENCES match_team(id),
  person_id TEXT REFERENCES person(id),
  position INTEGER NOT NULL,
  name TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT '',
  starting INTEGER NOT NULL DEFAULT 1,
  keeper INTEGER NOT NULL DEFAULT 0,
  libero INTEGER NOT NULL DEFAULT 0,
  UNIQUE (match_id, person_id)
);
CREATE INDEX match_player_person ON match_player(person_id);

CREATE TABLE match_event (
  id TEXT PRIMARY KEY,
  match_id TEXT NOT NULL REFERENCES match(id),
  academy_id TEXT,
  seq INTEGER NOT NULL,
  epoch INTEGER NOT NULL,
  type TEXT NOT NULL,
  version INTEGER NOT NULL,
  payload TEXT NOT NULL,
  occurred_at TEXT NOT NULL,
  device_id TEXT NOT NULL,
  recorded_by TEXT NOT NULL,
  received_at TEXT NOT NULL,
  UNIQUE (match_id, seq)
);

CREATE TABLE match_lock (
  match_id TEXT NOT NULL REFERENCES match(id),
  epoch INTEGER NOT NULL,
  person_id TEXT NOT NULL REFERENCES person(id),
  device_id TEXT NOT NULL,
  created_at TEXT NOT NULL,
  PRIMARY KEY (match_id, epoch, person_id)
) WITHOUT ROWID;

CREATE TABLE match_event_review (
  id TEXT PRIMARY KEY,
  match_id TEXT NOT NULL REFERENCES match(id),
  academy_id TEXT,
  epoch INTEGER NOT NULL,
  event TEXT NOT NULL,
  reason TEXT NOT NULL,
  sent_by TEXT NOT NULL,
  created_at TEXT NOT NULL,
  resolution TEXT NOT NULL DEFAULT '',
  resolved_by TEXT NOT NULL DEFAULT '',
  resolved_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX match_event_review_match ON match_event_review(match_id);

CREATE TABLE match_snapshot (
  match_id TEXT PRIMARY KEY REFERENCES match(id),
  seq INTEGER NOT NULL,
  body TEXT NOT NULL
) WITHOUT ROWID;

CREATE TABLE player_match_stats (
  match_id TEXT NOT NULL REFERENCES match(id),
  player_id TEXT NOT NULL REFERENCES match_player(id),
  person_id TEXT REFERENCES person(id),
  academy_id TEXT,
  tournament_id TEXT NOT NULL DEFAULT '',
  team_id TEXT NOT NULL,
  sport TEXT NOT NULL,
  kind TEXT NOT NULL,
  played_at TEXT NOT NULL,
  counts TEXT NOT NULL,
  progress TEXT NOT NULL,
  PRIMARY KEY (match_id, player_id)
) WITHOUT ROWID;
CREATE INDEX player_match_stats_person ON player_match_stats(person_id, sport, played_at);
CREATE INDEX player_match_stats_tournament ON player_match_stats(tournament_id);

CREATE TABLE player_totals (
  person_id TEXT NOT NULL REFERENCES person(id),
  sport TEXT NOT NULL,
  scope TEXT NOT NULL,
  matches INTEGER NOT NULL,
  counts TEXT NOT NULL,
  stats_version INTEGER NOT NULL,
  PRIMARY KEY (person_id, sport, scope)
) WITHOUT ROWID;

CREATE TABLE personal_best (
  person_id TEXT NOT NULL REFERENCES person(id),
  sport TEXT NOT NULL,
  key TEXT NOT NULL,
  value INTEGER NOT NULL,
  match_id TEXT NOT NULL REFERENCES match(id),
  achieved_at TEXT NOT NULL,
  PRIMARY KEY (person_id, sport, key)
) WITHOUT ROWID;

CREATE TABLE badge (
  person_id TEXT NOT NULL REFERENCES person(id),
  sport TEXT NOT NULL,
  kind TEXT NOT NULL,
  match_id TEXT NOT NULL REFERENCES match(id),
  earned_at TEXT NOT NULL,
  PRIMARY KEY (person_id, sport, kind)
) WITHOUT ROWID;

CREATE TABLE skill (
  sport TEXT NOT NULL,
  key TEXT NOT NULL,
  label TEXT NOT NULL,
  area TEXT NOT NULL,
  position INTEGER NOT NULL,
  PRIMARY KEY (sport, key)
) WITHOUT ROWID;

CREATE TABLE skill_phrase (
  sport TEXT NOT NULL,
  skill TEXT NOT NULL,
  phrase TEXT NOT NULL,
  PRIMARY KEY (sport, phrase)
) WITHOUT ROWID;

CREATE TABLE phrase_suggestion (
  academy_id TEXT NOT NULL REFERENCES academy(id),
  sport TEXT NOT NULL,
  phrase TEXT NOT NULL,
  skill TEXT NOT NULL,
  hits INTEGER NOT NULL,
  PRIMARY KEY (academy_id, sport, phrase, skill)
) WITHOUT ROWID;

CREATE TABLE voice_note (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  coach_id TEXT NOT NULL REFERENCES person(id),
  batch_id TEXT NOT NULL DEFAULT '',
  sport TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('recorded', 'uploaded', 'transcribing', 'needs_review', 'confirmed', 'transcription_failed')),
  is_private INTEGER NOT NULL DEFAULT 0,
  has_audio INTEGER NOT NULL DEFAULT 0,
  audio_type TEXT NOT NULL DEFAULT '',
  duration_ms INTEGER NOT NULL DEFAULT 0,
  transcript TEXT NOT NULL DEFAULT '',
  original_transcript TEXT NOT NULL DEFAULT '',
  skill TEXT NOT NULL DEFAULT '',
  direction TEXT NOT NULL DEFAULT '' CHECK (direction IN ('', 'needs_work', 'improving', 'good')),
  candidates TEXT NOT NULL DEFAULT '[]',
  problem TEXT NOT NULL DEFAULT '',
  recorded_at TEXT NOT NULL,
  confirmed_at TEXT NOT NULL DEFAULT '',
  deleted_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX voice_note_academy ON voice_note(academy_id, status, recorded_at);

CREATE TABLE note_recipient (
  note_id TEXT NOT NULL REFERENCES voice_note(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  academy_id TEXT NOT NULL REFERENCES academy(id),
  understood_at TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (note_id, person_id)
) WITHOUT ROWID;
CREATE INDEX note_recipient_person ON note_recipient(person_id);

CREATE TABLE goal (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  title TEXT NOT NULL,
  sport TEXT NOT NULL,
  stat_key TEXT NOT NULL DEFAULT '',
  target REAL NOT NULL DEFAULT 0,
  due_on TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL,
  created_at TEXT NOT NULL,
  done_at TEXT NOT NULL DEFAULT '',
  removed_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX goal_person ON goal(person_id);

CREATE TABLE alert (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  kind TEXT NOT NULL CHECK (kind IN ('form_dip', 'absence', 'no_feedback')),
  detail TEXT NOT NULL,
  raised_at TEXT NOT NULL,
  dismissed_at TEXT NOT NULL DEFAULT '',
  cleared_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX alert_academy ON alert(academy_id, cleared_at);
CREATE UNIQUE INDEX alert_open ON alert(academy_id, person_id, kind) WHERE cleared_at = '';

CREATE TABLE selection (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  title TEXT NOT NULL,
  sport TEXT NOT NULL,
  match_id TEXT NOT NULL DEFAULT '',
  batch_ids TEXT NOT NULL,
  picks TEXT NOT NULL,
  created_by TEXT NOT NULL,
  created_at TEXT NOT NULL,
  published_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX selection_academy ON selection(academy_id);

CREATE TABLE report_card (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  sport TEXT NOT NULL,
  from_day TEXT NOT NULL,
  to_day TEXT NOT NULL,
  ratings TEXT NOT NULL DEFAULT '[]',
  comment TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL,
  created_at TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX report_card_person ON report_card(person_id);
CREATE INDEX report_card_academy ON report_card(academy_id);

CREATE TABLE report_card_version (
  report_id TEXT NOT NULL REFERENCES report_card(id),
  version INTEGER NOT NULL,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  content TEXT NOT NULL,
  published_by TEXT NOT NULL,
  published_at TEXT NOT NULL,
  PRIMARY KEY (report_id, version)
) WITHOUT ROWID;

CREATE TABLE tournament (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  organiser TEXT NOT NULL REFERENCES person(id),
  name TEXT NOT NULL,
  sport TEXT NOT NULL,
  format TEXT NOT NULL CHECK (format IN ('league', 'knockout', 'groups')),
  status TEXT NOT NULL CHECK (status IN ('draft', 'teams', 'scheduled', 'live', 'finished')),
  starts_on TEXT NOT NULL,
  ends_on TEXT NOT NULL,
  team_count INTEGER NOT NULL,
  squad_size INTEGER NOT NULL,
  settings TEXT NOT NULL,
  public_token TEXT NOT NULL UNIQUE,
  is_public INTEGER NOT NULL DEFAULT 1,
  best_player TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE INDEX tournament_academy ON tournament(academy_id);

CREATE TABLE tournament_team (
  id TEXT PRIMARY KEY,
  tournament_id TEXT NOT NULL REFERENCES tournament(id),
  academy_id TEXT NOT NULL REFERENCES academy(id),
  name TEXT NOT NULL,
  crest TEXT NOT NULL DEFAULT '{}',
  captain TEXT NOT NULL DEFAULT '',
  is_guest INTEGER NOT NULL DEFAULT 0,
  seed INTEGER NOT NULL,
  group_no INTEGER NOT NULL DEFAULT 0,
  lot INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX tournament_team_tournament ON tournament_team(tournament_id);

CREATE TABLE squad_member (
  id TEXT PRIMARY KEY,
  tournament_id TEXT NOT NULL REFERENCES tournament(id),
  academy_id TEXT NOT NULL REFERENCES academy(id),
  person_id TEXT REFERENCES person(id),
  name TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT '',
  score INTEGER NOT NULL DEFAULT 50,
  rated INTEGER NOT NULL DEFAULT 0,
  tier TEXT NOT NULL DEFAULT '',
  team_id TEXT NOT NULL DEFAULT '',
  pick INTEGER NOT NULL DEFAULT 0,
  price INTEGER NOT NULL DEFAULT 0,
  UNIQUE (tournament_id, person_id)
);
CREATE INDEX squad_member_team ON squad_member(team_id);

CREATE TABLE fixture (
  id TEXT PRIMARY KEY,
  tournament_id TEXT NOT NULL REFERENCES tournament(id),
  academy_id TEXT NOT NULL REFERENCES academy(id),
  stage TEXT NOT NULL CHECK (stage IN ('league', 'group', 'knockout')),
  group_no INTEGER NOT NULL DEFAULT 0,
  round INTEGER NOT NULL,
  position INTEGER NOT NULL,
  home TEXT NOT NULL DEFAULT '',
  away TEXT NOT NULL DEFAULT '',
  home_from TEXT NOT NULL DEFAULT '',
  away_from TEXT NOT NULL DEFAULT '',
  ground_id TEXT NOT NULL DEFAULT '',
  slot INTEGER NOT NULL DEFAULT 0,
  starts_at TEXT NOT NULL DEFAULT '',
  ends_at TEXT NOT NULL DEFAULT '',
  match_id TEXT NOT NULL DEFAULT '',
  outcome TEXT NOT NULL DEFAULT '' CHECK (outcome IN ('', 'bye', 'played', 'walkover', 'abandoned')),
  winner TEXT NOT NULL DEFAULT '',
  metrics TEXT NOT NULL DEFAULT '{}',
  UNIQUE (tournament_id, stage, round, position)
);
CREATE INDEX fixture_match ON fixture(match_id);

CREATE TABLE standing (
  tournament_id TEXT NOT NULL REFERENCES tournament(id),
  team_id TEXT NOT NULL REFERENCES tournament_team(id),
  group_no INTEGER NOT NULL,
  rank INTEGER NOT NULL,
  body TEXT NOT NULL,
  PRIMARY KEY (tournament_id, team_id)
) WITHOUT ROWID;

CREATE TABLE auction (
  id TEXT PRIMARY KEY,
  tournament_id TEXT NOT NULL REFERENCES tournament(id),
  academy_id TEXT NOT NULL REFERENCES academy(id),
  settings TEXT NOT NULL,
  lots TEXT NOT NULL DEFAULT '[]',
  status TEXT NOT NULL CHECK (status IN ('draft', 'live', 'paused', 'finished')),
  auctioneer TEXT NOT NULL,
  screen_token TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL
);
CREATE INDEX auction_tournament ON auction(tournament_id);

CREATE TABLE auction_event (
  id TEXT PRIMARY KEY,
  auction_id TEXT NOT NULL REFERENCES auction(id),
  academy_id TEXT NOT NULL REFERENCES academy(id),
  seq INTEGER NOT NULL,
  type TEXT NOT NULL,
  payload TEXT NOT NULL,
  recorded_by TEXT NOT NULL,
  occurred_at TEXT NOT NULL,
  UNIQUE (auction_id, seq)
);

CREATE TABLE auction_snapshot (
  auction_id TEXT PRIMARY KEY REFERENCES auction(id),
  seq INTEGER NOT NULL,
  body TEXT NOT NULL
) WITHOUT ROWID;

CREATE TABLE fee_plan (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  name TEXT NOT NULL,
  amount INTEGER NOT NULL CHECK (amount > 0),
  currency TEXT NOT NULL,
  cycle TEXT NOT NULL CHECK (cycle IN ('monthly', 'quarterly', 'yearly', 'once')),
  due_day INTEGER NOT NULL CHECK (due_day BETWEEN 1 AND 28),
  created_at TEXT NOT NULL,
  archived_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX fee_plan_academy ON fee_plan(academy_id);

CREATE TABLE fee_assignment (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  plan_id TEXT NOT NULL REFERENCES fee_plan(id),
  batch_id TEXT NOT NULL DEFAULT '',
  person_id TEXT NOT NULL DEFAULT '',
  starts_on TEXT NOT NULL,
  ends_on TEXT NOT NULL DEFAULT '',
  UNIQUE (plan_id, batch_id, person_id)
);

CREATE TABLE fee_due (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  plan_id TEXT NOT NULL REFERENCES fee_plan(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  period TEXT NOT NULL,
  label TEXT NOT NULL,
  amount INTEGER NOT NULL,
  currency TEXT NOT NULL,
  due_on TEXT NOT NULL,
  UNIQUE (plan_id, person_id, period)
);
CREATE INDEX fee_due_academy ON fee_due(academy_id, due_on);
CREATE INDEX fee_due_person ON fee_due(person_id);

CREATE TABLE fee_entry (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  due_id TEXT NOT NULL REFERENCES fee_due(id),
  kind TEXT NOT NULL CHECK (kind IN ('payment', 'waiver', 'reversal')),
  amount INTEGER NOT NULL CHECK (amount > 0),
  paid_on TEXT NOT NULL,
  method TEXT NOT NULL DEFAULT '',
  reference TEXT NOT NULL DEFAULT '',
  reverses TEXT UNIQUE REFERENCES fee_entry(id),
  recorded_by TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX fee_entry_due ON fee_entry(due_id);

CREATE TABLE receipt (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  number INTEGER NOT NULL,
  entry_id TEXT NOT NULL UNIQUE REFERENCES fee_entry(id),
  created_at TEXT NOT NULL,
  UNIQUE (academy_id, number)
);

CREATE TABLE announcement (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  title TEXT NOT NULL,
  body TEXT NOT NULL,
  batch_ids TEXT NOT NULL,
  created_by TEXT NOT NULL REFERENCES person(id),
  created_at TEXT NOT NULL
);
CREATE INDEX announcement_academy ON announcement(academy_id, created_at);

CREATE TABLE announcement_recipient (
  announcement_id TEXT NOT NULL REFERENCES announcement(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  seen_at TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (announcement_id, person_id)
) WITHOUT ROWID;
CREATE INDEX announcement_recipient_person ON announcement_recipient(person_id);

CREATE TABLE notification (
  id TEXT PRIMARY KEY,
  person_id TEXT NOT NULL REFERENCES person(id),
  academy_id TEXT NOT NULL DEFAULT '',
  kind TEXT NOT NULL,
  title TEXT NOT NULL,
  body TEXT NOT NULL,
  link TEXT NOT NULL,
  dedupe TEXT NOT NULL,
  created_at TEXT NOT NULL,
  read_at TEXT NOT NULL DEFAULT '',
  UNIQUE (person_id, dedupe)
);
CREATE INDEX notification_person ON notification(person_id, created_at);

CREATE TABLE push_subscription (
  endpoint TEXT PRIMARY KEY,
  person_id TEXT NOT NULL REFERENCES person(id),
  p256dh TEXT NOT NULL,
  auth TEXT NOT NULL,
  created_at TEXT NOT NULL
) WITHOUT ROWID;
CREATE INDEX push_subscription_person ON push_subscription(person_id);

CREATE TABLE notification_setting (
  person_id TEXT NOT NULL REFERENCES person(id),
  kind TEXT NOT NULL,
  PRIMARY KEY (person_id, kind)
) WITHOUT ROWID;

CREATE TABLE email_queue (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL DEFAULT '',
  priority INTEGER NOT NULL,
  recipient TEXT NOT NULL,
  subject TEXT NOT NULL,
  body TEXT NOT NULL,
  link TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'sent', 'failed')),
  attempts INTEGER NOT NULL DEFAULT 0,
  due_at TEXT NOT NULL,
  sent_at TEXT NOT NULL DEFAULT '',
  problem TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE INDEX email_queue_due ON email_queue(status, due_at);

CREATE TABLE job (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  dedupe TEXT NOT NULL UNIQUE,
  payload TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'failed')),
  attempts INTEGER NOT NULL DEFAULT 0,
  due_at TEXT NOT NULL,
  problem TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE INDEX job_due ON job(status, due_at);

CREATE TABLE audit_log (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL DEFAULT '',
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  subject TEXT NOT NULL,
  detail TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX audit_log_academy ON audit_log(academy_id, id);

CREATE TABLE problem_report (
  id TEXT PRIMARY KEY,
  person_id TEXT NOT NULL REFERENCES person(id),
  message TEXT NOT NULL,
  app_version TEXT NOT NULL,
  device TEXT NOT NULL,
  sync_state TEXT NOT NULL,
  created_at TEXT NOT NULL,
  closed_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE idempotency_key (
  key TEXT NOT NULL,
  user_id TEXT NOT NULL,
  request_hash TEXT NOT NULL,
  status INTEGER NOT NULL,
  body BLOB NOT NULL,
  created_at TEXT NOT NULL,
  PRIMARY KEY (user_id, key)
) WITHOUT ROWID;

CREATE TABLE import_batch (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  people TEXT NOT NULL,
  created_by TEXT NOT NULL,
  created_at TEXT NOT NULL,
  undone_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX import_batch_academy ON import_batch(academy_id);

CREATE TABLE support_view (
  id TEXT PRIMARY KEY,
  admin_user TEXT NOT NULL,
  person_id TEXT NOT NULL REFERENCES person(id),
  reason TEXT NOT NULL,
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL
);

CREATE TRIGGER match_event_no_update BEFORE UPDATE ON match_event
BEGIN SELECT RAISE(ABORT, 'match events are append-only'); END;
CREATE TRIGGER match_event_no_delete BEFORE DELETE ON match_event
WHEN NOT EXISTS (SELECT 1 FROM academy WHERE id = OLD.academy_id AND is_demo = 1)
BEGIN SELECT RAISE(ABORT, 'match events are append-only'); END;
CREATE TRIGGER auction_event_no_update BEFORE UPDATE ON auction_event
BEGIN SELECT RAISE(ABORT, 'auction events are append-only'); END;
CREATE TRIGGER auction_event_no_delete BEFORE DELETE ON auction_event
WHEN NOT EXISTS (SELECT 1 FROM academy WHERE id = OLD.academy_id AND is_demo = 1)
BEGIN SELECT RAISE(ABORT, 'auction events are append-only'); END;
CREATE TRIGGER fee_entry_no_update BEFORE UPDATE ON fee_entry
BEGIN SELECT RAISE(ABORT, 'fee entries are append-only'); END;
CREATE TRIGGER fee_entry_no_delete BEFORE DELETE ON fee_entry
WHEN NOT EXISTS (SELECT 1 FROM academy WHERE id = OLD.academy_id AND is_demo = 1)
BEGIN SELECT RAISE(ABORT, 'fee entries are append-only'); END;
CREATE TRIGGER audit_log_no_update BEFORE UPDATE ON audit_log
BEGIN SELECT RAISE(ABORT, 'the audit log is append-only'); END;
CREATE TRIGGER audit_log_no_delete BEFORE DELETE ON audit_log
WHEN NOT EXISTS (SELECT 1 FROM academy WHERE id = OLD.academy_id AND is_demo = 1)
BEGIN SELECT RAISE(ABORT, 'the audit log is append-only'); END;

CREATE TABLE system_state (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
) WITHOUT ROWID;
