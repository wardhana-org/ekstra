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

func TestClassifyInvalidRefreshToken(t *testing.T) {
	now := time.Date(2026, time.December, 18, 12, 0, 0, 0, time.UTC)
	before, after := now.Add(-time.Second), now.Add(time.Hour)
	graceEnd := now.Add(5 * time.Second)
	rotated, logout := authTokenRevokedReasonRotated, authTokenRevokedReasonLogout
	replacementID, successorID := int64(2), int64(3)
	newState := func() invalidRefreshTokenState {
		return invalidRefreshTokenState{
			TokenRevokedAt: &before, SessionExpiresAt: after, SessionAbsoluteExpiresAt: after,
			Race: refreshTokenRaceState{
				RevokedReason: &rotated, ReplacementID: &replacementID,
				GraceExpiresAt: &graceEnd, ReplacementExpiresAt: &after,
			},
		}
	}
	for _, tc := range []struct {
		name   string
		change func(*invalidRefreshTokenState)
		want   invalidRefreshTokenAction
	}{
		{"valid grace", func(*invalidRefreshTokenState) {}, invalidRefreshTokenRace},
		{"normally rotated successor", func(s *invalidRefreshTokenState) {
			s.Race.ReplacementRevokedAt = &before
			s.Race.ReplacementRevokedReason = &rotated
			s.Race.ReplacementSuccessorID = &successorID
		}, invalidRefreshTokenRace},
		{"exact grace deadline", func(s *invalidRefreshTokenState) { s.Race.GraceExpiresAt = &now }, invalidRefreshTokenReuse},
		{"past grace deadline", func(s *invalidRefreshTokenState) { s.Race.GraceExpiresAt = &before }, invalidRefreshTokenReuse},
		{"invalid successor", func(s *invalidRefreshTokenState) { s.Race.ReplacementExpiresAt = nil }, invalidRefreshTokenReuse},
		{"non-rotation fallback", func(s *invalidRefreshTokenState) { s.Race.RevokedReason = &logout }, invalidRefreshTokenReuse},
		{"missing reason fallback", func(s *invalidRefreshTokenState) { s.Race.RevokedReason = nil }, invalidRefreshTokenReuse},
		{"expired unrevoked token", func(s *invalidRefreshTokenState) {
			// An expired, unrevoked token reaches this path after the active lookup fails.
			s.TokenRevokedAt = nil
			s.Race = refreshTokenRaceState{}
		}, invalidRefreshTokenUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := newState()
			tc.change(&state)
			if got := classifyInvalidRefreshToken(now, state); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
	for _, guard := range []struct {
		name   string
		change func(*invalidRefreshTokenState)
	}{
		{"unrevoked token", func(s *invalidRefreshTokenState) { s.TokenRevokedAt = nil }},
		{"revoked session", func(s *invalidRefreshTokenState) { s.SessionRevokedAt = &before }},
		{"exact session expiry", func(s *invalidRefreshTokenState) { s.SessionExpiresAt = now }},
		{"past session expiry", func(s *invalidRefreshTokenState) { s.SessionExpiresAt = before }},
		{"exact absolute expiry", func(s *invalidRefreshTokenState) { s.SessionAbsoluteExpiresAt = now }},
		{"past absolute expiry", func(s *invalidRefreshTokenState) { s.SessionAbsoluteExpiresAt = before }},
	} {
		for _, grace := range []struct {
			name    string
			expires time.Time
		}{
			{"otherwise race", graceEnd}, {"otherwise reuse", before},
		} {
			t.Run(guard.name+"/"+grace.name, func(t *testing.T) {
				state := newState()
				state.Race.GraceExpiresAt = &grace.expires
				guard.change(&state)
				if got := classifyInvalidRefreshToken(now, state); got != invalidRefreshTokenUnknown {
					t.Fatalf("guard did not take precedence: got %v", got)
				}
			})
		}
	}
}
