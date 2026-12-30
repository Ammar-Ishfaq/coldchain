// Package events fans live updates out to connected clients.
package events

import "sync"

// Event is one live update.
type Event struct {
	Type string `json:"type"` // reading, alert, sensor
	Data any    `json:"data"`
}

// Hub is a non-blocking publish/subscribe fan-out.
type Hub struct {
	mu   sync.Mutex
	subs map[chan Event]struct{}
}

// NewHub returns an empty hub.
func NewHub() *Hub { return &Hub{subs: map[chan Event]struct{}{}} }

// Subscribe returns a channel of events and a cancel function. The channel is
// closed if the subscriber falls too far behind, so that it reconnects and
// refetches instead of silently missing updates.
func (h *Hub) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, 64)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.drop(ch)
	}
}

// Publish never blocks ingestion.
func (h *Hub) Publish(typ string, data any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- Event{Type: typ, Data: data}:
		default:
			h.drop(ch)
		}
	}
}

func (h *Hub) drop(ch chan Event) {
	if _, ok := h.subs[ch]; ok {
		delete(h.subs, ch)
		close(ch)
	}
}
