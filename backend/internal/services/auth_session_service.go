package services

import (
	"context"
	"strings"
	"time"

	"github.com/wardhana-org/ekstra/backend/internal/auth"
	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

func (s *AuthService) createUserSession(ctx context.Context, input userSessionInput) (*AuthSessionResult, error) {
	prepared, err := s.prepareUserSession(input)
	if err != nil {
		return nil, err
	}
	prepared.persistence.Session.UserID = input.User.ID
	if _, _, err := s.sessions.CreateSessionWithTokens(ctx, prepared.persistence); err != nil {
		return nil, err
	}
	return prepared.result(input.User), nil
}

type preparedUserSession struct {
	persistence repository.CreateSessionWithTokensInput
	authResult  AuthSessionResult
}

// prepareUserSession generates secrets before either workflow opens a transaction.
func (s *AuthService) prepareUserSession(input userSessionInput) (*preparedUserSession, error) {
	accessToken, err := auth.GenerateRawToken()
	if err != nil {
		return nil, err
	}

	refreshToken, err := auth.GenerateRawToken()
	if err != nil {
		return nil, err
	}

	now := s.now().UTC()
	absoluteSessionExpiresAt := now.Add(absoluteSessionTTL)
	accessTokenExpiresAt := minTime(now.Add(accessTokenTTL), absoluteSessionExpiresAt)
	refreshTokenExpiresAt := minTime(now.Add(refreshTokenTTL), absoluteSessionExpiresAt)
	clientType := strings.TrimSpace(input.ClientType)
	if clientType == "" {
		clientType = defaultClientType
	}

	persistence := repository.CreateSessionWithTokensInput{
		Session: repository.CreateSessionInput{
			ClientType:        clientType,
			DeviceName:        input.DeviceName,
			UserAgent:         input.UserAgent,
			IPAddress:         input.IPAddress,
			ExpiresAt:         refreshTokenExpiresAt,
			AbsoluteExpiresAt: absoluteSessionExpiresAt,
		},
		Tokens: []repository.CreateTokenInput{
			{
				TokenHash: auth.HashToken(accessToken),
				TokenType: tokenTypeAccess,
				ExpiresAt: accessTokenExpiresAt,
			},
			{
				TokenHash:  auth.HashToken(refreshToken),
				TokenType:  tokenTypeRefresh,
				ExpiresAt:  refreshTokenExpiresAt,
				Generation: intPointer(1),
			},
		},
	}

	return &preparedUserSession{
		persistence: persistence,
		authResult: AuthSessionResult{
			AccessToken:           accessToken,
			RefreshToken:          refreshToken,
			AccessTokenExpiresAt:  accessTokenExpiresAt,
			RefreshTokenExpiresAt: refreshTokenExpiresAt,
		},
	}, nil
}

func (prepared *preparedUserSession) result(user *models.User) *AuthSessionResult {
	result := prepared.authResult
	result.User = user
	return &result
}

func intPointer(value int) *int {
	return &value
}

func minTime(a time.Time, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}

	return b
}
