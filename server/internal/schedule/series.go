package schedule

import (
	"context"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/academy"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type SeriesInput struct {
	BatchID   string `json:"batch_id"`
	GroundID  string `json:"ground_id"`
	Title     string `json:"title"`
	Weekdays  []int  `json:"weekdays"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	StartsOn  string `json:"starts_on"`
	EndsOn    string `json:"ends_on"`
}

type HolidayInput struct {
	Day  string `json:"day"`
	Name string `json:"name"`
}

func (s *Service) series(c *web.Context) (any, error) {
	return s.Store.Q().ListSeries(c, db.ListSeriesParams{AcademyID: c.Academy.ID, Today: c.Now.UTC().Format(store.Day)})
}

func (in *SeriesInput) check() error {
	if in.Title = strings.TrimSpace(in.Title); in.Title == "" {
		in.Title = "Training"
	}
	if len(in.Weekdays) == 0 || len(in.Weekdays) > 7 {
		return web.Invalid("bad_days", "Choose at least one day.")
	}
	for _, d := range in.Weekdays {
		if d < 0 || d > 6 {
			return web.Invalid("bad_days", "Choose days of the week.")
		}
	}
	if !academy.ValidTime(in.StartTime) || !academy.ValidTime(in.EndTime) || in.StartTime >= in.EndTime {
		return web.Invalid("bad_times", "The end must be after the start.")
	}
	if _, err := time.Parse(store.Day, in.StartsOn); err != nil {
		return web.Invalid("bad_date", "Choose a start date.")
	}
	if _, err := time.Parse(store.Day, in.EndsOn); in.EndsOn != "" && (err != nil || in.EndsOn < in.StartsOn) {
		return web.Invalid("bad_date", "The end date must be after the start date.")
	}
	return nil
}

func (s *Service) addSeries(c *web.Context) (any, error) {
	var in SeriesInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(); err != nil {
		return nil, err
	}
	err := s.Store.Tx(c, func(q *db.Queries) error { return AddSeries(c, q, c.Academy, in, c.Now) })
	if err != nil {
		return nil, err
	}
	return s.series(c)
}

func AddSeries(ctx context.Context, q *db.Queries, a db.Academy, in SeriesInput, now time.Time) error {
	if _, err := q.GetBatch(ctx, db.GetBatchParams{ID: in.BatchID, AcademyID: a.ID}); err != nil {
		return err
	}
	if err := access.Ground(ctx, q, a.ID, in.GroundID); err != nil {
		return err
	}
	for _, day := range in.Weekdays {
		if err := q.InsertSeries(ctx, db.InsertSeriesParams{
			ID: uuid.NewV7().String(), AcademyID: a.ID, BatchID: in.BatchID, GroundID: in.GroundID, Title: in.Title,
			Weekday: day, StartTime: in.StartTime, EndTime: in.EndTime, StartsOn: in.StartsOn, EndsOn: in.EndsOn,
		}); err != nil {
			return err
		}
	}
	return extend(ctx, q, a, now)
}

func (s *Service) endSeries(c *web.Context) (any, error) {
	err := s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.EndSeries(c, db.EndSeriesParams{EndsOn: c.Now.UTC().AddDate(0, 0, -1).Format(store.Day), ID: c.Path("series"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		if n == 0 {
			return web.NotFound()
		}
		series := c.Path("series")
		return q.DropFutureSessions(c, db.DropFutureSessionsParams{SeriesID: &series, AcademyID: c.Academy.ID, StartsAt: store.Stamp(c.Now)})
	})
	if err != nil {
		return nil, err
	}
	return s.series(c)
}

func (s *Service) extendAll(ctx context.Context) error {
	academies, err := s.Store.Q().ActiveAcademies(ctx)
	if err != nil {
		return err
	}
	for _, a := range academies {
		if err := s.Store.Tx(ctx, func(q *db.Queries) error { return extend(ctx, q, a, s.Now()) }); err != nil {
			return err
		}
	}
	return nil
}

func extend(ctx context.Context, q *db.Queries, a db.Academy, now time.Time) error {
	loc, err := time.LoadLocation(a.Timezone)
	if err != nil {
		return err
	}
	local := now.In(loc)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	all, err := q.AllSeries(ctx, db.AllSeriesParams{AcademyID: a.ID, Today: today.Format(store.Day)})
	if err != nil {
		return err
	}
	days, err := q.ListHolidays(ctx, a.ID)
	if err != nil {
		return err
	}
	closed := map[string]bool{}
	for _, h := range days {
		closed[h.Day] = true
	}
	for _, series := range all {
		for offset := range aheadDays {
			day := today.AddDate(0, 0, offset)
			key := day.Format(store.Day)
			if int(day.Weekday()) != series.Weekday || key < series.StartsOn || series.EndsOn != "" && key > series.EndsOn || closed[key] {
				continue
			}
			if err := q.InsertSession(ctx, db.InsertSessionParams{
				ID: uuid.NewV7().String(), AcademyID: a.ID, BatchID: series.BatchID, SeriesID: &series.ID, SeriesDay: key, GroundID: series.GroundID,
				Title: series.Title, StartsAt: at(day, series.StartTime), EndsAt: at(day, series.EndTime),
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func at(day time.Time, clock string) string {
	t, _ := time.Parse("15:04", clock)
	return store.Stamp(time.Date(day.Year(), day.Month(), day.Day(), t.Hour(), t.Minute(), 0, 0, day.Location()))
}

func (s *Service) holidays(c *web.Context) (any, error) {
	return s.Store.Q().ListHolidays(c, c.Academy.ID)
}

func (s *Service) addHoliday(c *web.Context) (any, error) {
	var in HolidayInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(c.Academy.Timezone)
	if err != nil {
		return nil, err
	}
	day, err := time.ParseInLocation(store.Day, in.Day, loc)
	if in.Name = strings.TrimSpace(in.Name); err != nil || in.Name == "" {
		return nil, web.Invalid("bad_holiday", "Enter a date and a name.")
	}
	err = s.Store.Tx(c, func(q *db.Queries) error {
		if err := q.InsertHoliday(c, db.InsertHolidayParams{ID: uuid.NewV7().String(), AcademyID: c.Academy.ID, Day: in.Day, Name: in.Name}); err != nil {
			return err
		}
		sessions, err := q.SessionsOnDay(c, db.SessionsOnDayParams{
			AcademyID:  c.Academy.ID,
			StartsAt:   store.Stamp(day),
			StartsAt_2: store.Stamp(day.AddDate(0, 0, 1)),
		})
		if err != nil {
			return err
		}
		for _, session := range sessions {
			if err := s.cancelOne(c, q, c.Academy, session, in.Name); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.holidays(c)
}

func (s *Service) deleteHoliday(c *web.Context) (any, error) {
	err := s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.DeleteHoliday(c, db.DeleteHolidayParams{ID: c.Path("holiday"), AcademyID: c.Academy.ID})
		if err == nil && n == 0 {
			return web.NotFound()
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.holidays(c)
}
