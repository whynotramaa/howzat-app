-- name: ExportAttendance :many
SELECT session.starts_at, session.title, coalesce(batch.name, '') AS batch, person.name, attendance.status FROM attendance
JOIN session ON session.id = attendance.session_id JOIN person ON person.id = attendance.person_id LEFT JOIN batch ON batch.id = session.batch_id
WHERE attendance.academy_id = ? AND session.starts_at >= ? AND session.starts_at < ? ORDER BY session.starts_at, session.id, person.name;

-- name: ExportStudents :many
SELECT person.id, person.name, person.birth_date, person.guardian_name, person.guardian_email, membership.status, membership.joined_at,
  CAST(coalesce((SELECT ps.role FROM person_sport ps WHERE ps.person_id = person.id AND ps.sport = @sport), '') AS TEXT) AS role,
  CAST(coalesce((SELECT group_concat(b.name, ', ') FROM batch_member bm JOIN batch b ON b.id = bm.batch_id WHERE bm.person_id = person.id AND bm.academy_id = membership.academy_id AND bm.left_at = ''), '') AS TEXT) AS batches
FROM membership JOIN person ON person.id = membership.person_id WHERE membership.academy_id = @academy_id AND membership.role = 'player' ORDER BY person.name, person.id;

-- name: ExportTotals :many
SELECT person.name, player_totals.person_id, player_totals.counts FROM player_totals JOIN person ON person.id = player_totals.person_id
WHERE player_totals.sport = ? AND player_totals.scope = ? ORDER BY person.name, person.id;
