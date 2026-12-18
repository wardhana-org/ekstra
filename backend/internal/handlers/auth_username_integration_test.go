//go:build integration

package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestAuthRegistrationUsernameLength(t *testing.T) {
	for _, tc := range []struct {
		name, username, stored string
		status                 int
	}{
		{"32 ASCII characters", strings.Repeat("a", 32), strings.Repeat("a", 32), http.StatusCreated},
		{"32 multibyte characters", strings.Repeat("密", 32), strings.Repeat("密", 32), http.StatusCreated},
		{"32 supplementary characters", strings.Repeat("😀", 32), strings.Repeat("😀", 32), http.StatusCreated},
		{"trimmed 32 characters", " \t" + strings.Repeat("a", 32) + "\n ", strings.Repeat("a", 32), http.StatusCreated},
		{"33 ASCII characters", strings.Repeat("a", 33), "", http.StatusBadRequest},
		{"33 multibyte characters", strings.Repeat("密", 33), "", http.StatusBadRequest},
		{"33 supplementary characters", strings.Repeat("😀", 33), "", http.StatusBadRequest},
		{"trimmed but still 33 characters", " " + strings.Repeat("a", 33) + " ", "", http.StatusBadRequest},
		{"101 characters", strings.Repeat("a", 101), "", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newAPIFixture(t)
			response := f.request(http.MethodPost, "/auth/register", credentials("boundary@example.com", tc.username, testPassword))
			requireStatus(t, response, tc.status)
			if tc.status == http.StatusBadRequest {
				if response.Body.String() != `{"error":"username must be 32 characters or fewer"}` {
					t.Fatalf("unexpected validation response: %s", response.Body.String())
				}
				if len(response.Result().Cookies()) != 0 {
					t.Fatal("invalid username issued cookies")
				}
				requireRegistrationRecordCounts(t, f, 0)
				return
			}

			requireRegistrationRecordCounts(t, f, 1)
			if f.count(t, "SELECT count(*) FROM users WHERE username=$1", tc.stored) != 1 {
				t.Fatal("username was not stored trimmed")
			}
			var body RegisterResponse
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.User.Username != tc.stored {
				t.Fatalf("response username %q, want %q", body.User.Username, tc.stored)
			}
			access := responseCookie(t, response, "access_token")
			responseCookie(t, response, "refresh_token")
			requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, access), http.StatusOK)
		})
	}
}

func TestAuthExistingLongUsernameCanStillLogIn(t *testing.T) {
	f := newAPIFixture(t)
	access, _ := f.register(t)
	// Simulate an account created before the registration limit was reduced.
	f.exec(t, "UPDATE users SET username=$1", strings.Repeat("a", 40))
	login := f.request(http.MethodPost, "/auth/login", loginCredentials("user@example.com", testPassword))
	requireStatus(t, login, http.StatusOK)
	requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, access), http.StatusOK)
	requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, responseCookie(t, login, "access_token")), http.StatusOK)
}
