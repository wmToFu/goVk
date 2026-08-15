package handler

import (
	"encoding/json"
	"goVkMessanger/internal/domain"
	"goVkMessanger/internal/dto"
	"goVkMessanger/internal/http/middleware"
	"goVkMessanger/internal/platform/httpx"
	"goVkMessanger/internal/service"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type ChatHandler struct {
	svc *service.ChatService
}

func NewChatHandler(svc *service.ChatService) *ChatHandler {
	return &ChatHandler{svc: svc}
}

func toChatDTO(c domain.Chat) dto.ChatResponse {
	return dto.ChatResponse{
		ID:        c.ID.String(),
		Type:      string(c.Type),
		Title:     c.Title,
		CreatedBy: c.CreatedBy.String(),
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func (h *ChatHandler) Register(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(middleware.Actor)
		r.Post("/chats/direct", h.createDirect)
		r.Get("/chats", h.list)
		r.Get("/chats/{id}", h.get)
	})
}

func (h *ChatHandler) createDirect(w http.ResponseWriter, r *http.Request) {

	var req dto.CreateDirectRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		httpx.Error(w, err)

		return
	}

	otherID, err := uuid.Parse(req.UserID)

	if err != nil {

		httpx.Error(w, err)

		return
	}

	actorID := middleware.GetActorID(r)

	chat, err := h.svc.CreateDirect(
		r.Context(),
		actorID,
		otherID,
	)

	if err != nil {

		httpx.Error(w, err)

		return
	}

	httpx.JSON(
		w,
		http.StatusCreated,
		toChatDTO(chat),
	)

}

func (h *ChatHandler) list(w http.ResponseWriter, r *http.Request) {
	actorID := middleware.GetActorID(r)
	chats, err := h.svc.List(r.Context(), actorID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	resp := make([]dto.ChatResponse, 0, len(chats))
	for _, chat := range chats {
		resp = append(resp, toChatDTO(chat))
	}
	httpx.JSON(w, http.StatusOK, resp)
}

func (h *ChatHandler) get(w http.ResponseWriter, r *http.Request) {
	chatID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, err)
		return
	}
	actorID := middleware.GetActorID(r)
	chat, err := h.svc.Get(r.Context(), actorID, chatID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toChatDTO(chat))
}
