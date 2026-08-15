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
)

type PostHandler struct {
	svc *service.PostService
}

func NewPostHandler(svc *service.PostService) *PostHandler {
	return &PostHandler{
		svc: svc,
	}
}

func toPostDTO(post domain.Post) dto.PostResponse {
	return dto.PostResponse{
		ID:         post.ID.String(),
		AuthorID:   post.AuthorID.String(),
		AuthorName: post.AuthorName,
		Content:    post.Content,
		CreatedAt:  post.CreatedAt,
		UpdatedAt:  post.UpdatedAt,
	}
}

func (h *PostHandler) Register(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(middleware.Actor)
		r.Post("/posts", h.create)
		r.Get("/posts", h.list)
	})
}

func (h *PostHandler) create(w http.ResponseWriter, r *http.Request) {

	var req dto.CreatePostRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, err)
		return
	}

	authorID := middleware.GetActorID(r)

	post, err := h.svc.Create(
		r.Context(),
		authorID,
		req.Content,
	)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	httpx.JSON(
		w,
		http.StatusCreated,
		toPostDTO(post),
	)
}

func (h *PostHandler) list(w http.ResponseWriter, r *http.Request) {

	posts, err := h.svc.List(r.Context())

	if err != nil {
		httpx.Error(w, err)
		return
	}

	resp := make(
		[]dto.PostResponse,
		0,
		len(posts),
	)

	for _, post := range posts {
		resp = append(
			resp,
			toPostDTO(post),
		)
	}

	httpx.JSON(
		w,
		http.StatusOK,
		resp,
	)
}
