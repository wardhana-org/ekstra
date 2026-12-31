package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wardhana-org/ekstra/backend/internal/models"
)

var (
	ErrContentForbidden = errors.New("content access denied")
	ErrContentConflict  = errors.New("content state or version conflict")
	ErrCreationConflict = errors.New("draft creation key conflicts with request")
	ErrContentPending   = errors.New("content write outcome unconfirmed")
	ErrDraftLimit       = errors.New("platform draft limit reached")
)

type ContentRepository struct {
	db         *pgxpool.Pool
	draftLimit int
}

func NewContentRepository(db *pgxpool.Pool, draftLimit int) *ContentRepository {
	return &ContentRepository{db: db, draftLimit: draftLimit}
}

type CreateVideoDraftInput struct {
	UserID, PlatformID       int64
	CreationKey, RequestHash string
}

type UpdateVideoDraftInput struct {
	UserID, ContentID, ExpectedVersion int64
	Title                              *string
	Summary                            *string
	SummaryProvided                    bool
}

const contentColumns = "id, platform_id, content_type, title, slug, summary, status, version, created_at, updated_at"

func scanContent(row pgx.Row) (*models.ContentDraft, error) {
	var c models.ContentDraft
	err := row.Scan(&c.ID, &c.PlatformID, &c.ContentType, &c.Title, &c.Slug, &c.Summary, &c.Status, &c.Version, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &c, err
}

// Share the permission row until transaction end so status/owner changes cannot
// invalidate a successful write halfway through. Updates lock content first.
func authorizeContentPlatform(ctx context.Context, tx pgx.Tx, userID, platformID int64, write bool) error {
	var owner int64
	var status string
	err := tx.QueryRow(ctx, "SELECT owner_user_id, status FROM platforms WHERE id=$1 FOR SHARE", platformID).Scan(&owner, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if owner != userID {
		return ErrContentForbidden
	}
	if write && status != "active" {
		return ErrPlatformInactive
	}
	return nil
}

func (r *ContentRepository) CreateVideoDraft(ctx context.Context, input CreateVideoDraftInput) (*models.ContentDraft, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback(ctx)
	// Serialize all new draft admission for this platform. Existing replays do
	// not consume capacity; the count runs after this lock and inside the same tx.
	if _, err := tx.Exec(ctx, "SELECT id FROM platforms WHERE id=$1 FOR UPDATE", input.PlatformID); err != nil {
		return nil, false, err
	}
	if err := authorizeContentPlatform(ctx, tx, input.UserID, input.PlatformID, true); err != nil {
		return nil, false, err
	}
	var id int64
	if err := tx.QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('contents', 'id'))").Scan(&id); err != nil {
		return nil, false, err
	}
	result, err := tx.Exec(ctx, `INSERT INTO content_draft_creation_requests
		(platform_id, creation_key, request_hash, original_content_id) VALUES ($1,$2::uuid,$3,$4)
		ON CONFLICT (platform_id, creation_key) DO NOTHING`, input.PlatformID, input.CreationKey, input.RequestHash, id)
	if err != nil {
		return nil, false, err
	}
	created := result.RowsAffected() == 1
	var content *models.ContentDraft
	if created {
		var count int64
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM contents WHERE platform_id=$1 AND status='DRAFT'", input.PlatformID).Scan(&count); err != nil {
			return nil, false, err
		}
		if count >= int64(r.draftLimit) {
			return nil, false, ErrDraftLimit
		}
		for attempt := 0; attempt < 5; attempt++ {
			slug := fmt.Sprintf("video-%d", id)
			if attempt > 0 {
				var suffix [8]byte
				if _, err := rand.Read(suffix[:]); err != nil {
					return nil, false, err
				}
				slug += "-" + hex.EncodeToString(suffix[:])
			}
			content, err = scanContent(tx.QueryRow(ctx, `INSERT INTO contents
				(id, platform_id, created_by_user_id, updated_by_user_id, content_type, title, slug, status)
				VALUES ($1,$2,$3,$3,'VIDEO','Untitled video',$4,'DRAFT')
				ON CONFLICT (platform_id, slug) DO NOTHING RETURNING `+contentColumns, id, input.PlatformID, input.UserID, slug))
			if !errors.Is(err, ErrNotFound) {
				break
			}
		}
		if errors.Is(err, ErrNotFound) {
			return nil, false, errors.New("draft slug allocation exhausted")
		}
	} else {
		content, err = readDraftCreation(ctx, tx, input)
	}
	if err != nil {
		return nil, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		if errors.Is(err, pgx.ErrTxCommitRollback) {
			return nil, false, err
		}
		// A fresh primary transaction resolves only; it never creates a replacement.
		resolveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		resolved, resolveErr := r.resolveCreation(resolveCtx, input)
		if resolveErr != nil {
			return nil, false, errors.Join(ErrContentPending, err, resolveErr)
		}
		// Another same-key request may have won after our transaction rolled back.
		// Only our allocated identity can confirm this request as the creator.
		return resolved, created && resolved.ID == id, nil
	}
	return content, created, nil
}

func readDraftCreation(ctx context.Context, tx pgx.Tx, input CreateVideoDraftInput) (*models.ContentDraft, error) {
	var hash string
	var id int64
	err := tx.QueryRow(ctx, `SELECT request_hash, original_content_id FROM content_draft_creation_requests
		WHERE platform_id=$1 AND creation_key=$2::uuid FOR UPDATE`, input.PlatformID, input.CreationKey).Scan(&hash, &id)
	if err != nil {
		return nil, err
	}
	if hash != input.RequestHash {
		return nil, ErrCreationConflict
	}
	return scanContent(tx.QueryRow(ctx, "SELECT "+contentColumns+" FROM contents WHERE id=$1 AND platform_id=$2", id, input.PlatformID))
}

func (r *ContentRepository) resolveCreation(ctx context.Context, input CreateVideoDraftInput) (*models.ContentDraft, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if err := authorizeContentPlatform(ctx, tx, input.UserID, input.PlatformID, true); err != nil {
		return nil, err
	}
	return readDraftCreation(ctx, tx, input)
}

func (r *ContentRepository) ListVideoDrafts(ctx context.Context, userID, platformID, beforeID int64) (*models.ContentDraftPage, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if err := authorizeContentPlatform(ctx, tx, userID, platformID, false); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, "SELECT "+contentColumns+` FROM contents WHERE platform_id=$1
		AND content_type='VIDEO' AND status='DRAFT' AND ($2::bigint=0 OR id<$2) ORDER BY id DESC LIMIT 21`, platformID, beforeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	page := &models.ContentDraftPage{Contents: []models.ContentDraft{}, DraftLimit: r.draftLimit}
	for rows.Next() {
		content, err := scanContent(rows)
		if err != nil {
			return nil, err
		}
		page.Contents = append(page.Contents, *content)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(page.Contents) > 20 {
		page.Contents = page.Contents[:20]
		lastID := page.Contents[19].ID
		page.NextCursor = &lastID
	}
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM contents WHERE platform_id=$1 AND status='DRAFT'", platformID).Scan(&page.DraftCount); err != nil {
		return nil, err
	}
	return page, nil
}

func (r *ContentRepository) GetVideoDraft(ctx context.Context, userID, contentID int64) (*models.ContentDraft, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	content, err := scanContent(tx.QueryRow(ctx, "SELECT "+contentColumns+" FROM contents WHERE id=$1 AND content_type='VIDEO'", contentID))
	if err != nil {
		return nil, err
	}
	if err := authorizeContentPlatform(ctx, tx, userID, content.PlatformID, false); err != nil {
		return nil, err
	}
	return content, nil
}

func summariesEqual(a, b *string) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

func (r *ContentRepository) UpdateVideoDraft(ctx context.Context, input UpdateVideoDraftInput) (*models.ContentDraft, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	content, err := scanContent(tx.QueryRow(ctx, "SELECT "+contentColumns+" FROM contents WHERE id=$1 FOR UPDATE", input.ContentID))
	if err != nil {
		return nil, err
	}
	if err := authorizeContentPlatform(ctx, tx, input.UserID, content.PlatformID, true); err != nil {
		return nil, err
	}
	if content.ContentType != "VIDEO" || content.Status != "DRAFT" || content.Version != input.ExpectedVersion {
		return nil, ErrContentConflict
	}
	title, summary := content.Title, content.Summary
	if input.Title != nil {
		title = *input.Title
	}
	if input.SummaryProvided {
		summary = input.Summary
	}
	if title == content.Title && summariesEqual(summary, content.Summary) {
		return content, nil
	}
	content, err = scanContent(tx.QueryRow(ctx, `UPDATE contents SET title=$2, summary=$3,
		version=version+1, updated_by_user_id=$4, updated_at=now() WHERE id=$1 RETURNING `+contentColumns,
		input.ContentID, title, summary, input.UserID))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		if errors.Is(err, pgx.ErrTxCommitRollback) {
			return nil, err
		}
		resolveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		resolved, resolveErr := r.resolveUpdate(resolveCtx, input, content)
		if resolveErr != nil {
			return nil, errors.Join(ErrContentPending, err, resolveErr)
		}
		return resolved, nil
	}
	return content, nil
}

func (r *ContentRepository) resolveUpdate(ctx context.Context, input UpdateVideoDraftInput, expected *models.ContentDraft) (*models.ContentDraft, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	current, err := scanContent(tx.QueryRow(ctx, "SELECT "+contentColumns+" FROM contents WHERE id=$1 FOR UPDATE", input.ContentID))
	if err != nil {
		return nil, err
	}
	if err := authorizeContentPlatform(ctx, tx, input.UserID, current.PlatformID, false); err != nil {
		return nil, err
	}
	if current.Version != expected.Version || current.Title != expected.Title || !summariesEqual(current.Summary, expected.Summary) || current.Status != expected.Status || current.ContentType != expected.ContentType || current.PlatformID != expected.PlatformID {
		return nil, ErrContentConflict
	}
	return current, nil
}
