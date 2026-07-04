package db

import (
	"context"
	"database/sql"

	"1337b04rd/internal/domain"

	_ "github.com/lib/pq"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(connStr string) (*PostgresRepository, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) SaveSession(ctx context.Context, s *domain.UserSession) error {
	query := `INSERT INTO sessions (token, character_id, api_name, avatar_url, custom_name, created_at) 
	          VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.ExecContext(ctx, query, s.Token, s.CharacterID, s.APIName, s.AvatarURL, s.CustomName, s.CreatedAt)
	return err
}

func (r *PostgresRepository) GetSession(ctx context.Context, token string) (*domain.UserSession, error) {
	query := `SELECT token, character_id, api_name, avatar_url, custom_name, created_at FROM sessions WHERE token = $1`
	var s domain.UserSession
	var customName sql.NullString
	err := r.db.QueryRowContext(ctx, query, token).Scan(&s.Token, &s.CharacterID, &s.APIName, &s.AvatarURL, &customName, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	if customName.Valid {
		s.CustomName = customName.String
	}
	return &s, nil
}

func (r *PostgresRepository) UpdateCustomName(ctx context.Context, token string, name string) error {
	query := `UPDATE sessions SET custom_name = $1 WHERE token = $2`
	_, err := r.db.ExecContext(ctx, query, name, token)
	return err
}

func (r *PostgresRepository) CreatePost(ctx context.Context, p *domain.Post) (int64, error) {
	query := `INSERT INTO posts (title, content, image_url, author_name, avatar_url, is_archived, created_at) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	var id int64
	err := r.db.QueryRowContext(ctx, query, p.Title, p.Content, p.ImageURL, p.AuthorName, p.AvatarURL, p.IsArchived, p.CreatedAt).Scan(&id)
	return id, err
}

func (r *PostgresRepository) GetActivePosts(ctx context.Context) ([]domain.Post, error) {
	query := `SELECT id, title, content, image_url, author_name, avatar_url, is_archived, created_at FROM posts WHERE is_archived = false ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post
	for rows.Next() {
		var p domain.Post
		var img sql.NullString
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &img, &p.AuthorName, &p.AvatarURL, &p.IsArchived, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.ImageURL = img.String
		posts = append(posts, p)
	}
	return posts, nil
}

func (r *PostgresRepository) GetArchivedPosts(ctx context.Context) ([]domain.Post, error) {
	// Change this query to ONLY pull posts that have been explicitly archived
	query := `SELECT id, title, content, image_url, author_name, avatar_url, is_archived, created_at 
	          FROM posts 
	          WHERE is_archived = true 
	          ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post
	for rows.Next() {
		var p domain.Post
		var img sql.NullString
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &img, &p.AuthorName, &p.AvatarURL, &p.IsArchived, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.ImageURL = img.String
		posts = append(posts, p)
	}
	return posts, nil
}

func (r *PostgresRepository) GetPostWithComments(ctx context.Context, id int64) (*domain.Post, []domain.Comment, error) {
	var p domain.Post
	var img sql.NullString
	queryPost := `SELECT id, title, content, image_url, author_name, avatar_url, is_archived, created_at FROM posts WHERE id = $1`
	err := r.db.QueryRowContext(ctx, queryPost, id).Scan(&p.ID, &p.Title, &p.Content, &img, &p.AuthorName, &p.AvatarURL, &p.IsArchived, &p.CreatedAt)
	if err != nil {
		return nil, nil, err
	}
	p.ImageURL = img.String

	queryComments := `SELECT id, post_id, parent_id, content, author_name, avatar_url, created_at FROM comments WHERE post_id = $1 ORDER BY created_at ASC`
	rows, err := r.db.QueryContext(ctx, queryComments, id)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var comments []domain.Comment
	for rows.Next() {
		var c domain.Comment
		var parentID sql.NullInt64
		if err := rows.Scan(&c.ID, &c.PostID, &parentID, &c.Content, &c.AuthorName, &c.AvatarURL, &c.CreatedAt); err != nil {
			return nil, nil, err
		}
		if parentID.Valid {
			c.ParentID = &parentID.Int64
		}
		comments = append(comments, c)
	}
	return &p, comments, nil
}

func (r *PostgresRepository) CreateComment(ctx context.Context, c *domain.Comment) error {
	query := `INSERT INTO comments (post_id, parent_id, content, author_name, avatar_url, created_at) VALUES ($1, $2, $3, $4, $5, $6)`
	var parent sql.NullInt64
	if c.ParentID != nil {
		parent.Int64 = *c.ParentID
		parent.Valid = true
	}
	_, err := r.db.ExecContext(ctx, query, c.PostID, parent, c.Content, c.AuthorName, c.AvatarURL, c.CreatedAt)
	return err
}

func (r *PostgresRepository) ArchiveExpiredThreads(ctx context.Context) error {
	// 1. Move posts without comments to archive if older than 10 minutes
	queryNoComments := `UPDATE posts SET is_archived = true WHERE id IN (
		SELECT p.id FROM posts p 
		LEFT JOIN comments c ON p.id = c.post_id 
		WHERE p.is_archived = false 
		GROUP BY p.id HAVING COUNT(c.id) = 0 AND NOW() - p.created_at > INTERVAL '10 minutes'
	)`
	if _, err := r.db.ExecContext(ctx, queryNoComments); err != nil {
		return err
	}

	// 2. Move active threads with comments to archive if last comment was more than 15 minutes ago
	queryWithComments := `UPDATE posts SET is_archived = true WHERE id IN (
		SELECT p.id FROM posts p 
		JOIN comments c ON p.id = c.post_id 
		WHERE p.is_archived = false 
		GROUP BY p.id HAVING NOW() - MAX(c.created_at) > INTERVAL '15 minutes'
	)`
	_, err := r.db.ExecContext(ctx, queryWithComments)
	return err
}
