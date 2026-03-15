package main

import (
	"context"
	"database/sql"
	"fmt"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return Repository{db: db}
}

// ListUsersWithPostCount returns all users with their post counts.
// Intentional N+1: issues a separate COUNT query per user.
func (r Repository) ListUsersWithPostCount(ctx context.Context) ([]UserWithPostCount, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name, email, created_at FROM users ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var users []UserWithPostCount
	for rows.Next() {
		var u UserWithPostCount
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	// N+1: one COUNT query per user.
	for i := range users {
		var count int
		err := r.db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM posts WHERE user_id = $1", users[i].ID,
		).Scan(&count)
		if err != nil {
			return nil, fmt.Errorf("count posts for user %d: %w", users[i].ID, err)
		}
		users[i].PostCount = count
	}

	return users, nil
}

// GetUser returns a single user with their posts.
// Intentional: queries posts without index on user_id.
func (r Repository) GetUser(ctx context.Context, id int) (*User, []Post, error) {
	var u User
	err := r.db.QueryRowContext(ctx,
		"SELECT id, name, email, created_at FROM users WHERE id = $1", id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err != nil {
		return nil, nil, fmt.Errorf("query user: %w", err)
	}

	// Sequential scan on posts (no index on user_id).
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, user_id, title, body, created_at FROM posts WHERE user_id = $1 ORDER BY created_at DESC", id,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("query posts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var posts []Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Body, &p.CreatedAt); err != nil {
			return nil, nil, fmt.Errorf("scan post: %w", err)
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate posts: %w", err)
	}

	return &u, posts, nil
}

// CreateUser inserts a user and their initial post in separate statements.
func (r Repository) CreateUser(ctx context.Context, name, email string) (*User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var u User
	err = tx.QueryRowContext(ctx,
		"INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id, name, email, created_at",
		name, email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		"INSERT INTO posts (user_id, title, body) VALUES ($1, $2, $3)",
		u.ID, "Welcome post", "Hello from "+name+"!",
	)
	if err != nil {
		return nil, fmt.Errorf("insert welcome post: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return &u, nil
}

// ListPosts returns all posts (baseline: no intentional problem).
func (r Repository) ListPosts(ctx context.Context) ([]Post, error) {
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

// HeavyQuery runs an intentionally slow query (sequential scan + sort on unindexed column).
func (r Repository) HeavyQuery(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM posts p JOIN users u ON u.id = p.user_id WHERE LENGTH(p.body) > 50",
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("heavy query: %w", err)
	}
	return count, nil
}
