-- name: InsertTournament :exec
INSERT INTO tournament (id, academy_id, organiser, name, sport, format, status, starts_on, ends_on, team_count, squad_size, settings, public_token, created_at)
VALUES (?, ?, ?, ?, ?, ?, 'draft', ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateTournament :exec
UPDATE tournament SET name = ?, format = ?, starts_on = ?, ends_on = ?, team_count = ?, squad_size = ?, settings = ? WHERE id = ? AND academy_id = ?;

-- name: GetTournament :one
SELECT * FROM tournament WHERE id = ? AND academy_id = ?;

-- name: TournamentOf :one
SELECT * FROM tournament WHERE id = ?;

-- name: GetTournamentByToken :one
SELECT * FROM tournament WHERE public_token = ? AND is_public = 1 AND status IN ('scheduled', 'live', 'finished');

-- name: ListTournaments :many
SELECT * FROM tournament WHERE academy_id = ? ORDER BY starts_on DESC, id DESC;

-- name: SetTournamentStatus :exec
UPDATE tournament SET status = ? WHERE id = ?;

-- name: SetTournamentPublic :exec
UPDATE tournament SET is_public = ? WHERE id = ? AND academy_id = ?;

-- name: SetBestPlayer :exec
UPDATE tournament SET best_player = ? WHERE id = ? AND academy_id = ?;

-- name: SetTurn :exec
UPDATE tournament SET picking = ?, turn_at = ? WHERE id = ? AND academy_id = ?;

-- name: DropTournament :exec
DELETE FROM tournament WHERE id = ? AND academy_id = ? AND status = 'draft';

-- name: DropTournamentTeams :exec
DELETE FROM tournament_team WHERE tournament_id = ?;

-- name: DropSquads :exec
DELETE FROM squad_member WHERE tournament_id = ?;

-- name: BusyMatches :many
SELECT m.id, m.ground_id, m.starts_at, m.tournament_id, CAST(coalesce((SELECT group_concat(mp.person_id) FROM match_player mp WHERE mp.match_id = m.id AND mp.person_id IS NOT NULL), '') AS TEXT) AS people
FROM match m WHERE m.academy_id = @academy_id AND m.tournament_id != @tournament_id AND m.status IN ('draft', 'ready', 'live', 'paused') AND m.starts_at > @since AND m.starts_at < @until;

-- name: ListTournamentTeams :many
SELECT * FROM tournament_team WHERE tournament_id = ? ORDER BY seed, id;

-- name: PutTournamentTeam :exec
INSERT INTO tournament_team (id, tournament_id, academy_id, name, crest, captain, is_guest, seed) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET name = excluded.name, crest = excluded.crest, captain = excluded.captain, is_guest = excluded.is_guest, seed = excluded.seed WHERE tournament_team.tournament_id = excluded.tournament_id;

-- name: DropTournamentTeam :exec
DELETE FROM tournament_team WHERE id = ? AND tournament_id = ?;

-- name: SetTeamGroup :exec
UPDATE tournament_team SET group_no = ? WHERE id = ? AND tournament_id = ?;

-- name: SetTeamLot :exec
UPDATE tournament_team SET lot = ? WHERE id = ? AND tournament_id = ?;

-- name: ListSquadMembers :many
SELECT squad_member.*, coalesce(person.birth_date, '') AS birth_date FROM squad_member LEFT JOIN person ON person.id = squad_member.person_id
WHERE squad_member.tournament_id = ? ORDER BY squad_member.pick, squad_member.score DESC, squad_member.name, squad_member.id;

-- name: InsertSquadMember :exec
INSERT INTO squad_member (id, tournament_id, academy_id, person_id, name, role, score, rated, team_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING;

-- name: SetSquadRole :exec
UPDATE squad_member SET role = ? WHERE id = ? AND tournament_id = ?;

-- name: PlaceSquadMember :exec
UPDATE squad_member SET team_id = ?, pick = ?, price = ? WHERE id = ? AND tournament_id = ?;

-- name: ClearSquads :exec
UPDATE squad_member SET team_id = '', pick = 0, price = 0 WHERE tournament_id = ? AND person_id IS NOT NULL;

-- name: DropSquadMember :exec
DELETE FROM squad_member WHERE id = ? AND tournament_id = ?;

-- name: InsertFixture :exec
INSERT INTO fixture (id, tournament_id, academy_id, stage, group_no, round, position, home, away, home_from, away_from, ground_id, slot, starts_at, ends_at, outcome, winner)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListFixtures :many
SELECT f.*, coalesce(ground.name, '') AS ground, coalesce(m.status, '') AS status, coalesce(m.summary, '') AS summary,
  CAST(coalesce(json_extract(s.body, '$.board.teams[0].score'), '') AS TEXT) AS home_score, CAST(coalesce(json_extract(s.body, '$.board.teams[1].score'), '') AS TEXT) AS away_score,
  CAST(coalesce(json_extract(s.body, '$.board.status'), '') AS TEXT) AS live_status, coalesce(m.public_token, '') AS match_token, CAST(coalesce(m.is_public, 0) AS INTEGER) AS match_public
FROM fixture f LEFT JOIN ground ON ground.id = f.ground_id LEFT JOIN match m ON m.id = f.match_id LEFT JOIN match_snapshot s ON s.match_id = m.id
WHERE f.tournament_id = ? ORDER BY CASE f.stage WHEN 'knockout' THEN 1 ELSE 0 END, f.round, f.position;

-- name: GetFixtureOfMatch :one
SELECT * FROM fixture WHERE match_id = ?;

-- name: MoveFixture :exec
UPDATE fixture SET ground_id = ?, slot = ?, starts_at = ?, ends_at = ? WHERE id = ? AND tournament_id = ?;

-- name: SetFixtureTeams :exec
UPDATE fixture SET home = ?, away = ?, match_id = ? WHERE id = ? AND tournament_id = ?;

-- name: SettleFixture :exec
UPDATE fixture SET outcome = ?, winner = ?, metrics = ? WHERE id = ? AND tournament_id = ?;

-- name: DropFixtures :exec
DELETE FROM fixture WHERE tournament_id = ?;

-- name: DropStandings :exec
DELETE FROM standing WHERE tournament_id = ?;

-- name: InsertStanding :exec
INSERT INTO standing (tournament_id, team_id, group_no, rank, body) VALUES (?, ?, ?, ?, ?);

-- name: ListStandings :many
SELECT * FROM standing WHERE tournament_id = ? ORDER BY group_no, rank;

-- name: TournamentLines :many
SELECT pms.person_id, pms.counts, match_player.name, coalesce(person.birth_date, '') AS birth_date, match_team.tournament_team_id AS team FROM player_match_stats pms
JOIN match_player ON match_player.id = pms.player_id JOIN match_team ON match_team.id = pms.team_id LEFT JOIN person ON person.id = pms.person_id
WHERE pms.tournament_id = ?;

-- name: GroundBookings :many
SELECT session.id, session.ground_id, session.starts_at, session.ends_at FROM session WHERE session.academy_id = @academy_id AND session.status = 'scheduled' AND session.ground_id != '' AND session.ends_at > @since AND session.starts_at < @until
UNION ALL SELECT f.id, f.ground_id, f.starts_at, f.ends_at FROM fixture f WHERE f.academy_id = @academy_id AND f.tournament_id != @tournament_id AND f.ground_id != '' AND f.ends_at > @since AND f.starts_at < @until;

-- name: DeleteMatchAvailability :exec
DELETE FROM availability WHERE subject_id = ?;

-- name: DropMatchLocks :exec
DELETE FROM match_lock WHERE match_id = ?;

-- name: DropMatchSnapshot :exec
DELETE FROM match_snapshot WHERE match_id = ?;

-- name: DropMatch :exec
DELETE FROM match WHERE id = ? AND seq = 0;

-- name: MoveMatch :exec
UPDATE match SET starts_at = ?, ground_id = ?, reminded_at = '' WHERE id = ?;

-- name: InsertAuction :exec
INSERT INTO auction (id, tournament_id, academy_id, settings, status, auctioneer, screen_token, created_at) VALUES (?, ?, ?, ?, 'draft', ?, ?, ?);

-- name: GetAuction :one
SELECT * FROM auction WHERE id = ? AND academy_id = ?;

-- name: GetAuctionByToken :one
SELECT * FROM auction WHERE screen_token = ?;

-- name: ListAuctions :many
SELECT * FROM auction WHERE tournament_id = ? ORDER BY created_at DESC, id DESC;

-- name: SetAuctionSettings :exec
UPDATE auction SET settings = ? WHERE id = ? AND academy_id = ? AND status = 'draft';

-- name: SetAuctioneer :exec
UPDATE auction SET auctioneer = ? WHERE id = ? AND academy_id = ?;

-- name: SetAuctionStatus :exec
UPDATE auction SET status = ?, lots = ? WHERE id = ? AND academy_id = ?;

-- name: ListAuctionEvents :many
SELECT * FROM auction_event WHERE auction_id = ? ORDER BY seq;

-- name: InsertAuctionEvent :exec
INSERT INTO auction_event (id, auction_id, academy_id, seq, type, payload, recorded_by, occurred_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: PutAuctionSnapshot :exec
INSERT INTO auction_snapshot (auction_id, seq, body) VALUES (?, ?, ?) ON CONFLICT (auction_id) DO UPDATE SET seq = excluded.seq, body = excluded.body;
