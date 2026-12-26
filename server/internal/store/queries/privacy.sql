-- name: LeaveEverything :exec
UPDATE membership SET status = 'left', ended_at = ? WHERE person_id = ? AND status != 'left';

-- name: LeaveBatches :exec
UPDATE batch_member SET left_at = ? WHERE person_id = ? AND left_at = '';

-- name: SoloNotesAbout :many
SELECT vn.id, vn.academy_id FROM voice_note vn JOIN note_recipient nr ON nr.note_id = vn.id AND nr.person_id = ?
WHERE (SELECT count(*) FROM note_recipient other WHERE other.note_id = vn.id) = 1;

-- name: EraseNote :exec
UPDATE voice_note SET has_audio = 0, transcript = '', original_transcript = '', deleted_at = ? WHERE id = ?;

-- name: MatchesOf :many
SELECT DISTINCT match_id FROM match_player WHERE person_id = ?;

-- name: SelectionsWith :many
SELECT id, academy_id, title, match_id, batch_ids, picks FROM selection WHERE instr(picks, sqlc.arg(person)) > 0;

-- name: ForgetReplies :exec
DELETE FROM idempotency_key WHERE user_id = ?;

-- name: ForgetMail :exec
DELETE FROM email_queue WHERE recipient = ? AND recipient != '';

-- name: NotesBy :many
SELECT id, academy_id FROM voice_note WHERE coach_id = ? AND has_audio = 1;

-- name: DropAudioBy :exec
UPDATE voice_note SET has_audio = 0 WHERE coach_id = ?;
