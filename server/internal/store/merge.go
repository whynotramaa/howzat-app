package store

import (
	"context"
	"database/sql"
	"fmt"
)

type MovedRows map[string][]string

var personTables = []struct{ table, key string }{
	{"match_player", "id"}, {"membership", "id"}, {"batch_member", "batch_id"}, {"batch_coach", "batch_id"},
	{"attendance", "session_id"}, {"availability", "subject_id"}, {"note_recipient", "note_id"}, {"goal", "id"},
	{"fee_due", "id"}, {"report_card", "id"}, {"squad_member", "id"}, {"notification", "id"},
	{"announcement_recipient", "announcement_id"}, {"join_request", "id"}, {"person_sport", "sport"}, {"nets_spell", "id"},
}

func MovePerson(ctx context.Context, tx *sql.Tx, from, into string) (MovedRows, error) {
	moved := MovedRows{}
	for _, t := range personTables {
		rows, err := tx.QueryContext(ctx, fmt.Sprintf("UPDATE OR IGNORE %s SET person_id = ? WHERE person_id = ? RETURNING %s", t.table, t.key), into, from)
		if err != nil {
			return nil, err
		}
		keys, err := scanStrings(rows)
		if err != nil {
			return nil, err
		}
		if len(keys) > 0 {
			moved[t.table] = keys
		}
	}
	return moved, nil
}

func ReturnRows(ctx context.Context, tx *sql.Tx, moved MovedRows, from, into string) error {
	for _, t := range personTables {
		for _, key := range moved[t.table] {
			if _, err := tx.ExecContext(ctx, fmt.Sprintf("UPDATE %s SET person_id = ? WHERE person_id = ? AND %s = ?", t.table, t.key), into, from, key); err != nil {
				return err
			}
		}
	}
	return nil
}

func scanStrings(rows *sql.Rows) ([]string, error) {
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
