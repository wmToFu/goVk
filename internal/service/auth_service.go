package service

import (
	"context"
	"strings"
	"time"

	"goVkMessanger/internal/domain"
	appErr "goVkMessanger/internal/errors"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo      UserRepository
	jwtSecret string
}

func NewAuthService(repo UserRepository, jwtSecret string) *AuthService {
	return &AuthService{repo: repo, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(ctx context.Context, username string, password string) (domain.User, string, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	password = strings.TrimSpace(password)

	if username == "" {
		return domain.User{}, "", appErr.BadRequest("invalid_username", "username cannot be blank")
	}
	if len(username) < 3 {
		return domain.User{}, "", appErr.BadRequest("invalid_username", "username must contain at least 3 characters")
	}
	if len(password) < 6 {
		return domain.User{}, "", appErr.BadRequest("invalid_password", "password must contain at least 6 characters")
	}

	_, ok, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return domain.User{}, "", appErr.Internal("check_username_failed", "failed to check username")
	}
	if ok {
		return domain.User{}, "", appErr.BadRequest("username_exists", "username already exists")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, "", appErr.Internal("password_hash_failed", "failed to hash password")
	}

	user := domain.User{
		ID:           uuid.New(),
		Username:     username,
		PasswordHash: string(passwordHash),
	}

	created, err := s.repo.Create(ctx, user)
	if err != nil {
		return domain.User{}, "", appErr.Internal("create_user_failed", "failed to create user")
	}

	token, err := s.createToken(created)
	if err != nil {
		return domain.User{}, "", appErr.Internal("create_token_failed", "failed to create token")
	}

	return created, token, nil
}

func (s *AuthService) Login(ctx context.Context, username string, password string) (domain.User, string, error) {
	username = strings.ToLower(strings.TrimSpace(username))

	if username == "" || password == "" {
		return domain.User{}, "", appErr.BadRequest("invalid_credentials", "username and password are required")
	}

	user, ok, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return domain.User{}, "", appErr.Internal("get_user_failed", "failed to find user")
	}
	if !ok {
		return domain.User{}, "", appErr.BadRequest("invalid_credentials", "invalid username or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return domain.User{}, "", appErr.BadRequest("invalid_credentials", "invalid username or password")
	}

	token, err := s.createToken(user)
	if err != nil {
		return domain.User{}, "", appErr.Internal("create_token_failed", "failed to create token")
	}

	return user, token, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, password string) error {
	password = strings.TrimSpace(password)

	if len(password) < 6 {
		return appErr.BadRequest("invalid_password", "password must contain at least 6 characters")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return appErr.Internal("password_hash_failed", "failed to hash password")
	}

	_, err = s.repo.UpdatePassword(ctx, userID, string(passwordHash))
	if err != nil {
		return appErr.Internal("update_password_failed", "failed to update password")
	}

	return nil
}

func (s *AuthService) createToken(user domain.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":      user.ID.String(),
		"username": user.Username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}
