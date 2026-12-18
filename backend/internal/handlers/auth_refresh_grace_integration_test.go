//go:build integration

package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wardhana-org/ekstra/backend/internal/auth"
)

func TestAuthRefreshGraceSurvivesSuccessiveRotations(t *testing.T) {
	f := newAPIFixture(t)
	_, initialRefresh := f.register(t)
	refreshes := []*http.Cookie{initialRefresh}
	deadlines := make(map[string]time.Time)
	for generation := 2; generation <= 4; generation++ {
		access, refresh := f.rotateRefresh(t, refreshes[len(refreshes)-1])
		refreshes = append(refreshes, refresh)
		consumed := refreshes[len(refreshes)-2]
		deadlines[consumed.Value] = f.refreshGraceDeadline(t, consumed)
		var sessionExpiresAt time.Time
		if err := f.db.QueryRow(t.Context(), "SELECT expires_at FROM auth_sessions").Scan(&sessionExpiresAt); err != nil {
			t.Fatal(err)
		}

		for _, old := range refreshes[:len(refreshes)-1] {
			response := f.request(http.MethodPost, "/auth/refresh", nil, old)
			requireStatus(t, response, http.StatusConflict)
			if len(response.Result().Cookies()) != 0 {
				t.Fatal("grace retry changed cookies")
			}
			if deadline := f.refreshGraceDeadline(t, old); !deadline.Equal(deadlines[old.Value]) {
				t.Fatal("rotation or retry extended an ancestor's grace deadline")
			}
		}
		if f.count(t, "SELECT count(*) FROM auth_tokens") != generation*2 {
			t.Fatal("grace retry issued new tokens")
		}
		if f.count(t, "SELECT count(*) FROM auth_sessions WHERE revoked_at IS NOT NULL OR reuse_detected_at IS NOT NULL OR expires_at<>$1", sessionExpiresAt) != 0 {
			t.Fatal("grace retry revoked or extended the session")
		}
		requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, access), http.StatusOK)
	}
	if f.count(t, "SELECT count(*) FROM auth_security_events WHERE event_type='refresh_token_race'") != 6 {
		t.Fatal("successive-rotation retries did not record race events")
	}
	if f.count(t, "SELECT count(*) FROM auth_security_events WHERE event_type='refresh_token_reused'") != 0 {
		t.Fatal("normal rotations were classified as token theft")
	}
	access, _ := f.rotateRefresh(t, refreshes[len(refreshes)-1])
	requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, access), http.StatusOK)
}

func TestAuthRefreshReuseAfterOriginalGraceRevokesSuccessors(t *testing.T) {
	f := newAPIFixture(t)
	initialAccess, initialRefresh := f.register(t)
	_, secondRefresh := f.rotateRefresh(t, initialRefresh)
	latestAccess, latestRefresh := f.rotateRefresh(t, secondRefresh)
	// Expire only R1's deadline; R2's newer deadline must not grant R1 extra grace.
	f.exec(t, "UPDATE auth_tokens SET reuse_grace_expires_at=now()-interval '1 second' WHERE token_hash=$1", auth.HashToken(initialRefresh.Value))
	if !f.refreshGraceDeadline(t, secondRefresh).After(time.Now()) {
		t.Fatal("expected the successor's grace deadline to remain in the future")
	}
	requireStatus(t, f.request(http.MethodPost, "/auth/refresh", nil, initialRefresh), http.StatusUnauthorized)
	for _, access := range []*http.Cookie{initialAccess, latestAccess} {
		requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, access), http.StatusUnauthorized)
	}
	requireStatus(t, f.request(http.MethodPost, "/auth/refresh", nil, latestRefresh), http.StatusUnauthorized)
	if f.count(t, "SELECT count(*) FROM auth_tokens WHERE revoked_at IS NULL") != 0 {
		t.Fatal("reuse left successor tokens active")
	}
	if f.count(t, "SELECT count(*) FROM auth_sessions WHERE revoked_reason='refresh_token_reuse' AND reuse_detected_at IS NOT NULL") != 1 {
		t.Fatal("reuse did not revoke the shared session")
	}
	if f.count(t, "SELECT count(*) FROM auth_security_events WHERE event_type='refresh_token_reused'") != 1 {
		t.Fatal("post-grace reuse event missing")
	}
}

func TestAuthRefreshGraceDoesNotOverrideInvalidState(t *testing.T) {
	for _, tc := range []struct {
		name, sql string
	}{
		{"revoked session", "UPDATE auth_sessions SET revoked_at=now()"},
		{"expired session", "UPDATE auth_sessions SET expires_at=now()-interval '1 second'"},
		{"absolute expiry", "UPDATE auth_sessions SET absolute_expires_at=now()-interval '1 second'"},
		{"replacement revoked for logout", "UPDATE auth_tokens SET revoked_reason='logout' WHERE generation=2"},
		{"replacement revoked for reuse", "UPDATE auth_tokens SET revoked_reason='refresh_token_reuse' WHERE generation=2"},
		{"replacement missing successor", "UPDATE auth_tokens SET replaced_by_token_id=NULL WHERE generation=2"},
		{"expired replacement", "UPDATE auth_tokens SET expires_at=now()-interval '1 second' WHERE generation=2"},
		{"replacement has wrong token type", "UPDATE auth_tokens SET replaced_by_token_id=(SELECT id FROM auth_tokens WHERE token_type='access' ORDER BY id LIMIT 1) WHERE generation=1"},
		{"logout", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newAPIFixture(t)
			_, initialRefresh := f.register(t)
			_, secondRefresh := f.rotateRefresh(t, initialRefresh)
			latestAccess, latestRefresh := f.rotateRefresh(t, secondRefresh)
			if tc.sql == "" {
				requireStatus(t, f.request(http.MethodPost, "/auth/logout", nil, latestRefresh), http.StatusNoContent)
			} else {
				f.exec(t, tc.sql)
			}
			rejectOnly := tc.name == "revoked session" || tc.name == "expired session" || tc.name == "absolute expiry" || tc.name == "logout"
			before := ""
			if rejectOnly {
				before = snapshotRefreshState(t, f)
			}
			requireStatus(t, f.request(http.MethodPost, "/auth/refresh", nil, initialRefresh), http.StatusUnauthorized)
			if rejectOnly && snapshotRefreshState(t, f) != before {
				t.Fatal("session rejection changed records or wrote a security event")
			}
			requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, latestAccess), http.StatusUnauthorized)
			if f.count(t, "SELECT count(*) FROM auth_security_events WHERE event_type='refresh_token_race'") != 0 {
				t.Fatal("invalid state was accepted as a refresh race")
			}
		})
	}
}

func TestAuthRefreshGraceRetryConcurrentWithSuccessorRotation(t *testing.T) {
	f := newAPIFixture(t)
	_, initialRefresh := f.register(t)
	_, secondRefresh := f.rotateRefresh(t, initialRefresh)
	deadline := f.refreshGraceDeadline(t, initialRefresh)
	start := make(chan struct{})
	oldResult := make(chan *httptest.ResponseRecorder, 1)
	newResult := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		<-start
		oldResult <- f.request(http.MethodPost, "/auth/refresh", nil, initialRefresh)
	}()
	go func() {
		<-start
		newResult <- f.request(http.MethodPost, "/auth/refresh", nil, secondRefresh)
	}()
	close(start)
	oldResponse, newResponse := <-oldResult, <-newResult
	requireStatus(t, oldResponse, http.StatusConflict)
	requireStatus(t, newResponse, http.StatusNoContent)
	if len(oldResponse.Result().Cookies()) != 0 {
		t.Fatal("concurrent grace retry changed cookies")
	}
	if !f.refreshGraceDeadline(t, initialRefresh).Equal(deadline) {
		t.Fatal("concurrent rotation changed the ancestor's grace deadline")
	}
	if f.count(t, "SELECT count(*) FROM auth_tokens") != 6 ||
		f.count(t, "SELECT count(*) FROM auth_sessions WHERE revoked_at IS NOT NULL") != 0 {
		t.Fatal("concurrent refresh revoked the session or issued extra tokens")
	}
	access := responseCookie(t, newResponse, "access_token")
	requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, access), http.StatusOK)
	f.rotateRefresh(t, responseCookie(t, newResponse, "refresh_token"))
}

func (f *apiFixture) rotateRefresh(t *testing.T, refresh *http.Cookie) (*http.Cookie, *http.Cookie) {
	t.Helper()
	response := f.request(http.MethodPost, "/auth/refresh", nil, refresh)
	requireStatus(t, response, http.StatusNoContent)
	return responseCookie(t, response, "access_token"), responseCookie(t, response, "refresh_token")
}

func (f *apiFixture) refreshGraceDeadline(t *testing.T, refresh *http.Cookie) time.Time {
	t.Helper()
	var deadline time.Time
	if err := f.db.QueryRow(t.Context(), "SELECT reuse_grace_expires_at FROM auth_tokens WHERE token_hash=$1", auth.HashToken(refresh.Value)).Scan(&deadline); err != nil {
		t.Fatal(err)
	}
	return deadline
}

func snapshotRefreshState(t *testing.T, f *apiFixture) string {
	t.Helper()
	var snapshot string
	err := f.db.QueryRow(t.Context(), `
		SELECT jsonb_build_object(
			'sessions', (SELECT jsonb_agg(to_jsonb(s) ORDER BY id) FROM auth_sessions s),
			'tokens', (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM auth_tokens t),
			'events', (SELECT jsonb_agg(to_jsonb(e) ORDER BY id) FROM auth_security_events e)
		)::text
	`).Scan(&snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}
