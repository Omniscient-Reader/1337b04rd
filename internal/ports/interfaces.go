package ports

import (
	"context"

	"1337b04rd/internal/domain"
)

type DBRepository interface {
	SaveSession(ctx context.Context, session *domain.UserSession) error
	GetSession(ctx context.Context, token string) (*domain.UserSession, error)
	UpdateCustomName(ctx context.Context, token string, customName string) error

	CreatePost(ctx context.Context, post *domain.Post) (int64, error)
	GetActivePosts(ctx context.Context) ([]domain.Post, error)
	GetArchivedPosts(ctx context.Context) ([]domain.Post, error)
	GetPostWithComments(ctx context.Context, id int64) (*domain.Post, []domain.Comment, error)

	CreateComment(ctx context.Context, comment *domain.Comment) error
	ArchiveExpiredThreads(ctx context.Context) error
}

type StorageRepository interface {
	UploadFile(ctx context.Context, bucket string, filename string, data []byte, contentType string) (string, error)
}

type AvatarRepository interface {
	FetchRandomCharacter(ctx context.Context) (int, string, string, error)
}
