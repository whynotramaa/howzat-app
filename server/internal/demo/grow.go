package demo

import (
	"context"
	"math/rand/v2"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/academy"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	seed        = 20260412
	seasonWeeks = 15
	cupWeek     = 3
	currency    = "INR"
	silent      = 13
	absentee    = 9
	fading      = 0
	unsigned    = 14
)

type student struct {
	id     string
	name   string
	role   string
	talent float64
}

type batch struct {
	group
	id       string
	coach    string
	students []student
}

type garden struct {
	*Service
	context.Context
	q       *db.Queries
	rng     *rand.Rand
	names   register
	story   story
	academy db.Academy
	loc     *time.Location
	today   time.Time
	start   time.Time
	coaches []string
	batches []batch
	nets    string
	oval    string
}

func (s *Service) grow(ctx context.Context, q *db.Queries, head string, in Input) (string, error) {
	loc, err := time.LoadLocation(in.Timezone)
	if err != nil {
		return "", err
	}
	rng := rand.New(rand.NewPCG(seed, seed))
	local := s.Now().In(loc)
	g := &garden{Service: s, Context: ctx, q: q, rng: rng, names: register{rng, map[string]bool{}}, story: stories[engine.SportID(in.Sport)], loc: loc}
	g.today = time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	g.start = g.today.AddDate(0, 0, -7*(seasonWeeks+1))
	g.academy = db.Academy{
		ID: uuid.NewV7().String(), Name: g.story.name, City: "Pune", Sport: in.Sport, Timezone: in.Timezone, Currency: currency, JoinCode: secret.Code(6),
		Crest: g.story.crest, AudioDays: s.Config.AudioRetentionDays, FeeReminders: true, IsDemo: true, CreatedBy: head, CreatedAt: store.Stamp(g.start),
	}
	for _, step := range []func() error{g.open, g.enrol, g.train, g.speak, g.collect, g.season, g.cups, g.aims} {
		if err := step(); err != nil {
			return "", err
		}
	}
	return g.academy.ID, audit.Log(ctx, q, audit.Entry{Academy: g.academy.ID, Actor: head, Action: "academy.demo_created", Subject: g.academy.ID, At: s.Now()})
}

func (g *garden) open() error {
	if err := academy.Insert(g, g.q, g.academy); err != nil {
		return err
	}
	g.nets, g.oval = uuid.NewV7().String(), uuid.NewV7().String()
	for _, ground := range []db.InsertGroundParams{
		{ID: g.nets, Name: "Training ground", Location: "Gate 2, Sports Complex", Slots: 2},
		{ID: g.oval, Name: "Main ground", Location: "Riverside Road", Slots: 2},
	} {
		ground.AcademyID, ground.Opens, ground.Closes = g.academy.ID, "07:00", "20:00"
		if err := g.q.InsertGround(g, ground); err != nil {
			return err
		}
	}
	for range 3 {
		id := uuid.NewV7().String()
		if err := g.q.InsertPerson(g, db.InsertPersonParams{
			ID:        id,
			Name:      g.names.name(),
			BirthDate: g.birth(28 + g.rng.IntN(15)),
			CreatedAt: g.academy.CreatedAt,
		}); err != nil {
			return err
		}
		if err := academy.AddMember(g, g.q, g.academy.ID, id, web.Coach, g.academy.CreatedAt); err != nil {
			return err
		}
		g.coaches = append(g.coaches, id)
	}
	if err := academy.AddMember(g, g.q, g.academy.ID, g.academy.CreatedBy, web.Coach, g.academy.CreatedAt); err != nil {
		return err
	}
	for i, group := range groups {
		b := batch{group: group, id: uuid.NewV7().String(), coach: g.coaches[i%len(g.coaches)]}
		row := db.InsertBatchParams{
			ID:        b.id,
			AcademyID: g.academy.ID,
			Name:      b.name,
			Sport:     g.academy.Sport,
			MinAge:    b.from,
			MaxAge:    b.to,
			GroundID:  g.nets,
			Capacity:  20,
			CreatedAt: g.academy.CreatedAt,
		}
		if err := g.q.InsertBatch(g, row); err != nil {
			return err
		}
		if err := g.q.AddBatchCoach(g, db.AddBatchCoachParams{PersonID: b.coach, BatchID: b.id, AcademyID: g.academy.ID}); err != nil {
			return err
		}
		g.batches = append(g.batches, b)
	}
	return nil
}

func (g *garden) birth(age int) string {
	return g.today.AddDate(-age, -g.rng.IntN(11), -g.rng.IntN(27)-1).Format(time.DateOnly)
}

func (g *garden) enrol() error {
	for i := range g.batches {
		b := &g.batches[i]
		for _, role := range g.story.roles {
			for range role.count {
				in := academy.StudentInput{Name: g.names.name(), BirthDate: g.birth(b.from + g.rng.IntN(b.to-b.from+1)), Role: role.role, Batches: []string{b.id}}
				minor := people.Minor(in.BirthDate, g.Now())
				if minor {
					in.GuardianName = g.names.name()
				}
				id, err := academy.InsertStudent(g, g.q, g.academy, in, g.start)
				if err != nil {
					return err
				}
				if minor && len(b.students) != unsigned {
					if err := g.sign(id, in.GuardianName); err != nil {
						return err
					}
				}
				b.students = append(b.students, student{id: id, name: in.Name, role: role.role, talent: 0.25 + 0.6*g.rng.Float64()})
			}
		}
		b.students[fading].talent = 0.9
	}
	return nil
}

func (g *garden) sign(person, guardian string) error {
	return g.q.InsertConsent(g, db.InsertConsentParams{
		ID: uuid.NewV7().String(), PersonID: person, AcademyID: g.academy.ID, Method: "paper", Status: "granted", GuardianName: guardian,
		SignedOn: g.start.Format(time.DateOnly), RecordedBy: g.academy.CreatedBy, CreatedAt: g.academy.CreatedAt, DecidedAt: g.academy.CreatedAt,
	})
}

func (g *garden) aims() error {
	for i := range 3 * len(g.batches) {
		aim, b := g.story.goals[i%len(g.story.goals)], g.batches[i%len(g.batches)]
		if err := g.q.InsertGoal(g, db.InsertGoalParams{
			ID: uuid.NewV7().String(), AcademyID: g.academy.ID, PersonID: b.students[i].id, Title: aim.title, Sport: g.academy.Sport, StatKey: aim.key, Target: aim.target,
			DueOn: g.today.AddDate(0, 2, 0).Format(time.DateOnly), CreatedBy: b.coach, CreatedAt: g.academy.CreatedAt,
		}); err != nil {
			return err
		}
	}
	id := uuid.NewV7().String()
	if err := g.q.InsertAnnouncement(g, db.InsertAnnouncementParams{
		ID: id, AcademyID: g.academy.ID, Title: "Winter Cup squads are out", Body: "Check your team and the first match time. Bring white kit on both days.", BatchIds: raw.JSON("[]"),
		CreatedBy: g.academy.CreatedBy, CreatedAt: store.Stamp(g.Now().Add(-20 * time.Hour)),
	}); err != nil {
		return err
	}
	for _, b := range g.batches {
		for _, p := range b.students {
			if err := g.q.AddAnnouncementRecipient(g, db.AddAnnouncementRecipientParams{AnnouncementID: id, PersonID: p.id}); err != nil {
				return err
			}
		}
	}
	return nil
}
