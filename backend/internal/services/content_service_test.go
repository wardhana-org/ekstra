package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

type contentSubstitute struct {
	t      *testing.T
	create func(repository.CreateVideoDraftInput) (*models.ContentDraft, bool, error)
	list   func(int64, int64, int64) (*models.ContentDraftPage, error)
	get    func(int64, int64) (*models.ContentDraft, error)
	update func(repository.UpdateVideoDraftInput) (*models.ContentDraft, error)
	remove func(int64, int64, int64) error
}

func (r *contentSubstitute) CreateVideoDraft(_ context.Context, in repository.CreateVideoDraftInput) (*models.ContentDraft, bool, error) {
	if r.create == nil {
		r.t.Fatal("unexpected create")
	}
	return r.create(in)
}
func (r *contentSubstitute) ListVideoDrafts(_ context.Context, u, p, b int64) (*models.ContentDraftPage, error) {
	if r.list == nil {
		r.t.Fatal("unexpected list")
	}
	return r.list(u, p, b)
}
func (r *contentSubstitute) GetVideoDraft(_ context.Context, u, id int64) (*models.ContentDraft, error) {
	if r.get == nil {
		r.t.Fatal("unexpected get")
	}
	return r.get(u, id)
}
func (r *contentSubstitute) UpdateVideoDraft(_ context.Context, in repository.UpdateVideoDraftInput) (*models.ContentDraft, error) {
	if r.update == nil {
		r.t.Fatal("unexpected update")
	}
	return r.update(in)
}

func (r *contentSubstitute) DeleteVideoDraft(_ context.Context, user, id, version int64) error {
	if r.remove == nil {
		r.t.Fatal("unexpected delete")
	}
	return r.remove(user, id, version)
}

func TestDraftDeleteValidationAndLimitTranslation(t *testing.T) {
	r := &contentSubstitute{t: t}
	s := NewContentService(r)
	if err := s.Delete(t.Context(), 1, 2, 0); !errors.Is(err, ErrInvalidContent) {
		t.Fatal(err)
	}
	r.remove = func(user, id, v int64) error {
		if user != 1 || id != 2 || v != 3 {
			t.Fatal("incorrect deletion scope")
		}
		return fmt.Errorf("wrapped: %w", repository.ErrContentConflict)
	}
	if err := s.Delete(t.Context(), 1, 2, 3); !errors.Is(err, ErrContentConflict) {
		t.Fatal(err)
	}
	r.create = func(repository.CreateVideoDraftInput) (*models.ContentDraft, bool, error) {
		return nil, false, fmt.Errorf("wrapped: %w", repository.ErrDraftLimit)
	}
	if _, _, err := s.Create(t.Context(), CreateVideoDraftInput{UserID: 1, PlatformID: 2, ContentType: "VIDEO", CreationKey: "01234567-89ab-cdef-0123-456789abcdef"}); !errors.Is(err, ErrDraftLimit) {
		t.Fatal(err)
	}
}

func TestDraftCreationNormalizationAndValidation(t *testing.T) {
	const key = "01234567-89AB-CDEF-0123-456789ABCDEF"
	want := &models.ContentDraft{ID: 42, Version: 3, Title: "Current saved title"}
	r := &contentSubstitute{t: t}
	s := NewContentService(r)
	for _, input := range []CreateVideoDraftInput{{}, {UserID: 1, PlatformID: 2, ContentType: "VIDEO", CreationKey: "bad"}, {UserID: 1, PlatformID: 2, ContentType: "ARTICLE", CreationKey: key}} {
		if _, _, err := s.Create(t.Context(), input); !errors.Is(err, ErrInvalidContent) {
			t.Fatalf("invalid creation: %v", err)
		}
	}
	r.create = func(in repository.CreateVideoDraftInput) (*models.ContentDraft, bool, error) {
		if in.UserID != 1 || in.PlatformID != 2 || in.CreationKey != strings.ToLower(key) || len(in.RequestHash) != 64 {
			t.Fatalf("incorrect persistence input: %+v", in)
		}
		return want, false, nil
	}
	got, created, err := s.Create(t.Context(), CreateVideoDraftInput{UserID: 1, PlatformID: 2, ContentType: "VIDEO", CreationKey: key})
	if err != nil || created || got != want {
		t.Fatal("replay state was not preserved")
	}
}

func TestDraftUpdateValidationBeforePersistence(t *testing.T) {
	r := &contentSubstitute{t: t}
	s := NewContentService(r)
	for _, title := range []string{" ", strings.Repeat("😀", 256), "invalid\x00title", string([]byte{0xff})} {
		if _, err := s.Update(t.Context(), UpdateVideoDraftInput{UserID: 1, ContentID: 2, ExpectedVersion: 1, Title: &title}); !errors.Is(err, ErrInvalidContent) {
			t.Fatalf("invalid title: %v", err)
		}
	}
	if _, err := s.Update(t.Context(), UpdateVideoDraftInput{UserID: 1, ContentID: 2, ExpectedVersion: 1}); !errors.Is(err, ErrInvalidContent) {
		t.Fatal(err)
	}
	title, summary := "  "+strings.Repeat("😀", 255)+"  ", " \n "
	r.update = func(in repository.UpdateVideoDraftInput) (*models.ContentDraft, error) {
		if in.Title == nil || *in.Title != strings.TrimSpace(title) || !in.SummaryProvided || in.Summary != nil || in.ExpectedVersion != 1 {
			t.Fatalf("normalization incorrect: %+v", in)
		}
		return &models.ContentDraft{ID: 2, Version: 2}, nil
	}
	if _, err := s.Update(t.Context(), UpdateVideoDraftInput{UserID: 1, ContentID: 2, ExpectedVersion: 1, Title: &title, Summary: &summary, SummaryProvided: true}); err != nil {
		t.Fatal(err)
	}
	r.update = func(in repository.UpdateVideoDraftInput) (*models.ContentDraft, error) {
		if in.Title != nil || !in.SummaryProvided || in.Summary != nil {
			t.Fatal("summary clearing changed title")
		}
		return &models.ContentDraft{}, nil
	}
	if _, err := s.Update(t.Context(), UpdateVideoDraftInput{UserID: 1, ContentID: 2, ExpectedVersion: 2, SummaryProvided: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(t.Context(), 1, 0); !errors.Is(err, ErrInvalidContent) {
		t.Fatal(err)
	}
	if _, err := s.List(t.Context(), 1, 2, -1); !errors.Is(err, ErrInvalidContent) {
		t.Fatal(err)
	}
}

func TestDraftWorkflowErrorTranslation(t *testing.T) {
	unexpected := errors.New("dependency failed")
	for _, pair := range [][2]error{{repository.ErrNotFound, ErrContentNotFound}, {repository.ErrContentForbidden, ErrContentForbidden}, {repository.ErrPlatformInactive, ErrPlatformReadOnly}, {repository.ErrContentConflict, ErrContentConflict}, {repository.ErrCreationConflict, ErrDraftKeyConflict}, {repository.ErrContentPending, ErrContentPending}, {unexpected, unexpected}} {
		t.Run(pair[0].Error(), func(t *testing.T) {
			wrapped := fmt.Errorf("repository: %w", pair[0])
			r := &contentSubstitute{t: t,
				create: func(repository.CreateVideoDraftInput) (*models.ContentDraft, bool, error) { return nil, false, wrapped },
				get: func(u, id int64) (*models.ContentDraft, error) {
					if u != 1 || id != 2 {
						t.Fatal("wrong read scope")
					}
					return nil, wrapped
				},
				list: func(u, p, b int64) (*models.ContentDraftPage, error) {
					if u != 1 || p != 2 || b != 3 {
						t.Fatal("wrong list scope")
					}
					return nil, wrapped
				},
				update: func(repository.UpdateVideoDraftInput) (*models.ContentDraft, error) { return nil, wrapped },
			}
			s := NewContentService(r)
			_, _, createErr := s.Create(t.Context(), CreateVideoDraftInput{UserID: 1, PlatformID: 2, ContentType: "VIDEO", CreationKey: "01234567-89ab-cdef-0123-456789abcdef"})
			_, getErr := s.Get(t.Context(), 1, 2)
			_, listErr := s.List(t.Context(), 1, 2, 3)
			title := "Title"
			_, updateErr := s.Update(t.Context(), UpdateVideoDraftInput{UserID: 1, ContentID: 2, ExpectedVersion: 1, Title: &title})
			for _, err := range []error{createErr, getErr, listErr, updateErr} {
				if !errors.Is(err, pair[1]) {
					t.Fatalf("got %v; want %v", err, pair[1])
				}
			}
		})
	}
}
