ALTER TABLE match_snapshot ADD COLUMN home_score TEXT NOT NULL DEFAULT '';
ALTER TABLE match_snapshot ADD COLUMN away_score TEXT NOT NULL DEFAULT '';
ALTER TABLE match_snapshot ADD COLUMN live_status TEXT NOT NULL DEFAULT '';
UPDATE match_snapshot SET home_score = coalesce(json_extract(body, '$.board.teams[0].score'), ''),
  away_score = coalesce(json_extract(body, '$.board.teams[1].score'), ''), live_status = coalesce(json_extract(body, '$.board.status'), '');
