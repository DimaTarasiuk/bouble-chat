package ws

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type RandomHub struct {
	upgrader  websocket.Upgrader
	grace     time.Duration
	onConnect func(guestID string)
	onGone    func(guestID string)

	mu      sync.Mutex
	clients map[string]*Client
	timers  map[string]*time.Timer
}

func NewRandomHub(checkOrigin func(r *http.Request) bool, grace time.Duration, onConnect, onGone func(guestID string)) *RandomHub {
	return &RandomHub{
		upgrader: websocket.Upgrader{
			CheckOrigin:  checkOrigin,
			Subprotocols: []string{AuthSubprotocol},
		},
		grace:     grace,
		onConnect: onConnect,
		onGone:    onGone,
		clients:   make(map[string]*Client),
		timers:    make(map[string]*time.Timer),
	}
}

func (h *RandomHub) Serve(w http.ResponseWriter, r *http.Request, guestID string) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Random upgrade failed: %v", err)
		return
	}

	client := &Client{
		conn:    conn,
		send:    make(chan []byte, 64),
		guestID: guestID,
	}
	client.release = func() { h.remove(client) }

	h.mu.Lock()
	if old, ok := h.clients[guestID]; ok {
		close(old.send)
	}
	h.clients[guestID] = client
	if t, ok := h.timers[guestID]; ok {
		t.Stop()
		delete(h.timers, guestID)
	}
	h.mu.Unlock()

	if h.onConnect != nil {
		h.onConnect(guestID)
	}

	go client.readPump()
	go client.writePump()
}

func (h *RandomHub) remove(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[client.guestID] != client {
		return
	}
	delete(h.clients, client.guestID)
	close(client.send)
	h.startTimerLocked(client.guestID)
}

func (h *RandomHub) startTimerLocked(guestID string) {
	if _, ok := h.timers[guestID]; ok {
		return
	}
	h.timers[guestID] = time.AfterFunc(h.grace, func() {
		h.mu.Lock()
		delete(h.timers, guestID)
		_, back := h.clients[guestID]
		h.mu.Unlock()
		if !back && h.onGone != nil {
			h.onGone(guestID)
		}
	})
}

func (h *RandomHub) ExpectReconnect(guestID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[guestID]; ok {
		return
	}
	h.startTimerLocked(guestID)
}

func (h *RandomHub) Send(guestID string, payload []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	client, ok := h.clients[guestID]
	if !ok {
		return
	}
	select {
	case client.send <- payload:
	default:
		delete(h.clients, guestID)
		close(client.send)
		h.startTimerLocked(guestID)
	}
}

func (h *RandomHub) IsConnected(guestID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, ok := h.clients[guestID]
	return ok
}

func (h *RandomHub) ConnectedIDs() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	ids := make([]string, 0, len(h.clients))
	for id := range h.clients {
		ids = append(ids, id)
	}
	return ids
}
