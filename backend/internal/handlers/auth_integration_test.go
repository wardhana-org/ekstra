//go:build integration

package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wardhana-org/ekstra/backend/internal/auth"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

const testPassword = "integration-password-123"

func credentials(email, username, password string) []byte {
	data, _ := json.Marshal(map[string]string{"email": email, "username": username, "password": password})
	return data
}

func loginCredentials(email, password string) []byte {
	data, _ := json.Marshal(map[string]string{"email": email, "password": password})
	return data
}

func (f *apiFixture) register(t *testing.T) (*http.Cookie, *http.Cookie) {
	t.Helper()
	r := f.request("POST", "/auth/register", credentials("user@example.com", "testuser", testPassword))
	requireStatus(t, r, http.StatusCreated)
	return responseCookie(t, r, "access_token"), responseCookie(t, r, "refresh_token")
}

func TestAuthRegistrationPersistsOnlySecretsHashes(t *testing.T) {
	f := newAPIFixture(t)
	r := f.request("POST", "/auth/register", credentials("User@Example.com", "testuser", testPassword))
	requireStatus(t, r, 201)
	var body map[string]map[string]any
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body) != 1 || len(body["user"]) != 4 || body["user"]["email"] != "user@example.com" {
		t.Fatal("unexpected public user response")
	}
	var hash string
	if err := f.db.QueryRow(t.Context(), "SELECT password_hash FROM user_auth_providers").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash == testPassword || auth.VerifyPassword(hash, testPassword) != nil {
		t.Fatal("password was not stored as a valid hash")
	}
	for _, name := range []string{"access_token", "refresh_token"} {
		cookie := responseCookie(t, r, name)
		if !cookie.HttpOnly || cookie.Path != "/" || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge <= 0 || !cookie.Expires.After(time.Now()) {
			t.Fatalf("unsafe or expired %s cookie", name)
		}
		if strings.Contains(r.Body.String(), cookie.Value) {
			t.Fatal("raw token leaked in JSON")
		}
		if f.count(t, "SELECT count(*) FROM auth_tokens WHERE token_hash=$1", auth.HashToken(cookie.Value)) != 1 {
			t.Fatal("hashed token missing")
		}
		if f.count(t, "SELECT count(*) FROM auth_tokens WHERE token_hash=$1", cookie.Value) != 0 {
			t.Fatal("raw token stored")
		}
	}
	if f.count(t, "SELECT count(*) FROM auth_sessions") != 1 {
		t.Fatal("expected one session")
	}
}

func TestAuthInvalidRequestsDoNotCreateAccounts(t *testing.T) {
	f := newAPIFixture(t)
	for name, body := range map[string][]byte{
		"malformed JSON": []byte("{"), "missing fields": []byte("{}"),
		"bad email":         credentials("bad", "user", testPassword),
		"blank username":    credentials("user@example.com", " ", testPassword),
		"short password":    credentials("user@example.com", "user", "too-short"),
		"oversize password": credentials("user@example.com", "user", strings.Repeat("x", 1025)),
	} {
		t.Run(name, func(t *testing.T) {
			r := f.request("POST", "/auth/register", body)
			requireStatus(t, r, 400)
			if len(r.Result().Cookies()) != 0 {
				t.Fatal("failed registration issued cookies")
			}
		})
	}
	if f.count(t, "SELECT count(*) FROM users") != 0 || f.count(t, "SELECT count(*) FROM auth_sessions") != 0 {
		t.Fatal("invalid request wrote auth data")
	}
}

func TestAuthDuplicatesAndLoginFailures(t *testing.T) {
	f := newAPIFixture(t)
	access, _ := f.register(t)
	for _, body := range [][]byte{credentials("USER@example.com", "otheruser", testPassword), credentials("other@example.com", "testuser", testPassword)} {
		r := f.request("POST", "/auth/register", body)
		requireStatus(t, r, 409)
		if len(r.Result().Cookies()) != 0 {
			t.Fatal("duplicate registration issued cookies")
		}
	}
	var failure string
	for _, body := range [][]byte{loginCredentials("user@example.com", "wrong-password"), loginCredentials("absent@example.com", testPassword)} {
		r := f.request("POST", "/auth/login", body)
		requireStatus(t, r, 401)
		if len(r.Result().Cookies()) != 0 {
			t.Fatal("failed login issued cookies")
		}
		if failure != "" && failure != r.Body.String() {
			t.Fatal("login failure reveals whether email exists")
		}
		failure = r.Body.String()
	}
	if f.count(t, "SELECT count(*) FROM auth_sessions") != 1 {
		t.Fatal("failure created a session")
	}
	r := f.request("POST", "/auth/login", loginCredentials("USER@example.com", testPassword))
	requireStatus(t, r, 200)
	if f.count(t, "SELECT count(*) FROM auth_sessions") != 2 {
		t.Fatal("login did not create an independent session")
	}
	requireStatus(t, f.request("GET", "/auth/me", nil, access), 200)
}

func TestAuthTokenAndSessionExpiry(t *testing.T) {
	for _, tc := range []struct {
		name, sql   string
		me, refresh int
	}{
		{"expired access", "UPDATE auth_tokens SET expires_at=now()-interval '1 second' WHERE token_type='access'", 401, 204},
		{"expired refresh", "UPDATE auth_tokens SET expires_at=now()-interval '1 second' WHERE token_type='refresh'", 200, 401},
		{"expired session", "UPDATE auth_sessions SET expires_at=now()-interval '1 second'", 401, 401},
		{"absolute expiry", "UPDATE auth_sessions SET absolute_expires_at=now()-interval '1 second'", 401, 401},
		{"revoked session", "UPDATE auth_sessions SET revoked_at=now()", 401, 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newAPIFixture(t)
			access, refresh := f.register(t)
			f.exec(t, tc.sql)
			requireStatus(t, f.request("GET", "/auth/me", nil, access), tc.me)
			r := f.request("POST", "/auth/refresh", nil, refresh)
			requireStatus(t, r, tc.refresh)
			if tc.refresh == 401 {
				for _, cookie := range r.Result().Cookies() {
					if cookie.MaxAge >= 0 || cookie.Value != "" {
						t.Fatal("invalid refresh did not clear cookies")
					}
				}
			}
		})
	}
}

func TestAuthTokenTypesAndUnknownTokens(t *testing.T) {
	f := newAPIFixture(t)
	access, refresh := f.register(t)
	for _, cookie := range []*http.Cookie{nil, {Name: "access_token", Value: "unknown"}, {Name: "access_token", Value: refresh.Value}} {
		if cookie == nil {
			requireStatus(t, f.request("GET", "/auth/me", nil), 401)
		} else {
			requireStatus(t, f.request("GET", "/auth/me", nil, cookie), 401)
		}
	}
	for _, cookie := range []*http.Cookie{{Name: "refresh_token", Value: "unknown"}, {Name: "refresh_token", Value: access.Value}} {
		requireStatus(t, f.request("POST", "/auth/refresh", nil, cookie), 401)
	}
	requireStatus(t, f.request("POST", "/auth/refresh", nil), 401)
	requireStatus(t, f.request("GET", "/auth/me", nil, access), 200)
}

func TestAuthConcurrentRefreshAndReuse(t *testing.T) {
	f := newAPIFixture(t)
	initialAccess, initialRefresh := f.register(t)
	start := make(chan struct{})
	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { <-start; results <- f.request("POST", "/auth/refresh", nil, initialRefresh) }()
	}
	close(start)
	var winner, loser *httptest.ResponseRecorder
	for range 2 {
		r := <-results
		if r.Code == 204 {
			winner = r
		} else if r.Code == 409 {
			loser = r
		} else {
			t.Fatalf("concurrent refresh status: %d", r.Code)
		}
	}
	if winner == nil || loser == nil {
		t.Fatal("expected one rotation and one conflict")
	}
	if len(loser.Result().Cookies()) != 0 {
		t.Fatal("conflict overwrote replacement cookies")
	}
	access := responseCookie(t, winner, "access_token")
	refresh := responseCookie(t, winner, "refresh_token")
	if access.Value == initialAccess.Value || refresh.Value == initialRefresh.Value {
		t.Fatal("tokens did not rotate")
	}
	if f.count(t, "SELECT count(*) FROM auth_tokens WHERE token_type='refresh' AND generation=2 AND revoked_at IS NULL") != 1 {
		t.Fatal("rotation created an invalid token chain")
	}
	if f.count(t, "SELECT count(*) FROM auth_security_events WHERE event_type='refresh_token_race'") != 1 {
		t.Fatal("refresh race was not recorded")
	}
	requireStatus(t, f.request("GET", "/auth/me", nil, access), 200)
	// Move the grace deadline instead of sleeping; test the post-grace security boundary.
	f.exec(t, "UPDATE auth_tokens SET reuse_grace_expires_at=now()-interval '1 second' WHERE token_hash=$1", auth.HashToken(initialRefresh.Value))
	requireStatus(t, f.request("POST", "/auth/refresh", nil, initialRefresh), 401)
	for _, token := range []*http.Cookie{initialAccess, access} {
		requireStatus(t, f.request("GET", "/auth/me", nil, token), 401)
	}
	requireStatus(t, f.request("POST", "/auth/refresh", nil, refresh), 401)
	if f.count(t, "SELECT count(*) FROM auth_tokens WHERE revoked_at IS NULL") != 0 {
		t.Fatal("reuse left active tokens")
	}
	if f.count(t, "SELECT count(*) FROM auth_security_events WHERE event_type='refresh_token_reused'") != 1 {
		t.Fatal("reuse event missing")
	}
	if f.count(t, "SELECT count(*) FROM auth_sessions WHERE revoked_reason='refresh_token_reuse' AND reuse_detected_at IS NOT NULL") != 1 {
		t.Fatal("session reuse metadata missing")
	}
}

func TestAuthRefreshRespectsAbsoluteLifetime(t *testing.T) {
	f := newAPIFixture(t)
	_, refresh := f.register(t)
	f.exec(t, "UPDATE auth_sessions SET absolute_expires_at=now()+interval '60 seconds'")
	r := f.request("POST", "/auth/refresh", nil, refresh)
	requireStatus(t, r, 204)
	access := responseCookie(t, r, "access_token")
	replacement := responseCookie(t, r, "refresh_token")
	if f.count(t, "SELECT count(*) FROM auth_tokens t JOIN auth_sessions s ON s.id=t.session_id WHERE t.token_hash IN ($1,$2) AND t.expires_at>s.absolute_expires_at", auth.HashToken(access.Value), auth.HashToken(replacement.Value)) != 0 {
		t.Fatal("refreshed tokens exceed absolute session lifetime")
	}
	for _, cookie := range r.Result().Cookies() {
		if cookie.MaxAge > 60 {
			t.Fatal("cookie exceeds absolute lifetime")
		}
	}
}

func TestAuthLogoutRevokesOnlyCurrentSession(t *testing.T) {
	f := newAPIFixture(t)
	firstAccess, firstRefresh := f.register(t)
	login := f.request("POST", "/auth/login", loginCredentials("user@example.com", testPassword))
	requireStatus(t, login, 200)
	secondAccess := responseCookie(t, login, "access_token")
	r := f.request("POST", "/auth/logout", nil, firstRefresh)
	requireStatus(t, r, 204)
	for _, name := range []string{"access_token", "refresh_token"} {
		cookie := responseCookie(t, r, name)
		if cookie.Value != "" || cookie.MaxAge >= 0 {
			t.Fatal("logout did not delete cookie")
		}
	}
	requireStatus(t, f.request("GET", "/auth/me", nil, firstAccess), 401)
	requireStatus(t, f.request("POST", "/auth/refresh", nil, firstRefresh), 401)
	requireStatus(t, f.request("GET", "/auth/me", nil, secondAccess), 200)
	requireStatus(t, f.request("POST", "/auth/logout", nil, firstRefresh), 204)
	requireStatus(t, f.request("POST", "/auth/logout", nil), 204)
	if f.count(t, "SELECT count(*) FROM auth_sessions WHERE revoked_reason='logout'") != 1 {
		t.Fatal("logout affected wrong sessions")
	}
}

func TestAuthRefreshFailureRollsBackTransaction(t *testing.T) {
	f := newAPIFixture(t)
	access, refresh := f.register(t)
	now := time.Now().UTC()
	_, err := repository.NewAuthRepository(f.db).RotateRefreshToken(t.Context(), repository.RotateRefreshTokenInput{
		RefreshTokenHash: auth.HashToken(refresh.Value), NewAccessTokenHash: auth.HashToken("new-access"),
		NewRefreshTokenHash:  auth.HashToken(refresh.Value), // Deliberate uniqueness failure after the access insert.
		AccessTokenExpiresAt: now.Add(time.Minute), RefreshTokenExpiresAt: now.Add(time.Hour), RotatedAt: now, ReuseGracePeriod: 5 * time.Second,
	})
	if err == nil {
		t.Fatal("expected an insertion failure")
	}
	if f.count(t, "SELECT count(*) FROM auth_tokens") != 2 || f.count(t, "SELECT count(*) FROM auth_tokens WHERE revoked_at IS NOT NULL") != 0 {
		t.Fatal("partial refresh transaction was persisted")
	}
	requireStatus(t, f.request("GET", "/auth/me", nil, access), 200)
	requireStatus(t, f.request("POST", "/auth/refresh", nil, refresh), 204)
}

func TestAuthCookieProductionAttributes(t *testing.T) {
	h := &WebAuthHandler{cookies: AuthCookieConfig{AccessTokenName: "access_token", RefreshTokenName: "refresh_token", Domain: "example.com", Secure: true, SameSite: http.SameSiteStrictMode}}
	r := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(r)
	h.setAuthCookies(ctx, "access", time.Now().Add(time.Minute), "refresh", time.Now().Add(time.Hour))
	for _, cookie := range r.Result().Cookies() {
		if !cookie.Secure || !cookie.HttpOnly || cookie.Domain != "example.com" || cookie.SameSite != http.SameSiteStrictMode {
			t.Fatal("production cookie attributes were lost")
		}
	}
	cleared := httptest.NewRecorder()
	ctx, _ = gin.CreateTestContext(cleared)
	h.clearAuthCookies(ctx)
	for _, cookie := range cleared.Result().Cookies() {
		if !cookie.Secure || !cookie.HttpOnly || cookie.Domain != "example.com" || cookie.Value != "" || cookie.MaxAge >= 0 {
			t.Fatal("cookie deletion did not match production scope")
		}
	}
}

func TestAuthDatabaseFailureReturnsGenericError(t *testing.T) {
	f := newAPIFixture(t)
	access, refresh := f.register(t)
	f.db.Close()
	for _, r := range []*httptest.ResponseRecorder{f.request("GET", "/auth/me", nil, access), f.request("POST", "/auth/refresh", nil, refresh), f.request("POST", "/auth/logout", nil, refresh), f.request("POST", "/auth/login", loginCredentials("user@example.com", testPassword))} {
		requireStatus(t, r, 500)
		body, _ := io.ReadAll(r.Result().Body)
		if string(body) != `{"error":"internal server error"}` || len(r.Result().Cookies()) != 0 {
			t.Fatal("database error leaked details or cleared session")
		}
	}
}
