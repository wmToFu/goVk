package service

import (
	"context"
	"goVkMessanger/internal/domain"
	appErr "goVkMessanger/internal/errors"

	"github.com/google/uuid"
)

type ChatRepository interface {
	CreateDirect(ctx context.Context, chat domain.Chat, userA, userB uuid.UUID) (domain.Chat, error)
	GetById(ctx context.Context, id uuid.UUID) (domain.Chat, bool, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Chat, error)
	IsMember(ctx context.Context, chatID, userID uuid.UUID) (bool, error)
	TouchUpdatedAt(ctx context.Context, chatID uuid.UUID) error
	FindDirectChatBetween(ctx context.Context, userA, userB uuid.UUID) (domain.Chat, bool, error)
}

type ChatService struct {
	repo     ChatRepository
	userRepo UserRepository
}

func NewChatService(repo ChatRepository, userRepo UserRepository) *ChatService {
	return &ChatService{repo: repo, userRepo: userRepo}
}

func (s *ChatService) GetUser(ctx context.Context, id uuid.UUID) (domain.User, error) {
	u, ok, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return domain.User{}, appErr.Internal("get_user_by_id_fail", "cannot get user")
	}
	if !ok {
		return domain.User{}, appErr.NotFound("user_not_found", "User not found")
	}
	return u, nil
}

func (s *ChatService) CreateDirect(ctx context.Context, userA, userB uuid.UUID) (domain.Chat, error) {
	if userA == userB {
		return domain.Chat{}, appErr.BadRequest("invalid_target", "cannot create a direct chat")
	}

	if _, err := s.GetUser(ctx, userB); err != nil {
		return domain.Chat{}, appErr.Internal("find_user_failed", err.Error())
	}

	existing, ok, err := s.repo.FindDirectChatBetween(ctx, userA, userB)
	if err != nil {
		return domain.Chat{}, appErr.Internal("find_direct_chat_failed", err.Error())
	}
	if ok {
		return existing, nil
	}

	chat := domain.Chat{
		ID:        uuid.New(),
		Type:      domain.ChatTypeDirect,
		Title:     nil,
		CreatedBy: userA,
	}

	created, err := s.repo.CreateDirect(ctx, chat, userA, userB)
	if err != nil {
		return domain.Chat{}, err
	}

	return created, nil
}

func (s *ChatService) Get(ctx context.Context, actorID, chatID uuid.UUID) (domain.Chat, error) {
	isMember, err := s.repo.IsMember(ctx, chatID, actorID)
	if err != nil {
		return domain.Chat{}, appErr.Internal("get_chat_failed", "cannot get chat")
	}
	if !isMember {
		return domain.Chat{}, appErr.Forbidden("forbidden", "you are not a member")
	}

	chat, ok, err := s.repo.GetById(ctx, chatID)
	if err != nil {
		return domain.Chat{}, appErr.Internal("get_chat_failed", "cannot get chat")
	}
	if !ok {
		return domain.Chat{}, appErr.NotFound("chat_not_found", "chat not found")
	}

	return chat, nil
}

func (s *ChatService) List(ctx context.Context, actorID uuid.UUID) ([]domain.Chat, error) {
	items, err := s.repo.ListByUser(ctx, actorID)
	if err != nil {
		return []domain.Chat{}, appErr.Internal("list_chats_failed", "cannot list chats")
	}
	return items, nil
}
