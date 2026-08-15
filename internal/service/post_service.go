package service

import (
	"context"
	"strings"

	"goVkMessanger/internal/domain"
	appErr "goVkMessanger/internal/errors"

	"github.com/google/uuid"
)

type PostRepository interface {
	Create(
		ctx context.Context,
		post domain.Post,
	) (domain.Post, error)

	List(
		ctx context.Context,
	) ([]domain.Post, error)
}

type PostService struct {
	repo PostRepository
}

func NewPostService(repo PostRepository) *PostService {
	return &PostService{
		repo: repo,
	}
}

func (s *PostService) Create(ctx context.Context, authorID uuid.UUID, content string) (domain.Post, error) {

	content = strings.TrimSpace(content)

	if content == "" {
		return domain.Post{},
			appErr.BadRequest(
				"invalid_content",
				"post content is required",
			)
	}

	post := domain.Post{
		ID:       uuid.New(),
		AuthorID: authorID,
		Content:  content,
	}

	created, err := s.repo.Create(ctx, post)

	if err != nil {
		return domain.Post{},
			appErr.Internal(
				"create_post_failed",
				"cannot create post",
			)
	}

	return created, nil
}

func (s *PostService) List(ctx context.Context) ([]domain.Post, error) {

	posts, err := s.repo.List(ctx)

	if err != nil {
		return nil,
			appErr.Internal(
				"list_posts_failed",
				"cannot list posts",
			)
	}

	return posts, nil
}
