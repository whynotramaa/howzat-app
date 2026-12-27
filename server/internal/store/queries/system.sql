-- name: GetIdempotency :one
SELECT * FROM idempotency_key WHERE user_id = ? AND key = ?;

-- name: SaveIdempotency :exec
INSERT INTO idempotency_key (key, user_id, request_hash, status, body, created_at) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT DO NOTHING;

-- name: PruneIdempotency :exec
DELETE FROM idempotency_key WHERE created_at < ?;

-- name: InsertAudit :exec
INSERT INTO audit_log (id, academy_id, actor, action, subject, detail, created_at) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: ListAudit :many
SELECT audit_log.*, coalesce(actor.name, '') AS actor_name, CAST(coalesce(subject.name, match.title, tournament.name, fee_plan.name, '') AS TEXT) AS about
FROM audit_log LEFT JOIN person actor ON actor.id = audit_log.actor LEFT JOIN person subject ON subject.id = audit_log.subject
LEFT JOIN match ON match.id = audit_log.subject LEFT JOIN auction ON auction.id = audit_log.subject LEFT JOIN tournament ON tournament.id = coalesce(auction.tournament_id, audit_log.subject) LEFT JOIN fee_plan ON fee_plan.id = audit_log.subject
WHERE audit_log.academy_id = @academy_id AND (CAST(@before AS TEXT) = '' OR audit_log.id < @before)
ORDER BY audit_log.id DESC LIMIT @most;

-- name: AddJob :exec
INSERT INTO job (id, kind, dedupe, payload, due_at, created_at) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (dedupe) DO UPDATE SET payload = excluded.payload, status = 'queued', attempts = 0,
  due_at = CASE WHEN job.status = 'queued' THEN min(job.due_at, excluded.due_at) ELSE excluded.due_at END;

-- name: DropJob :exec
DELETE FROM job WHERE dedupe = ? AND status != 'running';

-- name: NextJob :one
SELECT id FROM job WHERE status = 'queued' AND due_at <= ? ORDER BY due_at LIMIT 1;

-- name: ClaimJob :one
UPDATE job SET status = 'running', attempts = attempts + 1
WHERE id = (SELECT j.id FROM job j WHERE j.status = 'queued' AND j.due_at <= @now ORDER BY j.due_at LIMIT 1)
RETURNING *;

-- name: FinishJob :exec
DELETE FROM job WHERE id = ? AND status = 'running';

-- name: RetryJob :exec
UPDATE job SET status = ?, due_at = ?, problem = ? WHERE id = ? AND status = 'running';

-- name: RequeueRunningJobs :exec
UPDATE job SET status = 'queued' WHERE status = 'running';

-- name: ListFailedJobs :many
SELECT id, kind, attempts, problem, due_at, created_at FROM job WHERE status = 'failed' ORDER BY created_at DESC LIMIT 100;

-- name: RetryFailedJob :execrows
UPDATE job SET status = 'queued', attempts = 0, due_at = ? WHERE id = ? AND status = 'failed';

-- name: GetState :one
SELECT value FROM system_state WHERE key = ?;

-- name: SetState :exec
INSERT INTO system_state (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value;
