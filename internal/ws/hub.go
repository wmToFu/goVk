package ws

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/coder/websocket"
	"github.com/google/uuid"
)

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type Client struct {
	conn *websocket.Conn
	Send chan []byte
}

type Hub struct {
	mu      sync.RWMutex
	clients map[uuid.UUID]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[uuid.UUID]map[*Client]struct{}),
	}
}

func (h *Hub) Add(chatID uuid.UUID, conn *websocket.Conn) func() {
	client := &Client{
		conn: conn,
		Send: make(chan []byte, 256),
	}

	h.mu.Lock()
	if _, ok := h.clients[chatID]; !ok {
		h.clients[chatID] = make(map[*Client]struct{})
	}
	h.clients[chatID][client] = struct{}{}
	h.mu.Unlock()

	go func() {
		for msg := range client.Send {
			err := client.conn.Write(
				context.Background(),
				websocket.MessageText,
				msg,
			)

			if err != nil {
				return
			}
		}
	}()

	return func() {
		h.mu.Lock()

		if clients, ok := h.clients[chatID]; ok {
			delete(clients, client)

			if len(clients) == 0 {
				delete(h.clients, chatID)
			}
		}

		h.mu.Unlock()

		close(client.Send)

		_ = client.conn.Close(
			websocket.StatusNormalClosure,
			"closed",
		)
	}
}

func (h *Hub) Broadcast(chatID uuid.UUID, event Event) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	clients := h.clients[chatID]

	for client := range clients {
		select {
		case client.Send <- data:
		default:

		}
	}
}
