package services

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

func TestPlatformCreateWorkflow(t *testing.T) {
	failure := errors.New("storage failed")
	for _, tc := range []struct {
		name                       string
		lookupErr, createErr, want error
		create                     bool
	}{
		{"existing owner", nil, nil, ErrPlatformAlreadyOwned, false},
		{"lookup failure", failure, nil, failure, false},
		{"concurrent owner", repository.ErrNotFound, fmt.Errorf("insert: %w", repository.ErrPlatformOwnerExists), ErrPlatformAlreadyOwned, true},
		{"slug conflict", repository.ErrNotFound, fmt.Errorf("insert: %w", repository.ErrPlatformSlugTaken), ErrPlatformSlugTaken, true},
		{"insert failure", repository.ErrNotFound, failure, failure, true},
		{"success", repository.ErrNotFound, nil, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &platformRepositoryStub{t: t}
			created := &models.Platform{ID: 2}
			calls := 0
			store.findByOwner = func(_ context.Context, id int64) (*models.Platform, error) {
				if id != 42 {
					t.Fatal("wrong owner")
				}
				return &models.Platform{ID: 1}, tc.lookupErr
			}
			if tc.create {
				store.create = func(_ context.Context, input repository.CreatePlatformInput) (*models.Platform, error) {
					calls++
					if input.OwnerUserID != 42 || input.Name != "My platform" || input.Slug != "my-platform" || input.Description == nil || *input.Description != "About" {
						t.Fatal("incorrect normalized creation input")
					}
					if tc.createErr != nil {
						return nil, tc.createErr
					}
					return created, nil
				}
			}
			service := NewPlatformService(store)
			result, err := service.Create(t.Context(), CreatePlatformInput{OwnerUserID: 42, Name: " My platform ", Slug: " MY-PLATFORM ", Description: " About "})
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.create && calls != 1 {
				t.Fatal("create was not called exactly once")
			}
			if (tc.want != nil && result != nil) || (tc.want == nil && result != created) {
				t.Fatal("unexpected creation result")
			}
		})
	}
}

func TestInvalidPlatformWorkflowsStopBeforeStorage(t *testing.T) {
	service := NewPlatformService(&platformRepositoryStub{t: t})
	for _, input := range []CreatePlatformInput{{Name: " ", Slug: "valid"}, {Name: "Valid", Slug: "../invalid"}} {
		if result, err := service.Create(t.Context(), input); result != nil || !errors.Is(err, ErrInvalidPlatform) {
			t.Fatalf("create: %v %v", result, err)
		}
	}
	blank := " "
	for _, input := range []UpdatePlatformInput{{}, {Name: &blank}} {
		if result, err := service.UpdateOwned(t.Context(), input); result != nil || !errors.Is(err, ErrInvalidPlatform) {
			t.Fatalf("update: %v %v", result, err)
		}
	}
	if result, err := service.GetPublic(t.Context(), "../invalid"); result != nil || !errors.Is(err, ErrPlatformNotFound) {
		t.Fatalf("public: %v %v", result, err)
	}
}

func TestPlatformUpdatePreservesFieldPresence(t *testing.T) {
	for _, tc := range []struct {
		name        string
		description *string
		provided    bool
		stored      *string
	}{
		{name: "omitted"},
		{name: "clear", description: stringPointer(" "), provided: true},
		{name: "normalize", description: stringPointer(" About "), provided: true, stored: stringPointer("About")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &platformRepositoryStub{t: t}
			created := &models.Platform{ID: 2}
			name := " Changed "
			visibility := false
			store.updateByOwner = func(_ context.Context, input repository.UpdatePlatformInput) (*models.Platform, error) {
				if input.OwnerUserID != 42 || input.Name == nil || *input.Name != "Changed" || input.IsPublic == nil || *input.IsPublic || input.DescriptionProvided != tc.provided {
					t.Fatal("partial update semantics changed")
				}
				if (input.Description == nil) != (tc.stored == nil) || (tc.stored != nil && *input.Description != *tc.stored) {
					t.Fatal("incorrect description persistence")
				}
				return created, nil
			}
			result, err := NewPlatformService(store).UpdateOwned(t.Context(), UpdatePlatformInput{OwnerUserID: 42, Name: &name, Description: tc.description, IsPublic: &visibility})
			if err != nil || result != created {
				t.Fatalf("got %v, %v", result, err)
			}
		})
	}
}

func stringPointer(value string) *string { return &value }

func TestPlatformReadAndUpdateErrors(t *testing.T) {
	failure := errors.New("storage failed")
	for _, tc := range []struct {
		name             string
		storageErr, want error
	}{
		{"not found", fmt.Errorf("query: %w", repository.ErrNotFound), ErrPlatformNotFound},
		{"inactive", repository.ErrPlatformInactive, ErrPlatformReadOnly},
		{"unexpected", failure, failure},
		{"success", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &platformRepositoryStub{t: t}
			platform := &models.Platform{ID: 2}
			public := &models.PublicPlatform{ID: 2}
			store.findByOwner = func(_ context.Context, id int64) (*models.Platform, error) {
				if id != 42 {
					t.Fatal("wrong owner")
				}
				if tc.storageErr != nil {
					return nil, tc.storageErr
				}
				return platform, nil
			}
			store.findPublicBySlug = func(_ context.Context, slug string) (*models.PublicPlatform, error) {
				if slug != "my-platform" {
					t.Fatal("public slug was not normalized")
				}
				if tc.storageErr != nil {
					return nil, tc.storageErr
				}
				return public, nil
			}
			store.updateByOwner = func(context.Context, repository.UpdatePlatformInput) (*models.Platform, error) {
				if tc.storageErr != nil {
					return nil, tc.storageErr
				}
				return platform, nil
			}
			service := NewPlatformService(store)
			visibility := true
			owned, err := service.GetOwned(t.Context(), 42)
			if !errors.Is(err, tc.want) || (tc.want != nil && owned != nil) || (tc.want == nil && owned != platform) {
				t.Fatalf("owned: %v %v", owned, err)
			}
			visible, err := service.GetPublic(t.Context(), " MY-PLATFORM ")
			if !errors.Is(err, tc.want) || (tc.want != nil && visible != nil) || (tc.want == nil && visible != public) {
				t.Fatalf("public: %v %v", visible, err)
			}
			updated, err := service.UpdateOwned(t.Context(), UpdatePlatformInput{OwnerUserID: 42, IsPublic: &visibility})
			if !errors.Is(err, tc.want) || (tc.want != nil && updated != nil) || (tc.want == nil && updated != platform) {
				t.Fatalf("update: %v %v", updated, err)
			}
		})
	}
}
