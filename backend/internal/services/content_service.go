package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

var (
	ErrInvalidContent   = errors.New("invalid draft details")
	ErrContentNotFound  = errors.New("draft not found")
	ErrContentForbidden = errors.New("draft access denied")
	ErrContentConflict  = errors.New("draft state or version conflict")
	ErrDraftKeyConflict = errors.New("draft creation key conflicts with request")
	ErrContentPending   = errors.New("draft operation could not be confirmed; retry")
	ErrDraftLimit       = errors.New("platform draft limit reached")
)

type contentRepository interface {
	CreateVideoDraft(context.Context, repository.CreateVideoDraftInput) (*models.ContentDraft, bool, error)
	ListVideoDrafts(context.Context, int64, int64, int64) (*models.ContentDraftPage, error)
	GetVideoDraft(context.Context, int64, int64) (*models.ContentDraft, error)
	UpdateVideoDraft(context.Context, repository.UpdateVideoDraftInput) (*models.ContentDraft, error)
	DeleteVideoDraft(context.Context, int64, int64, int64) error
}

var _ contentRepository = (*repository.ContentRepository)(nil)

type ContentService struct{ contents contentRepository }

func NewContentService(contents contentRepository) *ContentService {
	return &ContentService{contents: contents}
}

type CreateVideoDraftInput struct {
	UserID, PlatformID       int64
	ContentType, CreationKey string
}

type UpdateVideoDraftInput struct {
	UserID, ContentID, ExpectedVersion int64
	Title, Summary                     *string
	SummaryProvided                    bool
}

var creationKeyPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (s *ContentService) Create(ctx context.Context, input CreateVideoDraftInput) (*models.ContentDraft, bool, error) {
	if input.UserID <= 0 || input.PlatformID <= 0 || input.ContentType != "VIDEO" || !creationKeyPattern.MatchString(input.CreationKey) {
		return nil, false, ErrInvalidContent
	}
	// The operation/table supplies the operation scope. Future creation inputs must
	// join this canonical representation before they are accepted by the API.
	digest := sha256.Sum256([]byte("create-video-draft:v1:VIDEO"))
	content, created, err := s.contents.CreateVideoDraft(ctx, repository.CreateVideoDraftInput{
		UserID: input.UserID, PlatformID: input.PlatformID, CreationKey: strings.ToLower(input.CreationKey), RequestHash: hex.EncodeToString(digest[:]),
	})
	return content, created, mapContentError(err)
}

func (s *ContentService) List(ctx context.Context, userID, platformID, beforeID int64) (*models.ContentDraftPage, error) {
	if userID <= 0 || platformID <= 0 || beforeID < 0 {
		return nil, ErrInvalidContent
	}
	page, err := s.contents.ListVideoDrafts(ctx, userID, platformID, beforeID)
	return page, mapContentError(err)
}

func (s *ContentService) Get(ctx context.Context, userID, contentID int64) (*models.ContentDraft, error) {
	if userID <= 0 || contentID <= 0 {
		return nil, ErrInvalidContent
	}
	content, err := s.contents.GetVideoDraft(ctx, userID, contentID)
	return content, mapContentError(err)
}

func (s *ContentService) Update(ctx context.Context, input UpdateVideoDraftInput) (*models.ContentDraft, error) {
	if input.UserID <= 0 || input.ContentID <= 0 || input.ExpectedVersion <= 0 || input.Title == nil && !input.SummaryProvided {
		return nil, ErrInvalidContent
	}
	if input.Title != nil {
		value := strings.TrimSpace(*input.Title)
		if !utf8.ValidString(value) || strings.ContainsRune(value, 0) || utf8.RuneCountInString(value) < 1 || utf8.RuneCountInString(value) > 255 {
			return nil, ErrInvalidContent
		}
		input.Title = &value
	}
	if input.SummaryProvided && input.Summary != nil {
		value := strings.TrimSpace(*input.Summary)
		if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
			return nil, ErrInvalidContent
		}
		input.Summary = &value
		if value == "" {
			input.Summary = nil
		}
	}
	content, err := s.contents.UpdateVideoDraft(ctx, repository.UpdateVideoDraftInput{
		UserID: input.UserID, ContentID: input.ContentID, ExpectedVersion: input.ExpectedVersion,
		Title: input.Title, Summary: input.Summary, SummaryProvided: input.SummaryProvided,
	})
	return content, mapContentError(err)
}

func mapContentError(err error) error {
	switch {
	case errors.Is(err, repository.ErrDraftLimit):
		return ErrDraftLimit
	case errors.Is(err, repository.ErrContentPending):
		return errors.Join(ErrContentPending, err)
	case errors.Is(err, repository.ErrNotFound):
		return ErrContentNotFound
	case errors.Is(err, repository.ErrContentForbidden):
		return ErrContentForbidden
	case errors.Is(err, repository.ErrPlatformInactive):
		return ErrPlatformReadOnly
	case errors.Is(err, repository.ErrContentConflict):
		return ErrContentConflict
	case errors.Is(err, repository.ErrCreationConflict):
		return ErrDraftKeyConflict
	default:
		return err
	}
}

func (s *ContentService) Delete(ctx context.Context, userID, contentID, version int64) error {
	if userID <= 0 || contentID <= 0 || version <= 0 {
		return ErrInvalidContent
	}
	return mapContentError(s.contents.DeleteVideoDraft(ctx, userID, contentID, version))
}
