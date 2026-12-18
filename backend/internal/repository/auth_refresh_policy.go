package repository

import "time"

type invalidRefreshTokenAction int

const (
	invalidRefreshTokenUnknown invalidRefreshTokenAction = iota
	invalidRefreshTokenRace
	invalidRefreshTokenReuse
)

// invalidRefreshTokenState is evaluated only after normal rotation cannot find
// a usable token. The repository loads these values under its existing locks.
type invalidRefreshTokenState struct {
	TokenRevokedAt           *time.Time
	SessionRevokedAt         *time.Time
	SessionExpiresAt         time.Time
	SessionAbsoluteExpiresAt time.Time
	Race                     refreshTokenRaceState
}

func classifyInvalidRefreshToken(now time.Time, state invalidRefreshTokenState) invalidRefreshTokenAction {
	if state.TokenRevokedAt == nil ||
		state.SessionRevokedAt != nil ||
		!state.SessionExpiresAt.After(now) ||
		!state.SessionAbsoluteExpiresAt.After(now) {
		return invalidRefreshTokenUnknown
	}
	if isRefreshTokenRace(now, state.Race) {
		return invalidRefreshTokenRace
	}
	return invalidRefreshTokenReuse
}

type refreshTokenRaceState struct {
	RevokedReason            *string
	ReplacementID            *int64
	GraceExpiresAt           *time.Time
	ReplacementExpiresAt     *time.Time
	ReplacementRevokedAt     *time.Time
	ReplacementRevokedReason *string
	ReplacementSuccessorID   *int64
}

func isRefreshTokenRace(now time.Time, state refreshTokenRaceState) bool {
	if state.RevokedReason == nil || *state.RevokedReason != authTokenRevokedReasonRotated {
		return false
	}

	if state.ReplacementID == nil || state.GraceExpiresAt == nil || !state.GraceExpiresAt.After(now) {
		return false
	}

	if state.ReplacementExpiresAt == nil || !state.ReplacementExpiresAt.After(now) {
		return false
	}

	if state.ReplacementRevokedAt == nil {
		return true
	}

	// Further normal rotations preserve this token's original, bounded grace window.
	return state.ReplacementRevokedReason != nil &&
		*state.ReplacementRevokedReason == authTokenRevokedReasonRotated &&
		state.ReplacementSuccessorID != nil
}
