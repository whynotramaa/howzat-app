package tournaments

import (
	"context"
	"fmt"

	"github.com/whynotramaa/howzat-app/server/internal/pdf"
	"github.com/whynotramaa/howzat-app/server/internal/share"
)

func (s *Service) Card(ctx context.Context, slug string) (share.Card, error) {
	t, a, err := s.publicOne(ctx, slug)
	if err != nil {
		return share.Card{}, err
	}
	teams, err := s.Store.Q().ListTournamentTeams(ctx, t.ID)
	if err != nil {
		return share.Card{}, err
	}
	out := share.Card{
		Path: "/t/" + share.Slug(t.PublicToken, t.Name), Key: fmt.Sprintf("%s.%d", t.Status, len(teams)),
		Title: t.Name, Over: a.Name, Line: pdf.Between(t.StartsOn, t.EndsOn),
	}
	switch t.Status {
	case Live:
		out.Tag, out.Live = "Live", true
	case Finished:
		out.Tag = "Final"
	}
	for _, team := range teams {
		out.Teams = append(out.Teams, share.Team{Name: team.Name, Crest: team.Crest})
	}
	out.Words = fmt.Sprintf("%d teams, %s. Fixtures, live scores and the table.", len(teams), out.Line)
	return out, nil
}
