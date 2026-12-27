package tournaments

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/bidding"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type AuctionInput struct {
	Settings bidding.Settings `json:"settings"`
}

type AuctionEvent struct {
	ID     string `json:"id"`
	Seq    int    `json:"seq"`
	Type   string `json:"type"`
	Team   string `json:"team"`
	Amount int    `json:"amount"`
}

type AuctionPlayer struct {
	ID       string `json:"id"`
	PersonID string `json:"person_id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Tier     string `json:"tier"`
	Score    int    `json:"score"`
	Rated    bool   `json:"rated"`
}

type AuctionView struct {
	ID           string           `json:"id"`
	TournamentID string           `json:"tournament_id"`
	Tournament   string           `json:"tournament"`
	Sport        string           `json:"sport"`
	Settings     bidding.Settings `json:"settings"`
	Status       string           `json:"status"`
	Auctioneer   string           `json:"auctioneer"`
	Control      bool             `json:"control"`
	Manage       bool             `json:"manage"`
	ScreenToken  string           `json:"screen_token"`
	Teams        []Team           `json:"teams"`
	Players      []AuctionPlayer  `json:"players"`
	State        bidding.State    `json:"state"`
}

type lots struct {
	Teams   []string `json:"teams"`
	Players []string `json:"players"`
}

type sale struct {
	row     db.Auction
	t       db.Tournament
	set     bidding.Settings
	lots    lots
	teams   []db.TournamentTeam
	members []db.ListSquadMembersRow
	game    *bidding.Auction
}

func (s *Service) auctions(c *web.Context) (any, error) {
	t, _, err := s.load(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	rows, err := s.Store.Q().ListAuctions(c, t.ID)
	if err != nil {
		return nil, err
	}
	out := []AuctionView{}
	for _, row := range rows {
		if row.Status == bidding.Draft && !c.Roles.Staff() {
			continue
		}
		v, err := s.viewAuction(c, s.Store.Q(), row, c, false)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *Service) addAuction(c *web.Context) (any, error) {
	var in AuctionInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	id := uuid.NewV7().String()
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Teams)
		if err != nil {
			return err
		}
		if err := s.noAuction(c, q, t.ID); err != nil {
			return err
		}
		return q.InsertAuction(c, db.InsertAuctionParams{
			ID:           id,
			TournamentID: t.ID,
			AcademyID:    t.AcademyID,
			Settings:     raw.Of(in.Settings),
			Auctioneer:   c.Viewer.PersonID,
			ScreenToken:  secret.Token(),
			CreatedAt:    store.Stamp(c.Now),
		})
	}); err != nil {
		return nil, err
	}
	c.R.SetPathValue("auction", id)
	return s.showAuction(c)
}

func (s *Service) saveAuction(c *web.Context) (any, error) {
	var in AuctionInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.onAuction(c, func(q *db.Queries, a *sale) error {
		if a.row.Status != bidding.Draft {
			return web.Conflict("locked", "These settings are locked. Copy the auction to change them.")
		}
		return q.SetAuctionSettings(c, db.SetAuctionSettingsParams{Settings: raw.Of(in.Settings), ID: a.row.ID, AcademyID: a.row.AcademyID})
	})
}

func (s *Service) openSale(ctx context.Context, q *db.Queries, row db.Auction) (*sale, error) {
	a := &sale{row: row}
	var err error
	if a.t, err = q.TournamentOf(ctx, row.TournamentID); err != nil {
		return nil, err
	}
	if err := row.Settings.Into(&a.set); err != nil {
		return nil, err
	}
	if a.teams, err = q.ListTournamentTeams(ctx, a.t.ID); err != nil {
		return nil, err
	}
	if a.members, err = q.ListSquadMembers(ctx, a.t.ID); err != nil {
		return nil, err
	}
	if row.Status == bidding.Draft {
		a.lots = lots{Teams: hosts(a.teams), Players: []string{}}
	} else if err := row.Lots.Into(&a.lots); err != nil {
		return nil, err
	}
	events, err := q.ListAuctionEvents(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	log := make([]bidding.Event, len(events))
	for i, e := range events {
		log[i] = bidding.Event{ID: e.ID, Seq: e.Seq, Type: e.Type, Payload: json.RawMessage(e.Payload)}
	}
	a.game, err = bidding.Replay(a.set, a.lots.Teams, a.lots.Players, log)
	return a, err
}

func (s *Service) onAuction(c *web.Context, act func(q *db.Queries, a *sale) error) (any, error) {
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		row, err := q.GetAuction(c, db.GetAuctionParams{ID: c.Path("auction"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		a, err := s.openSale(c, q, row)
		if err != nil {
			return err
		}
		return act(q, a)
	}); err != nil {
		if rule, ok := bidding.Code(err); ok {
			return nil, web.Conflict(rule.Code, rule.Message)
		}
		return nil, err
	}
	s.publishAuction(c.Path("auction"))
	s.Jobs.Wake()
	return s.showAuction(c)
}

func order(set bidding.Settings, open []db.ListSquadMembersRow) []string {
	tier := map[string]int{}
	for i, t := range set.Tiers {
		for _, p := range t.Players {
			tier[p] = i - len(set.Tiers)
		}
	}
	ids := make([]string, len(open))
	for i, m := range open {
		ids[i] = m.ID
	}
	rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	slices.SortStableFunc(ids, func(a, b string) int { return tier[a] - tier[b] })
	return ids
}

func (s *Service) startAuction(c *web.Context) (any, error) {
	return s.onAuction(c, func(q *db.Queries, a *sale) error {
		if a.row.Status != bidding.Draft {
			return web.Conflict("started", "This auction has already started.")
		}
		if a.t.Status != Teams {
			return web.Conflict("wrong_stage", "This tournament is past that step.")
		}
		if err := s.noAuction(c, q, a.t.ID); err != nil {
			return err
		}
		if err := q.ClearSquads(c, a.t.ID); err != nil {
			return err
		}
		captains := map[string]bool{}
		for _, t := range a.teams {
			if t.Captain == "" {
				continue
			}
			captains[t.Captain] = true
			if err := q.PlaceSquadMember(c, db.PlaceSquadMemberParams{TeamID: t.ID, ID: t.Captain, TournamentID: a.t.ID}); err != nil {
				return err
			}
		}
		open := slices.DeleteFunc(slices.Clone(a.members), func(m db.ListSquadMembersRow) bool { return m.PersonID == nil || captains[m.ID] })
		if err := a.set.Check(len(a.lots.Teams), len(open)); err != nil {
			return err
		}
		room := a.t.SquadSize
		if len(captains) > 0 {
			room--
		}
		if a.set.MaxSquad > room {
			return web.Invalid("bad_settings", "The biggest squad must fit the tournament's squad size, with captains counted.")
		}
		a.lots.Players = order(a.set, open)
		if err := q.SetAuctionStatus(c, db.SetAuctionStatusParams{Status: bidding.Live, Lots: raw.Of(a.lots), ID: a.row.ID, AcademyID: a.row.AcademyID}); err != nil {
			return err
		}
		var err error
		if a.game, err = bidding.Replay(a.set, a.lots.Teams, a.lots.Players, nil); err != nil {
			return err
		}
		return a.add(c, q, bidding.Event{ID: uuid.NewV7().String(), Seq: 1, Type: bidding.Started, Payload: json.RawMessage("{}")})
	})
}

func (a *sale) add(c *web.Context, q *db.Queries, e bidding.Event) error {
	if err := a.game.Append(e); err != nil {
		return err
	}
	if err := q.InsertAuctionEvent(c, db.InsertAuctionEventParams{
		ID:         e.ID,
		AuctionID:  a.row.ID,
		AcademyID:  a.row.AcademyID,
		Seq:        e.Seq,
		Type:       e.Type,
		Payload:    raw.JSON(e.Payload),
		RecordedBy: c.Viewer.PersonID,
		OccurredAt: store.Stamp(c.Now),
	}); err != nil {
		return err
	}
	state := a.game.State()
	return q.PutAuctionSnapshot(c, db.PutAuctionSnapshotParams{AuctionID: a.row.ID, Seq: e.Seq, Body: raw.Of(state)})
}

func (s *Service) takeAuction(c *web.Context) (any, error) {
	return s.onAuction(c, func(q *db.Queries, a *sale) error {
		if a.row.Status == bidding.Finished {
			return web.Conflict("finished", "This auction has finished.")
		}
		if err := q.SetAuctioneer(c, db.SetAuctioneerParams{Auctioneer: c.Viewer.PersonID, ID: a.row.ID, AcademyID: a.row.AcademyID}); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{
			Academy: a.row.AcademyID,
			Actor:   c.Viewer.PersonID,
			Action:  "auction.control",
			Subject: a.row.ID,
			Detail:  map[string]any{"from": a.row.Auctioneer},
			At:      c.Now,
		})
	})
}

func (s *Service) auctionEvent(c *web.Context) (any, error) {
	var in AuctionEvent
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(in.ID); err != nil {
		return nil, web.Invalid("bad_event", "This action needs its own ID.")
	}
	return s.onAuction(c, func(q *db.Queries, a *sale) error {
		if a.row.Auctioneer != c.Viewer.PersonID {
			return web.Conflict("not_auctioneer", "Someone else is running this auction.")
		}
		if a.game.Has(in.ID) {
			return nil
		}
		if err := a.add(c, q, bidding.Event{ID: in.ID, Seq: in.Seq, Type: in.Type, Payload: a.payload(in)}); err != nil {
			return err
		}
		state := a.game.State()
		if state.Status == a.row.Status {
			return nil
		}
		if err := q.SetAuctionStatus(c, db.SetAuctionStatusParams{
			Status:    state.Status,
			Lots:      raw.Of(a.lots),
			ID:        a.row.ID,
			AcademyID: a.row.AcademyID,
		}); err != nil || state.Status != bidding.Finished {
			return err
		}
		return s.deliverSquads(c, q, a, state)
	})
}

func (a *sale) payload(in AuctionEvent) json.RawMessage {
	state := a.game.State()
	switch in.Type {
	case bidding.LotOpened:
		if len(state.Queue) > 0 {
			return json.RawMessage(raw.Of(bidding.Lot{Player: state.Queue[0]}))
		}
	case bidding.LotReopened:
		if len(state.Passed) > 0 {
			return json.RawMessage(raw.Of(bidding.Lot{Player: state.Passed[0]}))
		}
	case bidding.Bid:
		return json.RawMessage(raw.Of(bidding.Offer{Team: in.Team, Amount: in.Amount}))
	case bidding.Voided:
		return json.RawMessage(raw.Of(bidding.Target{Target: state.UndoID}))
	}
	return json.RawMessage("{}")
}

func (s *Service) deliverSquads(c *web.Context, q *db.Queries, a *sale, state bidding.State) error {
	n := 0
	for _, team := range state.Teams {
		for _, p := range team.Squad {
			n++
			if err := q.PlaceSquadMember(c, db.PlaceSquadMemberParams{TeamID: team.ID, Price: p.Price, ID: p.Player, TournamentID: a.t.ID}); err != nil {
				return err
			}
		}
	}
	if err := audit.Log(c, q, audit.Entry{
		Academy: a.row.AcademyID,
		Actor:   c.Viewer.PersonID,
		Action:  "auction.finished",
		Subject: a.row.ID,
		Detail:  map[string]any{"sold": n},
		At:      c.Now,
	}); err != nil {
		return err
	}
	return s.Jobs.Add(c, q, changedJob, a.t.ID, map[string]string{"tournament": a.t.ID}, c.Now)
}

func (s *Service) showAuction(c *web.Context) (any, error) {
	q := s.Store.Q()
	row, err := q.GetAuction(c, db.GetAuctionParams{ID: c.Path("auction"), AcademyID: c.Academy.ID})
	if err != nil {
		return nil, err
	}
	if row.Status == bidding.Draft && !c.Roles.Staff() {
		return nil, web.NotFound()
	}
	return s.viewAuction(c, q, row, c, false)
}

func (s *Service) viewAuction(ctx context.Context, q *db.Queries, row db.Auction, viewer *web.Context, public bool) (AuctionView, error) {
	a, err := s.openSale(ctx, q, row)
	if err != nil {
		return AuctionView{}, err
	}
	out := AuctionView{
		ID:           row.ID,
		TournamentID: a.t.ID,
		Tournament:   a.t.Name,
		Sport:        a.t.Sport,
		Settings:     a.set,
		Status:       row.Status,
		Auctioneer:   row.Auctioneer,
		Teams:        []Team{},
		Players:      []AuctionPlayer{},
		State:        a.game.State(),
	}
	out.State.Status = row.Status
	if viewer != nil {
		out.Manage = viewer.Roles.RunsTournaments
		out.Control = out.Manage && row.Auctioneer == viewer.Viewer.PersonID
	}
	if out.Manage {
		out.ScreenToken = row.ScreenToken
	}
	for _, t := range a.teams {
		if slices.Contains(a.lots.Teams, t.ID) {
			out.Teams = append(out.Teams, Team{ID: t.ID, Name: t.Name, Crest: t.Crest, Captain: t.Captain})
		}
	}
	tiers := map[string]string{}
	for _, t := range a.set.Tiers {
		for _, p := range t.Players {
			tiers[p] = t.Name
		}
	}
	for i, m := range a.members {
		p := AuctionPlayer{ID: m.ID, Name: m.Name, Role: m.Role, Tier: tiers[m.ID]}
		if out.Manage {
			p.Score, p.Rated = m.Score, m.Rated
		}
		if public {
			if p.Name, err = s.publicName(ctx, q, m, i); err != nil {
				return out, err
			}
		} else if m.PersonID != nil {
			p.PersonID = *m.PersonID
		}
		out.Players = append(out.Players, p)
	}
	return out, nil
}

func (s *Service) publishAuction(id string) {
	s.Hub.Publish("auction/"+id, web.Message{Body: raw.Of(map[string]string{"auction": id})})
}

func (s *Service) watchAuction(c *web.Context, id string) (any, error) {
	return s.Hub.Serve(c, "auction/"+id, func() (web.Message, error) {
		return web.Message{Body: raw.Of(map[string]string{"auction": id})}, nil
	})
}

func (s *Service) streamAuction(c *web.Context) (any, error) {
	row, err := s.Store.Q().GetAuction(c, db.GetAuctionParams{ID: c.Path("auction"), AcademyID: c.Academy.ID})
	if err != nil {
		return nil, err
	}
	return s.watchAuction(c, row.ID)
}

func (s *Service) screen(c *web.Context) (db.Auction, error) {
	row, err := s.Store.Q().GetAuctionByToken(c, c.Path("token"))
	if err != nil {
		return row, err
	}
	_, err = s.openAcademy(c, row.AcademyID)
	return row, err
}

func (s *Service) publicAuction(c *web.Context) (any, error) {
	row, err := s.screen(c)
	if err != nil {
		return nil, err
	}
	return s.viewAuction(c, s.Store.Q(), row, nil, true)
}

func (s *Service) publicAuctionStream(c *web.Context) (any, error) {
	row, err := s.screen(c)
	if err != nil {
		return nil, err
	}
	return s.watchAuction(c, row.ID)
}
