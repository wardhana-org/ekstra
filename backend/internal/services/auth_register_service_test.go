package services

import (
	"errors"
	"strings"
	"testing"
)

func TestRegisterRejectsInvalidUsernameBeforeRepositoryAccess(t *testing.T) {
	for _, tc := range []struct {
		name, username string
		want           error
	}{
		{"empty", "", ErrUsernameRequired},
		{"whitespace only", " \t\n ", ErrUsernameRequired},
		{"33 ASCII characters", strings.Repeat("a", 33), ErrUsernameTooLong},
		{"33 multibyte characters", strings.Repeat("密", 33), ErrUsernameTooLong},
		{"33 supplementary characters", strings.Repeat("😀", 33), ErrUsernameTooLong},
		{"trimmed but still too long", " \t" + strings.Repeat("a", 33) + "\n ", ErrUsernameTooLong},
		{"101 characters", strings.Repeat("a", 101), ErrUsernameTooLong},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Invalid usernames must be rejected without configured repositories.
			service := NewAuthService(nil, nil)
			result, err := service.Register(t.Context(), RegisterInput{
				Email: "user@example.com", Username: tc.username, Password: "test-password-12345",
			})
			if !errors.Is(err, tc.want) || result != nil {
				t.Fatalf("got result %v, error %v; want nil, %v", result, err, tc.want)
			}
		})
	}
}
