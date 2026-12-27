package web

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

const keepAlive = 20 * time.Second

type Message struct {
	Seq  int
	Body []byte
}

type Hub struct {
	mu       sync.Mutex
	channels map[string]map[chan Message]bool
}

func NewHub() *Hub { return &Hub{channels: map[string]map[chan Message]bool{}} }

func (h *Hub) Publish(topic string, m Message) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.channels[topic] {
		newest := m
		select {
		case waiting := <-ch:
			if waiting.Seq > m.Seq {
				newest = waiting
			}
		default:
		}
		ch <- newest
	}
}

func (h *Hub) Watched(topic string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.channels[topic]) > 0
}

func (h *Hub) join(topic string) chan Message {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.channels[topic] == nil {
		h.channels[topic] = map[chan Message]bool{}
	}
	ch := make(chan Message, 1)
	h.channels[topic][ch] = true
	return ch
}

func (h *Hub) leave(topic string, ch chan Message) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.channels[topic], ch)
	if len(h.channels[topic]) == 0 {
		delete(h.channels, topic)
	}
}

func (h *Hub) Serve(c *Context, topic string, first func() (Message, error)) (any, error) {
	ch := h.join(topic)
	defer h.leave(topic, ch)
	m, err := first()
	if err != nil {
		return nil, err
	}
	c.W.Header().Set("Content-Type", "text/event-stream")
	c.W.Header().Set("Cache-Control", "no-store")
	c.W.Header().Set("X-Accel-Buffering", "no")
	flush := http.NewResponseController(c.W)
	send := func(m Message) error {
		if _, err := fmt.Fprintf(c.W, "id: %d\ndata: %s\n\n", m.Seq, m.Body); err != nil {
			return err
		}
		return flush.Flush()
	}
	if err := send(m); err != nil {
		return nil, nil
	}
	tick := time.NewTicker(keepAlive)
	defer tick.Stop()
	for {
		select {
		case <-c.Done():
			return nil, nil
		case m := <-ch:
			if err := send(m); err != nil {
				return nil, nil
			}
		case <-tick.C:
			if _, err := fmt.Fprint(c.W, ": still here\n\n"); err != nil {
				return nil, nil
			}
			if err := flush.Flush(); err != nil {
				return nil, nil
			}
		}
	}
}
