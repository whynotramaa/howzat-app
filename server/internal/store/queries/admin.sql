-- name: AdminAcademies :many
SELECT academy.id, academy.name, academy.city, academy.sport, academy.is_demo, academy.suspended_at, academy.suspended_reason, academy.created_at,
  (SELECT count(*) FROM membership m WHERE m.academy_id = academy.id AND m.role = 'player' AND m.status = 'active') AS students,
  (SELECT count(DISTINCT m.person_id) FROM membership m WHERE m.academy_id = academy.id AND m.role != 'player' AND m.status = 'active') AS coaches,
  (SELECT count(*) FROM match WHERE match.academy_id = academy.id AND match.starts_at > @since) AS matches,
  (SELECT count(*) FROM voice_note vn WHERE vn.academy_id = academy.id AND vn.recorded_at > @since) AS notes,
  CAST(max(coalesce((SELECT max(me.received_at) FROM match_event me WHERE me.academy_id = academy.id), ''),
    coalesce((SELECT max(s.attendance_at) FROM session s WHERE s.academy_id = academy.id), ''),
    coalesce((SELECT max(vn.recorded_at) FROM voice_note vn WHERE vn.academy_id = academy.id), '')) AS TEXT) AS last_sync
FROM academy ORDER BY academy.created_at DESC, academy.id;

-- name: SuspendAcademy :execrows
UPDATE academy SET suspended_at = ?, suspended_reason = ? WHERE id = ?;

-- name: AdminPeople :many
SELECT person.id, person.name, group_concat(DISTINCT membership.role) AS roles FROM membership JOIN person ON person.id = membership.person_id
WHERE membership.academy_id = ? AND membership.status = 'active' GROUP BY person.id ORDER BY person.name, person.id;

-- name: InsertProblem :exec
INSERT INTO problem_report (id, person_id, message, app_version, device, sync_state, created_at) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: ListProblems :many
SELECT problem_report.*, person.name FROM problem_report JOIN person ON person.id = problem_report.person_id WHERE problem_report.closed_at = '' ORDER BY problem_report.created_at DESC LIMIT 200;

-- name: CloseProblem :execrows
UPDATE problem_report SET closed_at = ? WHERE id = ? AND closed_at = '';

-- name: InsertSupportView :exec
INSERT INTO support_view (id, admin_user, person_id, reason, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: EndSupportViews :exec
UPDATE support_view SET expires_at = ? WHERE admin_user = ? AND expires_at > ?;

-- name: AcademiesOf :many
SELECT DISTINCT academy_id FROM membership WHERE person_id = ?;
