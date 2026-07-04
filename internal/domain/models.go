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

func (p *Post) IsOld(timeoutMinutes int) bool {
	deadline := time.Now().Add(-time.Duration(timeoutMinutes) * time.Minute)
	return p.CreatedAt.Before(deadline)
}

// Validate checks if a post conforms to core platform constraints
func (p *Post) Validate() bool {
	if len(p.Title) == 0 || len(p.Title) > 100 {
		return false
	}
	if len(p.Content) == 0 {
		return false
	}
	return true
}

// CanComment determines if a user session is active and allowed to publish
func (s *UserSession) CanComment() bool {
	if s.Token == "" || s.APIName == "" {
		return false
	}
	return true
}
