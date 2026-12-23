package services

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/wardhana-org/ekstra/backend/internal/auth"
	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

func TestEmptyTokenWorkflowsDoNotCallStorage(t *testing.T) {
	service := NewAuthService(&userRepositoryStub{t: t}, &sessionRepositoryStub{t: t})
	if result, err := service.AuthenticateAccessToken(t.Context(), " \t"); result != nil || !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("access: %v %v", result, err)
	}
	if result, err := service.Refresh(t.Context(), RefreshInput{RefreshToken: " \t"}); result != nil || !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("refresh: %v %v", result, err)
	}
	if err := service.Logout(t.Context(), " \t"); err != nil {
		t.Fatal(err)
	}
}

func TestAccessAndLogoutWorkflows(t *testing.T) {
	failure := errors.New("storage failed")
	for _, tc := range []struct {
		name                             string
		storageErr, accessErr, logoutErr error
	}{
		{"success", nil, nil, nil},
		{"missing", fmt.Errorf("lookup: %w", repository.ErrNotFound), ErrUnauthenticated, nil},
		{"unexpected", failure, failure, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sessions := &sessionRepositoryStub{t: t}
			user := &models.User{ID: 42}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			check := func(got context.Context, hash string, now time.Time) {
				t.Helper()
				if got != ctx || hash != auth.HashToken("token") || !now.Equal(workflowClock()) || now.Location() != time.UTC {
					t.Fatal("token, context or timestamp not forwarded correctly")
				}
			}
			sessions.findUserByAccessTokenHash = func(ctx context.Context, hash string, now time.Time) (*models.User, error) {
				check(ctx, hash, now)
				if tc.storageErr != nil {
					return nil, tc.storageErr
				}
				return user, nil
			}
			sessions.revokeSessionByRefreshTokenHash = func(ctx context.Context, hash string, now time.Time) error {
				check(ctx, hash, now)
				return tc.storageErr
			}
			service := NewAuthService(&userRepositoryStub{t: t}, sessions)
			service.now = workflowClock
			result, err := service.AuthenticateAccessToken(ctx, " token ")
			if !errors.Is(err, tc.accessErr) {
				t.Fatalf("access error %v, want %v", err, tc.accessErr)
			}
			if (tc.accessErr != nil && result != nil) || (tc.accessErr == nil && result != user) {
				t.Fatal("unexpected access result")
			}
			if err := service.Logout(ctx, " token "); !errors.Is(err, tc.logoutErr) {
				t.Fatalf("logout error %v, want %v", err, tc.logoutErr)
			}
		})
	}
}

func TestRefreshWorkflow(t *testing.T) {
	failure := errors.New("storage failed")
	for _, tc := range []struct {
		name             string
		storageErr, want error
	}{
		{"race", fmt.Errorf("rotation: %w", repository.ErrRefreshTokenRace), ErrRefreshTokenRace},
		{"reuse", fmt.Errorf("rotation: %w", repository.ErrRefreshTokenReused), ErrUnauthenticated},
		{"missing", fmt.Errorf("rotation: %w", repository.ErrNotFound), ErrUnauthenticated},
		{"unexpected", failure, failure},
		{"success", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sessions := &sessionRepositoryStub{t: t}
			var captured repository.RotateRefreshTokenInput
			calls := 0
			now := workflowClock().UTC()
			accessExpiry, refreshExpiry := now.Add(time.Minute), now.Add(time.Hour)
			sessions.rotateRefreshToken = func(_ context.Context, input repository.RotateRefreshTokenInput) (*repository.RotateRefreshTokenResult, error) {
				calls++
				captured = input
				return &repository.RotateRefreshTokenResult{AccessTokenExpiresAt: accessExpiry, RefreshTokenExpiresAt: refreshExpiry}, tc.storageErr
			}
			service := NewAuthService(&userRepositoryStub{t: t}, sessions)
			service.now = workflowClock
			agent, ip := "agent", "127.0.0.1"
			result, err := service.Refresh(t.Context(), RefreshInput{RefreshToken: " old-token ", UserAgent: &agent, IPAddress: &ip})
			if !errors.Is(err, tc.want) || calls != 1 {
				t.Fatalf("got %v, calls %d; want %v, 1", err, calls, tc.want)
			}
			if captured.RefreshTokenHash != auth.HashToken("old-token") || !captured.RotatedAt.Equal(now) || captured.RotatedAt.Location() != time.UTC || captured.ReuseGracePeriod != refreshReuseGracePeriod || captured.UserAgent != &agent || captured.IPAddress != &ip {
				t.Fatal("incorrect refresh request")
			}
			if !captured.AccessTokenExpiresAt.Equal(now.Add(accessTokenTTL)) || !captured.RefreshTokenExpiresAt.Equal(now.Add(refreshTokenTTL)) {
				t.Fatal("incorrect proposed expirations")
			}
			if tc.want != nil {
				if result != nil {
					t.Fatal("failed rotation returned tokens")
				}
				return
			}
			if result.AccessToken == "" || result.RefreshToken == "" || result.AccessToken == result.RefreshToken || captured.NewAccessTokenHash != auth.HashToken(result.AccessToken) || captured.NewRefreshTokenHash != auth.HashToken(result.RefreshToken) {
				t.Fatal("rotated tokens do not match persisted hashes")
			}
			if !result.AccessTokenExpiresAt.Equal(accessExpiry) || !result.RefreshTokenExpiresAt.Equal(refreshExpiry) {
				t.Fatal("repository expiration caps were discarded")
			}
		})
	}
}
