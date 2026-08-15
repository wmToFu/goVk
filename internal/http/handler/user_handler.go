package handler

import (
	"encoding/json"
	"net/http"

	"goVkMessanger/internal/domain"
	"goVkMessanger/internal/dto"
	"goVkMessanger/internal/http/middleware"
	"goVkMessanger/internal/platform/httpx"
	"goVkMessanger/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{
		svc: svc,
	}
}

func (h *UserHandler) Register(r chi.Router) {
	r.Post("/users", h.create)
	r.Get("/users", h.list)
	r.Get("/users/{id}", h.get)
	r.Group(func(r chi.Router) {
		r.Use(middleware.Actor)
		r.Patch("/users/me/username", h.updateUsername)
		r.Patch("/users/me/password", h.updatePassword)
	})
}

func (h *UserHandler) toUserDTO(u domain.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        u.ID.String(),
		Username:  u.Username,
		CreatedAt: u.CreatedAt,
	}
}

func (h *UserHandler) create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, err)
		return
	}

	u, err := h.svc.Create(
		r.Context(),
		req.Username,
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	httpx.JSON(
		w,
		http.StatusCreated,
		h.toUserDTO(u),
	)
}

func (h *UserHandler) list(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	items, err := h.svc.List(
		r.Context(),
		search,
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	resp := make(
		[]dto.UserResponse,
		0,
		len(items),
	)

	for _, item := range items {
		resp = append(
			resp,
			h.toUserDTO(item),
		)
	}

	httpx.JSON(
		w,
		http.StatusOK,
		resp,
	)
}

func (h *UserHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(
		chi.URLParam(r, "id"),
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	u, err := h.svc.Get(
		r.Context(),
		id,
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	httpx.JSON(
		w,
		http.StatusOK,
		h.toUserDTO(u),
	)
}

func (h *UserHandler) updateUsername(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdateUsernameRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, err)
		return
	}

	actorID := middleware.GetActorID(r)

	user, err := h.svc.UpdateUsername(
		r.Context(),
		actorID,
		req.Username,
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	httpx.JSON(
		w,
		http.StatusOK,
		h.toUserDTO(user),
	)
}

func (h *UserHandler) updatePassword(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdatePasswordRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, err)
		return
	}

	actorID := middleware.GetActorID(r)

	if err := h.svc.UpdatePassword(
		r.Context(),
		actorID,
		req.Password,
	); err != nil {
		httpx.Error(w, err)
		return
	}

	httpx.JSON(
		w,
		http.StatusOK,
		map[string]string{
			"message": "password updated",
		},
	)
}
