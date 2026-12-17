package repository

import (
	"testing"
	"time"
)

func TestRefreshTokenRaceGrace(t *testing.T) {
	now := time.Date(2026, time.December, 17, 12, 0, 0, 0, time.UTC)
	before, after := now.Add(-time.Second), now.Add(time.Second)
	graceEnd := now.Add(5 * time.Second)
	replacementID, successorID := int64(2), int64(3)
	rotated := authTokenRevokedReasonRotated
	logout := authTokenRevokedReasonLogout
	reused := authTokenRevokedReasonRefreshTokenReuse
	unknown := "unknown"
	for _, tc := range []struct {
		name   string
		change func(*refreshTokenRaceState)
		want   bool
	}{
		{"active replacement", func(*refreshTokenRaceState) {}, true},
		{"normally rotated replacement", func(s *refreshTokenRaceState) {
			s.ReplacementRevokedAt = &before
			s.ReplacementRevokedReason = &rotated
			s.ReplacementSuccessorID = &successorID
		}, true},
		{"original revocation reason missing", func(s *refreshTokenRaceState) { s.RevokedReason = nil }, false},
		{"original revoked for logout", func(s *refreshTokenRaceState) { s.RevokedReason = &logout }, false},
		{"replacement link missing", func(s *refreshTokenRaceState) { s.ReplacementID = nil }, false},
		{"grace deadline missing", func(s *refreshTokenRaceState) { s.GraceExpiresAt = nil }, false},
		{"exact grace deadline", func(s *refreshTokenRaceState) { s.GraceExpiresAt = &now }, false},
		{"past grace deadline", func(s *refreshTokenRaceState) { s.GraceExpiresAt = &before }, false},
		{"replacement missing", func(s *refreshTokenRaceState) { s.ReplacementExpiresAt = nil }, false},
		{"exact replacement expiry", func(s *refreshTokenRaceState) { s.ReplacementExpiresAt = &now }, false},
		{"expired replacement", func(s *refreshTokenRaceState) { s.ReplacementExpiresAt = &before }, false},
		{"replacement revocation reason missing", func(s *refreshTokenRaceState) {
			s.ReplacementRevokedAt = &before
			s.ReplacementSuccessorID = &successorID
		}, false},
		{"rotated replacement missing successor", func(s *refreshTokenRaceState) {
			s.ReplacementRevokedAt = &before
			s.ReplacementRevokedReason = &rotated
		}, false},
		{"replacement revoked for logout", func(s *refreshTokenRaceState) {
			s.ReplacementRevokedAt = &before
			s.ReplacementRevokedReason = &logout
			s.ReplacementSuccessorID = &successorID
		}, false},
		{"replacement revoked for reuse", func(s *refreshTokenRaceState) {
			s.ReplacementRevokedAt = &before
			s.ReplacementRevokedReason = &reused
			s.ReplacementSuccessorID = &successorID
		}, false},
		{"replacement revoked for unknown reason", func(s *refreshTokenRaceState) {
			s.ReplacementRevokedAt = &before
			s.ReplacementRevokedReason = &unknown
			s.ReplacementSuccessorID = &successorID
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := refreshTokenRaceState{
				RevokedReason:        &rotated,
				ReplacementID:        &replacementID,
				GraceExpiresAt:       &graceEnd,
				ReplacementExpiresAt: &after,
			}
			tc.change(&state)
			if got := isRefreshTokenRace(now, state); got != tc.want {
				t.Fatalf("isRefreshTokenRace() = %t, want %t", got, tc.want)
			}
		})
	}
}
