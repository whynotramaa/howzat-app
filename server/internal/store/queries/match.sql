-- name: InsertMatch :exec
INSERT INTO match (id, academy_id, batch_id, tournament_id, created_by, sport, kind, status, title, config, ground_id, starts_at, public_token, is_public, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetMatch :one
SELECT * FROM match WHERE id = ?;

-- name: GetMatchByToken :one
SELECT * FROM match WHERE (public_token = @token OR (old_token = @token AND old_token != '')) AND is_public = 1;

-- name: UpdateMatch :exec
UPDATE match SET title = @title, reminded_at = CASE starts_at WHEN @starts_at THEN reminded_at ELSE '' END, starts_at = @starts_at, ground_id = @ground_id, batch_id = @batch_id, config = @config, status = @status WHERE id = @id;

-- name: SetMatchKind :exec
UPDATE match SET kind = ? WHERE id = ?;

-- name: SetMatchPublic :exec
UPDATE match SET is_public = ? WHERE id = ?;

-- name: SetMatchProgress :exec
UPDATE match SET status = ?, seq = ?, winner = ?, summary = ?, finished_at = ? WHERE id = ?;

-- name: SetMatchLock :exec
UPDATE match SET epoch = ?, scorer = ?, scorer_device = ?, handover_hash = '', handover_expires = '' WHERE id = ?;

-- name: OfferHandover :exec
UPDATE match SET handover_hash = ?, handover_expires = ? WHERE id = ?;

-- name: InsertMatchLock :exec
INSERT INTO match_lock (match_id, epoch, person_id, device_id, created_at) VALUES (?, ?, ?, ?, ?) ON CONFLICT DO NOTHING;

-- name: HeldLock :one
SELECT count(*) FROM match_lock WHERE match_id = ? AND person_id = ? AND device_id = ?;

-- name: InsertMatchTeam :exec
INSERT INTO match_team (id, match_id, side, tournament_team_id, name, crest) VALUES (?, ?, ?, ?, ?, ?);

-- name: ListMatchTeams :many
SELECT * FROM match_team WHERE match_id = ? ORDER BY side;

-- name: InsertMatchPlayer :exec
INSERT INTO match_player (id, match_id, team_id, person_id, position, name, role, starting, keeper, libero) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListMatchPlayers :many
SELECT match_player.*, coalesce(person.birth_date, '') AS birth_date FROM match_player LEFT JOIN person ON person.id = match_player.person_id
WHERE match_player.match_id = ? ORDER BY match_player.team_id, match_player.position;

-- name: ClearMatchPlayers :exec
DELETE FROM match_player WHERE match_id = ?;

-- name: ClearMatchTeams :exec
DELETE FROM match_team WHERE match_id = ?;

-- name: LinkMatchPlayer :execrows
UPDATE match_player SET person_id = ?, name = ? WHERE id = ? AND match_id = ?;

-- name: PersonInMatch :one
SELECT count(*) FROM match_player WHERE match_id = ? AND person_id = ?;

-- name: MatchPeople :many
SELECT DISTINCT CAST(person_id AS TEXT) FROM match_player WHERE match_id = ? AND person_id IS NOT NULL;

-- name: ListMatchEvents :many
SELECT * FROM match_event WHERE match_id = ? ORDER BY seq;

-- name: ListEventAuthors :many
SELECT match_event.id, match_event.received_at, coalesce(person.name, '') AS name FROM match_event LEFT JOIN person ON person.id = match_event.recorded_by WHERE match_event.match_id = ?;

-- name: InsertMatchEvent :exec
INSERT INTO match_event (id, match_id, academy_id, seq, epoch, type, version, payload, occurred_at, device_id, recorded_by, received_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: InsertMatchReview :execrows
INSERT INTO match_event_review (id, match_id, academy_id, epoch, event, reason, sent_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING;

-- name: ListMatchReviews :many
SELECT match_event_review.*, person.name AS sent_by_name FROM match_event_review JOIN person ON person.id = match_event_review.sent_by
WHERE match_event_review.match_id = ? ORDER BY match_event_review.created_at, match_event_review.id;

-- name: GetMatchReview :one
SELECT * FROM match_event_review WHERE id = ? AND match_id = ?;

-- name: ResolveMatchReview :execrows
UPDATE match_event_review SET resolution = ?, resolved_by = ?, resolved_at = ? WHERE id = ? AND match_id = ? AND resolution = '';

-- name: CountMatchReviews :one
SELECT count(*) FROM match_event_review WHERE match_id = ? AND resolution = '';

-- name: PutMatchSnapshot :exec
INSERT INTO match_snapshot (match_id, seq, body, home_score, away_score, live_status) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (match_id) DO UPDATE SET seq = excluded.seq, body = excluded.body, home_score = excluded.home_score, away_score = excluded.away_score, live_status = excluded.live_status;

-- name: GetMatchSnapshot :one
SELECT * FROM match_snapshot WHERE match_id = ?;

-- name: ListAcademyMatches :many
SELECT m.id, m.academy_id, m.batch_id, m.tournament_id, m.sport, m.kind, m.status, m.title, m.starts_at, m.scorer, m.winner, m.summary,
  h.name AS home, h.crest AS home_crest, a.name AS away, a.crest AS away_crest, h.id AS home_id, a.id AS away_id,
  coalesce(s.home_score, '') AS home_score, coalesce(s.away_score, '') AS away_score,
  coalesce(s.live_status, '') AS live_status,
  CAST(coalesce((SELECT answer FROM availability v WHERE v.subject_id = m.id AND v.person_id = @person_id), '') AS TEXT) AS answer
FROM match m JOIN match_team h ON h.match_id = m.id AND h.side = 0 JOIN match_team a ON a.match_id = m.id AND a.side = 1 LEFT JOIN match_snapshot s ON s.match_id = m.id
WHERE m.id IN (SELECT m.id FROM match m
  WHERE m.academy_id = @academy_id AND (m.status IN ('draft', 'ready', 'live', 'paused')) = CAST(@open AS INTEGER)
    AND (CAST(@before AS TEXT) = '' OR (m.starts_at, m.id) < (@before, CAST(@before_id AS TEXT)))
    AND (CAST(@everything AS INTEGER) = 1 OR m.created_by = @person_id OR m.scorer = @person_id OR m.batch_id IN (sqlc.slice('batches'))
      OR EXISTS (SELECT 1 FROM match_player p WHERE p.match_id = m.id AND p.person_id = @person_id))
  ORDER BY CASE WHEN m.status IN ('draft', 'ready', 'live', 'paused') THEN m.starts_at END, m.starts_at DESC, m.id DESC LIMIT 50)
ORDER BY CASE WHEN m.status IN ('draft', 'ready', 'live', 'paused') THEN m.starts_at END, m.starts_at DESC, m.id DESC;

-- name: ListMyMatches :many
SELECT m.id, m.academy_id, m.batch_id, m.tournament_id, m.sport, m.kind, m.status, m.title, m.starts_at, m.scorer, m.winner, m.summary,
  h.name AS home, h.crest AS home_crest, a.name AS away, a.crest AS away_crest, h.id AS home_id, a.id AS away_id,
  coalesce(s.home_score, '') AS home_score, coalesce(s.away_score, '') AS away_score,
  coalesce(s.live_status, '') AS live_status,
  CAST(coalesce((SELECT answer FROM availability v WHERE v.subject_id = m.id AND v.person_id = @person_id), '') AS TEXT) AS answer
FROM match m JOIN match_team h ON h.match_id = m.id AND h.side = 0 JOIN match_team a ON a.match_id = m.id AND a.side = 1 LEFT JOIN match_snapshot s ON s.match_id = m.id
WHERE m.id IN (SELECT m.id FROM match m
  WHERE (m.status IN ('draft', 'ready', 'live', 'paused')) = CAST(@open AS INTEGER) AND (CAST(@before AS TEXT) = '' OR (m.starts_at, m.id) < (@before, CAST(@before_id AS TEXT)))
    AND (m.created_by = @person_id OR m.scorer = @person_id OR EXISTS (SELECT 1 FROM match_player p WHERE p.match_id = m.id AND p.person_id = @person_id)
      OR m.batch_id IN (SELECT bm.batch_id FROM batch_member bm WHERE bm.person_id = @person_id AND bm.left_at = ''))
  ORDER BY CASE WHEN m.status IN ('draft', 'ready', 'live', 'paused') THEN m.starts_at END, m.starts_at DESC, m.id DESC LIMIT 50)
ORDER BY CASE WHEN m.status IN ('draft', 'ready', 'live', 'paused') THEN m.starts_at END, m.starts_at DESC, m.id DESC;

-- name: MatchesToRemind :many
SELECT * FROM match WHERE academy_id IS NOT NULL AND status IN ('draft', 'ready') AND reminded_at = '' AND starts_at <= @until ORDER BY starts_at;

-- name: MarkMatchReminded :exec
UPDATE match SET reminded_at = ? WHERE id = ?;

-- name: EventOwner :one
SELECT match_id FROM match_event WHERE id = ?;
