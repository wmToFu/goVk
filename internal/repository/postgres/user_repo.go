package postgres

import (
	"context"
	"goVkMessanger/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, u domain.User) (domain.User, error) {
	q := "INSERT INTO users (id, username, password_hash) VALUES ($1, $2, $3) RETURNING created_at"
	err := r.db.QueryRow(ctx, q, u.ID, u.Username, u.PasswordHash).Scan(&u.CreatedAt)
	return u, err
}

func (r *UserRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.User, bool, error) {
	q := "SELECT id, username, created_at FROM users WHERE id = $1"
	var u domain.User
	err := r.db.QueryRow(ctx, q, id).Scan(&u.ID, &u.Username, &u.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return u, false, nil
		}
		return u, false, err
	}
	return u, true, nil
}

func (r *UserRepo) GetByUsername(ctx context.Context, username string) (domain.User, bool, error) {
	q := "SELECT id, username, password_hash, created_at FROM users WHERE username = $1"
	var u domain.User
	err := r.db.QueryRow(ctx, q, username).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return u, false, nil
		}
		return u, false, err
	}
	return u, true, nil
}

func (r *UserRepo) List(ctx context.Context, search string) ([]domain.User, error) {
	q := "SELECT id, username, created_at FROM users WHERE username ILIKE '%' || $1 || '%' ORDER BY created_at DESC"
	rows, err := r.db.Query(ctx, q, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]domain.User, 0)
	for rows.Next() {
		var u domain.User
		err := rows.Scan(&u.ID, &u.Username, &u.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *UserRepo) UpdateUsername(ctx context.Context, id uuid.UUID, username string) (domain.User, bool, error) {
	q := "UPDATE users SET username = $1 WHERE id = $2 RETURNING id, username, created_at"
	var u domain.User
	err := r.db.QueryRow(ctx, q, username, id).Scan(&u.ID, &u.Username, &u.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return u, false, nil
		}
		return u, false, err
	}
	return u, true, nil
}

func (r *UserRepo) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) (bool, error) {
	q := "UPDATE users SET password_hash = $1 WHERE id = $2"
	result, err := r.db.Exec(ctx, q, passwordHash, id)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() > 0, nil
}
