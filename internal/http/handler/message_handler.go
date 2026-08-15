package handler

import (
	"encoding/json"
	"net/http"

	"goVkMessanger/internal/domain"
	"goVkMessanger/internal/dto"
	"goVkMessanger/internal/http/middleware"
	"goVkMessanger/internal/platform/httpx"
	"goVkMessanger/internal/service"
	"goVkMessanger/internal/ws"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type MessageHandler struct {
	svc *service.MessageService
	hub *ws.Hub
}

func NewMessageHandler(svc *service.MessageService, hub *ws.Hub) *MessageHandler {
	return &MessageHandler{
		svc: svc,
		hub: hub,
	}
}

func toMessageDTO(m domain.Message) dto.MessageResponse {
	return dto.MessageResponse{
		ID:        m.ID.String(),
		ChatID:    m.ChatID.String(),
		SenderID:  m.SenderID.String(),
		Text:      m.Text,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		EditedAt:  m.EditedAt,
		DeletedAt: m.DeletedAt,
	}
}

func (h *MessageHandler) Register(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(middleware.Actor)

		r.Post("/chats/{id}/messages", h.create)
		r.Get("/chats/{id}/messages", h.list)
		r.Patch("/messages/{id}", h.update)
		r.Delete("/messages/{id}", h.delete)
	})
}

func (h *MessageHandler) create(w http.ResponseWriter, r *http.Request) {
	chatID, err := uuid.Parse(
		chi.URLParam(r, "id"),
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	var req dto.CreateMessageRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, err)
		return
	}

	actorID := middleware.GetActorID(r)

	msg, err := h.svc.Create(
		r.Context(),
		actorID,
		chatID,
		req.Text,
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	resp := toMessageDTO(msg)

	h.hub.Broadcast(
		chatID,
		ws.Event{
			Type: "message.created",
			Data: resp,
		},
	)

	httpx.JSON(
		w,
		http.StatusCreated,
		resp,
	)
}

func (h *MessageHandler) list(w http.ResponseWriter, r *http.Request) {
	chatID, err := uuid.Parse(
		chi.URLParam(r, "id"),
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	actorID := middleware.GetActorID(r)

	items, err := h.svc.List(
		r.Context(),
		chatID,
		actorID,
		50,
		0,
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	resp := make(
		[]dto.MessageResponse,
		0,
		len(items),
	)

	for _, item := range items {
		resp = append(
			resp,
			toMessageDTO(item),
		)
	}

	httpx.JSON(
		w,
		http.StatusOK,
		resp,
	)
}

func (h *MessageHandler) update(w http.ResponseWriter, r *http.Request) {
	messageID, err := uuid.Parse(
		chi.URLParam(r, "id"),
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	var req dto.UpdateMessageRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, err)
		return
	}

	actorID := middleware.GetActorID(r)

	msg, err := h.svc.Update(
		r.Context(),
		actorID,
		messageID,
		req.Text,
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	resp := toMessageDTO(msg)

	h.hub.Broadcast(
		msg.ChatID,
		ws.Event{
			Type: "message.updated",
			Data: resp,
		},
	)

	httpx.JSON(
		w,
		http.StatusOK,
		resp,
	)
}

func (h *MessageHandler) delete(w http.ResponseWriter, r *http.Request) {
	messageID, err := uuid.Parse(
		chi.URLParam(r, "id"),
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	actorID := middleware.GetActorID(r)

	msg, err := h.svc.Delete(
		r.Context(),
		actorID,
		messageID,
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	resp := toMessageDTO(msg)

	h.hub.Broadcast(
		msg.ChatID,
		ws.Event{
			Type: "message.deleted",
			Data: resp,
		},
	)

	httpx.JSON(
		w,
		http.StatusOK,
		resp,
	)
}
