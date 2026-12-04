package services

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

var ErrInvalidPlatform = errors.New("invalid platform details")
var platformSlugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type PlatformService struct {
	platforms *repository.PlatformRepository
}

func NewPlatformService(platforms *repository.PlatformRepository) *PlatformService {
	return &PlatformService{platforms: platforms}
}

func normalizePlatformName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) < 1 || utf8.RuneCountInString(value) > 255 {
		return "", ErrInvalidPlatform
	}
	return value, nil
}

func normalizePlatformSlug(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) > 255 || !platformSlugPattern.MatchString(value) {
		return "", ErrInvalidPlatform
	}
	return value, nil
}

func normalizePlatformDescription(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func (s *PlatformService) Create(ctx context.Context, ownerID int64, name, slug, description string) (*models.Platform, error) {
	name, err := normalizePlatformName(name)
	if err != nil {
		return nil, err
	}
	slug, err = normalizePlatformSlug(slug)
	if err != nil {
		return nil, err
	}
	if _, err := s.platforms.FindByOwner(ctx, ownerID); err == nil {
		return nil, repository.ErrPlatformOwnerExists
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	return s.platforms.Create(ctx, ownerID, name, slug, normalizePlatformDescription(description))
}

func (s *PlatformService) GetOwned(ctx context.Context, ownerID int64) (*models.Platform, error) {
	return s.platforms.FindByOwner(ctx, ownerID)
}

func (s *PlatformService) UpdateOwned(ctx context.Context, ownerID int64, input repository.UpdatePlatformInput) (*models.Platform, error) {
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
	return s.platforms.UpdateByOwner(ctx, ownerID, input, description)
}

func (s *PlatformService) GetPublic(ctx context.Context, slug string) (*models.PublicPlatform, error) {
	slug, err := normalizePlatformSlug(slug)
	if err != nil {
		return nil, repository.ErrNotFound
	}
	return s.platforms.FindPublicBySlug(ctx, slug)
}
