package services

import (
	"context"

	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

type platformRepository interface {
	FindByOwner(context.Context, int64) (*models.Platform, error)
	Create(context.Context, repository.CreatePlatformInput) (*models.Platform, error)
	UpdateByOwner(context.Context, repository.UpdatePlatformInput) (*models.Platform, error)
	FindPublicBySlug(context.Context, string) (*models.PublicPlatform, error)
}

var _ platformRepository = (*repository.PlatformRepository)(nil)

type PlatformService struct {
	platforms platformRepository
}

func NewPlatformService(platforms platformRepository) *PlatformService {
	return &PlatformService{platforms: platforms}
}
