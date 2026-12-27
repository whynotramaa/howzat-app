-- name: InsertAcademy :exec
INSERT INTO academy (id, name, city, sport, timezone, currency, join_code, crest, audio_days, is_demo, created_by, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateAcademy :exec
UPDATE academy SET name = ?, city = ?, timezone = ?, accent = ?, crest = ?, audio_days = ?, fee_reminders = ? WHERE id = ?;

-- name: SetAcademyLogo :exec
UPDATE academy SET logo_type = ? WHERE id = ?;

-- name: SetJoinCode :exec
UPDATE academy SET join_code = ? WHERE id = ?;

-- name: AcademyByCode :one
SELECT * FROM academy WHERE join_code = ? AND suspended_at = '';

-- name: ActiveAcademies :many
SELECT * FROM academy WHERE suspended_at = '';

-- name: AddMembership :exec
INSERT INTO membership (id, academy_id, person_id, role, status, joined_at) VALUES (?, ?, ?, ?, 'active', ?)
ON CONFLICT (academy_id, person_id, role) DO UPDATE SET resumed_at = CASE status WHEN 'active' THEN resumed_at ELSE excluded.joined_at END, status = 'active', ended_at = '';

-- name: SetMembership :execrows
UPDATE membership SET resumed_at = CASE WHEN status != 'active' AND @status = 'active' THEN @now ELSE resumed_at END,
  ended_at = CASE WHEN @status = 'active' THEN '' ELSE @now END, status = @status
WHERE academy_id = @academy_id AND person_id = @person_id AND role = @role;

-- name: SetRunsTournaments :exec
UPDATE membership SET runs_tournaments = ? WHERE academy_id = ? AND person_id = ? AND role = 'coach';

-- name: PeopleWithRole :many
SELECT DISTINCT person.id FROM membership JOIN person ON person.id = membership.person_id
WHERE membership.academy_id = ? AND membership.role = ? AND membership.status = 'active';

-- name: ListCoaches :many
SELECT person.id, person.name, CAST(max(membership.runs_tournaments) AS INTEGER) AS runs_tournaments, CAST(max(membership.role = 'head') AS INTEGER) AS head,
  (SELECT count(*) FROM voice_note v WHERE v.academy_id = membership.academy_id AND v.coach_id = person.id AND v.deleted_at = '' AND v.recorded_at >= @since) AS notes
FROM membership JOIN person ON person.id = membership.person_id
WHERE membership.academy_id = @academy_id AND membership.role IN ('coach', 'head') AND membership.status = 'active'
GROUP BY person.id ORDER BY person.name;

-- name: ListBatchCoaches :many
SELECT batch_coach.batch_id, batch_coach.person_id, person.name FROM batch_coach JOIN person ON person.id = batch_coach.person_id
WHERE batch_coach.academy_id = ? ORDER BY person.name;

-- name: ClearCoachBatches :exec
DELETE FROM batch_coach WHERE academy_id = ? AND person_id = ?;

-- name: ClearBatchCoaches :exec
DELETE FROM batch_coach WHERE academy_id = ? AND batch_id = ?;

-- name: AddBatchCoach :exec
INSERT INTO batch_coach (batch_id, person_id, academy_id)
SELECT batch.id, @person_id, batch.academy_id FROM batch WHERE batch.id = @batch_id AND batch.academy_id = @academy_id
ON CONFLICT DO NOTHING;

-- name: InsertBatch :exec
INSERT INTO batch (id, academy_id, name, sport, min_age, max_age, ground_id, capacity, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateBatch :execrows
UPDATE batch SET name = ?, min_age = ?, max_age = ?, ground_id = ?, capacity = ? WHERE id = ? AND academy_id = ?;

-- name: ArchiveBatch :execrows
UPDATE batch SET archived_at = ? WHERE id = ? AND academy_id = ? AND archived_at = '';

-- name: GetBatch :one
SELECT * FROM batch WHERE id = ? AND academy_id = ?;

-- name: ListBatches :many
SELECT batch.*, (SELECT count(*) FROM batch_member bm JOIN membership m ON m.person_id = bm.person_id AND m.academy_id = bm.academy_id AND m.role = 'player' AND m.status = 'active'
  WHERE bm.batch_id = batch.id AND bm.left_at = '') AS members
FROM batch WHERE batch.academy_id = ? AND batch.archived_at = '' ORDER BY batch.name;

-- name: BatchIDsOfCoach :many
SELECT batch_id FROM batch_coach WHERE academy_id = ? AND person_id = ?;

-- name: BatchIDsOfMember :many
SELECT batch_id FROM batch_member WHERE academy_id = ? AND person_id = ? AND left_at = '';

-- name: AddBatchMember :exec
INSERT INTO batch_member (batch_id, person_id, academy_id, joined_at)
SELECT batch.id, @person_id, batch.academy_id, @joined_at FROM batch WHERE batch.id = @batch_id AND batch.academy_id = @academy_id
ON CONFLICT (batch_id, person_id) DO UPDATE SET joined_at = CASE WHEN left_at IN ('', excluded.joined_at) THEN joined_at ELSE excluded.joined_at END, left_at = '';

-- name: LeaveBatch :exec
UPDATE batch_member SET left_at = ? WHERE academy_id = ? AND batch_id = ? AND person_id = ? AND left_at = '';

-- name: EmptyBatch :exec
UPDATE batch_member SET left_at = ? WHERE academy_id = ? AND batch_id = ? AND left_at = '';

-- name: LeaveAllBatches :exec
UPDATE batch_member SET left_at = ? WHERE academy_id = ? AND person_id = ? AND left_at = '';

-- name: BatchMembers :many
SELECT person.id, person.name, person.birth_date, coalesce(ps.role, '') AS role FROM batch_member bm
JOIN person ON person.id = bm.person_id
JOIN membership m ON m.person_id = bm.person_id AND m.academy_id = bm.academy_id AND m.role = 'player' AND m.status = 'active'
JOIN batch ON batch.id = bm.batch_id
LEFT JOIN person_sport ps ON ps.person_id = person.id AND ps.sport = batch.sport
WHERE bm.academy_id = ? AND bm.batch_id = ? AND bm.left_at = '' ORDER BY person.name;

-- name: ListStudents :many
SELECT person.id, person.name, person.birth_date, membership.status, membership.joined_at,
  CAST(coalesce((SELECT role FROM person_sport ps WHERE ps.person_id = person.id AND ps.sport = @sport), '') AS TEXT) AS role,
  EXISTS (SELECT 1 FROM user_link u WHERE u.person_id = person.id) AS claimed,
  CAST(coalesce((SELECT json_extract(ps.attributes, '$.second_position') FROM person_sport ps WHERE ps.person_id = person.id AND ps.sport = @sport), '') AS TEXT) AS second_role,
  CAST(coalesce((SELECT group_concat(bm.batch_id) FROM batch_member bm WHERE bm.person_id = person.id AND bm.academy_id = membership.academy_id AND bm.left_at = ''), '') AS TEXT) AS batch_ids
FROM membership JOIN person ON person.id = membership.person_id
WHERE membership.academy_id = @academy_id AND membership.role = 'player' AND membership.status = @status ORDER BY person.name;

-- name: FindStudent :many
SELECT person.id FROM membership JOIN person ON person.id = membership.person_id
WHERE membership.academy_id = ? AND membership.role = 'player' AND membership.status != 'left' AND lower(person.name) = lower(sqlc.arg(name)) AND person.birth_date = ?;

-- name: AttendanceRates :many
SELECT attendance.person_id, count(*) AS total, CAST(sum(attendance.status != 'absent') AS INTEGER) AS attended
FROM session CROSS JOIN attendance ON attendance.session_id = session.id
WHERE session.academy_id = ? AND session.starts_at >= ? AND session.status = 'scheduled' GROUP BY attendance.person_id;

-- name: TopTags :many
SELECT nr.person_id, v.skill, v.direction, count(*) AS hits FROM voice_note v JOIN note_recipient nr ON nr.note_id = v.id
WHERE v.academy_id = ? AND v.status = 'confirmed' AND v.deleted_at = '' AND v.skill != '' AND v.recorded_at >= ?
GROUP BY nr.person_id, v.skill, v.direction ORDER BY hits DESC;

-- name: InsertGround :exec
INSERT INTO ground (id, academy_id, name, location, slots, opens, closes) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: UpdateGround :execrows
UPDATE ground SET name = ?, location = ?, slots = ?, opens = ?, closes = ? WHERE id = ? AND academy_id = ?;

-- name: ArchiveGround :execrows
UPDATE ground SET archived_at = ? WHERE id = ? AND academy_id = ?;

-- name: OwnsGround :one
SELECT CAST(count(*) AS INTEGER) FROM ground WHERE id = ? AND academy_id = ?;

-- name: ListGrounds :many
SELECT * FROM ground WHERE academy_id = ? AND archived_at = '' ORDER BY name;

-- name: InsertInvite :exec
INSERT INTO invite (id, academy_id, email, token_hash, batch_ids, created_by, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListInvites :many
SELECT id, email, batch_ids, created_at, expires_at FROM invite WHERE academy_id = ? AND used_at = '' AND expires_at > ? ORDER BY created_at DESC;

-- name: CancelInvite :execrows
UPDATE invite SET expires_at = ? WHERE id = ? AND academy_id = ? AND used_at = '';

-- name: GetInvite :one
SELECT invite.*, academy.name AS academy_name FROM invite JOIN academy ON academy.id = invite.academy_id WHERE token_hash = ?;

-- name: UseInvite :execrows
UPDATE invite SET used_at = @now WHERE id = @id AND used_at = '' AND expires_at > @now;

-- name: InsertJoinRequest :exec
INSERT INTO join_request (id, academy_id, person_id, batch_id, status, created_at) VALUES (?, ?, ?, ?, 'pending', ?);

-- name: PendingJoin :one
SELECT * FROM join_request WHERE academy_id = ? AND person_id = ? AND status = 'pending';

-- name: ListJoinRequests :many
SELECT join_request.*, person.name AS person_name, person.birth_date FROM join_request JOIN person ON person.id = join_request.person_id
WHERE join_request.academy_id = ? AND join_request.status = 'pending' ORDER BY join_request.created_at;

-- name: GetJoinRequest :one
SELECT * FROM join_request WHERE id = ? AND academy_id = ?;

-- name: DecideJoinRequest :execrows
UPDATE join_request SET status = ?, batch_id = ?, decided_by = ?, decided_at = ? WHERE id = ? AND academy_id = ? AND status = 'pending';

-- name: InsertImport :exec
INSERT INTO import_batch (id, academy_id, people, created_by, created_at) VALUES (?, ?, ?, ?, ?);

-- name: ListImports :many
SELECT * FROM import_batch WHERE academy_id = ? ORDER BY created_at DESC LIMIT 20;

-- name: GetImport :one
SELECT * FROM import_batch WHERE id = ? AND academy_id = ?;

-- name: UndoImport :exec
UPDATE import_batch SET undone_at = ? WHERE id = ?;

-- name: InsertAnnouncement :exec
INSERT INTO announcement (id, academy_id, title, body, batch_ids, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: AddAnnouncementRecipient :exec
INSERT INTO announcement_recipient (announcement_id, person_id) VALUES (?, ?) ON CONFLICT DO NOTHING;

-- name: ListAnnouncements :many
SELECT announcement.*, person.name AS author,
  (SELECT count(*) FROM announcement_recipient r WHERE r.announcement_id = announcement.id) AS sent,
  (SELECT count(*) FROM announcement_recipient r WHERE r.announcement_id = announcement.id AND r.seen_at != '') AS seen
FROM announcement JOIN person ON person.id = announcement.created_by
WHERE announcement.academy_id = @academy_id AND (CAST(@everything AS INTEGER) = 1 OR announcement.created_by = @person_id
  OR EXISTS (SELECT 1 FROM announcement_recipient r WHERE r.announcement_id = announcement.id AND r.person_id = @person_id))
ORDER BY announcement.created_at DESC LIMIT 100;

-- name: SeeAnnouncements :exec
UPDATE announcement_recipient SET seen_at = @now WHERE person_id = @person_id AND seen_at = ''
AND announcement_id IN (SELECT id FROM announcement WHERE academy_id = @academy_id);

-- name: CountActiveStudents :one
SELECT count(*) FROM membership WHERE academy_id = ? AND role = 'player' AND status = 'active';

-- name: AttendanceBetween :one
SELECT count(*) AS total, CAST(coalesce(sum(attendance.status != 'absent'), 0) AS INTEGER) AS attended FROM session CROSS JOIN attendance ON attendance.session_id = session.id
WHERE session.academy_id = @academy_id AND session.starts_at >= @since AND session.starts_at < @until;

-- name: CountPendingJoins :one
SELECT count(*) FROM join_request WHERE academy_id = ? AND status = 'pending';

-- name: StudentStatus :one
SELECT status FROM membership WHERE academy_id = ? AND person_id = ? AND role = 'player';

-- name: RecentCounts :many
SELECT pms.person_id, pms.match_id, pms.counts, pms.played_at, match.title
FROM membership m CROSS JOIN player_match_stats pms ON pms.person_id = m.person_id AND pms.sport = @sport AND pms.played_at > coalesce((
  SELECT x.played_at FROM player_match_stats x WHERE x.person_id = m.person_id AND x.sport = @sport ORDER BY x.played_at DESC LIMIT 1 OFFSET @most), '')
JOIN match ON match.id = pms.match_id
WHERE m.academy_id = @academy_id AND m.role = 'player' AND m.status = 'active' AND pms.academy_id = m.academy_id AND pms.kind != 'practice'
ORDER BY pms.person_id, pms.played_at DESC, pms.match_id DESC;

-- name: PersonCounts :many
SELECT pms.person_id, pms.match_id, pms.counts, pms.played_at, match.title FROM player_match_stats pms JOIN match ON match.id = pms.match_id
WHERE pms.sport = @sport AND pms.kind != 'practice' AND pms.person_id = @person_id AND (CAST(@academy_id AS TEXT) = '' OR pms.academy_id = @academy_id) ORDER BY pms.played_at DESC, pms.match_id DESC;

-- name: Outstanding :one
SELECT CAST(coalesce(sum(max(owed, 0)), 0) AS INTEGER) AS amount, CAST(coalesce(sum(owed > 0 AND due_on < @today), 0) AS INTEGER) AS overdue FROM (
  SELECT fee_due.due_on, fee_due.amount - coalesce((SELECT sum(CASE e.kind WHEN 'reversal' THEN -e.amount ELSE e.amount END) FROM fee_entry e WHERE e.due_id = fee_due.id), 0) AS owed
  FROM fee_due WHERE fee_due.academy_id = @academy_id AND fee_due.due_on <= date(@today, '+31 days')
);

-- name: UpcomingMatches :one
SELECT count(*) FROM match WHERE academy_id = ? AND starts_at >= ? AND status IN ('draft', 'ready', 'live', 'paused');

-- name: PlayingRoles :many
SELECT DISTINCT ps.person_id, ps.role FROM membership m JOIN person_sport ps ON ps.person_id = m.person_id
WHERE m.academy_id = @academy_id AND ps.sport = @sport AND ps.role != '';
