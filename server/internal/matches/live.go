package matches

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/schedule"
	"github.com/whynotramaa/howzat-app/server/internal/share"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	resultDelay = 2 * time.Minute
	remindAhead = 24 * time.Hour
)

type LiveMatch struct {
	ID       string         `json:"id"`
	Title    string         `json:"title"`
	Sport    string         `json:"sport"`
	Kind     string         `json:"kind"`
	Status   string         `json:"status"`
	StartsAt string         `json:"starts_at"`
	Epoch    int            `json:"epoch"`
	Seq      int            `json:"seq"`
	Winner   string         `json:"winner"`
	Summary  string         `json:"summary"`
	Teams    []db.MatchTeam `json:"teams"`
	Snapshot raw.JSON       `json:"snapshot" tstype:"Snapshot | null"`
}

type namer func(p db.ListMatchPlayersRow) string

func keepName(p db.ListMatchPlayersRow) string { return p.Name }

func SetupOf(ctx context.Context, q *db.Queries, m db.Match, name namer) (engine.Setup, error) {
	var setup engine.Setup
	if err := m.Config.Into(&setup.Config); err != nil {
		return setup, err
	}
	teams, err := q.ListMatchTeams(ctx, m.ID)
	if err != nil {
		return setup, err
	}
	players, err := q.ListMatchPlayers(ctx, m.ID)
	if err != nil {
		return setup, err
	}
	for _, t := range teams {
		team := engine.Team{ID: t.ID, Name: t.Name, Players: []engine.Player{}}
		for _, p := range players {
			if p.TeamID == t.ID {
				team.Players = append(team.Players, engine.Player{ID: p.ID, Name: name(p), Role: p.Role, Starting: p.Starting, Keeper: p.Keeper, Libero: p.Libero})
			}
		}
		setup.Lineups[t.Side] = team
	}
	return setup, nil
}

func Replay(ctx context.Context, q *db.Queries, m db.Match) (*engine.Match, error) {
	return replayAs(ctx, q, m, keepName)
}

func replayAs(ctx context.Context, q *db.Queries, m db.Match, name namer) (*engine.Match, error) {
	setup, err := SetupOf(ctx, q, m, name)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListMatchEvents(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	events := make([]engine.Event, len(rows))
	for i, r := range rows {
		at, err := time.Parse(time.RFC3339Nano, r.OccurredAt)
		if err != nil {
			return nil, err
		}
		events[i] = engine.Event{
			ID:         r.ID,
			MatchID:    r.MatchID,
			Seq:        r.Seq,
			Epoch:      r.Epoch,
			Type:       r.Type,
			Version:    r.Version,
			Payload:    json.RawMessage(r.Payload),
			OccurredAt: at,
			DeviceID:   r.DeviceID,
		}
	}
	game, err := engine.Replay(setup, events)
	if err != nil {
		return nil, fmt.Errorf("replay match %s: %w", m.ID, err)
	}
	return game, nil
}

func (s *Service) Watch(ctx context.Context, q *db.Queries, m db.Match, public bool) (*engine.Match, error) {
	if !public {
		return Replay(ctx, q, m)
	}
	name, err := s.publicNames(ctx, q, m)
	if err != nil {
		return nil, err
	}
	return replayAs(ctx, q, m, name)
}

func (s *Service) live(ctx context.Context, q *db.Queries, m db.Match, public bool) (LiveMatch, error) {
	out := LiveMatch{
		ID:       m.ID,
		Title:    m.Title,
		Sport:    m.Sport,
		Kind:     m.Kind,
		Status:   m.Status,
		StartsAt: m.StartsAt,
		Epoch:    m.Epoch,
		Seq:      m.Seq,
		Winner:   m.Winner,
		Summary:  m.Summary,
	}
	var err error
	if out.Teams, err = q.ListMatchTeams(ctx, m.ID); err != nil {
		return out, err
	}
	if m.Status == Draft {
		return out, nil
	}
	if !public {
		saved, err := q.GetMatchSnapshot(ctx, m.ID)
		if err == nil {
			out.Snapshot = saved.Body
			return out, nil
		}
		if !store.Missing(err) {
			return out, err
		}
	}
	name := keepName
	if public {
		if name, err = s.publicNames(ctx, q, m); err != nil {
			return out, err
		}
	}
	game, err := replayAs(ctx, q, m, name)
	if err != nil {
		return out, err
	}
	out.Snapshot = raw.Of(game.Snapshot())
	return out, nil
}

func (s *Service) publicNames(ctx context.Context, q *db.Queries, m db.Match) (namer, error) {
	players, err := q.ListMatchPlayers(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for i, p := range players {
		names[p.ID] = people.PublicName(p.Name, p.BirthDate, s.Now())
		if p.PersonID == nil {
			continue
		}
		ok, err := people.Consented(ctx, q, db.Person{ID: *p.PersonID, BirthDate: p.BirthDate}, s.Now())
		if err != nil {
			return nil, err
		}
		if !ok {
			names[p.ID] = fmt.Sprintf("Player %d", i+1)
		}
	}
	return func(p db.ListMatchPlayersRow) string { return names[p.ID] }, nil
}

func (s *Service) refresh(ctx context.Context, q *db.Queries, m db.Match) (*engine.Match, error) {
	game, err := Replay(ctx, q, m)
	if err != nil {
		return nil, err
	}
	return game, SaveSnapshot(ctx, q, m.ID, game)
}

func SaveSnapshot(ctx context.Context, q *db.Queries, id string, game *engine.Match) error {
	now := game.Snapshot()
	return q.PutMatchSnapshot(ctx, db.PutMatchSnapshotParams{
		MatchID: id, Seq: now.Seq, Body: raw.Of(now), HomeScore: now.Board.Teams[0].Score, AwayScore: now.Board.Teams[1].Score, LiveStatus: now.Board.Status,
	})
}

func (s *Service) publish(ctx context.Context, id string) {
	ctx = context.WithoutCancel(ctx)
	q := s.Store.Q()
	m, err := q.GetMatch(ctx, id)
	if err == nil {
		err = s.publishTo(ctx, q, m, "match/"+id, false)
	}
	if err == nil && m.IsPublic {
		err = s.publishTo(ctx, q, m, "public/"+m.PublicToken, true)
	}
	if err != nil {
		s.Log.Error("live update failed", "match", id, "error", err)
	}
	if m.TournamentID != "" {
		s.Hub.Publish("tournament/"+m.TournamentID, web.Message{Seq: m.Seq, Body: raw.Of(map[string]string{"match": id})})
	}
}

func (s *Service) publishTo(ctx context.Context, q *db.Queries, m db.Match, topic string, public bool) error {
	if !s.Hub.Watched(topic) {
		return nil
	}
	body, err := s.live(ctx, q, m, public)
	if err == nil {
		s.Hub.Publish(topic, web.Message{Seq: m.Seq, Body: raw.Of(body)})
	}
	return err
}

func (s *Service) stream(c *web.Context) (any, error) {
	m, _, err := s.load(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	return s.Hub.Serve(c, "match/"+m.ID, func() (web.Message, error) { return s.first(c, m.ID, false) })
}

func (s *Service) first(c *web.Context, id string, public bool) (web.Message, error) {
	m, err := s.Store.Q().GetMatch(c, id)
	if err != nil {
		return web.Message{}, err
	}
	body, err := s.live(c, s.Store.Q(), m, public)
	return web.Message{Seq: m.Seq, Body: raw.Of(body)}, err
}

func (s *Service) publicMatch(c context.Context, slug string) (db.Match, error) {
	m, err := s.Store.Q().GetMatchByToken(c, share.Token(slug))
	if err != nil || m.AcademyID == nil {
		return m, err
	}
	a, err := s.Store.Q().GetAcademy(c, *m.AcademyID)
	if err == nil && a.SuspendedAt != "" {
		return m, web.NotFound()
	}
	return m, err
}

func (s *Service) publicShow(c *web.Context) (any, error) {
	m, err := s.publicMatch(c, c.Path("token"))
	if err != nil {
		return nil, err
	}
	return s.live(c, s.Store.Q(), m, true)
}

func (s *Service) publicStream(c *web.Context) (any, error) {
	m, err := s.publicMatch(c, c.Path("token"))
	if err != nil {
		return nil, err
	}
	return s.Hub.Serve(c, "public/"+m.PublicToken, func() (web.Message, error) { return s.first(c, m.ID, true) })
}

func (s *Service) tell(ctx context.Context, q *db.Queries, m db.Match, message notify.Message) error {
	if m.AcademyID == nil {
		return nil
	}
	a, err := q.GetAcademy(ctx, *m.AcademyID)
	if err != nil {
		return err
	}
	to, err := q.MatchPeople(ctx, m.ID)
	if err != nil {
		return err
	}
	message.Academy, message.People, message.Link = a, to, "/matches/"+m.ID
	return s.Notify.Send(ctx, q, message)
}

func (s *Service) announce(ctx context.Context, payload raw.JSON) error {
	var job struct {
		Match string `json:"match"`
	}
	if err := payload.Into(&job); err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *db.Queries) error {
		m, err := q.GetMatch(ctx, job.Match)
		if err != nil || m.Status != Finished && m.Status != Confirmed {
			return err
		}
		return s.tell(ctx, q, m, notify.Message{Kind: notify.Result, Title: m.Title, Body: m.Summary, Dedupe: "result/" + m.ID})
	})
}

func (s *Service) remind(ctx context.Context) error {
	now := s.Now()
	due, err := s.Store.Q().MatchesToRemind(ctx, store.Stamp(now.Add(remindAhead)))
	if err != nil {
		return err
	}
	for _, m := range due {
		a, err := s.Store.Q().GetAcademy(ctx, *m.AcademyID)
		if err != nil {
			return err
		}
		starts, err := store.ParseStamp(m.StartsAt)
		if err != nil {
			return err
		}
		if notify.ReminderAt(starts, a.Timezone).After(now) {
			continue
		}
		if err := s.Store.Tx(ctx, func(q *db.Queries) error {
			if err := q.MarkMatchReminded(ctx, db.MarkMatchRemindedParams{RemindedAt: store.Stamp(now), ID: m.ID}); err != nil {
				return err
			}
			if !starts.After(now) {
				s.Log.Info("late reminder dropped", "match", m.ID)
				return nil
			}
			return s.tell(ctx, q, m, notify.Message{
				Kind:   notify.Reminder,
				Title:  m.Title,
				Body:   schedule.When(m.StartsAt, a.Timezone),
				Dedupe: "reminder/" + m.ID + "/" + m.StartsAt,
			})
		}); err != nil {
			return err
		}
	}
	return nil
}
