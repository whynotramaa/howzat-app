package main

import (
	"encoding/json"
	"errors"

	"github.com/whynotramaa/howzat-app/engine"
)

type bridge struct {
	next    int
	matches map[int]*engine.Match
}

type openRequest struct {
	Setup  engine.Setup   `json:"setup"`
	Events []engine.Event `json:"events"`
}

type reply struct {
	ID       int                  `json:"id,omitempty"`
	Snapshot *engine.Snapshot     `json:"snapshot,omitempty"`
	History  []engine.HistoryItem `json:"history,omitempty"`
	Stats    []engine.PlayerLine  `json:"stats,omitempty"`
	Checks   []check              `json:"checks,omitempty"`
	Error    *failure             `json:"error,omitempty"`
}

type check struct {
	Problem string `json:"problem"`
	Text    string `json:"text"`
}

type failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	EventID string `json:"event_id,omitempty"`
}

func newBridge() *bridge { return &bridge{matches: map[int]*engine.Match{}} }

func (b *bridge) open(body string) string {
	var req openRequest
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		return encode(failed(err))
	}
	m, err := engine.Replay(req.Setup, req.Events)
	if err != nil {
		return encode(failed(err))
	}
	b.next++
	b.matches[b.next] = m
	return encode(b.view(b.next))
}

func (b *bridge) append(id int, body string) string {
	var e engine.Event
	if err := json.Unmarshal([]byte(body), &e); err != nil {
		return encode(failed(err))
	}
	m, ok := b.matches[id]
	if !ok {
		return encode(failed(errors.New("This match isn't open.")))
	}
	if err := m.Append(e); err != nil {
		return encode(failed(err))
	}
	return encode(b.view(id))
}

func (b *bridge) history(id int) string {
	m, ok := b.matches[id]
	if !ok {
		return encode(failed(errors.New("This match isn't open.")))
	}
	return encode(reply{ID: id, History: m.History(), Stats: m.Stats()})
}

func (b *bridge) check(id int, body string) string {
	var events []engine.Event
	if err := json.Unmarshal([]byte(body), &events); err != nil {
		return encode(failed(err))
	}
	m, ok := b.matches[id]
	if !ok {
		return encode(failed(errors.New("This match isn't open.")))
	}
	checks := make([]check, len(events))
	for i, e := range events {
		checks[i].Text = m.Describe(e)
		if err := m.Check(e); err != nil {
			checks[i].Problem = err.Error()
		}
	}
	return encode(reply{ID: id, Checks: checks})
}

func (b *bridge) close(id int) string {
	delete(b.matches, id)
	return "{}"
}

func (b *bridge) view(id int) reply {
	s := b.matches[id].Snapshot()
	return reply{ID: id, Snapshot: &s}
}

func failed(err error) reply {
	f := &failure{Code: engine.ErrorCode(err), Message: err.Error()}
	var broken *engine.BrokenError
	if errors.As(err, &broken) {
		f.EventID = broken.EventID
	}
	return reply{Error: f}
}

func encode(r reply) string {
	b, err := json.Marshal(r)
	if err != nil {
		return `{"error":{"code":"internal","message":"The match couldn't be read."}}`
	}
	return string(b)
}
