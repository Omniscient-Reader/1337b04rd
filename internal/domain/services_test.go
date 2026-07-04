package domain_test

import (
	"testing"
	"time"

	"1337b04rd/internal/domain"
)

func TestPostExpirationCheckingMechanisms(t *testing.T) {
	oldPost := domain.Post{CreatedAt: time.Now().Add(-30 * time.Minute)}
	newPost := domain.Post{CreatedAt: time.Now()}

	if !oldPost.IsOld(15) {
		t.Error("Validation failure on old post criteria")
	}
	if newPost.IsOld(10) {
		t.Error("Validation failure on active post criteria")
	}
}

func TestPostValidationRules(t *testing.T) {
	validPost := domain.Post{Title: "Valid Title Here", Content: "Leak content drop."}
	invalidTitle := domain.Post{Title: "", Content: "Data payload"}
	invalidContent := domain.Post{Title: "Secure Thread", Content: ""}

	if !validPost.Validate() {
		t.Error("Failed to approve structurally sound post")
	}
	if invalidTitle.Validate() {
		t.Error("Erroneously approved an empty post title string")
	}
	if invalidContent.Validate() {
		t.Error("Erroneously approved empty post content parameters")
	}
}

func TestSessionCommentPermissions(t *testing.T) {
	activeSession := domain.UserSession{Token: "xyz", APIName: "Rick"}
	deadSession := domain.UserSession{Token: "", APIName: ""}

	if !activeSession.CanComment() {
		t.Error("Blocked a valid authenticated user session state from posting")
	}
	if deadSession.CanComment() {
		t.Error("Allowed unauthenticated blank identity vector to drop message schemas")
	}
}
