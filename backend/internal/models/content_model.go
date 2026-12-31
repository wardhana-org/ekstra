package models

import "time"

// ContentDraft is post metadata, not an uploaded file or a storage reservation.
type ContentDraft struct {
	ID          int64     `json:"id"`
	PlatformID  int64     `json:"platformId"`
	ContentType string    `json:"contentType"`
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	Summary     *string   `json:"summary"`
	Status      string    `json:"status"`
	Version     int64     `json:"version"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type ContentDraftPage struct {
	DraftCount int64          `json:"draftCount"`
	DraftLimit int            `json:"draftLimit"`
	Contents   []ContentDraft `json:"contents"`
	NextCursor *int64         `json:"nextCursor"`
}
