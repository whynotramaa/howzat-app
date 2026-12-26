-- name: DemoOf :one
SELECT id FROM academy WHERE created_by = ? AND sport = ? AND is_demo = 1;

-- name: DemoMembers :many
SELECT DISTINCT m.person_id, CAST(NOT EXISTS (SELECT 1 FROM user_link WHERE user_link.person_id = m.person_id)
  AND NOT EXISTS (SELECT 1 FROM membership other WHERE other.person_id = m.person_id AND other.academy_id != m.academy_id) AS BOOLEAN) AS invented
FROM membership m WHERE m.academy_id = ?;

-- name: HearNote :exec
UPDATE voice_note SET status = 'transcribing' WHERE id = ? AND academy_id = ?;
