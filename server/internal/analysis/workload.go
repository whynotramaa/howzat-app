package analysis

import (
	"context"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	netsBack = 60
	mostNets = 300
)

type NetsInput struct {
	ID       string             `json:"id"`
	PersonID string             `json:"person_id"`
	Day      string             `json:"day"`
	Balls    int                `json:"balls"`
	Pitch    []engine.PitchSpot `json:"pitch"`
}

type NetsSpell struct {
	ID    string `json:"id"`
	Day   string `json:"day"`
	Balls int    `json:"balls"`
}

type loads struct {
	work  map[string]engine.Workload
	nets  map[string][]engine.PitchSpot
	spell map[string][]NetsSpell
}

func (s *Service) loads(ctx context.Context, q *db.Queries, academy, timezone string, people []string) (loads, error) {
	out := loads{work: map[string]engine.Workload{}, nets: map[string][]engine.PitchSpot{}, spell: map[string][]NetsSpell{}}
	now, loc := s.today(timezone)
	ids, since := string(raw.Of(people)), now.AddDate(0, 0, -seasonDays)
	bowled, err := q.BowledDays(ctx, db.BowledDaysParams{People: ids, Since: store.Stamp(since), AcademyID: academy})
	if err != nil {
		return out, err
	}
	nets, err := q.NetsOf(ctx, db.NetsOfParams{People: ids, Since: since.Format(store.Day), AcademyID: academy})
	if err != nil {
		return out, err
	}
	days := map[string][]engine.LoadDay{}
	for _, b := range bowled {
		if b.PersonID != nil {
			days[*b.PersonID] = append(days[*b.PersonID], engine.LoadDay{Day: localDay(b.StartsAt, loc), Match: int(b.Balls)})
		}
	}
	for _, n := range nets {
		days[n.PersonID] = append(days[n.PersonID], engine.LoadDay{Day: n.Day, Nets: n.Balls})
		var spots []engine.PitchSpot
		if err := n.Pitch.Into(&spots); err != nil {
			return out, err
		}
		out.nets[n.PersonID] = append(out.nets[n.PersonID], spots...)
		if n.Day >= now.AddDate(0, 0, -loadDays).Format(store.Day) {
			out.spell[n.PersonID] = append(out.spell[n.PersonID], NetsSpell{ID: n.ID, Day: n.Day, Balls: n.Balls})
		}
	}
	for person, list := range days {
		if out.work[person], err = engine.WorkloadOf(list, now.Format(store.Day)); err != nil {
			return out, err
		}
	}
	return out, nil
}

func (s *Service) addNets(c *web.Context) (any, error) {
	var in NetsInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	now, _ := s.today(c.Academy.Timezone)
	day, err := time.Parse(store.Day, in.Day)
	switch {
	case engine.SportID(c.Academy.Sport) != engine.Cricket:
		return nil, web.Invalid("wrong_sport", "Nets are for cricket.")
	case err != nil || in.Day > now.Format(store.Day) || day.Before(now.AddDate(0, 0, -netsBack)):
		return nil, web.Invalid("bad_day", "Choose a day in the last 60 days.")
	case in.Balls < 1 || in.Balls > mostNets:
		return nil, web.Invalid("bad_balls", "Enter 1 to 300 balls.")
	}
	if err := engine.CheckPitch(in.Pitch, in.Balls); err != nil {
		return nil, web.Invalid("bad_pitch", err.Error())
	}
	if _, err := uuid.Parse(in.ID); err != nil {
		in.ID = uuid.NewV7().String()
	}
	if in.Pitch == nil {
		in.Pitch = []engine.PitchSpot{}
	}
	return NetsSpell{ID: in.ID, Day: in.Day, Balls: in.Balls}, s.Store.Tx(c, func(q *db.Queries) error {
		if err := access.Student(c, q, in.PersonID); err != nil {
			return err
		}
		return q.InsertNets(c, db.InsertNetsParams{
			ID: in.ID, AcademyID: c.Academy.ID, PersonID: in.PersonID, Day: in.Day, Balls: in.Balls, Pitch: raw.Of(in.Pitch), RecordedBy: c.Viewer.PersonID, RecordedAt: store.Stamp(c.Now),
		})
	})
}

func (s *Service) removeNets(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		spell, err := q.GetNets(c, db.GetNetsParams{ID: c.Path("spell"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		if err := access.Student(c, q, spell.PersonID); err != nil {
			return err
		}
		return q.DeleteNets(c, db.DeleteNetsParams{ID: spell.ID, AcademyID: c.Academy.ID})
	})
}
