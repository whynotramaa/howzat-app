-- name: InsertNote :execrows
INSERT INTO voice_note (id, academy_id, coach_id, batch_id, sport, status, is_private, duration_ms, recorded_at)
VALUES (?, ?, ?, ?, ?, 'recorded', ?, ?, ?) ON CONFLICT DO NOTHING;

-- name: AddNoteRecipient :exec
INSERT INTO note_recipient (note_id, person_id, academy_id) VALUES (?, ?, ?) ON CONFLICT DO NOTHING;

-- name: DropNoteRecipient :exec
DELETE FROM note_recipient WHERE note_id = ? AND person_id = ? AND academy_id = ?;

-- name: GetNote :one
SELECT * FROM voice_note WHERE id = ? AND academy_id = ? AND deleted_at = '';

-- name: GetAnyNote :one
SELECT * FROM voice_note WHERE id = ? AND deleted_at = '';

-- name: SetNoteAudio :exec
UPDATE voice_note SET has_audio = 1, audio_type = ?, status = 'uploaded', problem = '' WHERE id = ? AND academy_id = ?;

-- name: SetNoteStatus :execrows
UPDATE voice_note SET status = ?, problem = ? WHERE id = ? AND status IN ('uploaded', 'transcribing', 'transcription_failed');

-- name: SetNoteText :execrows
UPDATE voice_note SET status = 'needs_review', problem = '', transcript = @transcript, original_transcript = @transcript, skill = ?, direction = ?, candidates = ? WHERE id = ? AND status = 'transcribing';

-- name: ConfirmNote :exec
UPDATE voice_note SET status = 'confirmed', problem = '', transcript = ?, skill = ?, direction = ?, is_private = ?, confirmed_at = ? WHERE id = ? AND academy_id = ?;

-- name: DeleteNote :exec
UPDATE voice_note SET deleted_at = ?, has_audio = 0 WHERE id = ? AND academy_id = ?;

-- name: DropNoteAudio :exec
UPDATE voice_note SET has_audio = 0 WHERE id = ?;

-- name: NoteRecipients :many
SELECT note_recipient.person_id, note_recipient.understood_at, person.name, person.birth_date FROM note_recipient JOIN person ON person.id = note_recipient.person_id
WHERE note_recipient.note_id = ? AND note_recipient.academy_id = ? ORDER BY person.name, person.id;

-- name: ListReviewNotes :many
SELECT v.*, CAST(coalesce((SELECT group_concat(p.name, ', ') FROM note_recipient nr JOIN person p ON p.id = nr.person_id WHERE nr.note_id = v.id), '') AS TEXT) AS names,
  coalesce((SELECT b.name FROM batch b WHERE b.id = v.batch_id), '') AS batch
FROM voice_note v WHERE v.academy_id = ? AND v.coach_id = ? AND v.status != 'confirmed' AND v.deleted_at = '' ORDER BY v.recorded_at DESC, v.id DESC LIMIT 200;

-- name: ListPersonNotes :many
SELECT v.*, nr.understood_at, person.name AS coach, academy.name AS academy
FROM voice_note v JOIN note_recipient nr ON nr.note_id = v.id JOIN person ON person.id = v.coach_id JOIN academy ON academy.id = v.academy_id
WHERE nr.person_id = @person_id AND (CAST(@academy_id AS TEXT) = '' OR v.academy_id = @academy_id) AND v.status = 'confirmed' AND v.deleted_at = ''
  AND (CAST(@staff AS INTEGER) = 1 OR v.is_private = 0) AND (CAST(@before AS TEXT) = '' OR (v.recorded_at, v.id) < (@before, CAST(@before_id AS TEXT)))
ORDER BY v.recorded_at DESC, v.id DESC LIMIT 50;

-- name: MarkUnderstood :execrows
UPDATE note_recipient SET understood_at = ? WHERE note_id = ? AND person_id = ? AND understood_at = '';

-- name: IsRecipient :one
SELECT count(*) FROM note_recipient WHERE note_id = ? AND person_id = ?;

-- name: TagTrend :many
SELECT CAST(substr(v.recorded_at, 1, 7) AS TEXT) AS month, v.skill, v.direction, count(*) AS hits FROM voice_note v JOIN note_recipient nr ON nr.note_id = v.id
WHERE nr.person_id = ? AND v.academy_id = ? AND v.status = 'confirmed' AND v.is_private = 0 AND v.deleted_at = '' AND v.skill != '' AND v.recorded_at >= ? AND v.recorded_at < ?
GROUP BY month, v.skill, v.direction ORDER BY month DESC, hits DESC, v.skill;

-- name: LearnPhrase :exec
INSERT INTO phrase_suggestion (academy_id, sport, phrase, skill, hits) VALUES (?, ?, ?, ?, 1)
ON CONFLICT (academy_id, sport, phrase, skill) DO UPDATE SET hits = phrase_suggestion.hits + 1;

-- name: LearnedPhrases :many
SELECT phrase, skill FROM phrase_suggestion WHERE academy_id = ? AND sport = ? AND hits >= ?;

-- name: ExpiredAudio :many
SELECT v.id, v.academy_id FROM voice_note v JOIN academy ON academy.id = v.academy_id
WHERE v.has_audio = 1 AND julianday(v.recorded_at) < julianday(CAST(@now AS TEXT)) - min(academy.audio_days, CAST(@most AS INTEGER)) LIMIT 500;

-- name: BatchTraining :one
SELECT CAST(count(*) AS INTEGER) FROM session s WHERE s.academy_id = @academy_id AND s.batch_id = @batch_id AND s.status = 'scheduled'
AND s.starts_at <= @starts_by AND s.ends_at >= @ends_from;

-- name: PersonTraining :one
SELECT CAST(count(*) AS INTEGER) FROM session s JOIN batch_member bm ON bm.batch_id = s.batch_id AND bm.academy_id = s.academy_id AND bm.left_at = ''
WHERE s.academy_id = @academy_id AND bm.person_id = @person_id AND s.status = 'scheduled' AND s.starts_at <= @starts_by AND s.ends_at >= @ends_from;
