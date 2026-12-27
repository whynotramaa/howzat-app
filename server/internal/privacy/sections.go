package privacy

type section struct{ name, query string }

var sections = []section{
	{
		"Profile",
		`SELECT name AS "Name", birth_date AS "Date of birth", guardian_name AS "Guardian", guardian_email AS "Guardian email", created_at AS "Added on"
			FROM person
			WHERE id = ?`,
	},
	{"Sports", `SELECT sport AS "Sport", role AS "Role", attributes AS "Details" FROM person_sport WHERE person_id = ?`},
	{
		"Academies",
		`SELECT academy.name AS "Academy", role AS "Role", status AS "Status", joined_at AS "Joined", ended_at AS "Ended"
			FROM membership
			JOIN academy ON academy.id = academy_id
			WHERE person_id = ?`,
	},
	{
		"Consent",
		`SELECT method AS "Method", status AS "Status", guardian_name AS "Guardian", signed_on AS "Signed on", created_at AS "Asked at", decided_at AS "Decided at"
			FROM guardian_consent
			WHERE person_id = ?`,
	},
	{
		"Attendance",
		`SELECT session.title AS "Session", session.starts_at AS "Starts at", attendance.status AS "Status"
			FROM attendance
			JOIN session ON session.id = session_id
			WHERE person_id = ?
			ORDER BY session.starts_at`,
	},
	{
		"Matches",
		`SELECT match.title AS "Match", match.sport AS "Sport", match.kind AS "Type", match.starts_at AS "Starts at", match.summary AS "Result", pms.counts AS "Figures"
			FROM player_match_stats pms
			JOIN match ON match.id = pms.match_id
			WHERE pms.person_id = ?
			ORDER BY match.starts_at`,
	},
	{"Nets bowling", `SELECT day AS "Day", balls AS "Balls", pitch AS "Where they pitched" FROM nets_spell WHERE person_id = ? ORDER BY day`},
	{"Badges", `SELECT sport AS "Sport", kind AS "Badge", earned_at AS "Earned at" FROM badge WHERE person_id = ?`},
	{
		"Coach notes",
		`SELECT vn.recorded_at AS "Recorded at", vn.skill AS "Skill", vn.direction AS "Direction", vn.transcript AS "Text", nr.understood_at AS "Marked understood"
			FROM note_recipient nr
			JOIN voice_note vn ON vn.id = nr.note_id
			WHERE nr.person_id = ? AND vn.status = 'confirmed' AND vn.is_private = 0 AND vn.deleted_at = ''
			ORDER BY vn.recorded_at`,
	},
	{
		"Goals",
		`SELECT title AS "Goal", target AS "Target", due_on AS "Due on", created_at AS "Set at", done_at AS "Done at"
			FROM goal
			WHERE person_id = ? AND removed_at = ''`,
	},
	{
		"Reports",
		`SELECT from_day AS "From", to_day AS "To", rv.version AS "Version", rv.published_at AS "Published at", rv.content AS "Content"
			FROM report_card rc
			JOIN report_card_version rv ON rv.report_id = rc.id
			WHERE rc.person_id = ?
			ORDER BY rv.published_at`,
	},
	{
		"Fees",
		`SELECT fee_plan.name AS "Plan", label AS "For", due_on AS "Due on", fee_due.amount AS "Amount in minor units", fee_due.currency AS "Currency"
			FROM fee_due
			JOIN fee_plan ON fee_plan.id = plan_id
			WHERE person_id = ?
			ORDER BY due_on`,
	},
	{
		"Payments",
		`SELECT fee_entry.kind AS "Type", fee_entry.amount AS "Amount in minor units", fee_entry.paid_on AS "Date", fee_entry.method AS "Method", fee_entry.reference AS "Reference", coalesce(receipt.number, '') AS "Receipt"
			FROM fee_entry
			JOIN fee_due ON fee_due.id = due_id
			LEFT JOIN receipt ON receipt.entry_id = fee_entry.id
			WHERE fee_due.person_id = ?
			ORDER BY fee_entry.id`,
	},
	{"Notifications", `SELECT created_at AS "Sent at", title AS "Title", body AS "Text", read_at AS "Read at" FROM notification WHERE person_id = ? ORDER BY id`},
}
