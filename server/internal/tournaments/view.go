package tournaments

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/branding"
	"github.com/whynotramaa/howzat-app/server/internal/league"
	"github.com/whynotramaa/howzat-app/server/internal/pdf"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/share"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const mostLeaders = 5

type Summary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Sport     string `json:"sport"`
	Format    string `json:"format"`
	Status    string `json:"status"`
	StartsOn  string `json:"starts_on"`
	EndsOn    string `json:"ends_on"`
	TeamCount int    `json:"team_count"`
}

type Team struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Crest   raw.JSON `json:"crest" tstype:"Crest"`
	Guest   bool     `json:"guest"`
	Captain string   `json:"captain"`
	Group   int      `json:"group"`
	Size    int      `json:"size"`
	Total   int      `json:"total"`
}

type Player struct {
	ID       string `json:"id"`
	PersonID string `json:"person_id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	TeamID   string `json:"team_id"`
	Score    int    `json:"score"`
	Rated    bool   `json:"rated"`
	Pick     int    `json:"pick"`
	Price    int    `json:"price"`
}

type Fixture struct {
	ID         string `json:"id"`
	Stage      string `json:"stage"`
	Group      int    `json:"group"`
	Round      int    `json:"round"`
	Position   int    `json:"position"`
	Home       string `json:"home"`
	Away       string `json:"away"`
	HomeFrom   string `json:"home_from"`
	AwayFrom   string `json:"away_from"`
	GroundID   string `json:"ground_id"`
	Ground     string `json:"ground"`
	StartsAt   string `json:"starts_at"`
	EndsAt     string `json:"ends_at"`
	MatchID    string `json:"match_id"`
	MatchToken string `json:"match_token"`
	Status     string `json:"status"`
	Outcome    string `json:"outcome"`
	Winner     string `json:"winner"`
	Summary    string `json:"summary"`
	HomeScore  string `json:"home_score"`
	AwayScore  string `json:"away_score"`
	LiveStatus string `json:"live_status"`
}

type Standing struct {
	league.Row `tstype:",extends"`
	Group      int `json:"group"`
}

type Turn struct {
	TeamID  string `json:"team_id"`
	Picks   int    `json:"picks"`
	Since   string `json:"since"`
	Seconds int    `json:"seconds"`
	Mine    bool   `json:"mine"`
}

type Leader struct {
	Player string `json:"player"`
	Name   string `json:"name"`
	TeamID string `json:"team_id"`
	Value  int    `json:"value"`
}

type Board struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Leaders []Leader `json:"leaders"`
}

type View struct {
	Summary     `tstype:",extends"`
	SquadSize   int        `json:"squad_size"`
	Settings    Settings   `json:"settings"`
	Public      bool       `json:"public"`
	PublicToken string     `json:"public_token"`
	Manage      bool       `json:"manage"`
	BestPlayer  string     `json:"best_player"`
	Teams       []Team     `json:"teams"`
	Players     []Player   `json:"players"`
	Fixtures    []Fixture  `json:"fixtures"`
	Standings   []Standing `json:"standings"`
	Boards      []Board    `json:"boards"`
	Suggested   []Leader   `json:"suggested"`
	Turn        *Turn      `json:"turn"`
	Academy     string     `json:"academy"`
	Timezone    string     `json:"timezone"`
}

type measure struct {
	key, label string
	worth      int
}

var measures = map[engine.SportID][]measure{
	engine.Cricket:    {{"runs", "Most runs", 1}, {"wickets", "Most wickets", 20}, {"catches", "Most catches", 10}, {"sixes", "Most sixes", 0}},
	engine.Football:   {{"goals", "Most goals", 3}, {"assists", "Most assists", 2}, {"clean_sheets", "Most clean sheets", 2}, {"saves", "Most saves", 0}},
	engine.Basketball: {{"points", "Most points", 1}, {"rebounds", "Most rebounds", 1}, {"assists", "Most assists", 1}},
	engine.Volleyball: {{"points", "Most points", 1}, {"kills", "Most kills", 0}, {"aces", "Most aces", 0}, {"blocks", "Most blocks", 0}},
}

func summarise(t db.Tournament) Summary {
	return Summary{ID: t.ID, Name: t.Name, Sport: t.Sport, Format: t.Format, Status: t.Status, StartsOn: t.StartsOn, EndsOn: t.EndsOn, TeamCount: t.TeamCount}
}

func (s *Service) show(c *web.Context) (any, error) {
	t, _, err := s.load(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	return s.view(c, s.Store.Q(), t, false, c.Academy, c)
}

func (s *Service) view(ctx context.Context, q *db.Queries, t db.Tournament, public bool, a db.Academy, viewer *web.Context) (View, error) {
	out := View{
		Summary:    summarise(t),
		SquadSize:  t.SquadSize,
		Public:     t.IsPublic,
		BestPlayer: t.BestPlayer,
		Academy:    a.Name,
		Timezone:   a.Timezone,
		Teams:      []Team{},
		Players:    []Player{},
		Fixtures:   []Fixture{},
	}
	var err error
	if out.Settings, err = settingsOf(t); err != nil {
		return out, err
	}
	teams, err := q.ListTournamentTeams(ctx, t.ID)
	if err != nil {
		return out, err
	}
	members, err := q.ListSquadMembers(ctx, t.ID)
	if err != nil {
		return out, err
	}
	out.Manage = !public && viewer.Roles.RunsTournaments
	if out.Manage {
		out.PublicToken = share.Slug(t.PublicToken, t.Name)
	}
	if err := s.fillSquads(ctx, q, &out, teams, members, public); err != nil {
		return out, err
	}
	fixtures, err := q.ListFixtures(ctx, t.ID)
	if err != nil {
		return out, err
	}
	for _, f := range fixtures {
		out.Fixtures = append(out.Fixtures, showFixture(f, public))
	}
	if out.Status == Scheduled && slices.ContainsFunc(fixtures, begun) {
		out.Status = Live
	}
	if out.Standings, err = standings(ctx, q, t.ID); err != nil {
		return out, err
	}
	if err := out.lead(ctx, q, t, members); err != nil {
		return out, err
	}
	if now := turnOf(t, teams, members); now.team != "" && !public {
		out.Turn = &Turn{
			TeamID:  now.team,
			Picks:   now.picks,
			Since:   t.TurnAt,
			Seconds: out.Settings.PickSeconds,
			Mine:    captains(teams, members, now.team, viewer.Viewer.PersonID),
		}
	}
	return out, nil
}

func captains(teams []db.TournamentTeam, members []db.ListSquadMembersRow, team, person string) bool {
	return slices.ContainsFunc(teams, func(t db.TournamentTeam) bool {
		return t.ID == team && slices.ContainsFunc(members, func(m db.ListSquadMembersRow) bool {
			return m.ID == t.Captain && m.PersonID != nil && *m.PersonID == person
		})
	})
}

func (s *Service) fillSquads(ctx context.Context, q *db.Queries, out *View, teams []db.TournamentTeam, members []db.ListSquadMembersRow, public bool) error {
	for _, t := range teams {
		team := Team{ID: t.ID, Name: t.Name, Crest: t.Crest, Guest: t.IsGuest, Captain: t.Captain, Group: t.GroupNo}
		for _, m := range members {
			if m.TeamID == t.ID {
				team.Size++
				if out.Manage {
					team.Total += m.Score
				}
			}
		}
		out.Teams = append(out.Teams, team)
	}
	for i, m := range members {
		if public && m.TeamID == "" {
			continue
		}
		p := Player{ID: m.ID, Name: m.Name, Role: m.Role, TeamID: m.TeamID, Pick: m.Pick, Price: m.Price}
		if out.Manage {
			p.Score, p.Rated = m.Score, m.Rated
		}
		if public {
			name, err := s.publicName(ctx, q, m, i)
			if err != nil {
				return err
			}
			p.Name = name
		} else if m.PersonID != nil {
			p.PersonID = *m.PersonID
		}
		out.Players = append(out.Players, p)
	}
	return nil
}

func (s *Service) publicName(ctx context.Context, q *db.Queries, m db.ListSquadMembersRow, position int) (string, error) {
	if m.PersonID != nil {
		ok, err := people.Consented(ctx, q, db.Person{ID: *m.PersonID, BirthDate: m.BirthDate}, s.Now())
		if err != nil {
			return "", err
		}
		if !ok {
			return fmt.Sprintf("Player %d", position+1), nil
		}
	}
	return people.PublicName(m.Name, m.BirthDate, s.Now()), nil
}

func showFixture(f db.ListFixturesRow, public bool) Fixture {
	out := Fixture{
		ID: f.ID, Stage: f.Stage, Group: f.GroupNo, Round: f.Round, Position: f.Position, Home: f.Home, Away: f.Away, HomeFrom: f.HomeFrom, AwayFrom: f.AwayFrom, GroundID: f.GroundID, Ground: f.Ground,
		StartsAt: f.StartsAt, EndsAt: f.EndsAt, Status: f.Status, Outcome: f.Outcome, Winner: f.Winner, Summary: f.Summary, HomeScore: f.HomeScore, AwayScore: f.AwayScore, LiveStatus: f.LiveStatus,
	}
	if f.MatchPublic != 0 {
		out.MatchToken = f.MatchToken
	}
	if !public {
		out.MatchID = f.MatchID
	}
	return out
}

func standings(ctx context.Context, q *db.Queries, tournament string) ([]Standing, error) {
	rows, err := q.ListStandings(ctx, tournament)
	out := []Standing{}
	for _, r := range rows {
		s := Standing{Group: r.GroupNo}
		if err := r.Body.Into(&s.Row); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, err
}

func (v *View) lead(ctx context.Context, q *db.Queries, t db.Tournament, members []db.ListSquadMembersRow) error {
	v.Boards, v.Suggested = []Board{}, []Leader{}
	lines, err := q.TournamentLines(ctx, t.ID)
	if err != nil || len(lines) == 0 {
		return err
	}
	totals := map[string]map[string]int{}
	for _, l := range lines {
		i := slices.IndexFunc(members, func(m db.ListSquadMembersRow) bool {
			if l.PersonID != nil && m.PersonID != nil {
				return *l.PersonID == *m.PersonID
			}
			return l.PersonID == nil && m.PersonID == nil && m.TeamID == l.Team && m.Name == l.Name
		})
		if i < 0 {
			continue
		}
		var counts map[string]int
		if err := l.Counts.Into(&counts); err != nil {
			return err
		}
		id := members[i].ID
		if totals[id] == nil {
			totals[id] = map[string]int{}
		}
		engine.Merge(totals[id], counts)
	}
	list := measures[engine.SportID(t.Sport)]
	for _, m := range list {
		if top := v.top(func(id string) int { return totals[id][m.key] }, mostLeaders); len(top) > 0 {
			v.Boards = append(v.Boards, Board{Key: m.key, Label: m.label, Leaders: top})
		}
	}
	v.Suggested = v.top(func(id string) int {
		sum := 0
		for _, m := range list {
			sum += m.worth * totals[id][m.key]
		}
		return sum
	}, 3)
	return nil
}

func (v *View) top(value func(id string) int, most int) []Leader {
	out := []Leader{}
	for _, p := range v.Players {
		if n := value(p.ID); n > 0 {
			out = append(out, Leader{Player: p.ID, Name: p.Name, TeamID: p.TeamID, Value: n})
		}
	}
	slices.SortStableFunc(out, func(a, b Leader) int {
		return cmp.Or(cmp.Compare(b.Value, a.Value), cmp.Compare(a.Name, b.Name))
	})
	return out[:min(len(out), most)]
}

func (s *Service) stream(c *web.Context) (any, error) {
	t, _, err := s.load(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	return s.watch(c, t.ID)
}

func (s *Service) watch(c *web.Context, id string) (any, error) {
	return s.Hub.Serve(c, "tournament/"+id, func() (web.Message, error) {
		return web.Message{Body: raw.Of(map[string]string{"match": ""})}, nil
	})
}

func (s *Service) publicOne(c context.Context, slug string) (db.Tournament, db.Academy, error) {
	t, err := s.Store.Q().GetTournamentByToken(c, share.Token(slug))
	if err != nil {
		return t, db.Academy{}, err
	}
	a, err := s.openAcademy(c, t.AcademyID)
	return t, a, err
}

func (s *Service) openAcademy(c context.Context, id string) (db.Academy, error) {
	a, err := s.Store.Q().GetAcademy(c, id)
	if err == nil && a.SuspendedAt != "" {
		err = web.NotFound()
	}
	return a, err
}

func (s *Service) publicShow(c *web.Context) (any, error) {
	t, a, err := s.publicOne(c, c.Path("token"))
	if err != nil {
		return nil, err
	}
	return s.view(c, s.Store.Q(), t, true, a, c)
}

func (s *Service) publicStream(c *web.Context) (any, error) {
	t, _, err := s.publicOne(c, c.Path("token"))
	if err != nil {
		return nil, err
	}
	return s.watch(c, t.ID)
}

func (s *Service) poster(c *web.Context) (any, error) {
	t, _, err := s.load(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	brand, err := branding.Of(s.Config.DataDir, c.Academy)
	if err != nil {
		return nil, err
	}
	doc := pdf.Blank(brand, t.Name)
	doc.Space(12)
	doc.Centre(t.Name, 44)
	doc.Centre(pdf.Between(t.StartsOn, t.EndsOn), 16)
	doc.Space(6)
	link := s.Link("/t/" + share.Slug(t.PublicToken, t.Name))
	if err := doc.QR(link, 120); err != nil {
		return nil, err
	}
	doc.Centre("Scan for fixtures, live scores and the table", 18)
	doc.Centre("No sign-in needed", 12)
	doc.Space(4)
	doc.Centre(link, 9)
	return doc.File("poster.pdf")
}
