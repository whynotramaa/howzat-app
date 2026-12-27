-- name: GetUserLink :one
SELECT * FROM user_link WHERE user_id = ?;

-- name: GetLinkByPerson :one
SELECT * FROM user_link WHERE person_id = ?;

-- name: InsertUserLink :exec
INSERT INTO user_link (user_id, person_id, email, created_at) VALUES (?, ?, ?, ?);

-- name: RelinkUser :exec
UPDATE user_link SET person_id = ? WHERE user_id = ?;

-- name: SaveOnboarding :exec
UPDATE user_link SET onboarding = ? WHERE user_id = ?;

-- name: FinishOnboarding :exec
UPDATE user_link SET onboarded_at = ? WHERE user_id = ? AND onboarded_at = '';

-- name: SetTheme :exec
UPDATE user_link SET theme = ? WHERE user_id = ?;

-- name: SetDeleteAfter :exec
UPDATE user_link SET delete_after = ? WHERE user_id = ?;

-- name: ListLinksToDelete :many
SELECT * FROM user_link WHERE delete_after != '' AND delete_after <= ?;

-- name: DeleteUserLink :exec
DELETE FROM user_link WHERE user_id = ?;

-- name: InsertPerson :exec
INSERT INTO person (id, name, birth_date, guardian_name, guardian_email, created_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: GetPerson :one
SELECT * FROM person WHERE id = ?;

-- name: UpdatePerson :exec
UPDATE person SET name = ?, birth_date = ?, guardian_name = ?, guardian_email = ? WHERE id = ?;

-- name: MarkMerged :exec
UPDATE person SET merged_into = ? WHERE id = ?;

-- name: AnonymisePerson :exec
UPDATE person SET name = 'Former player', birth_date = '', guardian_name = '', guardian_email = '', deleted_at = ? WHERE id = ?;

-- name: AnonymiseMatchPlayers :exec
UPDATE match_player SET name = 'Former player' WHERE person_id = ?;

-- name: AnonymiseSquads :exec
UPDATE squad_member SET name = 'Former player' WHERE person_id = ?;

-- name: PutPersonSport :exec
INSERT INTO person_sport (person_id, sport, role, attributes) VALUES (?, ?, ?, ?)
ON CONFLICT (person_id, sport) DO UPDATE SET role = excluded.role, attributes = excluded.attributes;

-- name: ListPersonSports :many
SELECT * FROM person_sport WHERE person_id = ? ORDER BY sport;

-- name: GetPersonSport :one
SELECT * FROM person_sport WHERE person_id = ? AND sport = ?;

-- name: DeletePersonSports :exec
DELETE FROM person_sport WHERE person_id = ?;

-- name: InsertConsent :exec
INSERT INTO guardian_consent (id, person_id, academy_id, method, status, token_hash, code_hash, guardian_name, signed_on, recorded_by, created_at, decided_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: LatestConsent :one
SELECT * FROM guardian_consent WHERE person_id = ? ORDER BY created_at DESC, id DESC LIMIT 1;

-- name: GetConsentByToken :one
SELECT * FROM guardian_consent WHERE token_hash = ? AND token_hash != '';

-- name: TryConsentCode :exec
UPDATE guardian_consent SET code_tries = code_tries + 1 WHERE id = ?;

-- name: DecideConsent :exec
UPDATE guardian_consent SET status = ?, guardian_name = ?, decided_at = ? WHERE id = ?;

-- name: WithdrawConsents :exec
UPDATE guardian_consent SET status = 'withdrawn', decided_at = ? WHERE person_id = ? AND status != 'withdrawn';

-- name: InsertClaimCode :exec
INSERT INTO claim_code (id, academy_id, person_id, code_hash, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: ExpireClaimCodes :exec
UPDATE claim_code SET expires_at = ? WHERE person_id = ? AND used_at = '';

-- name: GetClaimCode :one
SELECT * FROM claim_code WHERE code_hash = ?;

-- name: UseClaimCode :execrows
UPDATE claim_code SET used_at = @now WHERE id = @id AND used_at = '' AND expires_at > @now;

-- name: CountPersonMatches :one
SELECT count(*) FROM match_player WHERE person_id = ?;

-- name: InsertMerge :exec
INSERT INTO person_merge (id, academy_id, from_person, into_person, status, created_at) VALUES (?, ?, ?, ?, 'requested', ?);

-- name: ListMerges :many
SELECT person_merge.*, f.name AS from_name, t.name AS into_name FROM person_merge
JOIN person f ON f.id = from_person JOIN person t ON t.id = into_person
WHERE academy_id = ? ORDER BY person_merge.created_at DESC LIMIT 50;

-- name: GetMerge :one
SELECT * FROM person_merge WHERE id = ? AND academy_id = ?;

-- name: DecideMerge :exec
UPDATE person_merge SET status = ?, moved = ?, decided_at = ? WHERE id = ?;

-- name: MembershipsOf :many
SELECT membership.*, academy.name AS academy_name, academy.sport AS academy_sport, academy.accent AS academy_accent, academy.crest AS academy_crest,
  academy.logo_type AS academy_logo_type, academy.is_demo AS academy_is_demo, academy.timezone AS academy_timezone, academy.currency AS academy_currency
FROM membership JOIN academy ON academy.id = membership.academy_id
WHERE membership.person_id = ? AND membership.status = 'active' ORDER BY academy.name, membership.role;

-- name: RolesIn :many
SELECT role, runs_tournaments FROM membership WHERE academy_id = ? AND person_id = ? AND status = 'active';

-- name: GetAcademy :one
SELECT * FROM academy WHERE id = ?;

-- name: CoachHasBatch :one
SELECT count(*) FROM batch_coach WHERE academy_id = ? AND person_id = ? AND batch_id = ?;

-- name: CoachSeesPerson :one
SELECT count(*) FROM batch_coach bc JOIN batch_member bm ON bm.batch_id = bc.batch_id AND bm.left_at = ''
WHERE bc.academy_id = @academy_id AND bc.person_id = @coach_id AND bm.person_id = @person_id;

-- name: PersonInAcademy :one
SELECT count(*) FROM membership WHERE academy_id = ? AND person_id = ?;

-- name: GetSupportView :one
SELECT * FROM support_view WHERE id = ?;

-- name: PendingJoinOf :many
SELECT join_request.*, academy.name AS academy_name FROM join_request JOIN academy ON academy.id = join_request.academy_id
WHERE join_request.person_id = ? AND join_request.status = 'pending';
