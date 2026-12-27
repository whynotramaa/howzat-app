-- name: DropMatchStats :many
DELETE FROM player_match_stats WHERE match_id = ? RETURNING person_id;

-- name: InsertMatchStats :exec
INSERT INTO player_match_stats (match_id, player_id, person_id, academy_id, tournament_id, team_id, sport, kind, played_at, counts, progress) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: PersonMatchStats :many
SELECT pms.*, match.title, coalesce(academy.timezone, 'UTC') AS timezone FROM player_match_stats pms JOIN match ON match.id = pms.match_id LEFT JOIN academy ON academy.id = pms.academy_id
WHERE pms.person_id = @person_id AND pms.sport = @sport AND (CAST(@academy_id AS TEXT) = '' OR pms.academy_id = @academy_id)
ORDER BY pms.played_at, pms.match_id;

-- name: DropTotals :exec
DELETE FROM player_totals WHERE person_id = ? AND sport = ?;

-- name: InsertTotals :exec
INSERT INTO player_totals (person_id, sport, scope, matches, counts, stats_version) VALUES (?, ?, ?, ?, ?, ?);

-- name: ListTotals :many
SELECT * FROM player_totals WHERE person_id = ? AND sport = ? ORDER BY scope;

-- name: DropBests :exec
DELETE FROM personal_best WHERE person_id = ? AND sport = ?;

-- name: InsertBest :exec
INSERT INTO personal_best (person_id, sport, key, value, match_id, achieved_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: ListBests :many
SELECT personal_best.*, match.title FROM personal_best JOIN match ON match.id = personal_best.match_id
WHERE person_id = @person_id AND personal_best.sport = @sport AND (CAST(@academy_id AS TEXT) = '' OR match.academy_id = @academy_id) ORDER BY key;

-- name: DropBadges :exec
DELETE FROM badge WHERE person_id = ? AND sport = ?;

-- name: InsertBadge :exec
INSERT INTO badge (person_id, sport, kind, match_id, earned_at) VALUES (?, ?, ?, ?, ?);

-- name: ListBadges :many
SELECT badge.*, match.title FROM badge JOIN match ON match.id = badge.match_id
WHERE person_id = @person_id AND badge.sport = @sport AND (CAST(@academy_id AS TEXT) = '' OR match.academy_id = @academy_id) ORDER BY earned_at DESC;

-- name: EveryMatch :many
SELECT id FROM match ORDER BY starts_at, id;

-- name: TournamentNames :many
SELECT DISTINCT tournament.id, tournament.name FROM tournament JOIN player_match_stats pms ON pms.tournament_id = tournament.id WHERE pms.person_id = ?;

-- name: DumpStats :many
SELECT CAST('match/' || match_id || '/' || player_id AS TEXT) AS key, CAST(coalesce(person_id, '') || '|' || team_id || '|' || kind || '|' || counts || '|' || progress AS TEXT) AS body FROM player_match_stats
UNION ALL SELECT CAST('total/' || person_id || '/' || sport || '/' || scope AS TEXT), CAST(matches || '|' || counts AS TEXT) FROM player_totals
UNION ALL SELECT CAST('best/' || person_id || '/' || sport || '/' || personal_best.key AS TEXT), CAST(value || '|' || match_id AS TEXT) FROM personal_best
UNION ALL SELECT CAST('badge/' || person_id || '/' || sport || '/' || kind AS TEXT), CAST(match_id AS TEXT) FROM badge
UNION ALL SELECT CAST('snapshot/' || match_id AS TEXT), CAST(seq || '|' || match_snapshot.body AS TEXT) FROM match_snapshot
UNION ALL SELECT CAST('balls/' || match_id AS TEXT), CAST(balls AS TEXT) FROM match_balls
UNION ALL SELECT CAST('standing/' || tournament_id || '/' || team_id AS TEXT), CAST(rank || '|' || standing.body AS TEXT) FROM standing;

-- name: AlignMatchStats :exec
UPDATE player_match_stats SET person_id = (SELECT mp.person_id FROM match_player mp WHERE mp.id = player_match_stats.player_id)
WHERE player_match_stats.player_id IN (SELECT mp.id FROM match_player mp WHERE mp.person_id = sqlc.arg(person_id)) OR player_match_stats.person_id = sqlc.arg(person_id);
