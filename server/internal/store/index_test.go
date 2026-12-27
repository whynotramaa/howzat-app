package store_test

import (
	"database/sql"
	"testing"

	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

var rarelyErased = map[string]bool{"created_by": true, "organiser": true, "into_person": true, "from_person": true}

func TestParentsAreIndexed(t *testing.T) {
	s, err := store.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	err = s.TxSQL(t.Context(), func(tx *sql.Tx, _ *db.Queries) error {
		rows, err := tx.QueryContext(t.Context(), `
		SELECT m.name, fk."from" FROM sqlite_schema m JOIN pragma_foreign_key_list(m.name) fk
		WHERE m.type = 'table' AND NOT EXISTS (
			SELECT 1 FROM pragma_index_list(m.name) l JOIN pragma_index_info(l.name) i ON i.seqno = 0 AND i.name = fk."from" WHERE l.partial = 0)
		AND NOT EXISTS (SELECT 1 FROM pragma_table_info(m.name) c WHERE c.pk = 1 AND c.name = fk."from")`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var table, column string
			if err := rows.Scan(&table, &column); err != nil {
				return err
			}
			if !rarelyErased[column] {
				t.Errorf("%s.%s has no index, so erasing its parent reads the whole table", table, column)
			}
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
}
