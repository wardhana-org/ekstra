package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *ContentRepository) DeleteVideoDraft(ctx context.Context, userID, contentID, version int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	content, err := scanContent(tx.QueryRow(ctx, "SELECT "+contentColumns+" FROM contents WHERE id=$1 FOR UPDATE", contentID))
	if errors.Is(err, ErrNotFound) {
		return readDraftDeletion(ctx, tx, userID, contentID, version)
	}
	if err != nil {
		return err
	}
	if err := authorizeContentPlatform(ctx, tx, userID, content.PlatformID, true); err != nil {
		return err
	}
	if content.ContentType != "VIDEO" || content.Status != "DRAFT" || content.Version != version {
		return ErrContentConflict
	}
	if _, err := tx.Exec(ctx, `INSERT INTO content_draft_deletions(content_id,platform_id,deleted_version) VALUES ($1,$2,$3)`, contentID, content.PlatformID, version); err != nil {
		return err
	}
	// Foreign-key cascades remove post associations, not the referenced media.
	// No storage, upload, job or quota operation belongs in this transaction.
	if _, err := tx.Exec(ctx, "DELETE FROM contents WHERE id=$1", contentID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		if errors.Is(err, pgx.ErrTxCommitRollback) {
			return err
		}
		resolveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		if resolveErr := r.resolveDeletion(resolveCtx, userID, contentID, version); resolveErr != nil {
			return errors.Join(ErrContentPending, err, resolveErr)
		}
	}
	return nil
}

func readDraftDeletion(ctx context.Context, tx pgx.Tx, userID, contentID, version int64) error {
	var platformID, deletedVersion int64
	err := tx.QueryRow(ctx, "SELECT platform_id,deleted_version FROM content_draft_deletions WHERE content_id=$1", contentID).Scan(&platformID, &deletedVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := authorizeContentPlatform(ctx, tx, userID, platformID, true); err != nil {
		return err
	}
	if deletedVersion != version {
		return ErrContentConflict
	}
	return nil
}

func (r *ContentRepository) resolveDeletion(ctx context.Context, userID, contentID, version int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	return readDraftDeletion(ctx, tx, userID, contentID, version)
}
