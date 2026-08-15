package handler

import (
	"goVkMessanger/internal/ws"
	"net/http"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type WSHandler struct {
	hub *ws.Hub
}

func NewWSHandler(hub *ws.Hub) *WSHandler {
	return &WSHandler{
		hub: hub,
	}
}

func (h *WSHandler) Register(r chi.Router) {
	r.Get(
		"/ws/chats/{id}",
		h.connect,
	)
}

func (h *WSHandler) connect(w http.ResponseWriter, r *http.Request) {
	chatID, err := uuid.Parse(
		chi.URLParam(r, "id"),
	)
	if err != nil {
		http.Error(
			w,
			"invalid chat ID",
			http.StatusBadRequest,
		)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{
		"localhost:5173",
	},
	},
	)

	if err != nil {

		return

	}

	remove := h.hub.Add(
		chatID,
		conn,
	)

	defer remove()

	for {
		_, _, err := conn.Read(
			r.Context(),
		)
		if err != nil {
			return
		}
	}
}
