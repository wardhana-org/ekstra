package handlers

import (
	"encoding/json"
	"time"

	"github.com/wardhana-org/ekstra/backend/internal/models"
)

type CreatePlatformRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

type UpdatePlatformRequest struct {
	Name        json.RawMessage `json:"name"`
	Description json.RawMessage `json:"description"`
	IsPublic    json.RawMessage `json:"is_public"`
}

type PlatformResponse struct {
	Platform PlatformDetailsResponse `json:"platform"`
}

type PlatformDetailsResponse struct {
	ID          int64     `json:"id"`
	OwnerUserID int64     `json:"owner_user_id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	IsPublic    bool      `json:"is_public"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PublicPlatformResponse struct {
	Platform PublicPlatformDetailsResponse `json:"platform"`
}

type PublicPlatformDetailsResponse struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
}

func toPlatformResponse(platform *models.Platform) PlatformResponse {
	return PlatformResponse{Platform: PlatformDetailsResponse{
		ID:          platform.ID,
		OwnerUserID: platform.OwnerUserID,
		Name:        platform.Name,
		Slug:        platform.Slug,
		Description: platform.Description,
		IsPublic:    platform.IsPublic,
		Status:      platform.Status,
		CreatedAt:   platform.CreatedAt,
		UpdatedAt:   platform.UpdatedAt,
	}}
}

func toPublicPlatformResponse(platform *models.PublicPlatform) PublicPlatformResponse {
	return PublicPlatformResponse{Platform: PublicPlatformDetailsResponse{
		ID:          platform.ID,
		Name:        platform.Name,
		Slug:        platform.Slug,
		Description: platform.Description,
	}}
}
