package demo

import (
	"slices"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/fees"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/schedule"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/tags"
)

const monthlyFee = 250000

func (g *garden) clock(day time.Time, text string) time.Time {
	at, err := time.Parse("15:04", text)
	if err != nil {
		return day
	}
	return time.Date(day.Year(), day.Month(), day.Day(), at.Hour(), at.Minute(), 0, 0, g.loc)
}

func (g *garden) sessions(b batch) []time.Time {
	var out []time.Time
	for day := g.start.AddDate(0, 0, 1); day.Before(g.today); day = day.AddDate(0, 0, 1) {
		if slices.Contains(b.days, int(day.Weekday())) {
			out = append(out, day)
		}
	}
	return out
}

func (g *garden) train() error {
	plan := uuid.NewV7().String()
	if err := g.q.InsertPlan(g, db.InsertPlanParams{
		ID:        plan,
		AcademyID: g.academy.ID,
		Title:     "Match week",
		CreatedBy: g.coaches[0],
		CreatedAt: g.academy.CreatedAt,
	}); err != nil {
		return err
	}
	for i, d := range g.story.drills {
		if err := g.q.InsertDrill(g, db.InsertDrillParams{
			PlanID:    plan,
			Position:  i,
			AcademyID: g.academy.ID,
			Title:     d.title,
			Minutes:   d.minutes,
			Skill:     d.skill,
		}); err != nil {
			return err
		}
	}
	for _, b := range g.batches {
		days := g.sessions(b)
		for i, day := range days {
			if err := g.register(b, day, plan, len(days)-i); err != nil {
				return err
			}
		}
		if err := schedule.AddSeries(g, g.q, g.academy, schedule.SeriesInput{
			BatchID: b.id, GroundID: g.nets, Title: "Training", Weekdays: b.days, StartTime: b.start, EndTime: b.end, StartsOn: g.today.Format(time.DateOnly),
		}, g.Now()); err != nil {
			return err
		}
	}
	return g.trainNow(plan)
}

func (g *garden) trainNow(plan string) error {
	from := g.Now().Truncate(15 * time.Minute)
	return g.q.InsertSession(g, db.InsertSessionParams{
		ID: uuid.NewV7().String(), AcademyID: g.academy.ID, BatchID: g.batches[0].id, GroundID: g.nets, PlanID: plan,
		Title: "Extra nets", StartsAt: store.Stamp(from), EndsAt: store.Stamp(from.Add(2 * time.Hour)),
	})
}

func (g *garden) register(b batch, day time.Time, plan string, left int) error {
	id, from, to := uuid.NewV7().String(), g.clock(day, b.start), g.clock(day, b.end)
	if err := g.q.InsertSession(g, db.InsertSessionParams{
		ID:        id,
		AcademyID: g.academy.ID,
		BatchID:   b.id,
		GroundID:  g.nets,
		PlanID:    plan,
		Title:     "Training",
		StartsAt:  store.Stamp(from),
		EndsAt:    store.Stamp(to),
	}); err != nil {
		return err
	}
	saved := store.Stamp(from.Add(10 * time.Minute))
	if err := g.bowlInNets(b, day, left, saved); err != nil {
		return err
	}
	for i, p := range b.students {
		status, luck := "present", g.rng.Float64()
		switch {
		case i == absentee && left <= 3 || luck < 0.09:
			status = "absent"
		case luck < 0.14:
			status = "late"
		}
		if err := g.q.PutAttendance(g, db.PutAttendanceParams{
			SessionID:  id,
			PersonID:   p.id,
			AcademyID:  g.academy.ID,
			Status:     status,
			RecordedBy: b.coach,
			RecordedAt: saved,
		}); err != nil {
			return err
		}
	}
	return g.q.MarkAttendanceSaved(g, db.MarkAttendanceSavedParams{AttendanceAt: saved, ID: id, AcademyID: g.academy.ID})
}

func (g *garden) bowlInNets(b batch, day time.Time, left int, saved string) error {
	if engine.SportID(g.academy.Sport) != engine.Cricket {
		return nil
	}
	turn := 0
	for _, p := range b.students {
		if p.role != "bowler" {
			continue
		}
		balls := 18 + g.rng.IntN(13)
		if turn == 0 && left <= 2 {
			balls *= 3
		}
		turn++
		spots := make([]engine.PitchSpot, balls/2)
		for i := range spots {
			spots[i] = placed(g.rng, 0.6)
		}
		if err := g.q.InsertNets(g, db.InsertNetsParams{
			ID: uuid.NewV7().String(), AcademyID: g.academy.ID, PersonID: p.id, Day: day.Format(time.DateOnly), Balls: balls, Pitch: raw.Of(spots),
			RecordedBy: b.coach, RecordedAt: saved,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (g *garden) speak() error {
	matcher, err := tags.New(engine.SportID(g.academy.Sport))
	if err != nil {
		return err
	}
	for n, b := range g.batches {
		for i, day := range g.sessions(b) {
			at := i % (len(b.students) - 2)
			text := g.story.remarks[(i*5+n*3)%len(g.story.remarks)]
			id, tag, err := g.note(matcher, b, b.coach, b.students[at].id, text, g.clock(day, b.end))
			if err != nil {
				return err
			}
			done := store.Stamp(g.clock(day, b.end).Add(time.Hour))
			if err := g.q.ConfirmNote(g, db.ConfirmNoteParams{
				Transcript:  text,
				Skill:       tag.Skill,
				Direction:   tag.Direction,
				ConfirmedAt: done,
				ID:          id,
				AcademyID:   g.academy.ID,
			}); err != nil {
				return err
			}
			if g.rng.Float64() < 0.6 {
				if _, err := g.q.MarkUnderstood(g, db.MarkUnderstoodParams{UnderstoodAt: done, NoteID: id, PersonID: b.students[at].id}); err != nil {
					return err
				}
			}
		}
	}
	for i, text := range g.story.waiting {
		b := g.batches[i%len(g.batches)]
		if _, _, err := g.note(matcher, b, g.academy.CreatedBy, b.students[i+1].id, text, g.Now().Add(-time.Duration(i+2)*time.Hour)); err != nil {
			return err
		}
	}
	return nil
}

func (g *garden) note(matcher *tags.Matcher, b batch, coach, person, text string, at time.Time) (string, tags.Candidate, error) {
	id, found := uuid.NewV7().String(), matcher.Match(text)
	var tag tags.Candidate
	if found.Chosen != nil {
		tag = *found.Chosen
	}
	if _, err := g.q.InsertNote(g, db.InsertNoteParams{
		ID:         id,
		AcademyID:  g.academy.ID,
		CoachID:    coach,
		BatchID:    b.id,
		Sport:      g.academy.Sport,
		DurationMs: 4000 + g.rng.IntN(5000),
		RecordedAt: store.Stamp(at),
	}); err != nil {
		return id, tag, err
	}
	if err := g.q.AddNoteRecipient(g, db.AddNoteRecipientParams{NoteID: id, PersonID: person, AcademyID: g.academy.ID}); err != nil {
		return id, tag, err
	}
	if err := g.q.HearNote(g, db.HearNoteParams{ID: id, AcademyID: g.academy.ID}); err != nil {
		return id, tag, err
	}
	_, err := g.q.SetNoteText(g, db.SetNoteTextParams{Transcript: text, Skill: tag.Skill, Direction: tag.Direction, Candidates: raw.Of(found.Candidates), ID: id})
	return id, tag, err
}

func (g *garden) collect() error {
	plan := uuid.NewV7().String()
	if err := g.q.InsertFeePlan(g, db.InsertFeePlanParams{
		ID:        plan,
		AcademyID: g.academy.ID,
		Name:      "Monthly coaching",
		Amount:    monthlyFee,
		Currency:  g.academy.Currency,
		Cycle:     "monthly",
		DueDay:    5,
		CreatedAt: g.academy.CreatedAt,
	}); err != nil {
		return err
	}
	for _, b := range g.batches {
		if err := g.q.AssignFee(g, db.AssignFeeParams{
			ID:        uuid.NewV7().String(),
			AcademyID: g.academy.ID,
			PlanID:    plan,
			BatchID:   b.id,
			StartsOn:  g.start.Format(time.DateOnly),
		}); err != nil {
			return err
		}
	}
	if err := fees.Settle(g, g.q, g.academy, g.Now()); err != nil {
		return err
	}
	today := g.today.Format(time.DateOnly)
	items, err := fees.Items(g, g.q, g.academy, g.Now(), "", g.start.Format(time.DateOnly), today)
	if err != nil {
		return err
	}
	for i, item := range items {
		due, err := time.ParseInLocation(time.DateOnly, item.DueOn, g.loc)
		if err != nil {
			return err
		}
		paid := due.AddDate(0, 0, g.rng.IntN(9)-3)
		if paid.After(g.today) {
			paid = g.today
		}
		entry := fees.EntryInput{Kind: fees.Payment, Amount: item.Amount, PaidOn: paid.Format(time.DateOnly), Method: []string{"upi", "cash", "bank"}[g.rng.IntN(3)]}
		switch luck := g.rng.Float64(); {
		case i == 0:
			entry.Kind, entry.Method, entry.Reference = fees.Waiver, "", "Scholarship"
		case luck < 0.05:
			continue
		case luck < 0.09:
			entry.Amount /= 2
		}
		if _, err := fees.Record(g, g.q, item, entry, g.academy.CreatedBy, paid.Add(12*time.Hour)); err != nil {
			return err
		}
	}
	return nil
}
