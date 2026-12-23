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

const workflowPassword = "workflow-password-123"

func workflowClock() time.Time {
	return time.Date(2026, 12, 23, 12, 0, 0, 0, time.FixedZone("test", 7*60*60))
}

func TestRegisterWorkflowFailures(t *testing.T) {
	failure := errors.New("storage failed")
	for _, tc := range []struct {
		name                        string
		available                   repository.CredentialAvailability
		lookupErr, persistErr, want error
		password                    string
		persist                     bool
	}{
		{name: "lookup failure", lookupErr: failure, want: failure},
		{name: "email unavailable", available: repository.CredentialAvailability{UsernameAvailable: true}, want: ErrRegisterExistingEmail},
		{name: "username unavailable", available: repository.CredentialAvailability{EmailAvailable: true}, want: ErrRegisterExistingUsername},
		{name: "weak password", available: repository.CredentialAvailability{EmailAvailable: true, UsernameAvailable: true}, password: "short", want: ErrPasswordTooShort},
		{name: "duplicate email", available: repository.CredentialAvailability{EmailAvailable: true, UsernameAvailable: true}, persistErr: repository.ErrDuplicateEmail, want: ErrRegisterExistingEmail, persist: true},
		{name: "wrapped duplicate email", available: repository.CredentialAvailability{EmailAvailable: true, UsernameAvailable: true}, persistErr: fmt.Errorf("insert: %w", repository.ErrDuplicateEmail), want: ErrRegisterExistingEmail, persist: true},
		{name: "duplicate username", available: repository.CredentialAvailability{EmailAvailable: true, UsernameAvailable: true}, persistErr: repository.ErrDuplicateUsername, want: ErrRegisterExistingUsername, persist: true},
		{name: "wrapped duplicate username", available: repository.CredentialAvailability{EmailAvailable: true, UsernameAvailable: true}, persistErr: fmt.Errorf("insert: %w", repository.ErrDuplicateUsername), want: ErrRegisterExistingUsername, persist: true},
		{name: "persistence failure", available: repository.CredentialAvailability{EmailAvailable: true, UsernameAvailable: true}, persistErr: failure, want: failure, persist: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			users := &userRepositoryStub{t: t}
			users.checkCredentialAvailability = func(context.Context, string, string) (*repository.CredentialAvailability, error) {
				return &tc.available, tc.lookupErr
			}
			calls := 0
			if tc.persist {
				users.createPasswordUserWithSession = func(context.Context, repository.CreatePasswordUserWithSessionInput) (*models.User, error) {
					calls++
					return nil, tc.persistErr
				}
			}
			service := NewAuthService(users, &sessionRepositoryStub{t: t})
			password := tc.password
			if password == "" {
				password = workflowPassword
			}
			result, err := service.Register(t.Context(), RegisterInput{Email: "user@example.com", Username: "user", Password: password})
			if !errors.Is(err, tc.want) || result != nil {
				t.Fatalf("got %v, %v; want nil, %v", result, err, tc.want)
			}
			if tc.persist && calls != 1 {
				t.Fatalf("persistence calls = %d, want 1", calls)
			}
		})
	}
}

func requirePreparedSession(t *testing.T, input repository.CreateSessionWithTokensInput, result *AuthSessionResult) {
	t.Helper()
	now := workflowClock().UTC()
	if !result.AccessTokenExpiresAt.Equal(now.Add(accessTokenTTL)) || !result.RefreshTokenExpiresAt.Equal(now.Add(refreshTokenTTL)) {
		t.Fatal("unexpected token lifetimes")
	}
	if result.AccessTokenExpiresAt.Location() != time.UTC || result.RefreshTokenExpiresAt.Location() != time.UTC {
		t.Fatal("expiration timestamps are not UTC")
	}
	if input.Session.ClientType != "web" || !input.Session.ExpiresAt.Equal(result.RefreshTokenExpiresAt) || !input.Session.AbsoluteExpiresAt.Equal(now.Add(absoluteSessionTTL)) {
		t.Fatal("incorrect session metadata or lifetime")
	}
	if len(input.Tokens) != 2 || result.AccessToken == "" || result.RefreshToken == "" || result.AccessToken == result.RefreshToken {
		t.Fatal("missing or duplicated tokens")
	}
	seen := make(map[string]bool)
	for _, token := range input.Tokens {
		if seen[token.TokenType] {
			t.Fatalf("duplicate token type %q", token.TokenType)
		}
		seen[token.TokenType] = true
		switch token.TokenType {
		case tokenTypeAccess:
			if token.TokenHash != auth.HashToken(result.AccessToken) || !token.ExpiresAt.Equal(result.AccessTokenExpiresAt) {
				t.Fatal("access token does not match persistence")
			}
		case tokenTypeRefresh:
			if token.TokenHash != auth.HashToken(result.RefreshToken) || !token.ExpiresAt.Equal(result.RefreshTokenExpiresAt) || token.Generation == nil || *token.Generation != 1 {
				t.Fatal("refresh token does not match persistence")
			}
		default:
			t.Fatalf("unexpected token type %q", token.TokenType)
		}
	}
}

func TestRegisterWorkflowSuccess(t *testing.T) {
	users := &userRepositoryStub{t: t}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	user := &models.User{ID: 42}
	device, agent, ip := "device", "agent", "127.0.0.1"
	users.checkCredentialAvailability = func(got context.Context, email, username string) (*repository.CredentialAvailability, error) {
		if got != ctx || email != "user@example.com" || username != "user" {
			t.Fatal("availability input or context not normalized/forwarded")
		}
		return &repository.CredentialAvailability{EmailAvailable: true, UsernameAvailable: true}, nil
	}
	var persisted repository.CreatePasswordUserWithSessionInput
	calls := 0
	users.createPasswordUserWithSession = func(got context.Context, input repository.CreatePasswordUserWithSessionInput) (*models.User, error) {
		calls++
		if got != ctx {
			t.Fatal("persistence context changed")
		}
		persisted = input
		return user, nil
	}
	service := NewAuthService(users, &sessionRepositoryStub{t: t})
	service.now = workflowClock
	result, err := service.Register(ctx, RegisterInput{Email: " USER@EXAMPLE.COM ", Username: " user ", Password: workflowPassword, DeviceName: &device, UserAgent: &agent, IPAddress: &ip})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || result.User != user {
		t.Fatal("registration did not return the persisted account")
	}
	if persisted.User.Email != "user@example.com" || persisted.User.Username != "user" || persisted.User.PasswordHash == workflowPassword || auth.VerifyPassword(persisted.User.PasswordHash, workflowPassword) != nil {
		t.Fatal("incorrect persisted credentials")
	}
	if persisted.Session.Session.UserID != 0 || persisted.Session.Session.DeviceName != &device || persisted.Session.Session.UserAgent != &agent || persisted.Session.Session.IPAddress != &ip {
		t.Fatal("incorrect registration session metadata")
	}
	requirePreparedSession(t, persisted.Session, result)
}

func TestLoginWorkflow(t *testing.T) {
	hash, err := auth.HashPassword(workflowPassword)
	if err != nil {
		t.Fatal(err)
	}
	empty := ""
	failure := errors.New("storage failed")
	for _, tc := range []struct {
		name                                   string
		userErr, providerErr, sessionErr, want error
		provider                               bool
		passwordHash                           *string
		password                               string
		session                                bool
	}{
		{name: "missing user", userErr: fmt.Errorf("lookup: %w", repository.ErrNotFound), want: ErrInvalidCredentials},
		{name: "user lookup failure", userErr: failure, want: failure},
		{name: "missing provider", provider: true, providerErr: repository.ErrNotFound, want: ErrInvalidCredentials},
		{name: "provider failure", provider: true, providerErr: failure, want: failure},
		{name: "nil hash", provider: true, want: ErrInvalidCredentials},
		{name: "empty hash", provider: true, passwordHash: &empty, want: ErrInvalidCredentials},
		{name: "wrong password", provider: true, passwordHash: &hash, password: "wrong-password", want: ErrInvalidCredentials},
		{name: "session failure", provider: true, passwordHash: &hash, session: true, sessionErr: failure, want: failure},
		{name: "success", provider: true, passwordHash: &hash, session: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			user := &models.User{ID: 42}
			users := &userRepositoryStub{t: t}
			sessions := &sessionRepositoryStub{t: t}
			users.findByEmail = func(_ context.Context, email string) (*models.User, error) {
				if email != "user@example.com" {
					t.Fatal("email was not normalized")
				}
				return user, tc.userErr
			}
			if tc.provider {
				users.findPasswordAuthProviderByUserID = func(_ context.Context, id int64) (*models.UserAuthProvider, error) {
					if id != 42 {
						t.Fatal("wrong provider user ID")
					}
					return &models.UserAuthProvider{PasswordHash: tc.passwordHash}, tc.providerErr
				}
			}
			var persisted repository.CreateSessionWithTokensInput
			calls := 0
			if tc.session {
				sessions.createSessionWithTokens = func(_ context.Context, input repository.CreateSessionWithTokensInput) (*models.AuthSession, []models.AuthToken, error) {
					calls++
					persisted = input
					return nil, nil, tc.sessionErr
				}
			}
			service := NewAuthService(users, sessions)
			service.now = workflowClock
			password := tc.password
			if password == "" {
				password = workflowPassword
			}
			agent := "agent"
			result, err := service.LoginWithPassword(t.Context(), PasswordLoginInput{Email: " USER@EXAMPLE.COM ", Password: password, ClientType: " web ", UserAgent: &agent})
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.session && calls != 1 {
				t.Fatal("session creation was not called exactly once")
			}
			if tc.want != nil {
				if result != nil {
					t.Fatal("failure returned authentication result")
				}
				return
			}
			if result.User != user || persisted.Session.UserID != 42 || persisted.Session.UserAgent != &agent {
				t.Fatal("wrong login session identity/metadata")
			}
			requirePreparedSession(t, persisted, result)
		})
	}
}
