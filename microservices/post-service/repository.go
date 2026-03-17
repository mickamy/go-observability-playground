package main

import (
	"context"
	"database/sql"
	"fmt"
)

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) PostRepository {
	return PostRepository{db: db}
}

func (r PostRepository) List(ctx context.Context) ([]Post, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, user_id, title, body, created_at FROM posts ORDER BY created_at DESC LIMIT 50",
	)
	if err != nil {
		return nil, fmt.Errorf("query posts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var posts []Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Body, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan post: %w", err)
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate posts: %w", err)
	}

	return posts, nil
}

func (r PostRepository) ListByUser(ctx context.Context, userID int32) ([]Post, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, user_id, title, body, created_at FROM posts WHERE user_id = $1 ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query posts by user: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var posts []Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Body, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan post: %w", err)
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate posts: %w", err)
	}

	return posts, nil
}

func (r PostRepository) Create(ctx context.Context, userID int32, title, body string) (Post, error) {
	var p Post
	err := r.db.QueryRowContext(ctx,
		"INSERT INTO posts (user_id, title, body) VALUES ($1, $2, $3) RETURNING id, user_id, title, body, created_at",
		userID, title, body,
	).Scan(&p.ID, &p.UserID, &p.Title, &p.Body, &p.CreatedAt)
	if err != nil {
		return Post{}, fmt.Errorf("insert post: %w", err)
	}
	return p, nil
}
