package services

import (
	"errors"
	"strings"
	"testing"
)

func TestPasswordPolicy(t *testing.T) {
	cases := []struct {
		name, password string
		want           error
	}{
		{"empty", "", ErrPasswordTooShort},
		{"eleven characters", strings.Repeat("x", 11), ErrPasswordTooShort},
		{"minimum", strings.Repeat("x", 12), nil},
		{"maximum bytes", strings.Repeat("x", 1024), nil},
		{"over maximum", strings.Repeat("x", 1025), ErrPasswordTooLong},
		{"unicode minimum", strings.Repeat("密", 12), nil},
		{"unicode too short", strings.Repeat("密", 11), ErrPasswordTooShort},
		{"unicode too many bytes", strings.Repeat("密", 342), ErrPasswordTooLong},
		{"spaces are password characters", strings.Repeat(" ", 12), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := validatePasswordStrength(tc.password); !errors.Is(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
