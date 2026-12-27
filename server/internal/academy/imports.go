package academy

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/xuri/excelize/v2"

	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/fees"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/sheet"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	maxImport     = 2 << 20
	maxImportRows = 1000
	undoImportFor = 24 * time.Hour
)

var importColumns = []string{"Name", "Date of birth", "Role", "Batch", "Guardian name", "Guardian email"}

type ImportRow struct {
	Name          string `json:"name"`
	BirthDate     string `json:"birth_date"`
	Role          string `json:"role"`
	Batch         string `json:"batch"`
	GuardianName  string `json:"guardian_name"`
	GuardianEmail string `json:"guardian_email"`
}

type ImportCheck struct {
	ImportRow `tstype:",extends"`
	Problems  []string `json:"problems"`
	Duplicate bool     `json:"duplicate"`
}

type ImportInput struct {
	Rows []ImportRow `json:"rows"`
}

type ImportResult struct {
	ID      string `json:"id"`
	Added   int    `json:"added"`
	Skipped int    `json:"skipped"`
}

func (s *Service) importTemplate(c *web.Context) (any, error) {
	return sheet.File("students-template.xlsx", sheet.Table{
		Name: "Students",
		Head: importColumns,
		Rows: [][]any{{"Asha Example", "2012-05-31", "", "", "Ravi Example", "guardian@example.com"}},
	})
}

func (s *Service) previewImport(c *web.Context) (any, error) {
	body, err := io.ReadAll(http.MaxBytesReader(c.W, c.R.Body, maxImport))
	if err != nil {
		return nil, web.Invalid("too_large", "Use a file smaller than 2 MB.")
	}
	rows, err := readImport(body)
	if err != nil {
		return nil, err
	}
	return s.checkRows(c, s.Store.Q(), rows)
}

func (s *Service) checkImport(c *web.Context) (any, error) {
	var in ImportInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if len(in.Rows) > maxImportRows {
		return nil, web.Invalid("too_many", "Import fewer students at a time.")
	}
	return s.checkRows(c, s.Store.Q(), in.Rows)
}

func readImport(body []byte) ([]ImportRow, error) {
	bad := web.Invalid("bad_file", "Use the Excel template for this import.")
	f, err := excelize.OpenReader(bytes.NewReader(body), excelize.Options{UnzipSizeLimit: 32 << 20, UnzipXMLSizeLimit: 16 << 20})
	if err != nil {
		return nil, bad
	}
	defer f.Close()
	cells, err := f.GetRows(f.GetSheetName(0), excelize.Options{RawCellValue: true})
	if err != nil || len(cells) == 0 {
		return nil, bad
	}
	at := map[string]int{}
	for i, title := range cells[0] {
		at[strings.ToLower(strings.TrimSpace(title))] = i
	}
	for _, required := range importColumns[:2] {
		if _, ok := at[strings.ToLower(required)]; !ok {
			return nil, bad
		}
	}
	if len(cells)-1 > maxImportRows {
		return nil, web.Invalid("too_many_rows", fmt.Sprintf("Import up to %d students at a time.", maxImportRows))
	}
	var rows []ImportRow
	for _, line := range cells[1:] {
		cell := func(title string) string {
			if i, ok := at[strings.ToLower(title)]; ok && i < len(line) {
				return strings.TrimSpace(line[i])
			}
			return ""
		}
		row := ImportRow{
			Name: strings.Join(strings.Fields(cell("Name")), " "), BirthDate: readDate(cell("Date of birth")),
			Role: strings.ReplaceAll(strings.ToLower(cell("Role")), " ", "_"), Batch: cell("Batch"),
			GuardianName: cell("Guardian name"), GuardianEmail: cell("Guardian email"),
		}
		if row != (ImportRow{}) {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func readDate(v string) string {
	var serial float64
	if _, err := fmt.Sscanf(v, "%g", &serial); err == nil && !strings.ContainsAny(v, "-/") {
		if t, err := excelize.ExcelDateToTime(serial, false); err == nil {
			return t.Format(store.Day)
		}
	}
	for _, layout := range []string{store.Day, "02/01/2006", "2/1/2006", "02-01-2006"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t.Format(store.Day)
		}
	}
	return v
}

func (s *Service) checkRows(c *web.Context, q *db.Queries, rows []ImportRow) ([]ImportCheck, error) {
	batches, err := q.ListBatches(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	out := []ImportCheck{}
	seen := map[string]bool{}
	for _, r := range rows {
		check := ImportCheck{ImportRow: r, Problems: []string{}}
		in := StudentInput{Name: r.Name, BirthDate: r.BirthDate, Role: r.Role}
		if err := in.check(c.Academy.Sport, c.Now); err != nil {
			check.Problems = append(check.Problems, message(err))
		}
		if r.Batch != "" && batchNamed(batches, r.Batch) == "" {
			check.Problems = append(check.Problems, "There is no batch called "+r.Batch+".")
		}
		key := strings.ToLower(r.Name) + "|" + r.BirthDate
		same, err := q.FindStudent(c, db.FindStudentParams{AcademyID: c.Academy.ID, Name: r.Name, BirthDate: r.BirthDate})
		if err != nil {
			return nil, err
		}
		check.Duplicate = len(same) > 0 || seen[key]
		seen[key] = true
		out = append(out, check)
	}
	return out, nil
}

func message(err error) string {
	if e, ok := err.(*web.Error); ok {
		return e.Message
	}
	return err.Error()
}

func batchNamed(batches []db.ListBatchesRow, name string) string {
	i := slices.IndexFunc(batches, func(b db.ListBatchesRow) bool { return strings.EqualFold(b.Name, name) })
	if i < 0 {
		return ""
	}
	return batches[i].ID
}

func (s *Service) runImport(c *web.Context) (any, error) {
	var in ImportInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if len(in.Rows) == 0 || len(in.Rows) > maxImportRows {
		return nil, web.Invalid("no_rows", "There are no students to import.")
	}
	out := ImportResult{ID: uuid.NewV7().String()}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		checks, err := s.checkRows(c, q, in.Rows)
		if err != nil {
			return err
		}
		batches, err := q.ListBatches(c, c.Academy.ID)
		if err != nil {
			return err
		}
		added := []string{}
		for i, r := range checks {
			if r.Duplicate {
				out.Skipped++
				continue
			}
			if len(r.Problems) > 0 {
				return web.Invalid("bad_row", fmt.Sprintf("Row %d: %s", i+1, r.Problems[0]))
			}
			student := StudentInput{Name: r.Name, BirthDate: r.BirthDate, Role: r.Role, GuardianName: r.GuardianName, GuardianEmail: r.GuardianEmail}
			if id := batchNamed(batches, r.Batch); id != "" {
				student.Batches = []string{id}
			}
			id, err := InsertStudent(c, q, c.Academy, student, c.Now)
			if err != nil {
				return err
			}
			added = append(added, id)
		}
		out.Added = len(added)
		if out.Added == 0 {
			return nil
		}
		if err := q.InsertImport(c, db.InsertImportParams{
			ID:        out.ID,
			AcademyID: c.Academy.ID,
			People:    raw.Of(added),
			CreatedBy: c.Viewer.PersonID,
			CreatedAt: store.Stamp(c.Now),
		}); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{
			Academy: c.Academy.ID,
			Actor:   c.Viewer.PersonID,
			Action:  "students.imported",
			Subject: out.ID,
			Detail:  map[string]any{"added": out.Added},
			At:      c.Now,
		})
	})
	return out, err
}

type ImportSummary struct {
	ID        string `json:"id"`
	Added     int    `json:"added"`
	CreatedAt string `json:"created_at"`
	CanUndo   bool   `json:"can_undo"`
	Undone    bool   `json:"undone"`
}

func (s *Service) imports(c *web.Context) (any, error) {
	rows, err := s.Store.Q().ListImports(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	out := []ImportSummary{}
	for _, r := range rows {
		var ids []string
		if err := r.People.Into(&ids); err != nil {
			return nil, err
		}
		out = append(out, ImportSummary{ID: r.ID, Added: len(ids), CreatedAt: r.CreatedAt, Undone: r.UndoneAt != "", CanUndo: r.UndoneAt == "" && undoable(r, c.Now)})
	}
	return out, nil
}

func undoable(r db.ImportBatch, now time.Time) bool {
	at, err := store.ParseStamp(r.CreatedAt)
	return err == nil && now.Sub(at) < undoImportFor
}

func (s *Service) undoImport(c *web.Context) (any, error) {
	err := s.Store.Tx(c, func(q *db.Queries) error {
		r, err := q.GetImport(c, db.GetImportParams{ID: c.Path("import"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		if r.UndoneAt != "" || !undoable(r, c.Now) {
			return web.Conflict("too_late", "An import can be undone once, within 24 hours.")
		}
		var ids []string
		if err := r.People.Into(&ids); err != nil {
			return err
		}
		at := store.Stamp(c.Now)
		for _, id := range ids {
			if err := s.removeImported(c, q, id, at); err != nil {
				return err
			}
		}
		if err := fees.Settle(c, q, c.Academy, c.Now); err != nil {
			return err
		}
		if err := q.UndoImport(c, db.UndoImportParams{UndoneAt: at, ID: r.ID}); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{Academy: c.Academy.ID, Actor: c.Viewer.PersonID, Action: "students.import_undone", Subject: r.ID, At: c.Now})
	})
	if err != nil {
		return nil, err
	}
	return s.imports(c)
}

func (s *Service) removeImported(c *web.Context, q *db.Queries, id, at string) error {
	if _, err := q.GetLinkByPerson(c, id); err == nil {
		return nil
	} else if !store.Missing(err) {
		return err
	}
	if _, err := q.SetMembership(c, db.SetMembershipParams{Status: "left", Now: at, AcademyID: c.Academy.ID, PersonID: id, Role: string(web.Player)}); err != nil {
		return err
	}
	return q.LeaveAllBatches(c, db.LeaveAllBatchesParams{LeftAt: at, AcademyID: c.Academy.ID, PersonID: id})
}
