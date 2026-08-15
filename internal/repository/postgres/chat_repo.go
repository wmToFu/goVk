package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"goVkMessanger/internal/domain"
)

type ChatRepo struct {
	db *pgxpool.Pool
}

func NewChatRepo(db *pgxpool.Pool) *ChatRepo {
	return &ChatRepo{db: db}
}

func (r *ChatRepo) CreateDirect(ctx context.Context, chat domain.Chat, userA, userB uuid.UUID) (domain.Chat, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil && err == nil {
			err = rollbackErr
		}
	}()

	const insertChatQuery = "INSERT INTO chats (id, type, title, created_by) VALUES ($1, $2, $3, $4) RETURNING created_at, updated_at"
	if err = tx.QueryRow(ctx, insertChatQuery, chat.ID, chat.Type, chat.Title, chat.CreatedBy).Scan(&chat.CreatedAt, &chat.UpdatedAt); err != nil {
		return domain.Chat{}, fmt.Errorf("failed to insert chat: %w", err)
	}

	const insertMembersQuery = "INSERT INTO chat_members (chat_id, user_id) VALUES ($1, $2), ($1, $3)"
	if _, err = tx.Exec(ctx, insertMembersQuery, chat.ID, userA, userB); err != nil {
		return domain.Chat{}, fmt.Errorf("failed to insert chat members: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return domain.Chat{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return chat, nil
}

func (r *ChatRepo) GetById(ctx context.Context, id uuid.UUID) (domain.Chat, bool, error) {
	q := "SELECT id, type, title, created_at, created_by, updated_at FROM chats WHERE id = $1"
	var c domain.Chat
	err := r.db.QueryRow(ctx, q, id).Scan(&c.ID, &c.Type, &c.Title, &c.CreatedAt, &c.CreatedBy, &c.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return domain.Chat{}, false, nil
		}
		return domain.Chat{}, false, err
	}
	return c, true, nil
}

func (r *ChatRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Chat, error) {
	q := "SELECT c.id, c.type, c.title, c.created_at, c.created_by, c.updated_at, COALESCE(u.username, '') AS name FROM chats c JOIN chat_members cm ON c.id = cm.chat_id LEFT JOIN chat_members cm2 ON c.id = cm2.chat_id AND cm2.user_id != $1 LEFT JOIN users u ON u.id = cm2.user_id WHERE cm.user_id = $1 ORDER BY c.updated_at DESC"
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chats := make([]domain.Chat, 0)
	for rows.Next() {
		var c domain.Chat
		var name string
		err := rows.Scan(&c.ID, &c.Type, &c.Title, &c.CreatedAt, &c.CreatedBy, &c.UpdatedAt, &name)
		if err != nil {
			return nil, err
		}
		if c.Title == nil && name != "" {
			c.Title = &name
		}
		chats = append(chats, c)
	}
	return chats, rows.Err()
}

func (r *ChatRepo) IsMember(ctx context.Context, chatID, userID uuid.UUID) (bool, error) {
	q := "SELECT 1 FROM chat_members WHERE chat_id = $1 AND user_id = $2"
	var x int
	err := r.db.QueryRow(ctx, q, chatID, userID).Scan(&x)
	if err != nil {
		if isNoRows(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *ChatRepo) TouchUpdatedAt(ctx context.Context, chatID uuid.UUID) error {
	q := "UPDATE chats SET updated_at = now() WHERE id = $1"
	if _, err := r.db.Exec(ctx, q, chatID); err != nil {
		return err
	}
	return nil
}

func (r *ChatRepo) FindDirectChatBetween(ctx context.Context, userA, userB uuid.UUID) (domain.Chat, bool, error) {
	q := "SELECT c.id, c.type, c.title, c.created_at, c.created_by, c.updated_at FROM chats c JOIN chat_members cm1 ON c.id = cm1.chat_id AND cm1.user_id = $1 JOIN chat_members cm2 ON c.id = cm2.chat_id AND cm2.user_id = $2 WHERE c.type='direct' LIMIT 1"
	var c domain.Chat
	err := r.db.QueryRow(ctx, q, userA, userB).Scan(&c.ID, &c.Type, &c.Title, &c.CreatedAt, &c.CreatedBy, &c.UpdatedAt)
	if err != nil {
		if isNoRows(err) {
			return domain.Chat{}, false, nil
		}
		return domain.Chat{}, false, err
	}
	return c, true, nil
}
