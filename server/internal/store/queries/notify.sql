-- name: InsertNotification :execrows
INSERT INTO notification (id, person_id, academy_id, kind, title, body, link, dedupe, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT DO NOTHING;

-- name: GetNotification :one
SELECT * FROM notification WHERE id = ?;

-- name: RecentNotification :one
SELECT * FROM notification WHERE person_id = ? AND kind = ? AND read_at = '' AND created_at > ? ORDER BY created_at DESC LIMIT 1;

-- name: RewordNotification :exec
UPDATE notification SET title = ?, body = ?, link = ? WHERE id = ?;

-- name: ListNotifications :many
SELECT * FROM notification WHERE person_id = @person_id AND (CAST(@before AS TEXT) = '' OR id < @before) ORDER BY id DESC LIMIT @most;

-- name: CountUnread :one
SELECT count(*) FROM notification WHERE person_id = ? AND read_at = '';

-- name: ReadNotifications :exec
UPDATE notification SET read_at = @now WHERE person_id = @person_id AND read_at = '' AND id <= @upto;

-- name: ReadNotification :exec
UPDATE notification SET read_at = ? WHERE person_id = ? AND id = ? AND read_at = '';

-- name: PutPushSubscription :exec
INSERT INTO push_subscription (endpoint, person_id, p256dh, auth, created_at) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (endpoint) DO UPDATE SET person_id = excluded.person_id, p256dh = excluded.p256dh, auth = excluded.auth;

-- name: DeletePushSubscription :exec
DELETE FROM push_subscription WHERE endpoint = ?;

-- name: DeletePersonPush :exec
DELETE FROM push_subscription WHERE person_id = ?;

-- name: ListPushSubscriptions :many
SELECT * FROM push_subscription WHERE person_id = ?;

-- name: ListMuted :many
SELECT kind FROM notification_setting WHERE person_id = ?;

-- name: Mute :exec
INSERT INTO notification_setting (person_id, kind) VALUES (?, ?) ON CONFLICT DO NOTHING;

-- name: Unmute :exec
DELETE FROM notification_setting WHERE person_id = ? AND kind = ?;

-- name: QueueEmail :exec
INSERT INTO email_queue (id, academy_id, priority, recipient, subject, body, code, link, due_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: NextEmails :many
SELECT * FROM email_queue WHERE status = 'queued' AND due_at <= ? ORDER BY priority, created_at LIMIT ?;

-- name: SettleEmail :exec
UPDATE email_queue SET status = ?, attempts = attempts + 1, sent_at = ?, due_at = ?, problem = ? WHERE id = ?;

-- name: CountEmailsSince :one
SELECT count(*) FROM email_queue WHERE status = 'sent' AND sent_at >= ?;

-- name: CountHeldEmails :one
SELECT count(*) FROM email_queue WHERE academy_id = ? AND status = 'queued';

-- name: ForgetEmails :exec
UPDATE email_queue SET recipient = '', subject = '', body = '', code = '', link = '' WHERE status != 'queued' AND created_at < ?;

-- name: DropPushSubscription :exec
DELETE FROM push_subscription WHERE endpoint = ? AND person_id = ?;
