package service

import (
	"context"
	"strings"

	"goVkMessanger/internal/domain"
	appErr "goVkMessanger/internal/errors"

	"github.com/google/uuid"
)

type MessageRepository interface {
	Create(ctx context.Context, m domain.Message) (domain.Message, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Message, bool, error)
	ListByChat(ctx context.Context, chatID uuid.UUID, limit, offset int) ([]domain.Message, error)
	Update(ctx context.Context, id uuid.UUID, text string) (domain.Message, bool, error)
	Delete(ctx context.Context, id uuid.UUID) (domain.Message, bool, error)
}

type MessageService struct {
	repo     MessageRepository
	chatRepo ChatRepository
}

func NewMessageService(repo MessageRepository, chatRepo ChatRepository) *MessageService {
	return &MessageService{repo: repo, chatRepo: chatRepo}
}

func (s *MessageService) Create(ctx context.Context, actorID uuid.UUID, chatID uuid.UUID, text string) (domain.Message, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return domain.Message{}, appErr.BadRequest("empty_message", "message cannot be empty")
	}

	isMember, err := s.chatRepo.IsMember(ctx, chatID, actorID)
	if err != nil {
		return domain.Message{}, appErr.Internal("check_membership_failed", "failed to check membership")
	}
	if !isMember {
		return domain.Message{}, appErr.BadRequest("invalid_member", "you are not a member of the chat")
	}

	msg := domain.Message{
		ID:       uuid.New(),
		ChatID:   chatID,
		SenderID: actorID,
		Text:     text,
	}

	created, err := s.repo.Create(ctx, msg)
	if err != nil {
		return domain.Message{}, appErr.Internal("create_message_failed", "failed to create message")
	}

	_ = s.chatRepo.TouchUpdatedAt(ctx, chatID)

	return created, nil
}

func (s *MessageService) List(ctx context.Context, chatID uuid.UUID, actorID uuid.UUID, limit int, offset int) ([]domain.Message, error) {
	isMember, err := s.chatRepo.IsMember(ctx, chatID, actorID)
	if err != nil {
		return nil, appErr.Internal("check_membership_failed", "failed to check membership")
	}
	if !isMember {
		return nil, appErr.BadRequest("invalid_member", "you are not a member of the chat")
	}

	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	items, err := s.repo.ListByChat(ctx, chatID, limit, offset)
	if err != nil {
		return nil, appErr.Internal("list_message_failed", "failed to list messages")
	}

	return items, nil
}

func (s *MessageService) Update(ctx context.Context, actorID uuid.UUID, messageID uuid.UUID, text string) (domain.Message, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return domain.Message{}, appErr.BadRequest("empty_message", "message cannot be empty")
	}

	msg, ok, err := s.repo.GetByID(ctx, messageID)
	if err != nil {
		return domain.Message{}, appErr.Internal("get_message_failed", "failed to get message")
	}
	if !ok {
		return domain.Message{}, appErr.NotFound("message_not_found", "message not found")
	}

	if msg.SenderID != actorID {
		return domain.Message{}, appErr.Forbidden("message_owner_required", "you can edit only your own messages")
	}

	updated, ok, err := s.repo.Update(ctx, messageID, text)
	if err != nil {
		return domain.Message{}, appErr.Internal("update_message_failed", "failed to update message")
	}
	if !ok {
		return domain.Message{}, appErr.NotFound("message_not_found", "message not found")
	}

	_ = s.chatRepo.TouchUpdatedAt(ctx, msg.ChatID)

	return updated, nil
}

func (s *MessageService) Delete(ctx context.Context, actorID uuid.UUID, messageID uuid.UUID) (domain.Message, error) {
	msg, ok, err := s.repo.GetByID(ctx, messageID)
	if err != nil {
		return domain.Message{}, appErr.Internal("get_message_failed", "failed to get message")
	}
	if !ok {
		return domain.Message{}, appErr.NotFound("message_not_found", "message not found")
	}

	if msg.SenderID != actorID {
		return domain.Message{}, appErr.Forbidden("message_owner_required", "you can delete only your own messages")
	}

	deleted, ok, err := s.repo.Delete(ctx, messageID)
	if err != nil {
		return domain.Message{}, appErr.Internal("delete_message_failed", "failed to delete message")
	}
	if !ok {
		return domain.Message{}, appErr.NotFound("message_not_found", "message not found")
	}

	_ = s.chatRepo.TouchUpdatedAt(ctx, msg.ChatID)

	return deleted, nil
}
