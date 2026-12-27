package web

import "testing"

func TestALateUpdateNeverReplacesANewerOne(t *testing.T) {
	h := NewHub()
	ch := h.join("match/a")
	h.Publish("match/a", Message{Seq: 3})
	h.Publish("match/a", Message{Seq: 2})
	if m := <-ch; m.Seq != 3 {
		t.Fatalf("a slow reader got %d", m.Seq)
	}
	h.Publish("match/a", Message{Seq: 4})
	h.Publish("match/a", Message{Seq: 5})
	if m := <-ch; m.Seq != 5 {
		t.Fatalf("a slow reader got %d", m.Seq)
	}
}
