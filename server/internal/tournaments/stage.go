package tournaments

import (
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type Side struct {
	Name   string
	Crest  raw.JSON
	People []string
}

func (s *Service) Stage(c *web.Context, q *db.Queries, in Input, sides []Side) (string, error) {
	id, err := insert(c, q, in)
	if err != nil {
		return "", err
	}
	t, err := q.GetTournament(c, db.GetTournamentParams{ID: id, AcademyID: c.Academy.ID})
	if err != nil {
		return "", err
	}
	for i, side := range sides {
		if err := s.addPeople(c, q, t, side.People); err != nil {
			return "", err
		}
		members, err := q.ListSquadMembers(c, id)
		if err != nil {
			return "", err
		}
		team, captain := uuid.NewV7().String(), ""
		for _, m := range members {
			if m.TeamID != "" {
				continue
			}
			if captain == "" || *m.PersonID == side.People[0] {
				captain = m.ID
			}
			if err := q.PlaceSquadMember(c, db.PlaceSquadMemberParams{TeamID: team, ID: m.ID, TournamentID: id}); err != nil {
				return "", err
			}
		}
		if err := q.PutTournamentTeam(c, db.PutTournamentTeamParams{
			ID:           team,
			TournamentID: id,
			AcademyID:    t.AcademyID,
			Name:         side.Name,
			Crest:        side.Crest,
			Captain:      captain,
			Seed:         i + 1,
		}); err != nil {
			return "", err
		}
	}
	if err := q.SetTournamentStatus(c, db.SetTournamentStatusParams{Status: Teams, ID: id}); err != nil {
		return "", err
	}
	if t, err = q.GetTournament(c, db.GetTournamentParams{ID: id, AcademyID: c.Academy.ID}); err != nil {
		return "", err
	}
	teams, err := q.ListTournamentTeams(c, id)
	if err != nil {
		return "", err
	}
	members, err := q.ListSquadMembers(c, id)
	if err != nil {
		return "", err
	}
	if err := checkSquads(t, in.Settings, teams, members); err != nil {
		return "", err
	}
	return id, explain(s.publishFixtures(c, q, t, in.Settings, teams, members))
}
