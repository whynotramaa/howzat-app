package analysis

import (
	"context"
	"slices"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	gamesRead  = 60
	parGames   = 30
	loadDays   = 90
	trainDays  = 56
	seasonDays = 366
)

type Service struct {
	app.Deps
	matches    *matches.Service
	stories    *shelf[engine.Story]
	calls      *shelf[[]engine.Call]
	microphone chan struct{}
}

type Who struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	PersonID string `json:"person_id"`
}

func Register(r *web.Router, d app.Deps, m *matches.Service) {
	s := &Service{Deps: d, matches: m, stories: newShelf[engine.Story](200, d.Now), calls: newShelf[[]engine.Call](200, d.Now), microphone: make(chan struct{}, 1)}
	d.Jobs.Every("old commentary", 6*time.Hour, s.forgetSpoken)
	r.Handle("GET /me/analysis/{sport}", web.Ready, s.mine)
	r.Handle("GET /matches/{match}/story", web.Ready, s.story)
	r.Handle("GET /matches/{match}/commentary", web.Ready, s.commentary)
	r.Handle("GET /public/matches/{token}/commentary", web.Open, s.publicCommentary)
	r.Handle("GET /matches/{match}/commentary/{event}/voice", web.Ready, s.spoken)
	r.Handle("GET /public/matches/{token}/commentary/{event}/voice", web.Open, s.publicSpoken)
	r.Handle("GET /matches/{match}/plan", web.Ready, s.plan)
	r.Handle("GET /public/matches/{token}/story", web.Open, s.publicStory)
	r.Academy("GET /people/{person}/analysis", web.Player, s.person)
	r.Academy("GET /analysis", web.Coach, s.squad)
	r.Academy("POST /nets", web.Coach, s.addNets)
	r.Academy("DELETE /nets/{spell}", web.Coach, s.removeNets)
}

type book struct {
	games [][]engine.Delivery
	who   map[string]Who
}

func (b book) name(id string) string { return b.who[id].Name }

func (b book) people(ids map[string]bool) []Who {
	out := make([]Who, 0, len(ids))
	for id := range ids {
		if who, ok := b.who[id]; ok {
			out = append(out, who)
		}
	}
	slices.SortFunc(out, func(x, y Who) int {
		if x.Name != y.Name {
			if x.Name < y.Name {
				return -1
			}
			return 1
		}
		if x.ID < y.ID {
			return -1
		}
		return 1
	})
	return out
}

func open(ctx context.Context, q *db.Queries, ids []string, balls []raw.JSON) (book, error) {
	out := book{who: map[string]Who{}}
	players, err := q.PlayersIn(ctx, string(raw.Of(ids)))
	if err != nil {
		return out, err
	}
	same := map[string]string{}
	for _, p := range players {
		who := Who{ID: p.ID, Name: p.Name}
		if p.PersonID != nil {
			who.ID, who.PersonID = *p.PersonID, *p.PersonID
		}
		same[p.ID] = who.ID
		out.who[who.ID] = who
	}
	for i := len(balls) - 1; i >= 0; i-- {
		var game []engine.Delivery
		if err := balls[i].Into(&game); err != nil {
			return out, err
		}
		for j := range game {
			d := &game[j]
			d.Batter, d.Partner, d.Bowler, d.OutID, d.Fielder = same[d.Batter], same[d.Partner], same[d.Bowler], same[d.OutID], same[d.Fielder]
		}
		out.games = append(out.games, game)
	}
	return out, nil
}

func ofPerson(ctx context.Context, q *db.Queries, person, academy string) (book, error) {
	rows, err := q.PersonBalls(ctx, db.PersonBallsParams{PersonID: &person, AcademyID: academy, Most: gamesRead})
	if err != nil {
		return book{}, err
	}
	ids, balls := make([]string, len(rows)), make([]raw.JSON, len(rows))
	for i, r := range rows {
		ids[i], balls[i] = r.MatchID, r.Balls
	}
	return open(ctx, q, ids, balls)
}

func ofAcademy(ctx context.Context, q *db.Queries, academy, batch, before string, most int64) (book, error) {
	rows, err := q.AcademyBalls(ctx, db.AcademyBallsParams{AcademyID: &academy, Before: before, BatchID: batch, Most: most})
	if err != nil {
		return book{}, err
	}
	ids, balls := make([]string, len(rows)), make([]raw.JSON, len(rows))
	for i, r := range rows {
		ids[i], balls[i] = r.MatchID, r.Balls
	}
	return open(ctx, q, ids, balls)
}

func (s *Service) today(timezone string) (time.Time, *time.Location) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	return s.Now().In(loc), loc
}

func localDay(stamp string, loc *time.Location) string {
	at, err := store.ParseStamp(stamp)
	if err != nil {
		return ""
	}
	return at.In(loc).Format(store.Day)
}
