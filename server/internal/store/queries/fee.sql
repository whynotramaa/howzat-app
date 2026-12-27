-- name: InsertFeePlan :exec
INSERT INTO fee_plan (id, academy_id, name, amount, currency, cycle, due_day, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListFeePlans :many
SELECT * FROM fee_plan WHERE academy_id = ? AND archived_at = '' ORDER BY name, id;

-- name: GetFeePlan :one
SELECT * FROM fee_plan WHERE id = ? AND academy_id = ?;

-- name: ArchiveFeePlan :exec
UPDATE fee_plan SET archived_at = ? WHERE id = ? AND academy_id = ?;

-- name: AssignFee :exec
INSERT INTO fee_assignment (id, academy_id, plan_id, batch_id, person_id, starts_on) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (plan_id, batch_id, person_id) DO UPDATE SET starts_on = excluded.starts_on, ends_on = '' WHERE fee_assignment.ends_on != '';

-- name: ListFeeAssignments :many
SELECT * FROM fee_assignment WHERE academy_id = ? AND ends_on = '' ORDER BY id;

-- name: EndFeeAssignment :execrows
UPDATE fee_assignment SET ends_on = ? WHERE id = ? AND academy_id = ? AND ends_on = '';

-- name: EndPlanAssignments :exec
UPDATE fee_assignment SET ends_on = ? WHERE plan_id = ? AND academy_id = ? AND ends_on = '';

-- name: FeeTargets :many
SELECT fee_assignment.id, fee_assignment.plan_id, fee_assignment.starts_on, fee_plan.amount, fee_plan.currency, fee_plan.cycle, fee_plan.due_day,
  membership.person_id, CAST(max(coalesce(bm.joined_at, membership.joined_at), membership.resumed_at) AS TEXT) AS since
FROM fee_assignment JOIN fee_plan ON fee_plan.id = fee_assignment.plan_id
JOIN membership ON membership.academy_id = fee_assignment.academy_id AND membership.role = 'player' AND membership.status = 'active'
LEFT JOIN batch_member bm ON bm.batch_id = fee_assignment.batch_id AND bm.person_id = membership.person_id AND bm.left_at = ''
WHERE fee_assignment.academy_id = ? AND fee_assignment.ends_on = '' AND fee_plan.archived_at = '' AND (fee_assignment.person_id = membership.person_id OR bm.person_id IS NOT NULL);

-- name: InsertFeeDue :exec
INSERT INTO fee_due (id, academy_id, plan_id, person_id, period, label, amount, currency, due_on) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING;

-- name: DropStaleDues :exec
DELETE FROM fee_due WHERE fee_due.academy_id = @academy_id AND fee_due.due_on > @today
  AND NOT EXISTS (SELECT 1 FROM fee_entry WHERE fee_entry.due_id = fee_due.id)
  AND NOT EXISTS (
    SELECT 1 FROM fee_assignment fa
    JOIN membership m ON m.academy_id = fa.academy_id AND m.person_id = fee_due.person_id AND m.role = 'player' AND m.status = 'active'
    LEFT JOIN batch_member bm ON bm.batch_id = fa.batch_id AND bm.person_id = fee_due.person_id AND bm.left_at = ''
    WHERE fa.plan_id = fee_due.plan_id AND fa.ends_on = '' AND (fa.person_id = fee_due.person_id OR bm.person_id IS NOT NULL));

-- name: ListDues :many
SELECT fee_due.*, person.name, fee_plan.name AS plan, academy.name AS academy,
  CAST(coalesce((SELECT sum(e.amount) FROM fee_entry e WHERE e.due_id = fee_due.id AND e.kind = 'payment' AND NOT EXISTS (SELECT 1 FROM fee_entry r WHERE r.reverses = e.id)), 0) AS INTEGER) AS paid,
  CAST(coalesce((SELECT sum(e.amount) FROM fee_entry e WHERE e.due_id = fee_due.id AND e.kind = 'waiver' AND NOT EXISTS (SELECT 1 FROM fee_entry r WHERE r.reverses = e.id)), 0) AS INTEGER) AS waived
FROM fee_due JOIN person ON person.id = fee_due.person_id JOIN fee_plan ON fee_plan.id = fee_due.plan_id JOIN academy ON academy.id = fee_due.academy_id
WHERE (CAST(@academy_id AS TEXT) = '' OR fee_due.academy_id = @academy_id) AND (CAST(@person_id AS TEXT) = '' OR fee_due.person_id = @person_id) AND (CAST(@id AS TEXT) = '' OR fee_due.id = @id)
  AND fee_due.due_on >= @since AND fee_due.due_on <= @until
ORDER BY fee_due.due_on DESC, person.name, fee_due.id;

-- name: ListEntries :many
SELECT e.*, coalesce(receipt.id, '') AS receipt_id, coalesce(receipt.number, 0) AS receipt_number, recorder.name AS recorder,
  EXISTS (SELECT 1 FROM fee_entry r WHERE r.reverses = e.id) AS reversed
FROM fee_entry e LEFT JOIN receipt ON receipt.entry_id = e.id JOIN person recorder ON recorder.id = e.recorded_by
WHERE e.due_id = ? AND e.academy_id = ? ORDER BY e.created_at, e.id;

-- name: GetEntry :one
SELECT * FROM fee_entry WHERE id = ? AND academy_id = ?;

-- name: InsertEntry :exec
INSERT INTO fee_entry (id, academy_id, due_id, kind, amount, paid_on, method, reference, reverses, recorded_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: InsertReceipt :exec
INSERT INTO receipt (id, academy_id, number, entry_id, created_at)
VALUES (@id, @academy_id, (SELECT coalesce(max(r.number), 0) + 1 FROM receipt r WHERE r.academy_id = @academy_id), @entry_id, @created_at);

-- name: GetReceipt :one
SELECT receipt.id, receipt.number, receipt.academy_id, receipt.created_at, e.amount, e.paid_on, e.method, e.reference, fee_due.person_id, fee_due.label, fee_due.currency, person.name, fee_plan.name AS plan,
  EXISTS (SELECT 1 FROM fee_entry r WHERE r.reverses = e.id) AS reversed
FROM receipt JOIN fee_entry e ON e.id = receipt.entry_id JOIN fee_due ON fee_due.id = e.due_id JOIN person ON person.id = fee_due.person_id JOIN fee_plan ON fee_plan.id = fee_due.plan_id
WHERE receipt.id = ?;
