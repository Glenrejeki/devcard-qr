package realtime

import (
	"sync"
	"time"

	"github.com/Glenrejeki/devcard-qr/backend/internal/model"
)

// Hub fans out real-time database events to connected SSE clients.
type Hub struct {
	mu      sync.RWMutex
	clients map[chan model.RealtimeEvent]struct{}
}

// NewHub initializes a real-time event broker.
func NewHub() *Hub {
	return &Hub{
		clients: make(map[chan model.RealtimeEvent]struct{}),
	}
}

// Subscribe registers a client channel and returns an unsubscribe cleanup function.
func (h *Hub) Subscribe() (<-chan model.RealtimeEvent, func()) {
	ch := make(chan model.RealtimeEvent, 16)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()

	cleanup := func() {
		h.mu.Lock()
		if _, exists := h.clients[ch]; exists {
			delete(h.clients, ch)
			close(ch)
		}
		h.mu.Unlock()
	}
	return ch, cleanup
}

// Publish broadcasts an event to all currently connected clients without blocking.
func (h *Hub) Publish(eventType string, card *model.DevCard, cardID string) {
	evt := model.RealtimeEvent{
		Type:      eventType,
		Card:      card,
		CardID:    cardID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.clients {
		select {
		case ch <- evt:
		default:
			// Drop slow client backlog rather than stalling DB writes.
		}
	}
}

// ClientCount returns the number of active SSE subscribers.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
