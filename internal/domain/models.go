package domain

import "time"

type UserSession struct {
	Token       string    `json:"token"`
	CharacterID int       `json:"character_id"`
	APIName     string    `json:"api_name"`
	AvatarURL   string    `json:"avatar_url"`
	CustomName  string    `json:"custom_name,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type Post struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	ImageURL   string    `json:"image_url,omitempty"`
	AuthorName string    `json:"author_name"`
	AvatarURL  string    `json:"avatar_url"`
	IsArchived bool      `json:"is_archived"`
	CreatedAt  time.Time `json:"created_at"`
}

type Comment struct {
	ID         int64     `json:"id"`
	PostID     int64     `json:"post_id"`
	ParentID   *int64    `json:"parent_id,omitempty"` // ID of comment/post being replied to
	Content    string    `json:"content"`
	AuthorName string    `json:"author_name"`
	AvatarURL  string    `json:"avatar_url"`
	CreatedAt  time.Time `json:"created_at"`
}
