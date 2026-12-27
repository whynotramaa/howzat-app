package tournaments

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/league"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	Draft     = "draft"
	Teams     = "teams"
	Scheduled = "scheduled"
	Live      = "live"
	Finished  = "finished"

	changedJob = "tournament.changed"

	mostTeams = 32
	mostSquad = 30
	mostDays  = 180
)

var methods = []string{"auction", "captains", "balance", "manual"}

type Service struct {
	app.Deps
}

type Settings struct {
	Rules        json.RawMessage `json:"rules,omitempty" tstype:"{ [key: string]: unknown }"`
	Double       bool            `json:"double"`
	Groups       int             `json:"groups"`
	Advance      int             `json:"advance"`
	Points       league.Points   `json:"points"`
	Tiebreakers  []string        `json:"tiebreakers"`
	MatchMinutes int             `json:"match_minutes"`
	RestMinutes  int             `json:"rest_minutes"`
	Grounds      []string        `json:"grounds"`
	Method       string          `json:"method"`
	PickSeconds  int             `json:"pick_seconds"`
}

type Input struct {
	Name      string   `json:"name"`
	Format    string   `json:"format"`
	StartsOn  string   `json:"starts_on"`
	EndsOn    string   `json:"ends_on"`
	TeamCount int      `json:"team_count"`
	SquadSize int      `json:"squad_size"`
	Settings  Settings `json:"settings"`
}

type PointsInput struct {
	Points      league.Points `json:"points"`
	Tiebreakers []string      `json:"tiebreakers"`
}

type Defaults struct {
	Points      league.Points `json:"points"`
	Tiebreakers []string      `json:"tiebreakers"`
	Choices     []string      `json:"choices"`
}

type Sharing struct {
	Public bool `json:"public"`
}

type Award struct {
	Player string `json:"player"`
}

func Register(r *web.Router, d app.Deps) *Service {
	s := &Service{d}
	r.Academy("GET /tournaments", web.Player, s.list)
	r.Academy("POST /tournaments", web.Coach, s.organise(s.create))
	r.Academy("GET /tournaments/defaults", web.Coach, s.defaults)
	r.Academy("GET /tournaments/{tournament}", web.Player, s.show)
	r.Academy("PUT /tournaments/{tournament}", web.Coach, s.organise(s.update))
	r.Academy("DELETE /tournaments/{tournament}", web.Coach, s.organise(s.remove))
	r.Academy("PUT /tournaments/{tournament}/points", web.Coach, s.organise(s.setPoints))
	r.Academy("PUT /tournaments/{tournament}/sharing", web.Coach, s.organise(s.share))
	r.Academy("PUT /tournaments/{tournament}/award", web.Coach, s.organise(s.award))
	r.Academy("GET /tournaments/{tournament}/poster", web.Coach, s.poster)
	r.Academy("GET /tournaments/{tournament}/stream", web.Player, s.stream)
	r.Academy("PUT /tournaments/{tournament}/teams", web.Coach, s.organise(s.setTeams))
	r.Academy("POST /tournaments/{tournament}/players", web.Coach, s.organise(s.addPlayers))
	r.Academy("PUT /tournaments/{tournament}/players/{member}", web.Coach, s.organise(s.changePlayer))
	r.Academy("DELETE /tournaments/{tournament}/players/{member}", web.Coach, s.organise(s.removePlayer))
	r.Academy("POST /tournaments/{tournament}/moves", web.Coach, s.organise(s.assign))
	r.Academy("POST /tournaments/{tournament}/balance", web.Coach, s.organise(s.balance))
	r.Academy("POST /tournaments/{tournament}/picking", web.Coach, s.organise(s.startPicking))
	r.Academy("POST /tournaments/{tournament}/picks", web.Player, s.pick)
	r.Academy("DELETE /tournaments/{tournament}/picks", web.Coach, s.organise(s.undoPick))
	r.Academy("POST /tournaments/{tournament}/fixtures", web.Coach, s.organise(s.schedule))
	r.Academy("DELETE /tournaments/{tournament}/fixtures", web.Coach, s.organise(s.unschedule))
	r.Academy("PUT /tournaments/{tournament}/fixtures/{fixture}", web.Coach, s.organise(s.moveFixture))
	r.Academy("PUT /tournaments/{tournament}/lots", web.Coach, s.organise(s.drawLots))
	r.Academy("GET /tournaments/{tournament}/auctions", web.Player, s.auctions)
	r.Academy("POST /tournaments/{tournament}/auctions", web.Coach, s.organise(s.addAuction))
	r.Academy("GET /auctions/{auction}", web.Player, s.showAuction)
	r.Academy("PUT /auctions/{auction}", web.Coach, s.organise(s.saveAuction))
	r.Academy("POST /auctions/{auction}/start", web.Coach, s.organise(s.startAuction))
	r.Academy("POST /auctions/{auction}/control", web.Coach, s.organise(s.takeAuction))
	r.Academy("POST /auctions/{auction}/events", web.Coach, s.organise(s.auctionEvent))
	r.Academy("GET /auctions/{auction}/stream", web.Player, s.streamAuction)
	r.Handle("GET /public/tournaments/{token}", web.Open, s.publicShow)
	r.Handle("GET /public/tournaments/{token}/stream", web.Open, s.publicStream)
	r.Handle("GET /public/auctions/{token}", web.Open, s.publicAuction)
	r.Handle("GET /public/auctions/{token}/stream", web.Open, s.publicAuctionStream)
	d.Jobs.On(changedJob, 3, s.announceChange, nil)
	return s
}

func (s *Service) organise(h web.Handler) web.Handler {
	return func(c *web.Context) (any, error) {
		if !c.Roles.RunsTournaments {
			return nil, web.Forbidden()
		}
		return h(c)
	}
}

func (s *Service) load(c *web.Context, q *db.Queries) (db.Tournament, Settings, error) {
	t, err := q.GetTournament(c, db.GetTournamentParams{ID: c.Path("tournament"), AcademyID: c.Academy.ID})
	if err != nil {
		return t, Settings{}, err
	}
	if t.Status == Draft && !c.Roles.Staff() {
		return t, Settings{}, web.NotFound()
	}
	set, err := settingsOf(t)
	return t, set, err
}

func settingsOf(t db.Tournament) (Settings, error) {
	var set Settings
	return set, t.Settings.Into(&set)
}

func (s *Service) during(c *web.Context, q *db.Queries, stages ...string) (db.Tournament, Settings, error) {
	t, set, err := s.load(c, q)
	if err == nil && !slices.Contains(stages, t.Status) {
		err = web.Conflict("wrong_stage", "This tournament is past that step.")
	}
	return t, set, err
}

func (s *Service) change(c *web.Context, run func(q *db.Queries) error) (any, error) {
	if err := s.Store.Tx(c, run); err != nil {
		return nil, explain(err)
	}
	s.changed(c.Path("tournament"))
	s.Jobs.Wake()
	return s.show(c)
}

func explain(err error) error {
	var blocked *league.Blocked
	if errors.As(err, &blocked) {
		return &web.Error{Status: 409, Code: "cannot_fit", Message: blocked.Message, Details: map[string]any{"limit": blocked.Limit}}
	}
	return err
}

func (s *Service) changed(id string) {
	s.Hub.Publish("tournament/"+id, web.Message{Body: raw.Of(map[string]string{"match": ""})})
}

func (s *Service) defaults(c *web.Context) (any, error) {
	sport := engine.SportID(c.Academy.Sport)
	return Defaults{Points: league.DefaultPoints(sport), Tiebreakers: league.DefaultTiebreakers(sport), Choices: league.Breakers()}, nil
}

func (s *Service) list(c *web.Context) (any, error) {
	rows, err := s.Store.Q().ListTournaments(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	out := []Summary{}
	for _, t := range rows {
		if t.Status != Draft || c.Roles.Staff() {
			out = append(out, summarise(t))
		}
	}
	return out, nil
}

func (in *Input) check(c *web.Context, q *db.Queries) error {
	in.Name = strings.TrimSpace(in.Name)
	from, startErr := time.Parse(time.DateOnly, in.StartsOn)
	to, endErr := time.Parse(time.DateOnly, in.EndsOn)
	set := &in.Settings
	switch {
	case in.Name == "" || len(in.Name) > 80:
		return web.Invalid("bad_name", "Give the tournament a name.")
	case startErr != nil || endErr != nil || to.Before(from) || to.Sub(from) > mostDays*24*time.Hour:
		return web.Invalid("bad_dates", "Choose a first and a last day, up to 180 days apart.")
	case !slices.Contains([]string{league.League, league.Knockout, "groups"}, in.Format):
		return web.Invalid("bad_format", "Choose league, knockout or groups.")
	case in.TeamCount < 2 || in.TeamCount > mostTeams:
		return web.Invalid("bad_team_count", "Choose between 2 and 32 teams.")
	case in.SquadSize < 2 || in.SquadSize > mostSquad:
		return web.Invalid("bad_squad_size", "Choose a squad size between 2 and 30.")
	case set.MatchMinutes < 10 || set.MatchMinutes > 720 || set.RestMinutes < 0 || set.RestMinutes > 2880:
		return web.Invalid("bad_length", "Set how long a match and the rest after it take.")
	case !slices.Contains(methods, set.Method):
		return web.Invalid("bad_method", "Choose how teams are made.")
	case set.PickSeconds < 0 || set.PickSeconds > 600:
		return web.Invalid("bad_timer", "A pick can take up to 10 minutes.")
	case in.Format == "groups" && (set.Groups < 2 || set.Groups > 8 || set.Advance < 1 || in.TeamCount < set.Groups*max(2, set.Advance)):
		return web.Invalid("bad_groups", "Each group needs at least 2 teams, and enough to go through.")
	}
	starters, err := engine.Starters(engine.Config{Sport: engine.SportID(c.Academy.Sport), Rules: set.Rules})
	if err != nil || starters < 2 {
		return web.Invalid("bad_rules", "Check the match rules.")
	}
	if in.SquadSize < starters {
		return web.Invalid("bad_squad_size", "A squad must be big enough to start a match.")
	}
	if err := checkPoints(set.Points, set.Tiebreakers); err != nil {
		return err
	}
	return checkGrounds(c, q, set.Grounds)
}

func checkPoints(p league.Points, breakers []string) error {
	for _, n := range []int{p.Win, p.Draw, p.Loss, p.Forfeit, p.CloseWin, p.CloseLoss} {
		if n < 0 || n > 100 {
			return web.Invalid("bad_points", "Points go from 0 to 100.")
		}
	}
	known := league.Breakers()
	for i, b := range breakers {
		if !slices.Contains(known, b) || slices.Contains(breakers[:i], b) {
			return web.Invalid("bad_tiebreakers", "List each tiebreaker once.")
		}
	}
	return nil
}

func checkGrounds(c *web.Context, q *db.Queries, ids []string) error {
	grounds, err := q.ListGrounds(c, c.Academy.ID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if !slices.ContainsFunc(grounds, func(g db.Ground) bool { return g.ID == id }) {
			return web.Invalid("bad_ground", "Choose grounds from this academy.")
		}
	}
	return nil
}

func (s *Service) create(c *web.Context) (any, error) {
	var in Input
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	var id string
	if err := s.Store.Tx(c, func(q *db.Queries) (err error) {
		id, err = insert(c, q, in)
		return err
	}); err != nil {
		return nil, err
	}
	c.R.SetPathValue("tournament", id)
	return s.show(c)
}

func insert(c *web.Context, q *db.Queries, in Input) (string, error) {
	if err := in.check(c, q); err != nil {
		return "", err
	}
	id := uuid.NewV7().String()
	return id, q.InsertTournament(c, db.InsertTournamentParams{
		ID: id, AcademyID: c.Academy.ID, Organiser: c.Viewer.PersonID, Name: in.Name, Sport: c.Academy.Sport, Format: in.Format, StartsOn: in.StartsOn, EndsOn: in.EndsOn,
		TeamCount: in.TeamCount, SquadSize: in.SquadSize, Settings: raw.Of(in.Settings), PublicToken: secret.Short(), CreatedAt: store.Stamp(c.Now),
	})
}

func (s *Service) update(c *web.Context) (any, error) {
	var in Input
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Draft, Teams)
		if err != nil {
			return err
		}
		if err := in.check(c, q); err != nil {
			return err
		}
		return s.store(c, q, t, in)
	})
}

func (s *Service) store(c *web.Context, q *db.Queries, t db.Tournament, in Input) error {
	return q.UpdateTournament(c, db.UpdateTournamentParams{
		Name: in.Name, Format: in.Format, StartsOn: in.StartsOn, EndsOn: in.EndsOn, TeamCount: in.TeamCount, SquadSize: in.SquadSize, Settings: raw.Of(in.Settings), ID: t.ID, AcademyID: t.AcademyID,
	})
}

func (s *Service) remove(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Draft)
		if err != nil {
			return err
		}
		if err := q.DropSquads(c, t.ID); err != nil {
			return err
		}
		if err := q.DropTournamentTeams(c, t.ID); err != nil {
			return err
		}
		return q.DropTournament(c, db.DropTournamentParams{ID: t.ID, AcademyID: t.AcademyID})
	})
}

func (s *Service) setPoints(c *web.Context) (any, error) {
	var in PointsInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.change(c, func(q *db.Queries) error {
		t, set, err := s.load(c, q)
		if err != nil {
			return err
		}
		if err := checkPoints(in.Points, in.Tiebreakers); err != nil {
			return err
		}
		fixtures, err := q.ListFixtures(c, t.ID)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(fixtures, begun) {
			return web.Conflict("started", "Points can't change after the first match starts.")
		}
		set.Points, set.Tiebreakers = in.Points, in.Tiebreakers
		return s.store(c, q, t, Input{
			Name:      t.Name,
			Format:    t.Format,
			StartsOn:  t.StartsOn,
			EndsOn:    t.EndsOn,
			TeamCount: t.TeamCount,
			SquadSize: t.SquadSize,
			Settings:  set,
		})
	})
}

func (s *Service) share(c *web.Context) (any, error) {
	var in Sharing
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.change(c, func(q *db.Queries) error {
		return q.SetTournamentPublic(c, db.SetTournamentPublicParams{IsPublic: in.Public, ID: c.Path("tournament"), AcademyID: c.Academy.ID})
	})
}

func (s *Service) award(c *web.Context) (any, error) {
	var in Award
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Scheduled, Live, Finished)
		if err != nil {
			return err
		}
		if in.Player != "" {
			if _, err := memberOf(c, q, t.ID, in.Player); err != nil {
				return err
			}
		}
		if err := q.SetBestPlayer(c, db.SetBestPlayerParams{BestPlayer: in.Player, ID: t.ID, AcademyID: t.AcademyID}); err != nil {
			return err
		}
		return s.record(c, q, t, "tournament.award", map[string]any{"player": in.Player})
	})
}

func (s *Service) record(c *web.Context, q *db.Queries, t db.Tournament, action string, detail map[string]any) error {
	return audit.Log(c, q, audit.Entry{Academy: t.AcademyID, Actor: c.Viewer.PersonID, Action: action, Subject: t.ID, Detail: detail, At: c.Now})
}
