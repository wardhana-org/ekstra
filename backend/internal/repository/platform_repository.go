package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wardhana-org/ekstra/backend/internal/models"
)

var (
	ErrPlatformOwnerExists = errors.New("user already owns a platform")
	ErrPlatformSlugTaken   = errors.New("platform slug already in use")
	ErrPlatformInactive    = errors.New("platform is read-only")
)

type PlatformRepository struct{ db *pgxpool.Pool }

func NewPlatformRepository(db *pgxpool.Pool) *PlatformRepository { return &PlatformRepository{db: db} }

const platformColumns = "id, owner_user_id, name, slug, description, is_public, status, created_at, updated_at"

func scanPlatform(row pgx.Row) (*models.Platform, error) {
	var p models.Platform
	err := row.Scan(&p.ID, &p.OwnerUserID, &p.Name, &p.Slug, &p.Description, &p.IsPublic, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PlatformRepository) FindByOwner(ctx context.Context, ownerID int64) (*models.Platform, error) {
	return scanPlatform(r.db.QueryRow(ctx, "SELECT "+platformColumns+" FROM platforms WHERE owner_user_id=$1", ownerID))
}

func (r *PlatformRepository) Create(ctx context.Context, ownerID int64, name, slug string, description *string) (*models.Platform, error) {
	p, err := scanPlatform(r.db.QueryRow(ctx, `INSERT INTO platforms (owner_user_id, name, slug, description, is_public, status)
		VALUES ($1, $2, $3, $4, false, 'active') RETURNING `+platformColumns, ownerID, name, slug, description))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "uq_platforms_owner_user_id":
			return nil, ErrPlatformOwnerExists
		case "platforms_slug_key":
			return nil, ErrPlatformSlugTaken
		}
	}
	return p, err
}

type UpdatePlatformInput struct {
	Name        *string
	Description *string
	IsPublic    *bool
}

func (r *PlatformRepository) UpdateByOwner(ctx context.Context, ownerID int64, input UpdatePlatformInput, description *string) (*models.Platform, error) {
	p, err := scanPlatform(r.db.QueryRow(ctx, `UPDATE platforms SET
		name=COALESCE($2::text, name),
		description=CASE WHEN $3::boolean THEN $4::text ELSE description END,
		is_public=COALESCE($5::boolean, is_public), updated_at=now()
		WHERE owner_user_id=$1 AND status='active' RETURNING `+platformColumns,
		ownerID, input.Name, input.Description != nil, description, input.IsPublic))
	if errors.Is(err, ErrNotFound) {
		if _, lookupErr := r.FindByOwner(ctx, ownerID); lookupErr != nil {
			return nil, lookupErr
		}
		return nil, ErrPlatformInactive
	}
	return p, err
}

func (r *PlatformRepository) FindPublicBySlug(ctx context.Context, slug string) (*models.PublicPlatform, error) {
	var p models.PublicPlatform
	err := r.db.QueryRow(ctx, `SELECT id, name, slug, description FROM platforms
		WHERE slug=$1 AND is_public=true AND status='active'`, slug).Scan(&p.ID, &p.Name, &p.Slug, &p.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}
