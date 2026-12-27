CREATE TABLE match_balls (
  match_id TEXT PRIMARY KEY REFERENCES match(id),
  academy_id TEXT,
  balls TEXT NOT NULL
) WITHOUT ROWID;
CREATE INDEX match_balls_academy ON match_balls (academy_id);

CREATE TABLE nets_spell (
  id TEXT PRIMARY KEY,
  academy_id TEXT NOT NULL REFERENCES academy(id),
  person_id TEXT NOT NULL REFERENCES person(id),
  day TEXT NOT NULL,
  balls INTEGER NOT NULL CHECK (balls BETWEEN 1 AND 300),
  pitch TEXT NOT NULL DEFAULT '[]',
  recorded_by TEXT NOT NULL,
  recorded_at TEXT NOT NULL
);
CREATE INDEX nets_spell_person ON nets_spell (person_id, day);
CREATE INDEX nets_spell_academy ON nets_spell (academy_id, day);
