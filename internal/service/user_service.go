package service

import (
	"context"
	"strings"

	"goVkMessanger/internal/domain"
	appErr "goVkMessanger/internal/errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Create(ctx context.Context, u domain.User) (domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.User, bool, error)
	GetByUsername(ctx context.Context, username string) (domain.User, bool, error)
	List(ctx context.Context, search string) ([]domain.User, error)
	UpdateUsername(ctx context.Context, id uuid.UUID, username string) (domain.User, bool, error)
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) (bool, error)
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Create(ctx context.Context, username string) (domain.User, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" {
		return domain.User{}, appErr.BadRequest("invalid_username", "username cannot be blank")
	}

	u := domain.User{
		ID:       uuid.New(),
		Username: username,
	}

	created, err := s.repo.Create(ctx, u)
	if err != nil {
		return domain.User{}, appErr.Internal("create_user_failed", "failed to create user")
	}

	return created, nil
}

func (s *UserService) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	u, ok, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.User{}, appErr.Internal("get_user_failed", "failed to get user")
	}
	if !ok {
		return domain.User{}, appErr.NotFound("user_not_found", "user not found")
	}
	return u, nil
}

func (s *UserService) List(ctx context.Context, search string) ([]domain.User, error) {
	search = strings.ToLower(strings.TrimSpace(search))
	users, err := s.repo.List(ctx, search)
	if err != nil {
		return []domain.User{}, appErr.Internal("list_users_failed", "failed to list users")
	}
	return users, nil
}

func (s *UserService) UpdateUsername(ctx context.Context, id uuid.UUID, username string) (domain.User, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" {
		return domain.User{}, appErr.BadRequest("invalid_username", "username cannot be blank")
	}

	user, ok, err := s.repo.UpdateUsername(ctx, id, username)
	if err != nil {
		return domain.User{}, appErr.Internal("update_username_failed", "failed to update username")
	}
	if !ok {
		return domain.User{}, appErr.NotFound("user_not_found", "user not found")
	}
	return user, nil
}

func (s *UserService) UpdatePassword(ctx context.Context, id uuid.UUID, password string) error {
	password = strings.TrimSpace(password)
	if len(password) < 6 {
		return appErr.BadRequest("invalid_password", "password must contain at least 6 characters")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return appErr.Internal("password_hash_failed", "failed to hash password")
	}

	ok, err := s.repo.UpdatePassword(ctx, id, string(passwordHash))
	if err != nil {
		return appErr.Internal("update_password_failed", "failed to update password")
	}
	if !ok {
		return appErr.NotFound("user_not_found", "user not found")
	}

	return nil
}
