package academy

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/pdf"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	joinCodeLength = 6
	maxLogo        = 1 << 20
	maxLogoSide    = 4096
)

type Service struct {
	app.Deps
}

type NewAcademy struct {
	Name     string   `json:"name"`
	City     string   `json:"city"`
	Sport    string   `json:"sport"`
	Timezone string   `json:"timezone"`
	Currency string   `json:"currency"`
	Crest    raw.JSON `json:"crest,omitempty" tstype:"Crest"`
}

type AcademyChange struct {
	Name         string   `json:"name"`
	City         string   `json:"city"`
	Timezone     string   `json:"timezone"`
	Accent       string   `json:"accent"`
	Crest        raw.JSON `json:"crest" tstype:"Crest"`
	AudioDays    int      `json:"audio_days"`
	FeeReminders bool     `json:"fee_reminders"`
}

type Overview struct {
	Students       int         `json:"students"`
	Attendance     *int        `json:"attendance"`
	AttendancePrev *int        `json:"attendance_prev"`
	Outstanding    int         `json:"outstanding"`
	OverdueCount   int         `json:"overdue_count"`
	Joins          int         `json:"joins"`
	HeldEmails     int         `json:"held_emails"`
	Upcoming       int         `json:"upcoming"`
	Coaches        []CoachView `json:"coaches"`
}

func Register(r *web.Router, d app.Deps) *Service {
	s := &Service{Deps: d}
	r.Handle("POST /academies", web.Ready, s.create)
	r.Academy("GET ", web.Player, s.show)
	r.Academy("PATCH ", web.Head, s.update)
	r.Academy("POST /join-code", web.Head, s.newJoinCode)
	r.Academy("GET /logo", web.Player, s.logo)
	r.Academy("PUT /logo", web.Head, s.putLogo)
	r.Academy("GET /overview", web.Head, s.overview)
	r.Academy("GET /audit", web.Head, s.auditLog)

	r.Academy("GET /batches", web.Player, s.batches)
	r.Academy("POST /batches", web.Head, s.addBatch)
	r.Academy("PATCH /batches/{batch}", web.Head, s.updateBatch)
	r.Academy("DELETE /batches/{batch}", web.Head, s.archiveBatch)
	r.Academy("GET /batches/{batch}/members", web.Coach, s.batchMembers)

	r.Academy("GET /grounds", web.Player, s.grounds)
	r.Academy("POST /grounds", web.Head, s.addGround)
	r.Academy("PATCH /grounds/{ground}", web.Head, s.updateGround)
	r.Academy("DELETE /grounds/{ground}", web.Head, s.archiveGround)

	r.Academy("GET /people", web.Coach, s.squad)
	r.Academy("POST /people", web.Head, s.addStudent)
	r.Academy("GET /people/{person}", web.Player, s.student)
	r.Academy("PATCH /people/{person}", web.Head, s.updateStudent)
	r.Academy("PUT /people/{person}/status", web.Head, s.setStatus)
	r.Academy("POST /people/{person}/claim-code", web.Head, s.claimCode)
	r.Academy("PUT /people/{person}/consent", web.Head, s.paperConsent)

	r.Academy("GET /coaches", web.Coach, s.coaches)
	r.Academy("PATCH /coaches/{person}", web.Head, s.updateCoach)
	r.Academy("DELETE /coaches/{person}", web.Head, s.removeCoach)
	r.Academy("GET /invites", web.Head, s.invites)
	r.Academy("POST /invites", web.Head, s.invite)
	r.Academy("DELETE /invites/{invite}", web.Head, s.cancelInvite)
	r.Strict("GET /invites/{token}", web.Open, s.showInvite)
	r.Strict("POST /invites/{token}", web.Ready, s.acceptInvite)

	r.Strict("GET /join/{code}", web.Open, s.showJoin)
	r.Strict("POST /join", web.Ready, s.join)
	r.Academy("GET /join-requests", web.Coach, s.joinRequests)
	r.Academy("POST /join-requests/{request}/{action}", web.Coach, s.decideJoin)

	r.Academy("GET /imports", web.Head, s.imports)
	r.Academy("GET /imports/template", web.Head, s.importTemplate)
	r.Academy("POST /imports/preview", web.Head, s.previewImport)
	r.Academy("POST /imports/check", web.Head, s.checkImport)
	r.Academy("POST /imports", web.Head, s.runImport)
	r.Academy("POST /imports/{import}/undo", web.Head, s.undoImport)

	r.Academy("GET /announcements", web.Player, s.announcements)
	r.Academy("POST /announcements", web.Coach, s.announce)
	r.Academy("POST /announcements/seen", web.Player, s.seeAnnouncements)
	return s
}

func (s *Service) create(c *web.Context) (any, error) {
	var in NewAcademy
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	a, err := s.newAcademy(c, in)
	if err != nil {
		return nil, err
	}
	err = s.Store.Tx(c, func(q *db.Queries) error {
		if err := Insert(c, q, a); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{Academy: a.ID, Actor: c.Viewer.PersonID, Action: "academy.created", Subject: a.ID, At: c.Now})
	})
	return a, err
}

func (s *Service) newAcademy(c *web.Context, in NewAcademy) (db.Academy, error) {
	name, city := strings.TrimSpace(in.Name), strings.TrimSpace(in.City)
	switch {
	case name == "" || len(name) > 80:
		return db.Academy{}, web.Invalid("bad_name", "Enter the academy's name.")
	case city == "" || len(city) > 80:
		return db.Academy{}, web.Invalid("bad_city", "Enter the city.")
	case !s.Config.SportEnabled(engine.SportID(in.Sport)):
		return db.Academy{}, web.Invalid("sport_unavailable", "That sport isn't available yet.")
	case len(in.Currency) != 3 || strings.ToUpper(in.Currency) != in.Currency:
		return db.Academy{}, web.Invalid("bad_currency", "Choose a currency.")
	}
	if err := checkZone(in.Timezone); err != nil {
		return db.Academy{}, err
	}
	if len(in.Crest) == 0 {
		in.Crest = raw.JSON("{}")
	}
	return db.Academy{
		ID: uuid.NewV7().String(), Name: name, City: city, Sport: in.Sport, Timezone: in.Timezone, Currency: in.Currency,
		JoinCode: secret.Code(joinCodeLength), Crest: in.Crest, AudioDays: s.Config.AudioRetentionDays, FeeReminders: true,
		CreatedBy: c.Viewer.PersonID, CreatedAt: store.Stamp(c.Now),
	}, nil
}

func checkZone(zone string) error {
	if _, err := time.LoadLocation(zone); err != nil || zone == "" || zone == "Local" {
		return web.Invalid("bad_timezone", "Choose a time zone.")
	}
	return nil
}

func (s *Service) show(c *web.Context) (any, error) {
	if !c.Roles.Head {
		c.Academy.JoinCode = ""
	}
	return c.Academy, nil
}

func (s *Service) update(c *web.Context) (any, error) {
	var in AcademyChange
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.City) == "" {
		return nil, web.Invalid("bad_name", "Enter the academy's name and city.")
	}
	if err := checkZone(in.Timezone); err != nil {
		return nil, err
	}
	if in.AudioDays < 1 || in.AudioDays > s.Config.AudioRetentionDays {
		return nil, web.Invalid("bad_audio_days", "Voice clips can be kept for less time, not longer.")
	}
	accent, err := ReadableAccent(in.Accent)
	if err != nil {
		return nil, err
	}
	err = s.Store.Tx(c, func(q *db.Queries) error {
		return q.UpdateAcademy(c, db.UpdateAcademyParams{
			Name: strings.TrimSpace(in.Name), City: strings.TrimSpace(in.City), Timezone: in.Timezone, Accent: accent,
			Crest: in.Crest, AudioDays: in.AudioDays, FeeReminders: in.FeeReminders, ID: c.Academy.ID,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().GetAcademy(c, c.Academy.ID)
}

func (s *Service) newJoinCode(c *web.Context) (any, error) {
	code := secret.Code(joinCodeLength)
	err := s.Store.Tx(c, func(q *db.Queries) error {
		return q.SetJoinCode(c, db.SetJoinCodeParams{JoinCode: code, ID: c.Academy.ID})
	})
	return map[string]string{"join_code": code}, err
}

func (s *Service) logoPath(academy string) string {
	return filepath.Join(s.Config.DataDir, "logos", academy)
}

func (s *Service) logo(c *web.Context) (any, error) {
	body, err := Logo(s.Config.DataDir, c.Academy)
	if err != nil {
		return nil, err
	}
	return web.File{Type: c.Academy.LogoType, Body: body}, nil
}

func Logo(dataDir string, a db.Academy) ([]byte, error) {
	if a.LogoType == "" {
		return nil, web.NotFound()
	}
	return os.ReadFile(filepath.Join(dataDir, "logos", a.ID))
}

func (s *Service) putLogo(c *web.Context) (any, error) {
	body, err := io.ReadAll(http.MaxBytesReader(c.W, c.R.Body, maxLogo))
	if err != nil {
		return nil, web.Invalid("too_large", "Use a logo smaller than 1 MB.")
	}
	kind := http.DetectContentType(body)
	size, _, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil || (kind != "image/png" && kind != "image/jpeg") || size.Width > maxLogoSide || size.Height > maxLogoSide {
		return nil, web.Invalid("bad_image", "Use a PNG or JPEG logo.")
	}
	if err := os.MkdirAll(filepath.Join(s.Config.DataDir, "logos"), 0o750); err != nil {
		return nil, err
	}
	if err := os.WriteFile(s.logoPath(c.Academy.ID), body, 0o600); err != nil {
		return nil, err
	}
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		return q.SetAcademyLogo(c, db.SetAcademyLogoParams{LogoType: kind, ID: c.Academy.ID})
	})
}

func (s *Service) auditLog(c *web.Context) (any, error) {
	return s.Store.Q().ListAudit(c, db.ListAuditParams{AcademyID: c.Academy.ID, Before: c.Query("before"), Most: int64(c.QueryInt("limit", 50, 100))})
}

func (s *Service) batches(c *web.Context) (any, error) {
	q := s.Store.Q()
	all, err := q.ListBatches(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	coaches, err := q.ListBatchCoaches(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	mine, err := access.Batches(c, q)
	if err != nil {
		return nil, err
	}
	out := []BatchView{}
	for _, b := range all {
		if !mine[b.ID] {
			continue
		}
		view := BatchView{ListBatchesRow: b, Coaches: []PersonRef{}}
		for _, coach := range coaches {
			if coach.BatchID == b.ID {
				view.Coaches = append(view.Coaches, PersonRef{ID: coach.PersonID, Name: coach.Name})
			}
		}
		out = append(out, view)
	}
	return out, nil
}

func Brand(dataDir string, a db.Academy) (pdf.Brand, error) {
	logo, err := Logo(dataDir, a)
	if a.LogoType == "" {
		logo, err = nil, nil
	}
	return pdf.Brand{Name: a.Name, Place: a.City, Accent: a.Accent, Logo: logo, LogoType: a.LogoType}, err
}
