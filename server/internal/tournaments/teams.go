package tournaments

import (
	"context"
	"slices"
	"strings"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/form"
	"github.com/whynotramaa/howzat-app/server/internal/league"
	"github.com/whynotramaa/howzat-app/server/internal/lineup"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	middleScore = 50
	mostPlayers = 400
)

type TeamInput struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Crest   raw.JSON `json:"crest,omitempty" tstype:"Crest"`
	Guest   bool     `json:"guest"`
	Captain string   `json:"captain"`
}

type TeamsInput struct {
	Teams []TeamInput `json:"teams"`
}

type GuestInput struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	TeamID string `json:"team_id"`
}

type PlayersInput struct {
	People []string     `json:"people"`
	Guests []GuestInput `json:"guests"`
}

type PlayerChange struct {
	Role string `json:"role"`
}

type Move struct {
	Player string `json:"player"`
	TeamID string `json:"team_id"`
}

type MovesInput struct {
	Moves []Move `json:"moves"`
}

type PickInput struct {
	Player string `json:"player"`
}

func (s *Service) setTeams(c *web.Context) (any, error) {
	var in TeamsInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Draft, Teams)
		if err != nil {
			return err
		}
		if err := s.noAuction(c, q, t.ID); err != nil {
			return err
		}
		if len(in.Teams) > t.TeamCount {
			return web.Invalid("too_many_teams", "This tournament has a set number of teams. Change it in settings.")
		}
		old, err := q.ListTournamentTeams(c, t.ID)
		if err != nil {
			return err
		}
		members, err := q.ListSquadMembers(c, t.ID)
		if err != nil {
			return err
		}
		names := map[string]bool{}
		for i := range in.Teams {
			team := &in.Teams[i]
			team.Name = strings.TrimSpace(team.Name)
			key := strings.ToLower(team.Name)
			if team.Name == "" || len(team.Name) > 60 || names[key] {
				return web.Invalid("bad_team", "Every team needs its own name.")
			}
			names[key] = true
			if !slices.ContainsFunc(old, func(o db.TournamentTeam) bool { return o.ID == team.ID }) {
				team.ID = uuid.NewV7().String()
			}
			if len(team.Crest) == 0 {
				team.Crest = raw.JSON("{}")
			}
			if team.Captain != "" && !slices.ContainsFunc(members, func(m db.ListSquadMembersRow) bool { return m.ID == team.Captain }) {
				return web.Invalid("bad_captain", "Choose a captain from the player list.")
			}
			if err := q.PutTournamentTeam(c, db.PutTournamentTeamParams{
				ID:           team.ID,
				TournamentID: t.ID,
				AcademyID:    t.AcademyID,
				Name:         team.Name,
				Crest:        team.Crest,
				Captain:      team.Captain,
				IsGuest:      team.Guest,
				Seed:         i + 1,
			}); err != nil {
				return err
			}
			if team.Captain != "" {
				if err := q.PlaceSquadMember(c, db.PlaceSquadMemberParams{TeamID: team.ID, ID: team.Captain, TournamentID: t.ID}); err != nil {
					return err
				}
			}
		}
		for _, o := range old {
			if slices.ContainsFunc(in.Teams, func(team TeamInput) bool { return team.ID == o.ID }) {
				continue
			}
			if err := s.dropTeam(c, q, o, members); err != nil {
				return err
			}
		}
		return s.toTeams(c, q, t)
	})
}

func (s *Service) dropTeam(c *web.Context, q *db.Queries, team db.TournamentTeam, members []db.ListSquadMembersRow) error {
	for _, m := range members {
		if m.TeamID != team.ID {
			continue
		}
		var err error
		if m.PersonID == nil {
			err = q.DropSquadMember(c, db.DropSquadMemberParams{ID: m.ID, TournamentID: team.TournamentID})
		} else {
			err = q.PlaceSquadMember(c, db.PlaceSquadMemberParams{ID: m.ID, TournamentID: team.TournamentID})
		}
		if err != nil {
			return err
		}
	}
	return q.DropTournamentTeam(c, db.DropTournamentTeamParams{ID: team.ID, TournamentID: team.TournamentID})
}

func (s *Service) toTeams(c *web.Context, q *db.Queries, t db.Tournament) error {
	if t.Status != Draft {
		return nil
	}
	return q.SetTournamentStatus(c, db.SetTournamentStatusParams{Status: Teams, ID: t.ID})
}

func (s *Service) noAuction(c *web.Context, q *db.Queries, tournament string) error {
	rows, err := q.ListAuctions(c, tournament)
	if err == nil && slices.ContainsFunc(rows, func(a db.Auction) bool { return a.Status == "live" || a.Status == "paused" }) {
		err = web.Conflict("auction_running", "Finish the auction first.")
	}
	return err
}

func (s *Service) addPlayers(c *web.Context) (any, error) {
	var in PlayersInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Draft, Teams)
		if err != nil {
			return err
		}
		if err := s.noAuction(c, q, t.ID); err != nil {
			return err
		}
		have, err := q.ListSquadMembers(c, t.ID)
		if err != nil {
			return err
		}
		if len(have)+len(in.People)+len(in.Guests) > mostPlayers {
			return web.Invalid("too_many_players", "A tournament can have up to 400 players.")
		}
		if err := s.addPeople(c, q, t, in.People); err != nil {
			return err
		}
		return s.addGuests(c, q, t, in.Guests)
	})
}

func (s *Service) addPeople(c *web.Context, q *db.Queries, t db.Tournament, people []string) error {
	if len(people) == 0 {
		return nil
	}
	students, err := q.ListStudents(c, db.ListStudentsParams{Sport: t.Sport, AcademyID: t.AcademyID, Status: "active"})
	if err != nil {
		return err
	}
	scores, err := s.strengths(c, q, c.Academy, students)
	if err != nil {
		return err
	}
	for _, id := range people {
		i := slices.IndexFunc(students, func(p db.ListStudentsRow) bool { return p.ID == id })
		if i < 0 {
			return web.Invalid("not_a_student", "Choose active players from this academy.")
		}
		p := students[i]
		row := db.InsertSquadMemberParams{
			ID:           uuid.NewV7().String(),
			TournamentID: t.ID,
			AcademyID:    t.AcademyID,
			PersonID:     &p.ID,
			Name:         p.Name,
			Role:         p.Role,
			Score:        middleScore,
		}
		if score, ok := scores[p.ID]; ok {
			row.Score, row.Rated = score, true
		}
		if err := q.InsertSquadMember(c, row); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) strengths(ctx context.Context, q *db.Queries, a db.Academy, students []db.ListStudentsRow) (map[string]int, error) {
	book, err := form.ForAcademy(ctx, q, a, s.Config.Form, form.Lately)
	if err != nil {
		return nil, err
	}
	list := make([]lineup.Candidate, 0, len(students))
	for _, p := range students {
		rows := book.Rows(p.ID)
		who := lineup.Candidate{ID: p.ID, Role: p.Role, Matches: len(rows)}
		rate, err := form.Rate(engine.SportID(a.Sport), p.Role, rows[:min(len(rows), s.Config.Form.Recent)])
		if err != nil {
			return nil, err
		}
		if rate.Known {
			who.Recent = &rate.Value
		}
		list = append(list, who)
	}
	return lineup.Strengths(list), nil
}

func (s *Service) addGuests(c *web.Context, q *db.Queries, t db.Tournament, guests []GuestInput) error {
	teams, err := q.ListTournamentTeams(c, t.ID)
	if err != nil {
		return err
	}
	for _, g := range guests {
		g.Name = strings.TrimSpace(g.Name)
		if g.Name == "" || len(g.Name) > 80 {
			return web.Invalid("bad_name", "Every guest needs a name.")
		}
		if !slices.ContainsFunc(teams, func(o db.TournamentTeam) bool { return o.ID == g.TeamID && o.IsGuest }) {
			return web.Invalid("bad_team", "Guests join a guest team.")
		}
		if err := q.InsertSquadMember(c, db.InsertSquadMemberParams{
			ID:           uuid.NewV7().String(),
			TournamentID: t.ID,
			AcademyID:    t.AcademyID,
			Name:         g.Name,
			Role:         g.Role,
			Score:        middleScore,
			TeamID:       g.TeamID,
		}); err != nil {
			return err
		}
	}
	return checkSizes(c, q, t)
}

func checkSizes(ctx context.Context, q *db.Queries, t db.Tournament) error {
	members, err := q.ListSquadMembers(ctx, t.ID)
	if err != nil {
		return err
	}
	sizes := map[string]int{}
	for _, m := range members {
		if sizes[m.TeamID]++; m.TeamID != "" && sizes[m.TeamID] > t.SquadSize {
			return web.Conflict("team_full", "That team already has a full squad.")
		}
	}
	return nil
}

func memberOf(ctx context.Context, q *db.Queries, tournament, id string) (db.ListSquadMembersRow, error) {
	members, err := q.ListSquadMembers(ctx, tournament)
	if err != nil {
		return db.ListSquadMembersRow{}, err
	}
	i := slices.IndexFunc(members, func(m db.ListSquadMembersRow) bool { return m.ID == id })
	if i < 0 {
		return db.ListSquadMembersRow{}, web.Invalid("not_in_list", "That player isn't in this tournament.")
	}
	return members[i], nil
}

func (s *Service) onMember(c *web.Context, act func(q *db.Queries, t db.Tournament, m db.ListSquadMembersRow) error) (any, error) {
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Draft, Teams)
		if err != nil {
			return err
		}
		if err := s.noAuction(c, q, t.ID); err != nil {
			return err
		}
		m, err := memberOf(c, q, t.ID, c.Path("member"))
		if err != nil {
			return err
		}
		return act(q, t, m)
	})
}

func (s *Service) changePlayer(c *web.Context) (any, error) {
	var in PlayerChange
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.onMember(c, func(q *db.Queries, t db.Tournament, m db.ListSquadMembersRow) error {
		if in.Role != "" && lineup.RoleLabels[in.Role] == "" {
			return web.Invalid("bad_role", "Choose a role from the list.")
		}
		return q.SetSquadRole(c, db.SetSquadRoleParams{Role: in.Role, ID: m.ID, TournamentID: t.ID})
	})
}

func (s *Service) removePlayer(c *web.Context) (any, error) {
	return s.onMember(c, func(q *db.Queries, t db.Tournament, m db.ListSquadMembersRow) error {
		if err := s.noCaptain(c, q, t.ID, m.ID, ""); err != nil {
			return err
		}
		return q.DropSquadMember(c, db.DropSquadMemberParams{ID: m.ID, TournamentID: t.ID})
	})
}

func (s *Service) noCaptain(c *web.Context, q *db.Queries, tournament, member, team string) error {
	teams, err := q.ListTournamentTeams(c, tournament)
	if err == nil && slices.ContainsFunc(teams, func(t db.TournamentTeam) bool { return t.Captain == member && t.ID != team }) {
		err = web.Conflict("is_captain", "Choose another captain for that team first.")
	}
	return err
}

func (s *Service) assign(c *web.Context) (any, error) {
	var in MovesInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Teams)
		if err != nil {
			return err
		}
		if err := s.noAuction(c, q, t.ID); err != nil {
			return err
		}
		teams, err := q.ListTournamentTeams(c, t.ID)
		if err != nil {
			return err
		}
		for _, move := range in.Moves {
			m, err := memberOf(c, q, t.ID, move.Player)
			if err != nil {
				return err
			}
			if move.TeamID != "" && !slices.ContainsFunc(teams, func(o db.TournamentTeam) bool { return o.ID == move.TeamID }) || move.TeamID == "" && m.PersonID == nil {
				return web.Invalid("bad_team", "Choose a team in this tournament.")
			}
			if err := s.noCaptain(c, q, t.ID, m.ID, move.TeamID); err != nil {
				return err
			}
			if err := q.PlaceSquadMember(c, db.PlaceSquadMemberParams{TeamID: move.TeamID, ID: m.ID, TournamentID: t.ID}); err != nil {
				return err
			}
		}
		return checkSizes(c, q, t)
	})
}

func hosts(teams []db.TournamentTeam) []string {
	var out []string
	for _, t := range teams {
		if !t.IsGuest {
			out = append(out, t.ID)
		}
	}
	return out
}

func (s *Service) clear(c *web.Context, q *db.Queries, t db.Tournament) ([]db.TournamentTeam, []db.ListSquadMembersRow, error) {
	if err := s.noAuction(c, q, t.ID); err != nil {
		return nil, nil, err
	}
	teams, err := q.ListTournamentTeams(c, t.ID)
	if err != nil {
		return nil, nil, err
	}
	if len(hosts(teams)) < 2 {
		return nil, nil, web.Invalid("few_teams", "Add at least 2 teams of your own first.")
	}
	if err := q.ClearSquads(c, t.ID); err != nil {
		return nil, nil, err
	}
	for _, team := range teams {
		if team.Captain == "" {
			continue
		}
		if err := q.PlaceSquadMember(c, db.PlaceSquadMemberParams{TeamID: team.ID, ID: team.Captain, TournamentID: t.ID}); err != nil {
			return nil, nil, err
		}
	}
	members, err := q.ListSquadMembers(c, t.ID)
	return teams, slices.DeleteFunc(members, func(m db.ListSquadMembersRow) bool { return m.TeamID != "" }), err
}

var required = map[engine.SportID][][]string{
	engine.Cricket:    {{"keeper"}, {"bowler", "all_rounder"}},
	engine.Football:   {{"goalkeeper"}},
	engine.Volleyball: {{"setter"}},
}

func (s *Service) balance(c *web.Context) (any, error) {
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Teams)
		if err != nil {
			return err
		}
		teams, open, err := s.clear(c, q, t)
		if err != nil {
			return err
		}
		list := make([]league.Member, len(open))
		for i, m := range open {
			list[i] = league.Member{ID: m.ID, Role: m.Role, Score: m.Score}
		}
		started := map[string]league.Member{}
		for _, team := range teams {
			if team.Captain != "" && !team.IsGuest {
				m, err := memberOf(c, q, t.ID, team.Captain)
				if err != nil {
					return err
				}
				started[team.ID] = league.Member{ID: m.ID, Role: m.Role, Score: m.Score}
			}
		}
		placed, _ := league.Balance(hosts(teams), started, list, required[engine.SportID(t.Sport)])
		for id, team := range placed {
			if err := q.PlaceSquadMember(c, db.PlaceSquadMemberParams{TeamID: team, ID: id, TournamentID: t.ID}); err != nil {
				return err
			}
		}
		return checkSizes(c, q, t)
	})
}

func (s *Service) startPicking(c *web.Context) (any, error) {
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Teams)
		if err != nil {
			return err
		}
		teams, _, err := s.clear(c, q, t)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(teams, func(o db.TournamentTeam) bool { return !o.IsGuest && o.Captain == "" }) {
			return web.Invalid("no_captain", "Every team needs a captain before picking starts.")
		}
		return q.SetTurn(c, db.SetTurnParams{Picking: true, TurnAt: store.Stamp(c.Now), ID: t.ID, AcademyID: t.AcademyID})
	})
}

type turn struct {
	team  string
	picks int
	last  db.ListSquadMembersRow
}

func turnOf(t db.Tournament, teams []db.TournamentTeam, members []db.ListSquadMembersRow) turn {
	out := turn{}
	open := 0
	sizes := map[string]int{}
	for _, m := range members {
		sizes[m.TeamID]++
		if m.Pick > out.picks {
			out.picks, out.last = m.Pick, m
		}
		if m.TeamID == "" {
			open++
		}
	}
	order := hosts(teams)
	if !t.Picking || open == 0 || len(order) == 0 {
		return out
	}
	if next := league.SnakeTurn(order, out.picks); sizes[next] < t.SquadSize {
		out.team = next
	}
	return out
}

func (s *Service) pick(c *web.Context) (any, error) {
	var in PickInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Teams)
		if err != nil {
			return err
		}
		teams, err := q.ListTournamentTeams(c, t.ID)
		if err != nil {
			return err
		}
		members, err := q.ListSquadMembers(c, t.ID)
		if err != nil {
			return err
		}
		now := turnOf(t, teams, members)
		if now.team == "" {
			return web.Conflict("no_turn", "Nobody is picking right now.")
		}
		m, err := memberOf(c, q, t.ID, in.Player)
		if err != nil {
			return err
		}
		if m.TeamID != "" {
			return web.Conflict("taken", m.Name+" is already in a team.")
		}
		if !c.Roles.RunsTournaments {
			team := teams[slices.IndexFunc(teams, func(o db.TournamentTeam) bool { return o.ID == now.team })]
			captain, err := memberOf(c, q, t.ID, team.Captain)
			if err != nil {
				return err
			}
			if captain.PersonID == nil || *captain.PersonID != c.Viewer.PersonID {
				return web.Conflict("not_your_turn", "It's another captain's turn.")
			}
		}
		if err := q.PlaceSquadMember(c, db.PlaceSquadMemberParams{TeamID: now.team, Pick: now.picks + 1, ID: m.ID, TournamentID: t.ID}); err != nil {
			return err
		}
		return q.SetTurn(c, db.SetTurnParams{Picking: true, TurnAt: store.Stamp(c.Now), ID: t.ID, AcademyID: t.AcademyID})
	})
}

func (s *Service) undoPick(c *web.Context) (any, error) {
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Teams)
		if err != nil {
			return err
		}
		members, err := q.ListSquadMembers(c, t.ID)
		if err != nil {
			return err
		}
		last := turnOf(t, nil, members)
		if last.picks == 0 {
			return web.Conflict("nothing_to_undo", "Nobody has been picked yet.")
		}
		if err := q.PlaceSquadMember(c, db.PlaceSquadMemberParams{ID: last.last.ID, TournamentID: t.ID}); err != nil {
			return err
		}
		return q.SetTurn(c, db.SetTurnParams{Picking: true, TurnAt: store.Stamp(c.Now), ID: t.ID, AcademyID: t.AcademyID})
	})
}
