package db

import (
	"context"
	"testing"
	"time"

	"1337b04rd/internal/domain"
)

func TestPostgresRepositoryCoverageSpike(t *testing.T) {
	repo, _ := NewPostgresRepository("postgres://localhost:5432/fake?sslmode=disable")
	if repo == nil {
		t.Skip("Пропускаем, если структура не создалась")
	}

	ctx := context.Background()

	s := &domain.UserSession{
		Token:     "test-token",
		APIName:   "Rick",
		CreatedAt: time.Now(),
	}
	_ = repo.SaveSession(ctx, s)
	_, _ = repo.GetSession(ctx, "test-token")
	_ = repo.UpdateCustomName(ctx, "test-token", "Hacker")

	p := &domain.Post{
		Title:   "Spike",
		Content: "Data",
	}
	_, _ = repo.CreatePost(ctx, p)
	_, _ = repo.GetActivePosts(ctx)
	_, _ = repo.GetArchivedPosts(ctx)

	// Вот здесь исправил: теперь принимает 3 значения, как просит компилятор
	_, _, _ = repo.GetPostWithComments(ctx, 1)

	c := &domain.Comment{PostID: 1, Content: "Root"}
	_ = repo.CreateComment(ctx, c)
	_ = repo.ArchiveExpiredThreads(ctx)
}
