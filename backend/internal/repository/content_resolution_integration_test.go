//go:build integration

package repository

import (
	"errors"
	"strings"
	"testing"

	"github.com/wardhana-org/ekstra/backend/internal/testutil"
)

func TestDraftPrimaryResolutionPreservesIdentityAndNewerEdits(t *testing.T) {
	db := testutil.NewDatabase(t)
	var userID, platformID int64
	if err := db.QueryRow(t.Context(), "INSERT INTO users(email,username) VALUES ('resolve@example.com','resolver') RETURNING id").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(t.Context(), "INSERT INTO platforms(owner_user_id,name,slug) VALUES ($1,'Studio','studio') RETURNING id", userID).Scan(&platformID); err != nil {
		t.Fatal(err)
	}
	r := NewContentRepository(db, 20)
	in := CreateVideoDraftInput{UserID: userID, PlatformID: platformID, CreationKey: "01234567-89ab-cdef-0123-456789abcdef", RequestHash: strings.Repeat("a", 64)}
	created, isNew, err := r.CreateVideoDraft(t.Context(), in)
	if err != nil || !isNew {
		t.Fatalf("creation: %v", err)
	}
	resolved, err := r.resolveCreation(t.Context(), in)
	if err != nil || resolved.ID != created.ID {
		t.Fatalf("primary did not resolve original creation: %v", err)
	}
	title := "Confirmed edit"
	update := UpdateVideoDraftInput{UserID: userID, ContentID: created.ID, ExpectedVersion: 1, Title: &title}
	saved, err := r.UpdateVideoDraft(t.Context(), update)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err = r.resolveUpdate(t.Context(), update, saved)
	if err != nil || resolved.Version != 2 || resolved.Title != title {
		t.Fatalf("primary did not resolve saved edit: %v", err)
	}
	wrongKind := *saved
	wrongKind.ContentType = "ARTICLE"
	if _, err := r.resolveUpdate(t.Context(), update, &wrongKind); !errors.Is(err, ErrContentConflict) {
		t.Fatalf("resolution confirmed a different content kind: %v", err)
	}
	newer := "Newer edit"
	if _, err := r.UpdateVideoDraft(t.Context(), UpdateVideoDraftInput{UserID: userID, ContentID: created.ID, ExpectedVersion: 2, Title: &newer}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.resolveUpdate(t.Context(), update, saved); !errors.Is(err, ErrContentConflict) {
		t.Fatalf("resolution overwrote/claimed newer state: %v", err)
	}
	unknown := in
	unknown.CreationKey = "01234567-89ab-cdef-0123-456789abcdee"
	if _, err := r.resolveCreation(t.Context(), unknown); err == nil {
		t.Fatal("unknown identity resolved as success")
	}
	var count int
	if err := db.QueryRow(t.Context(), "SELECT count(*) FROM content_draft_creation_requests").Scan(&count); err != nil || count != 1 {
		t.Fatal("resolution created a replacement identity")
	}
	if _, err := db.Exec(t.Context(), "DELETE FROM contents WHERE id=$1", created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.resolveCreation(t.Context(), in); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted creation was resurrected: %v", err)
	}
}
