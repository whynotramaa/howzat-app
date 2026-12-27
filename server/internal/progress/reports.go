package progress

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/pdf"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/tags"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	mostRatings    = 8
	longestComment = 2000
	longestRange   = 366 * 24 * time.Hour
	reportEmailJob = "report.email"
)

type ReportsInput struct {
	People  []string `json:"people"`
	BatchID string   `json:"batch_id"`
	FromDay string   `json:"from_day"`
	ToDay   string   `json:"to_day"`
}

type Rating struct {
	Skill string `json:"skill"`
	Label string `json:"label"`
	Score int    `json:"score"`
}

type ReportEdit struct {
	Ratings []Rating `json:"ratings"`
	Comment string   `json:"comment"`
}

type Turnout struct {
	Attended int  `json:"attended"`
	Total    int  `json:"total"`
	Percent  *int `json:"percent"`
}

type ReportStat struct {
	engine.Stat `tstype:",extends"`
	Before      string `json:"before"`
}

type TagFact struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

type ReportContent struct {
	Academy    string       `json:"academy"`
	City       string       `json:"city"`
	Player     string       `json:"player"`
	Sport      string       `json:"sport"`
	FromDay    string       `json:"from_day"`
	ToDay      string       `json:"to_day"`
	Matches    int          `json:"matches"`
	Attendance Turnout      `json:"attendance"`
	Previous   Turnout      `json:"previous"`
	Stats      []ReportStat `json:"stats"`
	Tags       []TagFact    `json:"tags"`
	Goals      []Goal       `json:"goals"`
	Ratings    []Rating     `json:"ratings"`
	Comment    string       `json:"comment"`
	Coach      string       `json:"coach"`
}

type Report struct {
	ID          string                     `json:"id"`
	PersonID    string                     `json:"person_id"`
	Version     int                        `json:"version"`
	PublishedAt string                     `json:"published_at"`
	Content     ReportContent              `json:"content"`
	Versions    []db.ListReportVersionsRow `json:"versions"`
}

type reportJob struct {
	Report string `json:"report"`
}

func (s *Service) addReports(c *web.Context) (any, error) {
	var in ReportsInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	from, err := dayStart(in.FromDay, c.Academy)
	to, toErr := dayStart(in.ToDay, c.Academy)
	if err != nil || toErr != nil || to.Before(from) || to.Sub(from) > longestRange || from.After(c.Now) {
		return nil, web.Invalid("bad_range", "Choose a start and end date within one year.")
	}
	ids := []string{}
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		if in.BatchID != "" {
			if err := access.Batch(c, q, in.BatchID); err != nil {
				return err
			}
			members, err := q.BatchMembers(c, db.BatchMembersParams{BatchID: in.BatchID, AcademyID: c.Academy.ID})
			if err != nil {
				return err
			}
			in.People = nil
			for _, m := range members {
				in.People = append(in.People, m.ID)
			}
		}
		if len(in.People) == 0 || len(in.People) > 200 {
			return web.Invalid("no_one", "Choose a player or a batch.")
		}
		for _, person := range in.People {
			if err := access.Student(c, q, person); err != nil {
				return err
			}
			id := uuid.NewV7().String()
			if err := q.InsertReport(c, db.InsertReportParams{
				ID:        id,
				AcademyID: c.Academy.ID,
				PersonID:  person,
				Sport:     c.Academy.Sport,
				FromDay:   in.FromDay,
				ToDay:     in.ToDay,
				CreatedBy: c.Viewer.PersonID,
				CreatedAt: store.Stamp(c.Now),
			}); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return map[string][]string{"ids": ids}, nil
}

func (s *Service) reports(c *web.Context) (any, error) {
	rows, err := s.Store.Q().ListReports(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	person := c.Query("person")
	out := []db.ListReportsRow{}
	for _, r := range rows {
		if (person == "" || person == r.PersonID) && access.Student(c, s.Store.Q(), r.PersonID) == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *Service) load(c *web.Context, q *db.Queries) (db.ReportCard, error) {
	r, err := q.GetReport(c, db.GetReportParams{ID: c.Path("report"), AcademyID: c.Academy.ID})
	if err != nil {
		return r, err
	}
	return r, access.Student(c, q, r.PersonID)
}

func (s *Service) report(c *web.Context) (any, error) {
	r, err := s.load(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	return s.reportView(c, s.Store.Q(), r)
}

func (s *Service) reportView(c *web.Context, q *db.Queries, r db.ReportCard) (Report, error) {
	out := Report{ID: r.ID, PersonID: r.PersonID, Version: r.Version}
	var err error
	if out.Versions, err = q.ListReportVersions(c, db.ListReportVersionsParams{ReportID: r.ID, AcademyID: r.AcademyID}); err != nil {
		return out, err
	}
	if len(out.Versions) > 0 {
		out.PublishedAt = out.Versions[0].PublishedAt
	}
	if want := c.QueryInt("version", 0, r.Version); want > 0 {
		v, err := q.GetReportVersion(c, db.GetReportVersionParams{ReportID: r.ID, Version: want, AcademyID: r.AcademyID})
		if err != nil {
			return out, err
		}
		out.Version, out.PublishedAt = v.Version, v.PublishedAt
		return out, v.Content.Into(&out.Content)
	}
	out.Content, err = s.content(c, q, r)
	return out, err
}

func (s *Service) saveReport(c *web.Context) (any, error) {
	var in ReportEdit
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	book, err := tags.New(engine.SportID(c.Academy.Sport))
	if err != nil {
		return nil, err
	}
	if len(in.Ratings) > mostRatings {
		return nil, web.Invalid("too_many", "Rate up to 8 skills.")
	}
	for i, r := range in.Ratings {
		in.Ratings[i].Label = book.Label(r.Skill)
		if in.Ratings[i].Label == "" || r.Score < 1 || r.Score > 5 || slices.ContainsFunc(in.Ratings[:i], func(o Rating) bool { return o.Skill == r.Skill }) {
			return nil, web.Invalid("bad_rating", "Rate each skill once, from 1 to 5.")
		}
	}
	if in.Comment = strings.TrimSpace(in.Comment); len(in.Comment) > longestComment {
		return nil, web.Invalid("too_long", "Shorten the comment a little.")
	}
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		r, err := s.load(c, q)
		if err != nil {
			return err
		}
		return q.SaveReport(c, db.SaveReportParams{Ratings: raw.Of(in.Ratings), Comment: in.Comment, ID: r.ID, AcademyID: r.AcademyID})
	}); err != nil {
		return nil, err
	}
	return s.report(c)
}

func (s *Service) removeReport(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		r, err := s.load(c, q)
		if err != nil {
			return err
		}
		if r.Version > 0 {
			return web.Conflict("published", "This report has been published. It can be updated but not deleted.")
		}
		return q.DeleteReport(c, db.DeleteReportParams{ID: r.ID, AcademyID: r.AcademyID})
	})
}

func (s *Service) publishReport(c *web.Context) (any, error) {
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		r, err := s.load(c, q)
		if err != nil {
			return err
		}
		content, err := s.content(c, q, r)
		if err != nil {
			return err
		}
		version, err := q.BumpReport(c, db.BumpReportParams{ID: r.ID, AcademyID: r.AcademyID})
		if err != nil {
			return err
		}
		if err := q.InsertReportVersion(c, db.InsertReportVersionParams{
			ReportID:    r.ID,
			Version:     version,
			AcademyID:   r.AcademyID,
			Content:     raw.Of(content),
			PublishedBy: c.Viewer.PersonID,
			PublishedAt: store.Stamp(c.Now),
		}); err != nil {
			return err
		}
		if err := audit.Log(c, q, audit.Entry{
			Academy: r.AcademyID,
			Actor:   c.Viewer.PersonID,
			Action:  "report.published",
			Subject: r.PersonID,
			Detail:  map[string]any{"report": r.ID, "version": version},
			At:      c.Now,
		}); err != nil {
			return err
		}
		title := "Your report card is ready"
		if version > 1 {
			title = "Your report card was updated"
		}
		dedupe := fmt.Sprintf("report/%s/%d", r.ID, version)
		if err := s.Notify.Send(c, q, notify.Message{
			Academy: c.Academy,
			People:  []string{r.PersonID},
			Kind:    notify.Report,
			Title:   title,
			Body:    pdf.Between(r.FromDay, r.ToDay),
			Link:    "/reports/" + r.ID,
			Dedupe:  dedupe,
		}); err != nil {
			return err
		}
		if c.Academy.IsDemo {
			return nil
		}
		return s.Jobs.Add(c, q, reportEmailJob, dedupe, reportJob{r.ID}, c.Now)
	}); err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.report(c)
}

func (s *Service) emailReport(ctx context.Context, payload raw.JSON) error {
	var job reportJob
	if err := payload.Into(&job); err != nil {
		return err
	}
	q := s.Store.Q()
	r, err := q.GetReportAnywhere(ctx, job.Report)
	if err != nil {
		return err
	}
	link, err := q.GetLinkByPerson(ctx, r.PersonID)
	if store.Missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	muted, err := q.ListMuted(ctx, r.PersonID)
	if err != nil || slices.Contains(muted, string(notify.Report)) {
		return err
	}
	a, err := q.GetAcademy(ctx, r.AcademyID)
	if err != nil {
		return err
	}
	to, err := s.accounts.Email(ctx, link.UserID)
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *db.Queries) error {
		return s.Notify.QueueEmail(ctx, q, notify.Email{
			Academy: a.ID, Priority: notify.Reports, To: to, Subject: "Your report card from " + a.Name,
			Body: "A new report card is ready. Sign in to read it.", Link: s.Link("/reports/" + r.ID),
		})
	})
}

func (s *Service) content(ctx context.Context, q *db.Queries, r db.ReportCard) (ReportContent, error) {
	out := ReportContent{
		Sport:   r.Sport,
		FromDay: r.FromDay,
		ToDay:   r.ToDay,
		Comment: r.Comment,
		Stats:   []ReportStat{},
		Tags:    []TagFact{},
		Goals:   []Goal{},
		Ratings: []Rating{},
	}
	a, err := q.GetAcademy(ctx, r.AcademyID)
	if err != nil {
		return out, err
	}
	out.Academy, out.City = a.Name, a.City
	if err := r.Ratings.Into(&out.Ratings); err != nil {
		return out, err
	}
	person, err := q.GetPerson(ctx, r.PersonID)
	if err != nil {
		return out, err
	}
	coach, err := q.GetPerson(ctx, r.CreatedBy)
	if err != nil {
		return out, err
	}
	out.Player, out.Coach = person.Name, coach.Name
	from, err := dayStart(r.FromDay, a)
	if err != nil {
		return out, err
	}
	last, err := dayStart(r.ToDay, a)
	if err != nil {
		return out, err
	}
	until := last.AddDate(0, 0, 1)
	before := from.Add(-until.Sub(from))
	if out.Attendance, err = turnout(ctx, q, r, from, until); err != nil {
		return out, err
	}
	if out.Previous, err = turnout(ctx, q, r, before, from); err != nil {
		return out, err
	}
	played, err := countedMatches(ctx, q, r.PersonID, r.AcademyID, r.Sport)
	if err != nil {
		return out, err
	}
	now, then := totalBetween(played, store.Stamp(from), store.Stamp(until)), totalBetween(played, store.Stamp(before), store.Stamp(from))
	out.Matches = now["matches"]
	if out.Matches > 0 {
		out.Stats = compare(engine.SportID(r.Sport), now, then)
	}
	if out.Tags, err = tagFacts(ctx, q, r, from, until); err != nil {
		return out, err
	}
	out.Goals, err = goalsOf(ctx, q, r.PersonID, r.AcademyID)
	return out, err
}

func turnout(ctx context.Context, q *db.Queries, r db.ReportCard, from, until time.Time) (Turnout, error) {
	days, err := q.AttendanceOf(ctx, db.AttendanceOfParams{PersonID: r.PersonID, AcademyID: r.AcademyID, Since: store.Stamp(from), Until: store.Stamp(until)})
	out := Turnout{Total: len(days)}
	for _, d := range days {
		if d.Status != "absent" {
			out.Attended++
		}
	}
	if out.Total > 0 {
		pct := 100 * out.Attended / out.Total
		out.Percent = &pct
	}
	return out, err
}

func compare(sport engine.SportID, now, then map[string]int) []ReportStat {
	out := []ReportStat{}
	earlier := engine.Derive(sport, then)
	for _, stat := range engine.Derive(sport, now) {
		if stat.Value == nil || *stat.Value == 0 {
			continue
		}
		row := ReportStat{Stat: stat}
		if i := slices.IndexFunc(earlier, func(e engine.Stat) bool { return e.Key == stat.Key }); then["matches"] > 0 && i >= 0 {
			row.Before = earlier[i].Text
		}
		out = append(out, row)
	}
	return out
}

func tagFacts(ctx context.Context, q *db.Queries, r db.ReportCard, from, until time.Time) ([]TagFact, error) {
	rows, err := q.TagTrend(ctx, db.TagTrendParams{PersonID: r.PersonID, AcademyID: r.AcademyID, RecordedAt: store.Stamp(from), RecordedAt_2: store.Stamp(until)})
	if err != nil {
		return nil, err
	}
	book, err := tags.New(engine.SportID(r.Sport))
	if err != nil {
		return nil, err
	}
	slices.Reverse(rows)
	type key struct{ skill, direction string }
	months := map[key][]string{}
	total := map[key]int64{}
	var order []key
	for _, t := range rows {
		k := key{t.Skill, t.Direction}
		if months[k] == nil {
			order = append(order, k)
		}
		month, err := time.Parse("2006-01", t.Month)
		if err != nil {
			return nil, err
		}
		months[k] = append(months[k], times(t.Hits)+" in "+month.Format("January"))
		total[k] += t.Hits
	}
	slices.SortStableFunc(order, func(a, b key) int { return cmp.Compare(total[b], total[a]) })
	out := []TagFact{}
	for _, k := range order {
		out = append(out, TagFact{Label: book.Label(k.skill), Text: tags.DirectionLabels[k.direction] + " " + strings.Join(months[k], ", ")})
	}
	return out, nil
}

func times(n int64) string {
	switch n {
	case 1:
		return "once"
	case 2:
		return "twice"
	}
	return fmt.Sprintf("%d times", n)
}

func (s *Service) myReports(c *web.Context) (any, error) {
	return s.Store.Q().ListPersonReports(c, db.ListPersonReportsParams{PersonID: c.Viewer.PersonID})
}

func (s *Service) published(c *web.Context) (Report, db.ReportCardVersion, error) {
	v, err := s.Store.Q().PublishedReport(c, db.PublishedReportParams{ID: c.Path("report"), PersonID: c.Viewer.PersonID})
	if err != nil {
		return Report{}, v, err
	}
	out := Report{ID: v.ReportID, PersonID: c.Viewer.PersonID, Version: v.Version, PublishedAt: v.PublishedAt, Versions: []db.ListReportVersionsRow{}}
	return out, v, v.Content.Into(&out.Content)
}

func (s *Service) myReport(c *web.Context) (any, error) {
	out, _, err := s.published(c)
	return out, err
}
