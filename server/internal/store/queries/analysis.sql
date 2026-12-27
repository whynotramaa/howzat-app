-- name: PutMatchBalls :exec
INSERT INTO match_balls (match_id, academy_id, balls) VALUES (?, ?, ?);

-- name: DropMatchBalls :exec
DELETE FROM match_balls WHERE match_id = ?;

-- name: PersonBalls :many
SELECT match_balls.match_id, match.starts_at, match_balls.balls FROM match_player JOIN match_balls ON match_balls.match_id = match_player.match_id JOIN match ON match.id = match_player.match_id
WHERE match_player.person_id = @person_id AND match.kind != 'practice' AND (CAST(@academy_id AS TEXT) = '' OR match.academy_id = @academy_id)
ORDER BY match.starts_at DESC, match.id DESC LIMIT @most;

-- name: AcademyBalls :many
SELECT match_balls.match_id, match.starts_at, match_balls.balls FROM match_balls JOIN match ON match.id = match_balls.match_id
WHERE match_balls.academy_id = @academy_id AND match.kind != 'practice' AND match.starts_at < @before AND (CAST(@batch_id AS TEXT) = '' OR match.batch_id = @batch_id)
ORDER BY match.starts_at DESC, match.id DESC LIMIT @most;

-- name: PlayersIn :many
SELECT id, person_id, name FROM match_player WHERE match_id IN (SELECT value FROM json_each(CAST(@matches AS TEXT)));

-- name: BowledDays :many
SELECT person_id, starts_at, CAST(json_extract(counts, '$.balls_bowled') + coalesce(json_extract(counts, '$.wides'), 0) + coalesce(json_extract(counts, '$.no_balls'), 0) AS INTEGER) AS balls FROM (
  SELECT pms.person_id, pms.played_at AS starts_at, pms.counts FROM player_match_stats pms
  WHERE pms.person_id IN (SELECT value FROM json_each(CAST(@people AS TEXT))) AND pms.sport = 'cricket' AND pms.played_at >= @since AND (CAST(@academy_id AS TEXT) = '' OR pms.academy_id = @academy_id)
) WHERE json_extract(counts, '$.balls_bowled') > 0;

-- name: NetsOf :many
SELECT nets_spell.* FROM nets_spell
WHERE person_id IN (SELECT value FROM json_each(CAST(@people AS TEXT))) AND day >= @since AND (CAST(@academy_id AS TEXT) = '' OR academy_id = @academy_id) ORDER BY day DESC, id DESC;

-- name: InsertNets :exec
INSERT INTO nets_spell (id, academy_id, person_id, day, balls, pitch, recorded_by, recorded_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetNets :one
SELECT * FROM nets_spell WHERE id = ? AND academy_id = ?;

-- name: DeleteNets :exec
DELETE FROM nets_spell WHERE id = ? AND academy_id = ?;

-- name: TrainedMinutes :many
SELECT plan_drill.skill, CAST(sum(plan_drill.minutes) AS INTEGER) AS minutes, count(DISTINCT session.id) AS sessions
FROM attendance JOIN session ON session.id = attendance.session_id JOIN plan_drill ON plan_drill.plan_id = session.plan_id
WHERE attendance.person_id = @person_id AND attendance.status != 'absent' AND session.status = 'scheduled' AND session.starts_at >= @since AND plan_drill.skill != ''
  AND (CAST(@academy_id AS TEXT) = '' OR session.academy_id = @academy_id)
GROUP BY plan_drill.skill;

-- name: SquadCounts :many
SELECT person.id, person.name, person.birth_date, CAST(coalesce(t.counts, '{}') AS TEXT) AS counts,
  CAST(coalesce((SELECT group_concat(bm.batch_id) FROM batch_member bm WHERE bm.person_id = person.id AND bm.academy_id = membership.academy_id AND bm.left_at = ''), '') AS TEXT) AS batch_ids
FROM membership JOIN person ON person.id = membership.person_id
LEFT JOIN player_totals t ON t.person_id = person.id AND t.sport = @sport AND t.scope = 'academy:' || membership.academy_id || '/career'
WHERE membership.academy_id = @academy_id AND membership.role = 'player' AND membership.status = 'active' ORDER BY person.name, person.id;

-- name: NextMatch :many
SELECT id, title, starts_at, batch_id FROM match WHERE academy_id = @academy_id AND status IN ('draft', 'ready') AND starts_at >= @since ORDER BY starts_at, id LIMIT 20;
