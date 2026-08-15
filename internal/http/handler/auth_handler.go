package handler

import (
	"encoding/json"
	"net/http"

	"goVkMessanger/internal/dto"
	"goVkMessanger/internal/platform/httpx"
	"goVkMessanger/internal/service"

	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{
		svc: svc,
	}
}

func (h *AuthHandler) Register(r chi.Router) {

	r.Post("/auth/register", h.register)
	r.Post("/auth/login", h.login)

}

func (h *AuthHandler) register(w http.ResponseWriter, r *http.Request) {

	var req dto.CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, err)
		return
	}

	user, token, err := h.svc.Register(
		r.Context(),
		req.Username,
		req.Password,
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	resp := dto.LoginResponse{
		Token:    token,
		UserID:   user.ID.String(),
		Username: user.Username,
	}

	httpx.JSON(
		w,
		http.StatusCreated,
		resp,
	)

}

func (h *AuthHandler) login(w http.ResponseWriter, r *http.Request) {

	var req dto.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, err)
		return
	}

	user, token, err := h.svc.Login(r.Context(), req.Username, req.Password)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	resp := dto.LoginResponse{
		Token:    token,
		UserID:   user.ID.String(),
		Username: user.Username,
	}

	httpx.JSON(
		w,
		http.StatusOK,
		resp,
	)

}
