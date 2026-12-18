//go:build integration

package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCrossSiteMutationsDoNotChangeState(t *testing.T) {
	f := newAPIFixture(t)
	access, refresh := f.register(t)
	for _, tc := range []struct {
		method, path string
		body         []byte
	}{
		{http.MethodPost, "/auth/login", loginCredentials("user@example.com", testPassword)},
		{http.MethodPost, "/auth/register", credentials("other@example.com", "other", testPassword)},
		{http.MethodPost, "/auth/refresh", nil},
		{http.MethodPost, "/auth/logout", nil},
		{http.MethodPost, "/platforms", platformBody("Rejected", "rejected")},
	} {
		t.Run(tc.path, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, bytes.NewReader(tc.body))
			request.Header.Set("Sec-Fetch-Site", "cross-site")
			if tc.body != nil {
				request.Header.Set("Content-Type", "application/json")
			}
			request.AddCookie(access)
			request.AddCookie(refresh)
			response := f.serve(request)
			requireStatus(t, response, http.StatusForbidden)
			if len(response.Result().Cookies()) != 0 {
				t.Fatal("rejected request changed cookies")
			}
		})
	}
	for _, check := range []struct {
		query string
		want  int
	}{
		{"SELECT count(*) FROM users", 1},
		{"SELECT count(*) FROM auth_sessions", 1},
		{"SELECT count(*) FROM auth_sessions WHERE revoked_at IS NOT NULL", 0},
		{"SELECT count(*) FROM auth_tokens", 2},
		{"SELECT count(*) FROM auth_tokens WHERE revoked_at IS NOT NULL", 0},
		{"SELECT count(*) FROM platforms", 0},
	} {
		if count := f.count(t, check.query); count != check.want {
			t.Errorf("%s returned %d, want %d", check.query, count, check.want)
		}
	}

	requireStatus(t, f.request(http.MethodPost, "/platforms", platformBody("Private", "private"), access), http.StatusCreated)
	request := httptest.NewRequest(http.MethodPatch, "/me/platform", bytes.NewBufferString(`{"is_public":true}`))
	request.Header.Set("Origin", "http://other.example.test")
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(access)
	requireStatus(t, f.serve(request), http.StatusForbidden)
	requireStatus(t, f.request(http.MethodGet, "/public/platforms/private", nil), http.StatusNotFound)
}

func TestAuthJSONContentType(t *testing.T) {
	f := newAPIFixture(t)
	for _, path := range []string{"/auth/login", "/auth/register"} {
		authBody := credentials("user@example.com", "testuser", testPassword)
		if path == "/auth/login" {
			authBody = loginCredentials("user@example.com", testPassword)
		}
		for _, contentType := range []string{"", "text/plain", "application/json; charset"} {
			request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(authBody))
			if contentType != "" {
				request.Header.Set("Content-Type", contentType)
			}
			response := f.serve(request)
			requireStatus(t, response, http.StatusUnsupportedMediaType)
			if len(response.Result().Cookies()) != 0 {
				t.Fatal("unsupported content type changed cookies")
			}
		}
	}
	if f.count(t, "SELECT count(*) FROM users") != 0 {
		t.Fatal("unsupported content type created a user")
	}
	request := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(credentials("user@example.com", "testuser", testPassword)))
	request.Header.Set("Content-Type", "application/json; charset=utf-8")
	requireStatus(t, f.serve(request), http.StatusCreated)
}
