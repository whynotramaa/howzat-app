package progress

import (
	"slices"
	"strings"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/form"
	"github.com/whynotramaa/howzat-app/server/internal/lineup"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	latelyDays = 30
	mostPicks  = 30
)

type SuggestInput struct {
	Batches   []string `json:"batches"`
	MatchID   string   `json:"match_id"`
	Formation string   `json:"formation"`
	Pins      []string `json:"pins"`
	Removed   []string `json:"removed"`
}

type SelectionInput struct {
	Title   string        `json:"title"`
	MatchID string        `json:"match_id"`
	Batches []string      `json:"batches"`
	Picks   []lineup.Pick `json:"picks"`
}

type Selection struct {
	ID          string        `json:"id"`
	Title       string        `json:"title"`
	MatchID     string        `json:"match_id"`
	Batches     []string      `json:"batches"`
	Picks       []lineup.Pick `json:"picks"`
	CreatedAt   string        `json:"created_at"`
	PublishedAt string        `json:"published_at"`
}

func checkBatches(c *web.Context, q *db.Queries, batches []string) error {
	if len(batches) == 0 || len(batches) > 50 {
		return web.Invalid("no_batch", "Choose at least one batch.")
	}
	for _, b := range batches {
		if err := access.Batch(c, q, b); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) suggest(c *web.Context) (any, error) {
	var in SuggestInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	players, err := s.candidates(c, in)
	if err != nil {
		return nil, err
	}
	out, ok := lineup.Suggest(lineup.Request{
		Sport:     engine.SportID(c.Academy.Sport),
		Formation: in.Formation,
		Players:   players,
		Pins:      in.Pins,
		Removed:   in.Removed,
	})
	if !ok {
		return nil, web.Invalid("bad_formation", "Choose a formation with 10 outfield players, such as 4-3-3.")
	}
	return out, nil
}

func (s *Service) candidates(c *web.Context, in SuggestInput) ([]lineup.Candidate, error) {
	q := s.Store.Q()
	if err := checkBatches(c, q, in.Batches); err != nil {
		return nil, err
	}
	var absent []string
	if in.MatchID != "" {
		var err error
		if absent, err = q.AbsentFrom(c, db.AbsentFromParams{SubjectID: in.MatchID, AcademyID: c.Academy.ID}); err != nil {
			return nil, err
		}
	}
	students, err := q.ListStudents(c, db.ListStudentsParams{Sport: c.Academy.Sport, AcademyID: c.Academy.ID, Status: "active"})
	if err != nil {
		return nil, err
	}
	book, err := form.ForAcademy(c, q, c.Academy, s.Config.Form, form.Season)
	if err != nil {
		return nil, err
	}
	lately := store.Stamp(c.Now.AddDate(0, 0, -latelyDays))
	rates, err := q.AttendanceRates(c, db.AttendanceRatesParams{AcademyID: c.Academy.ID, StartsAt: lately})
	if err != nil {
		return nil, err
	}
	attendance := map[string]float64{}
	for _, r := range rates {
		attendance[r.PersonID] = 100 * float64(r.Attended) / float64(r.Total)
	}
	local := c.Now.In(zone(c.Academy))
	season, err := stampDay(local.Format("2006")+"-01-01", c.Academy, 0)
	if err != nil {
		return nil, err
	}
	sport := engine.SportID(c.Academy.Sport)
	var out []lineup.Candidate
	for _, p := range students {
		if slices.Contains(absent, p.ID) || !slices.ContainsFunc(strings.Split(p.BatchIds, ","), func(b string) bool { return slices.Contains(in.Batches, b) }) {
			continue
		}
		rows := book.Rows(p.ID)
		since := func(stamp string) []form.Row {
			end := slices.IndexFunc(rows, func(r form.Row) bool { return r.PlayedAt < stamp })
			if end < 0 {
				end = len(rows)
			}
			return rows[:end]
		}
		recent, err := form.Rate(sport, p.Role, rows[:min(len(rows), s.Config.Form.Recent)])
		if err != nil {
			return nil, err
		}
		whole, err := form.Rate(sport, p.Role, since(season))
		if err != nil {
			return nil, err
		}
		who := lineup.Candidate{ID: p.ID, Name: p.Name, Role: p.Role, SecondRole: p.SecondRole, Matches: len(rows), Lately: len(since(lately)), Fact: recent.Fact}
		if recent.Known {
			who.Recent = &recent.Value
		}
		if whole.Known {
			who.Season = &whole.Value
		}
		if rate, ok := attendance[p.ID]; ok {
			who.Attendance = &rate
		}
		out = append(out, who)
	}
	return out, nil
}

func (s *Service) selections(c *web.Context) (any, error) {
	q := s.Store.Q()
	rows, err := q.ListSelections(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	mine, err := access.Batches(c, q)
	if err != nil {
		return nil, err
	}
	out := []Selection{}
	for _, r := range rows {
		v, err := readSelection(r)
		if err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(v.Batches, func(b string) bool { return mine[b] }) {
			continue
		}
		if !c.Roles.Staff() {
			if v.PublishedAt == "" {
				continue
			}
			for i, p := range v.Picks {
				v.Picks[i] = lineup.Pick{PersonID: p.PersonID, Name: p.Name, Role: p.Role}
			}
		}
		out = append(out, v)
	}
	return out, nil
}

func readSelection(r db.Selection) (Selection, error) {
	out := Selection{ID: r.ID, Title: r.Title, MatchID: r.MatchID, CreatedAt: r.CreatedAt, PublishedAt: r.PublishedAt}
	if err := r.BatchIds.Into(&out.Batches); err != nil {
		return out, err
	}
	return out, r.Picks.Into(&out.Picks)
}

func (s *Service) checkSelection(c *web.Context, q *db.Queries, in *SelectionInput) error {
	if in.Title = strings.TrimSpace(in.Title); in.Title == "" || len(in.Title) > 80 {
		return web.Invalid("bad_title", "Give the team a short name.")
	}
	if len(in.Picks) == 0 || len(in.Picks) > mostPicks {
		return web.Invalid("no_picks", "Pick at least one player.")
	}
	if err := checkBatches(c, q, in.Batches); err != nil {
		return err
	}
	for i, p := range in.Picks {
		if err := access.Student(c, q, p.PersonID); err != nil {
			return err
		}
		person, err := q.GetPerson(c, p.PersonID)
		if err != nil {
			return err
		}
		in.Picks[i].Name = person.Name
	}
	return nil
}

func (s *Service) addSelection(c *web.Context) (any, error) {
	return s.putSelection(c, func(q *db.Queries, in SelectionInput) (string, error) {
		id := uuid.NewV7().String()
		return id, q.InsertSelection(c, db.InsertSelectionParams{
			ID: id, AcademyID: c.Academy.ID, Title: in.Title, Sport: c.Academy.Sport, MatchID: in.MatchID, BatchIds: raw.Of(in.Batches), Picks: raw.Of(in.Picks), CreatedBy: c.Viewer.PersonID, CreatedAt: store.Stamp(c.Now),
		})
	})
}

func (s *Service) saveSelection(c *web.Context) (any, error) {
	return s.putSelection(c, func(q *db.Queries, in SelectionInput) (string, error) {
		old, err := s.ownSelection(c, q)
		if err != nil {
			return "", err
		}
		return old.ID, q.UpdateSelection(c, db.UpdateSelectionParams{
			Title:     in.Title,
			MatchID:   in.MatchID,
			BatchIds:  raw.Of(in.Batches),
			Picks:     raw.Of(in.Picks),
			ID:        old.ID,
			AcademyID: c.Academy.ID,
		})
	})
}

func (s *Service) putSelection(c *web.Context, write func(*db.Queries, SelectionInput) (string, error)) (any, error) {
	var in SelectionInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	var saved db.Selection
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		if err := s.checkSelection(c, q, &in); err != nil {
			return err
		}
		id, err := write(q, in)
		if err != nil {
			return err
		}
		saved, err = q.GetSelection(c, db.GetSelectionParams{ID: id, AcademyID: c.Academy.ID})
		return err
	}); err != nil {
		return nil, err
	}
	return readSelection(saved)
}

func (s *Service) ownSelection(c *web.Context, q *db.Queries) (Selection, error) {
	r, err := q.GetSelection(c, db.GetSelectionParams{ID: c.Path("selection"), AcademyID: c.Academy.ID})
	if err != nil {
		return Selection{}, err
	}
	v, err := readSelection(r)
	if err != nil {
		return v, err
	}
	return v, checkBatches(c, q, v.Batches)
}

func (s *Service) removeSelection(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		v, err := s.ownSelection(c, q)
		if err != nil {
			return err
		}
		if v.PublishedAt != "" {
			return web.Conflict("published", "Players can already see this team.")
		}
		return q.DeleteSelection(c, db.DeleteSelectionParams{ID: v.ID, AcademyID: c.Academy.ID})
	})
}

func (s *Service) publishSelection(c *web.Context) (any, error) {
	var v Selection
	if err := s.Store.Tx(c, func(q *db.Queries) (err error) {
		if v, err = s.ownSelection(c, q); err != nil {
			return err
		}
		v.PublishedAt = store.Stamp(c.Now)
		if err := q.PublishSelection(c, db.PublishSelectionParams{PublishedAt: v.PublishedAt, ID: v.ID, AcademyID: c.Academy.ID}); err != nil {
			return err
		}
		var to []string
		for _, b := range v.Batches {
			members, err := q.BatchMembers(c, db.BatchMembersParams{BatchID: b, AcademyID: c.Academy.ID})
			if err != nil {
				return err
			}
			for _, m := range members {
				if !slices.Contains(to, m.ID) {
					to = append(to, m.ID)
				}
			}
		}
		return s.Notify.Send(c, q, notify.Message{
			Academy: c.Academy,
			People:  to,
			Kind:    notify.Announcement,
			Title:   "Team announced: " + v.Title,
			Link:    "/teams/" + v.ID,
			Dedupe:  "team/" + v.ID,
		})
	}); err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return v, nil
}
