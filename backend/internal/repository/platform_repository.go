package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wardhana-org/ekstra/backend/internal/models"
)

type PlatformRepository struct {
	db *pgxpool.Pool
}

func NewPlatformRepository(db *pgxpool.Pool) *PlatformRepository {
	return &PlatformRepository{db: db}
}

const platformColumns = "id, owner_user_id, name, slug, description, is_public, status, created_at, updated_at"

func scanPlatform(row pgx.Row) (*models.Platform, error) {
	var platform models.Platform
	err := row.Scan(
		&platform.ID,
		&platform.OwnerUserID,
		&platform.Name,
		&platform.Slug,
		&platform.Description,
		&platform.IsPublic,
		&platform.Status,
		&platform.CreatedAt,
		&platform.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &platform, nil
}

func (r *PlatformRepository) FindByOwner(ctx context.Context, ownerID int64) (*models.Platform, error) {
	return scanPlatform(r.db.QueryRow(ctx, "SELECT "+platformColumns+" FROM platforms WHERE owner_user_id=$1", ownerID))
}

type CreatePlatformInput struct {
	OwnerUserID int64
	Name        string
	Slug        string
	Description *string
}

func (r *PlatformRepository) Create(ctx context.Context, input CreatePlatformInput) (*models.Platform, error) {
	const query = `
		INSERT INTO platforms (owner_user_id, name, slug, description, is_public, status)
		VALUES ($1, $2, $3, $4, false, 'active') RETURNING ` + platformColumns

	platform, err := scanPlatform(r.db.QueryRow(
		ctx, query, input.OwnerUserID, input.Name, input.Slug, input.Description,
	))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "uq_platforms_owner_user_id":
			return nil, ErrPlatformOwnerExists
		case "platforms_slug_key":
			return nil, ErrPlatformSlugTaken
		}
	}
	return platform, err
}

type UpdatePlatformInput struct {
	OwnerUserID         int64
	Name                *string
	Description         *string
	DescriptionProvided bool
	IsPublic            *bool
}

func (r *PlatformRepository) UpdateByOwner(ctx context.Context, input UpdatePlatformInput) (*models.Platform, error) {
	const query = `UPDATE platforms SET
		name=COALESCE($2::text, name),
		description=CASE WHEN $3::boolean THEN $4::text ELSE description END,
		is_public=COALESCE($5::boolean, is_public), updated_at=now()
		WHERE owner_user_id=$1 AND status='active' RETURNING ` + platformColumns

	platform, err := scanPlatform(r.db.QueryRow(
		ctx, query, input.OwnerUserID, input.Name, input.DescriptionProvided, input.Description, input.IsPublic,
	))
	if errors.Is(err, ErrNotFound) {
		if _, lookupErr := r.FindByOwner(ctx, input.OwnerUserID); lookupErr != nil {
			return nil, lookupErr
		}
		return nil, ErrPlatformInactive
	}
	return platform, err
}

func (r *PlatformRepository) FindPublicBySlug(ctx context.Context, slug string) (*models.PublicPlatform, error) {
	const query = `
		SELECT id, name, slug, description FROM platforms
		WHERE slug=$1 AND is_public=true AND status='active'
	`
	var platform models.PublicPlatform
	err := r.db.QueryRow(ctx, query, slug).Scan(
		&platform.ID, &platform.Name, &platform.Slug, &platform.Description,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &platform, nil
}
