package services

import (
	"context"
	"errors"

	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

func (s *PlatformService) Create(ctx context.Context, input CreatePlatformInput) (*models.Platform, error) {
	name, err := normalizePlatformName(input.Name)
	if err != nil {
		return nil, err
	}
	slug, err := normalizePlatformSlug(input.Slug)
	if err != nil {
		return nil, err
	}
	if _, err := s.platforms.FindByOwner(ctx, input.OwnerUserID); err == nil {
		return nil, ErrPlatformAlreadyOwned
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, mapPlatformRepositoryError(err)
	}

	platform, err := s.platforms.Create(ctx, repository.CreatePlatformInput{
		OwnerUserID: input.OwnerUserID,
		Name:        name,
		Slug:        slug,
		Description: normalizePlatformDescription(input.Description),
	})
	return platform, mapPlatformRepositoryError(err)
}

func (s *PlatformService) GetOwned(ctx context.Context, ownerID int64) (*models.Platform, error) {
	platform, err := s.platforms.FindByOwner(ctx, ownerID)
	return platform, mapPlatformRepositoryError(err)
}

func (s *PlatformService) UpdateOwned(ctx context.Context, input UpdatePlatformInput) (*models.Platform, error) {
	if input.Name == nil && input.Description == nil && input.IsPublic == nil {
		return nil, ErrInvalidPlatform
	}
	if input.Name != nil {
		name, err := normalizePlatformName(*input.Name)
		if err != nil {
			return nil, err
		}
		input.Name = &name
	}
	var description *string
	if input.Description != nil {
		description = normalizePlatformDescription(*input.Description)
	}

	platform, err := s.platforms.UpdateByOwner(ctx, repository.UpdatePlatformInput{
		OwnerUserID:         input.OwnerUserID,
		Name:                input.Name,
		Description:         description,
		DescriptionProvided: input.Description != nil,
		IsPublic:            input.IsPublic,
	})
	return platform, mapPlatformRepositoryError(err)
}

func (s *PlatformService) GetPublic(ctx context.Context, slug string) (*models.PublicPlatform, error) {
	slug, err := normalizePlatformSlug(slug)
	if err != nil {
		return nil, ErrPlatformNotFound
	}
	platform, err := s.platforms.FindPublicBySlug(ctx, slug)
	return platform, mapPlatformRepositoryError(err)
}

func mapPlatformRepositoryError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrPlatformNotFound
	case errors.Is(err, repository.ErrPlatformOwnerExists):
		return ErrPlatformAlreadyOwned
	case errors.Is(err, repository.ErrPlatformSlugTaken):
		return ErrPlatformSlugTaken
	case errors.Is(err, repository.ErrPlatformInactive):
		return ErrPlatformReadOnly
	default:
		return err
	}
}
