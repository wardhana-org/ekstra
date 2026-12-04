package services

import "github.com/wardhana-org/ekstra/backend/internal/repository"

type PlatformService struct {
	platforms *repository.PlatformRepository
}

func NewPlatformService(platforms *repository.PlatformRepository) *PlatformService {
	return &PlatformService{platforms: platforms}
}
