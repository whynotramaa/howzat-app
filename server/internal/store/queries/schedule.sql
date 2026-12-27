-- name: InsertSeries :exec
INSERT INTO session_series (id, academy_id, batch_id, ground_id, title, weekday, start_time, end_time, starts_on, ends_on) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListSeries :many
SELECT * FROM session_series WHERE academy_id = @academy_id AND (ends_on = '' OR ends_on >= @today) ORDER BY weekday, start_time;

-- name: EndSeries :execrows
UPDATE session_series SET ends_on = ? WHERE id = ? AND academy_id = ?;

-- name: EndBatchSeries :exec
UPDATE session_series SET ends_on = @ends_on WHERE academy_id = @academy_id AND batch_id = @batch_id AND (ends_on = '' OR ends_on > @ends_on);

-- name: DropBatchSessions :exec
DELETE FROM session WHERE session.academy_id = ? AND session.batch_id = ? AND session.starts_at > ? AND session.attendance_at = ''
AND NOT EXISTS (SELECT 1 FROM attendance a WHERE a.session_id = session.id);

-- name: DropFutureSessions :exec
DELETE FROM session WHERE session.series_id = ? AND session.academy_id = ? AND session.starts_at > ? AND session.attendance_at = ''
AND NOT EXISTS (SELECT 1 FROM attendance a WHERE a.session_id = session.id);

-- name: InsertSession :exec
INSERT INTO session (id, academy_id, batch_id, series_id, series_day, ground_id, plan_id, title, starts_at, ends_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING;

-- name: GetSession :one
SELECT * FROM session WHERE id = ? AND academy_id = ?;

-- name: UpdateSession :exec
UPDATE session SET title = @title, reminded_at = CASE starts_at WHEN @starts_at THEN reminded_at ELSE '' END, starts_at = @starts_at, ends_at = @ends_at, ground_id = @ground_id, plan_id = @plan_id
WHERE id = @id AND academy_id = @academy_id;

-- name: CancelSession :execrows
UPDATE session SET status = 'cancelled', cancel_reason = ? WHERE id = ? AND academy_id = ? AND status = 'scheduled';

-- name: SessionsBetween :many
SELECT session.*, batch.name AS batch_name, coalesce(ground.name, '') AS ground_name,
  (SELECT count(*) FROM batch_member bm JOIN membership m ON m.person_id = bm.person_id AND m.academy_id = bm.academy_id AND m.role = 'player' AND m.status = 'active'
    WHERE bm.batch_id = session.batch_id AND bm.left_at = '') AS members,
  (SELECT count(*) FROM availability v WHERE v.subject_id = session.id AND v.answer = 'out') AS out_count,
  (SELECT count(*) FROM availability v WHERE v.subject_id = session.id AND v.answer = 'in') AS in_count
FROM session JOIN batch ON batch.id = session.batch_id LEFT JOIN ground ON ground.id = session.ground_id
WHERE session.academy_id = @academy_id AND session.starts_at >= @since AND session.starts_at < @until AND session.batch_id IN (sqlc.slice('batches'))
ORDER BY session.starts_at;

-- name: SessionsOnDay :many
SELECT * FROM session WHERE academy_id = ? AND starts_at >= ? AND starts_at < ? AND status = 'scheduled';

-- name: SessionsToRemind :many
SELECT * FROM session WHERE status = 'scheduled' AND reminded_at = '' AND starts_at <= @until ORDER BY starts_at;

-- name: MarkSessionReminded :exec
UPDATE session SET reminded_at = ? WHERE id = ? AND academy_id = ?;

-- name: AllSeries :many
SELECT * FROM session_series WHERE academy_id = @academy_id AND (ends_on = '' OR ends_on >= @today);

-- name: OwnsPlan :one
SELECT CAST(count(*) AS INTEGER) FROM session_plan WHERE id = ? AND academy_id = ?;

-- name: GetPlan :one
SELECT * FROM session_plan WHERE id = ? AND academy_id = ?;

-- name: SessionPeople :many
SELECT bm.person_id FROM batch_member bm JOIN membership m ON m.person_id = bm.person_id AND m.academy_id = bm.academy_id AND m.role = 'player' AND m.status = 'active'
WHERE bm.academy_id = @academy_id AND bm.batch_id = @batch_id AND bm.left_at = ''
UNION SELECT bc.person_id FROM batch_coach bc WHERE bc.academy_id = @academy_id AND bc.batch_id = @batch_id;

-- name: MarkAttendanceSaved :exec
UPDATE session SET attendance_at = ? WHERE id = ? AND academy_id = ?;

-- name: PutAttendance :exec
INSERT INTO attendance (session_id, person_id, academy_id, status, recorded_by, recorded_at) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (session_id, person_id) DO UPDATE SET status = excluded.status, recorded_by = excluded.recorded_by, recorded_at = excluded.recorded_at;

-- name: ListAttendance :many
SELECT * FROM attendance WHERE session_id = ? AND academy_id = ?;

-- name: AttendanceOf :many
SELECT attendance.status, session.id AS session_id, session.title, session.starts_at, session.batch_id FROM attendance JOIN session ON session.id = attendance.session_id
WHERE attendance.person_id = @person_id AND (CAST(@academy_id AS TEXT) = '' OR attendance.academy_id = @academy_id) AND session.starts_at >= @since AND session.starts_at < @until AND session.status = 'scheduled'
ORDER BY session.starts_at DESC;

-- name: PutAvailability :exec
INSERT INTO availability (subject_id, person_id, academy_id, answer, updated_at) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (subject_id, person_id) DO UPDATE SET answer = excluded.answer, updated_at = excluded.updated_at;

-- name: ListAvailability :many
SELECT * FROM availability WHERE subject_id = ?;

-- name: MyAvailability :many
SELECT * FROM availability WHERE person_id = ? AND subject_id IN (sqlc.slice('subjects'));

-- name: InsertHoliday :exec
INSERT INTO holiday (id, academy_id, day, name) VALUES (?, ?, ?, ?) ON CONFLICT (academy_id, day) DO UPDATE SET name = excluded.name;

-- name: DeleteHoliday :execrows
DELETE FROM holiday WHERE id = ? AND academy_id = ?;

-- name: ListHolidays :many
SELECT * FROM holiday WHERE academy_id = ? ORDER BY day;

-- name: InsertPlan :exec
INSERT INTO session_plan (id, academy_id, title, created_by, created_at) VALUES (?, ?, ?, ?, ?);

-- name: RenamePlan :execrows
UPDATE session_plan SET title = ? WHERE id = ? AND academy_id = ?;

-- name: ArchivePlan :execrows
UPDATE session_plan SET archived_at = ? WHERE id = ? AND academy_id = ?;

-- name: ListPlans :many
SELECT * FROM session_plan WHERE academy_id = ? AND archived_at = '' ORDER BY created_at DESC;

-- name: ClearDrills :exec
DELETE FROM plan_drill WHERE plan_id = ? AND academy_id = ?;

-- name: InsertDrill :exec
INSERT INTO plan_drill (plan_id, position, academy_id, title, minutes, skill) VALUES (?, ?, ?, ?, ?, ?);

-- name: ListDrills :many
SELECT * FROM plan_drill WHERE academy_id = ? ORDER BY plan_id, position;
