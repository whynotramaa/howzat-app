package admin

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/backup"
	"github.com/whynotramaa/howzat-app/server/internal/notes"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	activeDays  = 30
	viewFor     = 30 * time.Minute
	longestText = 2000
)

type Service struct{ app.Deps }

type Academy struct {
	db.AdminAcademiesRow `tstype:",extends"`
	Bytes                int64 `json:"bytes"`
}

type Reason struct {
	Reason string `json:"reason"`
}

type Feature struct {
	Name    string   `json:"name"`
	Enabled bool     `json:"enabled"`
	Missing []string `json:"missing"`
}

type Status struct {
	Features   []Feature     `json:"features"`
	Backup     backup.Status `json:"backup"`
	FreeBytes  uint64        `json:"free_bytes"`
	TotalBytes uint64        `json:"total_bytes"`
}

type Problem struct {
	Message    string `json:"message"`
	AppVersion string `json:"app_version"`
	Device     string `json:"device"`
	SyncState  string `json:"sync_state"`
}

type ViewAs struct {
	PersonID string `json:"person_id"`
	Reason   string `json:"reason"`
}

type ViewTicket struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ExpiresAt string `json:"expires_at"`
}

func Register(r *web.Router, d app.Deps) {
	s := &Service{d}
	r.Strict("POST /problems", web.SignedIn, s.report)
	r.Handle("GET /admin/status", web.Admin, s.status)
	r.Handle("GET /admin/academies", web.Admin, s.academies)
	r.Handle("GET /admin/academies/{id}/people", web.Admin, s.people)
	r.Handle("POST /admin/academies/{id}/suspension", web.Admin, s.suspend)
	r.Handle("DELETE /admin/academies/{id}/suspension", web.Admin, s.restore)
	r.Handle("GET /admin/jobs", web.Admin, s.failed)
	r.Handle("POST /admin/jobs/{id}/retry", web.Admin, s.retry)
	r.Handle("GET /admin/problems", web.Admin, s.problems)
	r.Handle("POST /admin/problems/{id}/close", web.Admin, s.closeProblem)
	r.Handle("POST /admin/views", web.Admin, s.viewAs)
	r.Handle("DELETE /admin/views", web.Admin, s.endViews)
}

func (s *Service) status(c *web.Context) (any, error) {
	out := Status{Features: []Feature{}}
	for _, f := range s.Config.Features {
		out.Features = append(out.Features, Feature{Name: f.Name, Enabled: f.Enabled, Missing: append([]string{}, f.Missing...)})
	}
	var disk syscall.Statfs_t
	if err := syscall.Statfs(s.Config.DataDir, &disk); err != nil {
		return nil, err
	}
	size := uint64(disk.Bsize)
	out.FreeBytes, out.TotalBytes = disk.Bavail*size, disk.Blocks*size
	var err error
	out.Backup, err = backup.StatusOf(c, s.Store.Q())
	return out, err
}

func (s *Service) academies(c *web.Context) (any, error) {
	rows, err := s.Store.Q().AdminAcademies(c, store.Stamp(c.Now.AddDate(0, 0, -activeDays)))
	if err != nil {
		return nil, err
	}
	out := make([]Academy, len(rows))
	for i, r := range rows {
		size, err := sizeOf(filepath.Dir(notes.Path(s.Config.DataDir, r.ID, "any")))
		if err != nil {
			return nil, err
		}
		out[i] = Academy{r, size}
	}
	return out, nil
}

func sizeOf(dir string) (total int64, err error) {
	err = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err == nil {
			total += info.Size()
		}
		return err
	})
	return total, err
}

func (s *Service) people(c *web.Context) (any, error) {
	return s.Store.Q().AdminPeople(c, c.Path("id"))
}

func reasonOf(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 300 {
		return "", web.Invalid("reason_required", "Give a short reason.")
	}
	return text, nil
}

func (s *Service) suspend(c *web.Context) (any, error) {
	var in Reason
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	reason, err := reasonOf(in.Reason)
	if err != nil {
		return nil, err
	}
	return s.setSuspended(c, store.Stamp(c.Now), reason, "academy.suspended")
}

func (s *Service) restore(c *web.Context) (any, error) {
	return s.setSuspended(c, "", "", "academy.restored")
}

func (s *Service) setSuspended(c *web.Context, at, reason, action string) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.SuspendAcademy(c, db.SuspendAcademyParams{SuspendedAt: at, SuspendedReason: reason, ID: c.Path("id")})
		if err != nil {
			return err
		}
		if n == 0 {
			return web.NotFound()
		}
		return audit.Log(c, q, audit.Entry{
			Academy: c.Path("id"),
			Actor:   s.actor(c),
			Action:  action,
			Subject: c.Path("id"),
			Detail:  map[string]any{"reason": reason},
			At:      c.Now,
		})
	})
}

func (s *Service) actor(c *web.Context) string {
	if c.Viewer.PersonID != "" {
		return c.Viewer.PersonID
	}
	return "admin/" + c.Viewer.UserID
}

func (s *Service) failed(c *web.Context) (any, error) { return s.Store.Q().ListFailedJobs(c) }

func (s *Service) retry(c *web.Context) (any, error) {
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.RetryFailedJob(c, db.RetryFailedJobParams{DueAt: store.Stamp(c.Now), ID: c.Path("id")})
		if err == nil && n == 0 {
			err = web.NotFound()
		}
		return err
	}); err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return nil, nil
}

func (s *Service) report(c *web.Context) (any, error) {
	var in Problem
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	in.Message = strings.TrimSpace(in.Message)
	if in.Message == "" || len(in.Message) > longestText || len(in.Device) > 300 || len(in.SyncState) > longestText || len(in.AppVersion) > 60 {
		return nil, web.Invalid("bad_report", "Describe the problem in a few sentences.")
	}
	if c.Viewer.PersonID == "" {
		return nil, web.Invalid("name_required", "Enter your name first.")
	}
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		return q.InsertProblem(c, db.InsertProblemParams{
			ID:         uuid.NewV7().String(),
			PersonID:   c.Viewer.PersonID,
			Message:    in.Message,
			AppVersion: in.AppVersion,
			Device:     in.Device,
			SyncState:  in.SyncState,
			CreatedAt:  store.Stamp(c.Now),
		})
	})
}

func (s *Service) problems(c *web.Context) (any, error) { return s.Store.Q().ListProblems(c) }

func (s *Service) closeProblem(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.CloseProblem(c, db.CloseProblemParams{ClosedAt: store.Stamp(c.Now), ID: c.Path("id")})
		if err == nil && n == 0 {
			err = web.NotFound()
		}
		return err
	})
}

func (s *Service) viewAs(c *web.Context) (any, error) {
	var in ViewAs
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	reason, err := reasonOf(in.Reason)
	if err != nil {
		return nil, err
	}
	out := ViewTicket{ID: uuid.NewV7().String(), ExpiresAt: store.Stamp(c.Now.Add(viewFor))}
	return &out, s.Store.Tx(c, func(q *db.Queries) error {
		person, err := q.GetPerson(c, in.PersonID)
		if err != nil {
			return err
		}
		out.Name = person.Name
		if err := q.InsertSupportView(c, db.InsertSupportViewParams{
			ID:        out.ID,
			AdminUser: c.Viewer.UserID,
			PersonID:  person.ID,
			Reason:    reason,
			CreatedAt: store.Stamp(c.Now),
			ExpiresAt: out.ExpiresAt,
		}); err != nil {
			return err
		}
		academies, err := q.AcademiesOf(c, person.ID)
		if err != nil {
			return err
		}
		for _, a := range append(academies, "") {
			if err := audit.Log(c, q, audit.Entry{
				Academy: a,
				Actor:   s.actor(c),
				Action:  "admin.viewed_as",
				Subject: person.ID,
				Detail:  map[string]any{"reason": reason, "until": out.ExpiresAt},
				At:      c.Now,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) endViews(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		now := store.Stamp(c.Now)
		return q.EndSupportViews(c, db.EndSupportViewsParams{ExpiresAt: now, AdminUser: c.Viewer.UserID, ExpiresAt_2: now})
	})
}
