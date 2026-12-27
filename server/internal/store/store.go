package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/whynotramaa/howzat-app/migrations"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

const (
	pragmas = "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
	layout  = "2006-01-02T15:04:05Z"
	Day     = "2006-01-02"
)

type Store struct {
	read    *sql.DB
	write   *sql.DB
	queries *db.Queries
	changes *db.Queries
}

func Open(ctx context.Context, dir string) (*Store, error) {
	dsn := "file:" + filepath.Join(dir, "app.db") + pragmas
	write, err := sql.Open("sqlite", dsn+"&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	read, err := sql.Open("sqlite", dsn+"&_pragma=query_only(1)")
	if err != nil {
		return nil, errors.Join(err, write.Close())
	}
	write.SetMaxOpenConns(1)
	read.SetMaxOpenConns(8)
	read.SetMaxIdleConns(8)
	s := &Store{read: read, write: write}
	if err := s.prepare(ctx); err != nil {
		return nil, errors.Join(err, read.Close(), write.Close())
	}
	return s, nil
}

func (s *Store) prepare(ctx context.Context) (err error) {
	if err := migrate(ctx, s.write); err != nil {
		return err
	}
	if s.changes, err = db.Prepare(ctx, s.write); err != nil {
		return err
	}
	s.queries, err = db.Prepare(ctx, s.read)
	return err
}

func (s *Store) Close() error {
	return errors.Join(s.queries.Close(), s.changes.Close(), s.read.Close(), s.write.Close())
}

func (s *Store) Q() *db.Queries { return s.queries }

func (s *Store) Tx(ctx context.Context, fn func(q *db.Queries) error) error {
	return s.TxSQL(ctx, func(_ *sql.Tx, q *db.Queries) error { return fn(q) })
}

func (s *Store) TxSQL(ctx context.Context, fn func(tx *sql.Tx, q *db.Queries) error) error {
	tx, err := s.write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx, s.changes.WithTx(tx)); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

func (s *Store) CopyTo(ctx context.Context, path string) error {
	_, err := s.write.ExecContext(ctx, "VACUUM INTO ?", path)
	return err
}

func (s *Store) Exec(ctx context.Context, query string, args ...any) error {
	_, err := s.write.ExecContext(ctx, query, args...)
	return err
}

func Stamp(t time.Time) string { return t.UTC().Format(layout) }

func ParseStamp(s string) (time.Time, error) { return time.Parse(time.RFC3339, s) }

func Missing(err error) bool { return errors.Is(err, sql.ErrNoRows) }

func migrate(ctx context.Context, w *sql.DB) error {
	if _, err := w.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_migration (name TEXT PRIMARY KEY)"); err != nil {
		return err
	}
	names, err := fs.Glob(migrations.Files, "*.sql")
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := migrateOne(ctx, w, name); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
	}
	return nil
}

func migrateOne(ctx context.Context, w *sql.DB, name string) error {
	var done int
	if err := w.QueryRowContext(ctx, "SELECT count(*) FROM schema_migration WHERE name = ?", name).Scan(&done); err != nil || done > 0 {
		return err
	}
	body, err := migrations.Files.ReadFile(name)
	if err != nil {
		return err
	}
	tx, err := w.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	for _, step := range []func() error{
		func() error { _, err := tx.ExecContext(ctx, string(body)); return err },
		func() error {
			_, err := tx.ExecContext(ctx, "INSERT INTO schema_migration VALUES (?)", name)
			return err
		},
	} {
		if err := step(); err != nil {
			return errors.Join(err, tx.Rollback())
		}
	}
	return tx.Commit()
}

func (s *Store) Table(ctx context.Context, query string, args ...any) (head []string, rows [][]any, err error) {
	found, err := s.read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer found.Close()
	if head, err = found.Columns(); err != nil {
		return nil, nil, err
	}
	for found.Next() {
		row, into := make([]any, len(head)), make([]any, len(head))
		for i := range row {
			into[i] = &row[i]
		}
		if err := found.Scan(into...); err != nil {
			return nil, nil, err
		}
		rows = append(rows, row)
	}
	return head, rows, found.Err()
}

func EraseAcademy(ctx context.Context, tx *sql.Tx, academy string) error {
	if _, err := tx.ExecContext(ctx, "PRAGMA defer_foreign_keys = ON"); err != nil {
		return err
	}
	tables, err := tablesWith(ctx, tx, "academy_id")
	if err != nil {
		return err
	}
	for _, child := range []struct{ table, key, parent string }{
		{"match_team", "match_id", "match"}, {"match_player", "match_id", "match"}, {"match_lock", "match_id", "match"}, {"match_snapshot", "match_id", "match"},
		{"match_balls", "match_id", "match"},
		{"personal_best", "match_id", "match"}, {"badge", "match_id", "match"}, {"standing", "tournament_id", "tournament"}, {"auction_snapshot", "auction_id", "auction"},
		{"announcement_recipient", "announcement_id", "announcement"},
	} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+child.table+" WHERE "+child.key+" IN (SELECT id FROM "+child.parent+" WHERE academy_id = ?)", academy); err != nil {
			return err
		}
	}
	for _, table := range tables {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE academy_id = ?", academy); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM academy WHERE id = ?", academy)
	return err
}

func tablesWith(ctx context.Context, tx *sql.Tx, column string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, "SELECT m.name FROM sqlite_schema m JOIN pragma_table_info(m.name) c ON c.name = ? WHERE m.type = 'table'", column)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func ErasePerson(ctx context.Context, tx *sql.Tx, person string) error {
	tables, err := tablesWith(ctx, tx, "person_id")
	if err != nil {
		return err
	}
	for _, table := range tables {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE person_id = ?", person); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM person WHERE id = ?", person)
	return err
}

func Forget(ctx context.Context, tx *sql.Tx, person string) error {
	for _, table := range []string{
		"person_sport",
		"guardian_consent",
		"goal",
		"nets_spell",
		"alert",
		"note_recipient",
		"availability",
		"push_subscription",
		"notification",
		"notification_setting",
		"announcement_recipient",
		"claim_code",
		"join_request",
		"problem_report",
	} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE person_id = ?", person); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, "DELETE FROM report_card_version WHERE report_id IN (SELECT id FROM report_card WHERE person_id = ?)", person)
	if err == nil {
		_, err = tx.ExecContext(ctx, "DELETE FROM report_card WHERE person_id = ?", person)
	}
	return err
}
