package postgres

import (
	"context"
	"goVkMessanger/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MessageRepo struct {
	db *pgxpool.Pool
}

func NewMessageRepo(db *pgxpool.Pool) *MessageRepo {
	return &MessageRepo{db: db}
}

func (r *MessageRepo) Create(ctx context.Context, m domain.Message) (domain.Message, error) {
	q := "INSERT INTO messages (id, chat_id, sender_id, text) VALUES ($1, $2, $3, $4) RETURNING created_at, updated_at"
	err := r.db.QueryRow(ctx, q, m.ID, m.ChatID, m.SenderID, m.Text).Scan(&m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (r *MessageRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Message, bool, error) {
	q := "SELECT id, chat_id, sender_id, text, created_at, updated_at, edited_at, deleted_at FROM messages WHERE id = $1"
	var m domain.Message
	err := r.db.QueryRow(ctx, q, id).Scan(&m.ID, &m.ChatID, &m.SenderID, &m.Text, &m.CreatedAt, &m.UpdatedAt, &m.EditedAt, &m.DeletedAt)
	if err != nil {
		if isNoRows(err) {
			return domain.Message{}, false, nil
		}
		return domain.Message{}, false, err
	}
	return m, true, nil
}

func (r *MessageRepo) ListByChat(ctx context.Context, chatID uuid.UUID, limit int, offset int) ([]domain.Message, error) {
	q := "SELECT id, chat_id, sender_id, text, created_at, updated_at, edited_at, deleted_at FROM messages WHERE chat_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3"
	rows, err := r.db.Query(ctx, q, chatID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.Message, 0)
	for rows.Next() {
		var m domain.Message
		if err := rows.Scan(&m.ID, &m.ChatID, &m.SenderID, &m.Text, &m.CreatedAt, &m.UpdatedAt, &m.EditedAt, &m.DeletedAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *MessageRepo) Update(ctx context.Context, id uuid.UUID, text string) (domain.Message, bool, error) {
	q := "UPDATE messages SET text = $2, updated_at = NOW(), edited_at = NOW() WHERE id = $1 AND deleted_at IS NULL RETURNING id, chat_id, sender_id, text, created_at, updated_at, edited_at, deleted_at"
	var m domain.Message
	err := r.db.QueryRow(ctx, q, id, text).Scan(&m.ID, &m.ChatID, &m.SenderID, &m.Text, &m.CreatedAt, &m.UpdatedAt, &m.EditedAt, &m.DeletedAt)
	if err != nil {
		if isNoRows(err) {
			return domain.Message{}, false, nil
		}
		return domain.Message{}, false, err
	}
	return m, true, nil
}

func (r *MessageRepo) Delete(ctx context.Context, id uuid.UUID) (domain.Message, bool, error) {
	q := `UPDATE messages SET text = 'Сообщение удалено', updated_at = NOW(), deleted_at = NOW() ,
    WHERE id = $1 AND deleted_at IS NULL RETURNING id, chat_id, sender_id, text, created_at, updated_at, edited_at, deleted_at`
	var m domain.Message
	err := r.db.QueryRow(ctx, q, id).Scan(&m.ID, &m.ChatID, &m.SenderID, &m.Text, &m.CreatedAt, &m.UpdatedAt, &m.EditedAt, &m.DeletedAt)
	if err != nil {
		if isNoRows(err) {
			return domain.Message{}, false, nil
		}
		return domain.Message{}, false, err
	}
	return m, true, nil
}
