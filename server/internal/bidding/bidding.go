package bidding

import (
	"encoding/json"
	"errors"
	"slices"
)

const (
	Started     = "started"
	LotOpened   = "lot_opened"
	Bid         = "bid"
	Sold        = "sold"
	Unsold      = "unsold"
	LotReopened = "lot_reopened"
	Paused      = "paused"
	Resumed     = "resumed"
	Finished    = "finished"
	Voided      = "voided"

	Draft = "draft"
	Live  = "live"

	Increments = 3
)

type Settings struct {
	Purse      int    `json:"purse"`
	Base       int    `json:"base"`
	Increments []int  `json:"increments"`
	MinSquad   int    `json:"min_squad"`
	MaxSquad   int    `json:"max_squad"`
	Tiers      []Tier `json:"tiers"`
}

type Tier struct {
	Name    string   `json:"name"`
	Players []string `json:"players"`
}

type Event struct {
	ID      string          `json:"id"`
	Seq     int             `json:"seq"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload" tstype:"unknown"`
}

type Lot struct {
	Player string `json:"player"`
}

type Offer struct {
	Team   string `json:"team"`
	Amount int    `json:"amount"`
}

type Target struct {
	Target string `json:"target"`
}

type Purchase struct {
	Player string `json:"player"`
	Price  int    `json:"price"`
}

type Team struct {
	ID     string     `json:"id"`
	Left   int        `json:"left"`
	MaxBid int        `json:"max_bid"`
	Squad  []Purchase `json:"squad"`
}

type State struct {
	Status string   `json:"status"`
	Seq    int      `json:"seq"`
	Round  int      `json:"round"`
	Player string   `json:"player"`
	Price  int      `json:"price"`
	Leader string   `json:"leader"`
	Bids   []Offer  `json:"bids"`
	Queue  []string `json:"queue"`
	Passed []string `json:"passed"`
	Teams  []Team   `json:"teams"`
	Undo   string   `json:"undo"`
	UndoID string   `json:"undo_id"`
	Short  []string `json:"short"`
}

type RuleError struct{ Code, Message string }

func (e *RuleError) Error() string { return e.Message }

func reject(code, message string) error { return &RuleError{code, message} }

type Auction struct {
	settings Settings
	teams    []string
	order    []string
	log      []Event
}

func (s Settings) Check(teams, players int) error {
	switch {
	case s.Base < 1 || s.MinSquad < 1 || s.MaxSquad < s.MinSquad:
		return reject("bad_settings", "Set a base price and squad sizes.")
	case len(s.Increments) != Increments || slices.Min(s.Increments) < 1 || len(slices.Compact(slices.Sorted(slices.Values(s.Increments)))) != Increments:
		return reject("bad_increments", "Set exactly 3 different bid steps.")
	case s.Purse < s.Base*s.MinSquad:
		return reject("small_purse", "The purse must cover the smallest squad at the base price.")
	case teams < 2:
		return reject("few_teams", "Add at least 2 teams.")
	case players < teams*s.MinSquad:
		return reject("few_players", "There aren't enough players for every team's smallest squad.")
	}
	return nil
}

func Replay(settings Settings, teams, order []string, log []Event) (*Auction, error) {
	a := &Auction{settings: settings, teams: teams, order: order, log: log}
	_, err := a.play(log)
	return a, err
}

func (a *Auction) Append(e Event) error {
	if e.Seq != len(a.log)+1 {
		return reject("seq_conflict", "This screen is behind the saved auction.")
	}
	next := append(slices.Clip(a.log), e)
	if _, err := a.play(next); err != nil {
		return err
	}
	a.log = next
	return nil
}

func (a *Auction) Has(id string) bool {
	return slices.ContainsFunc(a.log, func(e Event) bool { return e.ID == id })
}

func (a *Auction) Seq() int { return len(a.log) }

func (a *Auction) State() State {
	s, err := a.play(a.log)
	if err != nil {
		panic(err)
	}
	return *s
}

func (a *Auction) play(log []Event) (*State, error) {
	active, err := standing(log)
	if err != nil {
		return nil, err
	}
	s := &State{Status: Draft, Round: 1, Bids: []Offer{}, Queue: slices.Clone(a.order), Passed: []string{}, Short: []string{}}
	for _, id := range a.teams {
		s.Teams = append(s.Teams, Team{ID: id, Left: a.settings.Purse, Squad: []Purchase{}})
	}
	for _, e := range active {
		if err := a.apply(s, e); err != nil {
			return nil, err
		}
	}
	s.Seq = len(log)
	for i := range s.Teams {
		s.Teams[i].MaxBid = a.most(s.Teams[i])
		if len(s.Teams[i].Squad) < a.settings.MinSquad {
			s.Short = append(s.Short, s.Teams[i].ID)
		}
	}
	if n := len(active); n > 0 && active[n-1].Type != Finished {
		s.Undo, s.UndoID = active[n-1].Type, active[n-1].ID
	}
	return s, nil
}

func standing(log []Event) ([]Event, error) {
	var active []Event
	for _, e := range log {
		if e.Type != Voided {
			active = append(active, e)
			continue
		}
		var t Target
		if err := json.Unmarshal(e.Payload, &t); err != nil {
			return nil, reject("bad_event", "This action couldn't be read.")
		}
		n := len(active)
		if n == 0 || active[n-1].ID != t.Target {
			return nil, reject("not_latest", "Only the latest action can be undone.")
		}
		if active[n-1].Type == Finished {
			return nil, reject("finished", "This auction has finished.")
		}
		active = active[:n-1]
	}
	return active, nil
}

func (a *Auction) most(t Team) int {
	if len(t.Squad) >= a.settings.MaxSquad {
		return 0
	}
	return max(0, t.Left-a.settings.Base*max(0, a.settings.MinSquad-len(t.Squad)-1))
}

func (a *Auction) apply(s *State, e Event) error {
	if s.Status == Finished {
		return reject("finished", "This auction has finished.")
	}
	if e.Type == Started {
		if s.Status != Draft {
			return reject("started", "This auction has already started.")
		}
		s.Status = Live
		return nil
	}
	if e.Type == Resumed {
		if s.Status != Paused {
			return reject("not_paused", "This auction isn't paused.")
		}
		s.Status = Live
		return nil
	}
	if s.Status != Live {
		return reject("not_live", "Start or resume the auction first.")
	}
	switch e.Type {
	case Paused:
		s.Status = Paused
	case LotOpened, LotReopened:
		return a.open(s, e)
	case Bid:
		return a.bid(s, e)
	case Sold:
		return a.sell(s)
	case Unsold:
		if s.Player == "" || s.Leader != "" {
			return reject("has_bid", "A player with a bid can't go unsold.")
		}
		s.Passed = append(s.Passed, s.Player)
		s.clear()
	case Finished:
		if s.Player != "" {
			return reject("lot_open", "Close the current player first.")
		}
		s.Status = Finished
	default:
		return reject("bad_event", "This action isn't known.")
	}
	return nil
}

func (s *State) clear() { s.Player, s.Price, s.Leader, s.Bids = "", 0, "", []Offer{} }

func (a *Auction) open(s *State, e Event) error {
	var lot Lot
	if err := json.Unmarshal(e.Payload, &lot); err != nil {
		return reject("bad_event", "This action couldn't be read.")
	}
	if s.Player != "" {
		return reject("lot_open", "Close the current player first.")
	}
	if e.Type == LotReopened {
		if len(s.Queue) > 0 {
			return reject("round_open", "Unsold players return after everyone has come up.")
		}
		s.Queue, s.Passed = s.Passed, []string{}
		s.Round++
	}
	if len(s.Queue) == 0 || s.Queue[0] != lot.Player {
		return reject("wrong_player", "Players come up in the drawn order.")
	}
	s.Player, s.Queue = lot.Player, s.Queue[1:]
	return nil
}

func (a *Auction) bid(s *State, e Event) error {
	var o Offer
	if err := json.Unmarshal(e.Payload, &o); err != nil {
		return reject("bad_event", "This action couldn't be read.")
	}
	i := slices.IndexFunc(s.Teams, func(t Team) bool { return t.ID == o.Team })
	switch {
	case s.Player == "":
		return reject("no_lot", "Bring up a player first.")
	case i < 0:
		return reject("bad_team", "This team isn't in the auction.")
	case len(s.Teams[i].Squad) >= a.settings.MaxSquad:
		return reject("team_full", "This team is full.")
	case s.Leader == o.Team:
		return reject("already_leads", "This team already leads.")
	case s.Leader == "" && o.Amount != a.settings.Base:
		return reject("bad_amount", "The first bid is the base price.")
	case s.Leader != "" && !slices.Contains(a.settings.Increments, o.Amount-s.Price):
		return reject("bad_amount", "Raise the price by one of the bid steps.")
	case o.Amount > a.most(s.Teams[i]):
		return reject("over_limit", "This team must keep enough for its smallest squad.")
	}
	s.Price, s.Leader = o.Amount, o.Team
	s.Bids = append(s.Bids, o)
	return nil
}

func (a *Auction) sell(s *State) error {
	i := slices.IndexFunc(s.Teams, func(t Team) bool { return t.ID == s.Leader })
	if s.Player == "" || i < 0 {
		return reject("no_bid", "Nobody has bid for this player.")
	}
	s.Teams[i].Left -= s.Price
	s.Teams[i].Squad = append(s.Teams[i].Squad, Purchase{s.Player, s.Price})
	s.clear()
	return nil
}

func Code(err error) (*RuleError, bool) {
	var r *RuleError
	return r, errors.As(err, &r)
}
