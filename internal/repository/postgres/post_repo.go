package postgres

import (
	"context"
	"goVkMessanger/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostRepo struct {
	db *pgxpool.Pool
}

func NewPostRepo(db *pgxpool.Pool) *PostRepo {
	return &PostRepo{db: db}
}

func (r *PostRepo) Create(ctx context.Context, post domain.Post) (domain.Post, error) {
	insertQuery := `INSERT INTO posts (id, author_id, content) 
		VALUES ($1, $2, $3) RETURNING created_at, updated_at`
	err := r.db.QueryRow(ctx, insertQuery, post.ID, post.AuthorID, post.Content).Scan(&post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		return domain.Post{}, err
	}
	userQuery := "SELECT username FROM users WHERE id = $1"
	err = r.db.QueryRow(ctx, userQuery, post.AuthorID).Scan(&post.AuthorName)
	if err != nil {
		return domain.Post{}, err
	}
	return post, nil
}

func (r *PostRepo) List(ctx context.Context) ([]domain.Post, error) {
	q := `SELECT p.id, p.author_id, u.username, p.content, p.created_at, p.updated_at
		 FROM posts p INNER JOIN users u ON u.id = p.author_id ORDER BY p.created_at DESC`
	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	posts := make([]domain.Post, 0)
	for rows.Next() {
		var post domain.Post
		if err := rows.Scan(&post.ID, &post.AuthorID, &post.AuthorName,
			&post.Content, &post.CreatedAt, &post.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return posts, nil
}
