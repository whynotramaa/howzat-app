package bidding

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

type room struct {
	*Auction
	t *testing.T
}

func start(t *testing.T, s Settings, players ...string) *room {
	t.Helper()
	a, err := Replay(s, []string{"red", "blue"}, players, nil)
	if err != nil {
		t.Fatal(err)
	}
	r := &room{a, t}
	r.do(Started, nil)
	return r
}

func (r *room) try(kind string, payload any) string {
	b, _ := json.Marshal(payload)
	err := r.Append(Event{ID: fmt.Sprintf("e%d", r.Seq()+1), Seq: r.Seq() + 1, Type: kind, Payload: b})
	if rule, ok := Code(err); ok {
		return rule.Code
	}
	return ""
}

func (r *room) do(kind string, payload any) {
	r.t.Helper()
	if code := r.try(kind, payload); code != "" {
		r.t.Fatalf("%s refused: %s", kind, code)
	}
}

func (r *room) refuse(code, kind string, payload any) {
	r.t.Helper()
	if got := r.try(kind, payload); got != code {
		r.t.Fatalf("%s gave %q, want %q", kind, got, code)
	}
}

func (r *room) sell(player, team string, amounts ...int) {
	r.t.Helper()
	r.do(LotOpened, Lot{player})
	other := map[string]string{"red": "blue", "blue": "red"}
	for i, a := range amounts {
		who := team
		if (len(amounts)-i)%2 == 0 {
			who = other[team]
		}
		r.do(Bid, Offer{who, a})
	}
	r.do(Sold, nil)
}

var usual = Settings{Purse: 100, Base: 10, Increments: []int{5, 10, 20}, MinSquad: 2, MaxSquad: 3}

func TestBidLimitsKeepTheSmallestSquadAffordable(t *testing.T) {
	r := start(t, usual, "p1", "p2", "p3")
	if got := r.State().Teams[0].MaxBid; got != 90 {
		t.Fatalf("first limit %d, want 90", got)
	}
	r.do(LotOpened, Lot{"p1"})
	r.refuse("bad_amount", Bid, Offer{"red", 15})
	r.do(Bid, Offer{"red", 10})
	r.refuse("already_leads", Bid, Offer{"red", 20})
	r.refuse("bad_amount", Bid, Offer{"blue", 17})
	for price, team := 30, "blue"; price <= 90; price += 20 {
		r.do(Bid, Offer{team, price})
		team = map[string]string{"blue": "red", "red": "blue"}[team]
	}
	r.refuse("over_limit", Bid, Offer{"blue", 95})
	r.refuse("has_bid", Unsold, nil)
	r.do(Sold, nil)
	s := r.State()
	if s.Teams[0].Left != 10 || s.Teams[0].MaxBid != 10 || len(s.Teams[0].Squad) != 1 {
		t.Fatalf("got %+v", s.Teams[0])
	}
}

func TestFullSquadCannotBid(t *testing.T) {
	r := start(t, usual, "p1", "p2", "p3", "p4")
	for _, p := range []string{"p1", "p2", "p3"} {
		r.sell(p, "red", 10)
	}
	r.do(LotOpened, Lot{"p4"})
	r.refuse("team_full", Bid, Offer{"red", 10})
	if m := r.State().Teams[0].MaxBid; m != 0 {
		t.Fatalf("full team may bid %d", m)
	}
}

func TestUndoWorksOnTheLatestActionOnly(t *testing.T) {
	r := start(t, usual, "p1", "p2")
	r.do(LotOpened, Lot{"p1"})
	r.do(Bid, Offer{"red", 10})
	before := r.State()
	r.do(Bid, Offer{"blue", 15})
	r.do(Sold, nil)
	r.refuse("not_latest", Voided, Target{"e4"})
	r.do(Voided, Target{"e5"})
	if s := r.State(); s.Leader != "blue" || s.Teams[1].Left != 100 {
		t.Fatalf("sale not undone: %+v", s)
	}
	r.do(Voided, Target{"e4"})
	after := r.State()
	after.Seq = before.Seq
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("undo left a trace:\n%+v\n%+v", before, after)
	}
}

func TestUnsoldPlayersReturn(t *testing.T) {
	r := start(t, usual, "p1", "p2")
	r.do(LotOpened, Lot{"p1"})
	r.do(Unsold, nil)
	r.refuse("round_open", LotReopened, Lot{"p1"})
	r.refuse("wrong_player", LotOpened, Lot{"p1"})
	r.sell("p2", "blue", 10)
	r.do(LotReopened, Lot{"p1"})
	r.do(Bid, Offer{"red", 10})
	r.refuse("lot_open", Finished, nil)
	r.do(Sold, nil)
	if s := r.State(); s.Round != 2 || len(s.Passed) != 0 || len(s.Short) != 2 {
		t.Fatalf("got %+v", s)
	}
	r.do(Finished, nil)
	r.refuse("finished", Voided, Target{"e10"})
	r.refuse("finished", LotOpened, Lot{"p1"})
}

func TestDroppedConnectionResumesFromTheLog(t *testing.T) {
	r := start(t, usual, "p1", "p2")
	r.do(LotOpened, Lot{"p1"})
	r.do(Bid, Offer{"red", 10})
	r.do(Paused, nil)
	r.refuse("not_live", Bid, Offer{"blue", 15})
	again, err := Replay(usual, []string{"red", "blue"}, []string{"p1", "p2"}, r.log)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again.State(), r.State()) {
		t.Fatal("the stored log gives a different auction")
	}
	r.Auction = again
	r.do(Resumed, nil)
	r.do(Bid, Offer{"blue", 15})
	if s := r.State(); s.Player != "p1" || s.Price != 15 || s.Leader != "blue" {
		t.Fatalf("got %+v", s)
	}
}

func TestSettingsAreChecked(t *testing.T) {
	bad := func(change func(*Settings)) string {
		s := usual
		s.Increments = append([]int{}, usual.Increments...)
		change(&s)
		rule, _ := Code(s.Check(2, 6))
		if rule == nil {
			return ""
		}
		return rule.Code
	}
	for want, change := range map[string]func(*Settings){
		"":               func(*Settings) {},
		"bad_increments": func(s *Settings) { s.Increments = []int{5, 5, 10} },
		"small_purse":    func(s *Settings) { s.Purse = 19 },
		"bad_settings":   func(s *Settings) { s.MaxSquad = 1 },
		"few_players":    func(s *Settings) { s.MinSquad, s.MaxSquad = 4, 5 },
	} {
		if got := bad(change); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
