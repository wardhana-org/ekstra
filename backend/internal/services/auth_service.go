package services

import (
	"context"
	"time"

	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

type userRepository interface {
	FindByEmail(context.Context, string) (*models.User, error)
	FindPasswordAuthProviderByUserID(context.Context, int64) (*models.UserAuthProvider, error)
	CheckCredentialAvailability(context.Context, string, string) (*repository.CredentialAvailability, error)
	CreatePasswordUserWithSession(context.Context, repository.CreatePasswordUserWithSessionInput) (*models.User, error)
}

type sessionRepository interface {
	CreateSessionWithTokens(context.Context, repository.CreateSessionWithTokensInput) (*models.AuthSession, []models.AuthToken, error)
	FindUserByAccessTokenHash(context.Context, string, time.Time) (*models.User, error)
	RotateRefreshToken(context.Context, repository.RotateRefreshTokenInput) (*repository.RotateRefreshTokenResult, error)
	RevokeSessionByRefreshTokenHash(context.Context, string, time.Time) error
}

var _ userRepository = (*repository.UserRepository)(nil)
var _ sessionRepository = (*repository.AuthRepository)(nil)

type AuthService struct {
	users    userRepository
	sessions sessionRepository
	now      func() time.Time
}

func NewAuthService(users userRepository, sessions sessionRepository) *AuthService {
	return &AuthService{
		users:    users,
		sessions: sessions,
		now:      time.Now,
	}
}
