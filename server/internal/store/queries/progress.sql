-- name: InsertGoal :exec
INSERT INTO goal (id, academy_id, person_id, title, sport, stat_key, target, due_on, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListGoals :many
SELECT * FROM goal WHERE person_id = @person_id AND (CAST(@academy_id AS TEXT) = '' OR academy_id = @academy_id) AND removed_at = '' ORDER BY done_at != '', created_at DESC, id DESC;

-- name: GetGoal :one
SELECT * FROM goal WHERE id = ? AND academy_id = ? AND removed_at = '';

-- name: SetGoal :exec
UPDATE goal SET done_at = ?, removed_at = ? WHERE id = ? AND academy_id = ?;

-- name: RecentRegisters :many
SELECT attendance.person_id, attendance.status, session.starts_at FROM session CROSS JOIN attendance ON attendance.session_id = session.id
WHERE session.academy_id = ? AND session.status = 'scheduled' AND session.starts_at >= ? ORDER BY attendance.person_id, session.starts_at DESC;

-- name: LastFeedback :many
SELECT nr.person_id, CAST(max(v.recorded_at) AS TEXT) AS last FROM note_recipient nr JOIN voice_note v ON v.id = nr.note_id
WHERE v.academy_id = ? AND v.status = 'confirmed' AND v.deleted_at = '' GROUP BY nr.person_id;

-- name: OpenAlerts :many
SELECT * FROM alert WHERE academy_id = ? AND cleared_at = '';

-- name: ListAlerts :many
SELECT alert.id, alert.person_id, alert.kind, alert.detail, alert.raised_at, person.name FROM alert JOIN person ON person.id = alert.person_id
WHERE alert.academy_id = ? AND alert.cleared_at = '' AND alert.dismissed_at = '' ORDER BY alert.raised_at DESC, person.name;

-- name: GetAlert :one
SELECT * FROM alert WHERE id = ? AND academy_id = ?;

-- name: RaiseAlert :exec
INSERT INTO alert (id, academy_id, person_id, kind, detail, raised_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: RewordAlert :exec
UPDATE alert SET detail = ? WHERE id = ?;

-- name: ClearAlert :exec
UPDATE alert SET cleared_at = ? WHERE id = ?;

-- name: DismissAlert :exec
UPDATE alert SET dismissed_at = ? WHERE id = ? AND academy_id = ? AND dismissed_at = '';

-- name: InsertSelection :exec
INSERT INTO selection (id, academy_id, title, sport, match_id, batch_ids, picks, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateSelection :exec
UPDATE selection SET title = ?, match_id = ?, batch_ids = ?, picks = ? WHERE id = ? AND academy_id = ?;

-- name: PublishSelection :exec
UPDATE selection SET published_at = ? WHERE id = ? AND academy_id = ?;

-- name: DeleteSelection :exec
DELETE FROM selection WHERE id = ? AND academy_id = ? AND published_at = '';

-- name: GetSelection :one
SELECT * FROM selection WHERE id = ? AND academy_id = ?;

-- name: ListSelections :many
SELECT * FROM selection WHERE academy_id = ? ORDER BY created_at DESC, id DESC LIMIT 50;

-- name: AbsentFrom :many
SELECT person_id FROM availability WHERE subject_id = ? AND academy_id = ? AND answer = 'out';

-- name: InsertReport :exec
INSERT INTO report_card (id, academy_id, person_id, sport, from_day, to_day, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetReport :one
SELECT * FROM report_card WHERE id = ? AND academy_id = ?;

-- name: SaveReport :exec
UPDATE report_card SET ratings = ?, comment = ? WHERE id = ? AND academy_id = ?;

-- name: DeleteReport :exec
DELETE FROM report_card WHERE id = ? AND academy_id = ? AND version = 0;

-- name: BumpReport :one
UPDATE report_card SET version = version + 1 WHERE id = ? AND academy_id = ? RETURNING version;

-- name: InsertReportVersion :exec
INSERT INTO report_card_version (report_id, version, academy_id, content, published_by, published_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: GetReportVersion :one
SELECT * FROM report_card_version WHERE report_id = ? AND version = ? AND academy_id = ?;

-- name: ListReportVersions :many
SELECT version, published_at FROM report_card_version WHERE report_id = ? AND academy_id = ? ORDER BY version DESC;

-- name: ListReports :many
SELECT report_card.*, person.name FROM report_card JOIN person ON person.id = report_card.person_id
WHERE report_card.academy_id = ? ORDER BY report_card.created_at DESC, report_card.id DESC LIMIT 300;

-- name: ListPersonReports :many
SELECT report_card.id, report_card.academy_id, report_card.from_day, report_card.to_day, report_card.version, academy.name AS academy, v.published_at
FROM report_card JOIN academy ON academy.id = report_card.academy_id JOIN report_card_version v ON v.report_id = report_card.id AND v.version = report_card.version
WHERE report_card.person_id = @person_id AND (CAST(@academy_id AS TEXT) = '' OR report_card.academy_id = @academy_id) ORDER BY v.published_at DESC;

-- name: PublishedReport :one
SELECT v.* FROM report_card r JOIN report_card_version v ON v.report_id = r.id AND v.version = r.version WHERE r.id = ? AND r.person_id = ?;

-- name: GetReportAnywhere :one
SELECT * FROM report_card WHERE id = ?;
