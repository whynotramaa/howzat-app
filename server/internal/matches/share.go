package matches

import (
	"context"
	"fmt"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/schedule"
	"github.com/whynotramaa/howzat-app/server/internal/share"
	"github.com/whynotramaa/howzat-app/server/internal/store"
)

func (s *Service) Card(ctx context.Context, slug string) (share.Card, error) {
	m, err := s.publicMatch(ctx, slug)
	if err != nil {
		return share.Card{}, err
	}
	q := s.Store.Q()
	teams, err := q.ListMatchTeams(ctx, m.ID)
	if err != nil {
		return share.Card{}, err
	}
	out := share.Card{
		Path: "/m/" + share.Slug(m.PublicToken, teams[0].Name, teams[1].Name), Key: fmt.Sprintf("%d.%d.%s", m.Epoch, m.Seq, m.Status),
		Duel: true, Line: m.Summary,
	}
	for _, t := range teams {
		out.Teams = append(out.Teams, share.Team{Name: t.Name, Crest: t.Crest})
	}
	var now struct {
		Board engine.Board `json:"board"`
	}
	if saved, err := q.GetMatchSnapshot(ctx, m.ID); err == nil {
		if err := saved.Body.Into(&now); err != nil {
			return out, err
		}
	} else if !store.Missing(err) {
		return out, err
	}
	begun := m.Seq > 0
	if begun {
		for i, t := range now.Board.Teams {
			out.Teams[i].Score, out.Teams[i].Detail = t.Score, t.Detail
		}
	}
	switch m.Status {
	case Finished, Confirmed:
		out.Tag = "Final"
	case Live, Paused:
		out.Tag, out.Live, out.Line = "Live", true, now.Board.Status
	default:
		out.Line = s.when(ctx, m.AcademyID, m.StartsAt)
	}
	out.Title = out.Teams[0].Name + " v " + out.Teams[1].Name
	if begun {
		out.Title = fmt.Sprintf("%s %s v %s %s", out.Teams[0].Name, out.Teams[0].Score, out.Teams[1].Name, out.Teams[1].Score)
	}
	out.Words = out.Line
	if out.Live {
		out.Words = "Live now on Howzat. " + out.Line
	}
	return out, nil
}

func (s *Service) when(ctx context.Context, academy *string, starts string) string {
	if academy == nil || starts == "" {
		return ""
	}
	a, err := s.Store.Q().GetAcademy(ctx, *academy)
	if err != nil {
		return ""
	}
	return schedule.When(starts, a.Timezone)
}
