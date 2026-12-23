package services

import (
	"context"
	"testing"
	"time"

	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

// Callbacks supply outcomes only; unconfigured calls fail the current test.
type userRepositoryStub struct {
	t                                *testing.T
	findByEmail                      func(context.Context, string) (*models.User, error)
	findPasswordAuthProviderByUserID func(context.Context, int64) (*models.UserAuthProvider, error)
	checkCredentialAvailability      func(context.Context, string, string) (*repository.CredentialAvailability, error)
	createPasswordUserWithSession    func(context.Context, repository.CreatePasswordUserWithSessionInput) (*models.User, error)
}

var _ userRepository = (*userRepositoryStub)(nil)

func (f *userRepositoryStub) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	f.t.Helper()
	if f.findByEmail == nil {
		f.t.Fatalf("unexpected FindByEmail call")
	}
	return f.findByEmail(ctx, email)
}
func (f *userRepositoryStub) FindPasswordAuthProviderByUserID(ctx context.Context, userID int64) (*models.UserAuthProvider, error) {
	f.t.Helper()
	if f.findPasswordAuthProviderByUserID == nil {
		f.t.Fatalf("unexpected FindPasswordAuthProviderByUserID call")
	}
	return f.findPasswordAuthProviderByUserID(ctx, userID)
}
func (f *userRepositoryStub) CheckCredentialAvailability(ctx context.Context, email string, username string) (*repository.CredentialAvailability, error) {
	f.t.Helper()
	if f.checkCredentialAvailability == nil {
		f.t.Fatalf("unexpected CheckCredentialAvailability call")
	}
	return f.checkCredentialAvailability(ctx, email, username)
}
func (f *userRepositoryStub) CreatePasswordUserWithSession(ctx context.Context, input repository.CreatePasswordUserWithSessionInput) (*models.User, error) {
	f.t.Helper()
	if f.createPasswordUserWithSession == nil {
		f.t.Fatalf("unexpected CreatePasswordUserWithSession call")
	}
	return f.createPasswordUserWithSession(ctx, input)
}

type sessionRepositoryStub struct {
	t                               *testing.T
	createSessionWithTokens         func(context.Context, repository.CreateSessionWithTokensInput) (*models.AuthSession, []models.AuthToken, error)
	findUserByAccessTokenHash       func(context.Context, string, time.Time) (*models.User, error)
	rotateRefreshToken              func(context.Context, repository.RotateRefreshTokenInput) (*repository.RotateRefreshTokenResult, error)
	revokeSessionByRefreshTokenHash func(context.Context, string, time.Time) error
}

var _ sessionRepository = (*sessionRepositoryStub)(nil)

func (f *sessionRepositoryStub) CreateSessionWithTokens(ctx context.Context, input repository.CreateSessionWithTokensInput) (*models.AuthSession, []models.AuthToken, error) {
	f.t.Helper()
	if f.createSessionWithTokens == nil {
		f.t.Fatalf("unexpected CreateSessionWithTokens call")
	}
	return f.createSessionWithTokens(ctx, input)
}
func (f *sessionRepositoryStub) FindUserByAccessTokenHash(ctx context.Context, hash string, now time.Time) (*models.User, error) {
	f.t.Helper()
	if f.findUserByAccessTokenHash == nil {
		f.t.Fatalf("unexpected FindUserByAccessTokenHash call")
	}
	return f.findUserByAccessTokenHash(ctx, hash, now)
}
func (f *sessionRepositoryStub) RotateRefreshToken(ctx context.Context, input repository.RotateRefreshTokenInput) (*repository.RotateRefreshTokenResult, error) {
	f.t.Helper()
	if f.rotateRefreshToken == nil {
		f.t.Fatalf("unexpected RotateRefreshToken call")
	}
	return f.rotateRefreshToken(ctx, input)
}
func (f *sessionRepositoryStub) RevokeSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error {
	f.t.Helper()
	if f.revokeSessionByRefreshTokenHash == nil {
		f.t.Fatalf("unexpected RevokeSessionByRefreshTokenHash call")
	}
	return f.revokeSessionByRefreshTokenHash(ctx, hash, revokedAt)
}

type platformRepositoryStub struct {
	t                *testing.T
	findByOwner      func(context.Context, int64) (*models.Platform, error)
	create           func(context.Context, repository.CreatePlatformInput) (*models.Platform, error)
	updateByOwner    func(context.Context, repository.UpdatePlatformInput) (*models.Platform, error)
	findPublicBySlug func(context.Context, string) (*models.PublicPlatform, error)
}

var _ platformRepository = (*platformRepositoryStub)(nil)

func (f *platformRepositoryStub) FindByOwner(ctx context.Context, ownerID int64) (*models.Platform, error) {
	f.t.Helper()
	if f.findByOwner == nil {
		f.t.Fatalf("unexpected FindByOwner call")
	}
	return f.findByOwner(ctx, ownerID)
}
func (f *platformRepositoryStub) Create(ctx context.Context, input repository.CreatePlatformInput) (*models.Platform, error) {
	f.t.Helper()
	if f.create == nil {
		f.t.Fatalf("unexpected Create call")
	}
	return f.create(ctx, input)
}
func (f *platformRepositoryStub) UpdateByOwner(ctx context.Context, input repository.UpdatePlatformInput) (*models.Platform, error) {
	f.t.Helper()
	if f.updateByOwner == nil {
		f.t.Fatalf("unexpected UpdateByOwner call")
	}
	return f.updateByOwner(ctx, input)
}
func (f *platformRepositoryStub) FindPublicBySlug(ctx context.Context, slug string) (*models.PublicPlatform, error) {
	f.t.Helper()
	if f.findPublicBySlug == nil {
		f.t.Fatalf("unexpected FindPublicBySlug call")
	}
	return f.findPublicBySlug(ctx, slug)
}
