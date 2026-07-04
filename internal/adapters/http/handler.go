package http

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"1337b04rd/internal/domain"
	"1337b04rd/internal/ports"
)

type ContextKey string

const SessionKey ContextKey = "user_session"

type HTTPHandler struct {
	db      ports.DBRepository
	s3      ports.StorageRepository
	rm      ports.AvatarRepository
	tmpl    *template.Template
	buckets []string
}

func NewHTTPHandler(db ports.DBRepository, s3 ports.StorageRepository, rm ports.AvatarRepository) *HTTPHandler {
	tmpl := template.Must(template.ParseGlob("templates/*.html"))
	return &HTTPHandler{
		db:      db,
		s3:      s3,
		rm:      rm,
		tmpl:    tmpl,
		buckets: []string{"img-bucket-1", "img-bucket-2"},
	}
}

func (h *HTTPHandler) SessionMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var session *domain.UserSession
		cookie, err := r.Cookie("session_token")

		if err == http.ErrNoCookie {
			b := make([]byte, 16)
			rand.Read(b)
			token := hex.EncodeToString(b)

			id, name, img, err := h.rm.FetchRandomCharacter(r.Context())
			if err != nil {
				slog.Error("Failed retrieving random character details", "err", err)
				h.renderError(w, http.StatusInternalServerError, "Failed to initialize identity.")
				return
			}

			session = &domain.UserSession{
				Token:       token,
				CharacterID: id,
				APIName:     name,
				AvatarURL:   img,
				CreatedAt:   time.Now(),
			}

			if err := h.db.SaveSession(r.Context(), session); err != nil {
				slog.Error("Session failed storage validation", "err", err)
				h.renderError(w, http.StatusInternalServerError, "Session system failure.")
				return
			}

			http.SetCookie(w, &http.Cookie{
				Name:     "session_token",
				Value:    token,
				Expires:  time.Now().Add(7 * 24 * time.Hour),
				HttpOnly: true,
				Path:     "/",
			})
		} else {
			session, err = h.db.GetSession(r.Context(), cookie.Value)
			if err != nil {
				http.SetCookie(w, &http.Cookie{Name: "session_token", MaxAge: -1, Path: "/"})
				http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
				return
			}
		}

		ctx := context.WithValue(r.Context(), SessionKey, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *HTTPHandler) ServeCatalog(w http.ResponseWriter, r *http.Request) {
	posts, err := h.db.GetActivePosts(r.Context())
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, "Failed to retrieve threads.")
		return
	}
	h.tmpl.ExecuteTemplate(w, "catalog.html", posts)
}

func (h *HTTPHandler) ServeArchive(w http.ResponseWriter, r *http.Request) {
	posts, err := h.db.GetArchivedPosts(r.Context())
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, "Failed to retrieve archive updates.")
		return
	}
	h.tmpl.ExecuteTemplate(w, "archive.html", posts)
}

func (h *HTTPHandler) ServePost(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/post/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.renderError(w, http.StatusBadRequest, "Malformed identification string.")
		return
	}

	post, comments, err := h.db.GetPostWithComments(r.Context(), id)
	if err != nil {
		h.renderError(w, http.StatusNotFound, "Target thread structural vector index missing.")
		return
	}

	data := map[string]interface{}{"Post": post, "Comments": comments}
	if post.IsArchived {
		h.tmpl.ExecuteTemplate(w, "archive-post.html", data)
	} else {
		h.tmpl.ExecuteTemplate(w, "post.html", data)
	}
}

func (h *HTTPHandler) ServeCreatePostPage(w http.ResponseWriter, r *http.Request) {
	h.tmpl.ExecuteTemplate(w, "create-post.html", nil)
}

func (h *HTTPHandler) HandleCreatePost(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionKey).(*domain.UserSession)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		h.renderError(w, http.StatusBadRequest, "Invalid form transmission boundary limits.")
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	customName := r.FormValue("custom_name")

	authorName := session.APIName
	if customName != "" {
		authorName = customName
		_ = h.db.UpdateCustomName(r.Context(), session.Token, customName)
	}

	var imageURL string
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		fileBytes, _ := io.ReadAll(file)
		ext := filepath.Ext(header.Filename)
		filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)

		// Use deterministic assignment to distribute across custom storage buckets
		bucket := h.buckets[time.Now().Unix()%2]
		imageURL, _ = h.s3.UploadFile(r.Context(), bucket, filename, fileBytes, header.Header.Get("Content-Type"))
	}

	post := &domain.Post{
		Title:      title,
		Content:    content,
		ImageURL:   imageURL,
		AuthorName: authorName,
		AvatarURL:  session.AvatarURL,
		IsArchived: false,
		CreatedAt:  time.Now(),
	}

	_, err = h.db.CreatePost(r.Context(), post)
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, "Post configuration creation storage failure.")
		return
	}

	http.Redirect(w, r, "/catalog", http.StatusSeeOther)
}

func (h *HTTPHandler) HandleCreateComment(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionKey).(*domain.UserSession)

	postID, _ := strconv.ParseInt(r.FormValue("post_id"), 10, 64)
	content := r.FormValue("content")
	parentIDStr := r.FormValue("parent_id")

	post, _, err := h.db.GetPostWithComments(r.Context(), postID)
	if err != nil || post.IsArchived {
		h.renderError(w, http.StatusForbidden, "Cannot append remarks to historical reference vectors.")
		return
	}

	var parentID *int64
	if parentIDStr != "" {
		pID, err := strconv.ParseInt(parentIDStr, 10, 64)
		if err == nil {
			parentID = &pID
		}
	}

	comment := &domain.Comment{
		PostID:     postID,
		ParentID:   parentID,
		Content:    content,
		AuthorName: session.APIName,
		AvatarURL:  session.AvatarURL,
		CreatedAt:  time.Now(),
	}
	if session.CustomName != "" {
		comment.AuthorName = session.CustomName
	}

	if err := h.db.CreateComment(r.Context(), comment); err != nil {
		h.renderError(w, http.StatusInternalServerError, "Failed to write data sequence entry.")
		return
	}

	http.Redirect(w, r, "/post/"+strconv.FormatInt(postID, 10), http.StatusSeeOther)
}

func (h *HTTPHandler) renderError(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	_ = h.tmpl.ExecuteTemplate(w, "error.html", map[string]interface{}{"Code": code, "Message": msg})
}
