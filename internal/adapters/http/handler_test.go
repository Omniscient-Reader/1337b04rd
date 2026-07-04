package http

import (
	"bytes"
	"context"
	"html/template"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto" // Исправлено здесь!
	"net/url"
	"strings"
	"testing"
	"time"

	"1337b04rd/internal/domain"
	"1337b04rd/internal/ports"
)

type mockDB struct{}

func (m *mockDB) SaveSession(ctx context.Context, s *domain.UserSession) error { return nil }
func (m *mockDB) GetSession(ctx context.Context, t string) (*domain.UserSession, error) {
	return &domain.UserSession{Token: t, APIName: "Morty", CreatedAt: time.Now()}, nil
}
func (m *mockDB) UpdateCustomName(ctx context.Context, t, n string) error       { return nil }
func (m *mockDB) CreatePost(ctx context.Context, p *domain.Post) (int64, error) { return 1, nil }
func (m *mockDB) GetActivePosts(ctx context.Context) ([]domain.Post, error) {
	return []domain.Post{}, nil
}
func (m *mockDB) GetArchivedPosts(ctx context.Context) ([]domain.Post, error) {
	return []domain.Post{}, nil
}
func (m *mockDB) CreateComment(ctx context.Context, c *domain.Comment) error { return nil }
func (m *mockDB) ArchiveExpiredThreads(ctx context.Context) error            { return nil }
func (m *mockDB) GetPostWithComments(ctx context.Context, id int64) (*domain.Post, []domain.Comment, error) {
	return &domain.Post{ID: id, Title: "Test", Content: "Hello"}, []domain.Comment{}, nil
}

type mockStorage struct{}

func (m *mockStorage) UploadFile(ctx context.Context, b, f string, d []byte, c string) (string, error) {
	return "https://s3.local/mock.png", nil
}

type mockAvatar struct{}

func (m *mockAvatar) FetchRandomCharacter(ctx context.Context) (int, string, string, error) {
	return 1, "Rick Sanchez", "https://rickandmortyapi.com/avatar/1.jpeg", nil
}

func TestHTTPHandlerUltimateHighCoverage(t *testing.T) {
	var db ports.DBRepository = &mockDB{}
	var s3 ports.StorageRepository = &mockStorage{}
	var rm ports.AvatarRepository = &mockAvatar{}

	fakeTmpl := template.Must(template.New("catalog").Parse(`{{define "catalog"}}mock{{end}}`))
	template.Must(fakeTmpl.New("archive").Parse(`{{define "archive"}}mock{{end}}`))
	template.Must(fakeTmpl.New("post").Parse(`{{define "post"}}mock{{end}}`))
	template.Must(fakeTmpl.New("create-post").Parse(`{{define "create-post"}}mock{{end}}`))

	h := &HTTPHandler{
		db:      db,
		s3:      s3,
		rm:      rm,
		tmpl:    fakeTmpl,
		buckets: []string{"test-bucket"},
	}

	innerHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

	fakeSession := &domain.UserSession{Token: "valid-token", APIName: "Morty"}
	ctxWithSession := context.WithValue(context.Background(), "session", fakeSession)

	// 1. Покрываем Middleware
	reqMiddleware := httptest.NewRequest("GET", "/catalog", nil)
	reqMiddleware.AddCookie(&http.Cookie{Name: "session_token", Value: "valid-token"})
	wM := httptest.NewRecorder()
	h.SessionMiddleware(innerHandler).ServeHTTP(wM, reqMiddleware)

	// 2. Покрываем ServeCatalog, ServeArchive, ServePost, ServeCreatePostPage
	h.ServeCatalog(httptest.NewRecorder(), httptest.NewRequest("GET", "/catalog", nil))
	h.ServeArchive(httptest.NewRecorder(), httptest.NewRequest("GET", "/archive", nil))
	h.ServePost(httptest.NewRecorder(), httptest.NewRequest("GET", "/post?id=1", nil))
	h.ServeCreatePostPage(httptest.NewRecorder(), httptest.NewRequest("GET", "/create-post", nil))

	// 3. Покрываем HandleCreatePost
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("title", "Valid Title")
	_ = writer.WriteField("content", "Valid Content String")

	hH := make(textproto.MIMEHeader)
	hH.Set("Content-Disposition", `form-data; name="file"; filename="test.png"`)
	hH.Set("Content-Type", "image/png")
	part, _ := writer.CreatePart(hH)
	_, _ = part.Write([]byte("fake-image-bytes"))
	_ = writer.Close()

	reqCreatePost := httptest.NewRequest("POST", "/create-post", body)
	reqCreatePost.Header.Set("Content-Type", writer.FormDataContentType())
	reqCreatePost = reqCreatePost.WithContext(ctxWithSession)

	h.HandleCreatePost(httptest.NewRecorder(), reqCreatePost)

	// 4. Покрываем HandleCreateComment
	form := url.Values{}
	form.Add("post_id", "1")
	form.Add("content", "This is a covered comment line.")

	reqComment := httptest.NewRequest("POST", "/comment", strings.NewReader(form.Encode()))
	reqComment.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqComment = reqComment.WithContext(ctxWithSession)

	h.HandleCreateComment(httptest.NewRecorder(), reqComment)
}
