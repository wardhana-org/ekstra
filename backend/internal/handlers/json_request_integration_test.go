//go:build integration

package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthStrictJSONRequests(t *testing.T) {
	for _, path := range []string{"/auth/login", "/auth/register"} {
		t.Run(path, func(t *testing.T) {
			f := newAPIFixture(t)
			access, refresh := f.register(t)
			valid := loginCredentials("user@example.com", testPassword)
			badEmail := loginCredentials("invalid", testPassword)
			if path == "/auth/register" {
				valid = credentials("new@example.com", "newuser", testPassword)
				badEmail = credentials("invalid", "newuser", testPassword)
			}
			unknownField := append([]byte(nil), valid[:len(valid)-1]...)
			unknownField = append(unknownField, []byte(`,"unsupported":"ignored"}`)...)
			for _, tc := range []struct {
				name, contentType string
				body              []byte
				status            int
			}{
				{"unknown field", "application/json", unknownField, 400},
				{"login username is unsupported", "application/json", credentials("user@example.com", "testuser", testPassword), 400},
				{"second value", "application/json", append(append([]byte(nil), valid...), []byte(" {}")...), 400},
				{"trailing garbage", "application/json", append(append([]byte(nil), valid...), []byte(" broken")...), 400},
				{"over body limit", "application/json", append(append([]byte(nil), valid...), bytes.Repeat([]byte(" "), maxJSONRequestBytes-len(valid)+1)...), 413},
				{"null", "application/json", []byte("null"), 400},
				{"missing required", "application/json", []byte(`{}`), 400},
				{"invalid email", "application/json", badEmail, 400},
				{"missing media type", "", valid, 415},
				{"unsupported media type", "text/plain", valid, 415},
			} {
				if tc.name == "login username is unsupported" {
					if path != "/auth/login" {
						continue
					}
				}
				t.Run(tc.name, func(t *testing.T) {
					request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(tc.body))
					request.ContentLength = -1
					if tc.contentType != "" {
						request.Header.Set("Content-Type", tc.contentType)
					}
					request.AddCookie(access)
					request.AddCookie(refresh)
					response := f.serve(request)
					requireStatus(t, response, tc.status)
					wantBody := map[int]string{400: `{"error":"invalid request"}`, 413: `{"error":"request too large"}`, 415: `{"error":"application/json required"}`}[tc.status]
					if response.Body.String() != wantBody || len(response.Result().Cookies()) != 0 {
						t.Fatal("rejected JSON changed response or cookies")
					}
					requireRegistrationRecordCounts(t, f, 1)
					if f.count(t, "SELECT count(*) FROM auth_sessions WHERE revoked_at IS NOT NULL") != 0 || f.count(t, "SELECT count(*) FROM auth_tokens WHERE revoked_at IS NOT NULL") != 0 {
						t.Fatal("rejected request revoked existing credentials")
					}
					requireRequestDiagnostics(t, f, response, "", "")
				})
			}
			// A valid body exactly at the transport limit must still reach the workflow.
			padded := append(append([]byte(nil), valid...), bytes.Repeat([]byte(" "), maxJSONRequestBytes-len(valid))...)
			request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(padded))
			request.Header.Set("Content-Type", "application/json; charset=utf-8")
			response := f.serve(request)
			wantStatus := http.StatusOK
			if path == "/auth/register" {
				wantStatus = http.StatusCreated
			}
			requireStatus(t, response, wantStatus)
			responseCookie(t, response, "refresh_token")
			requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, responseCookie(t, response, "access_token")), http.StatusOK)
			for _, secret := range []string{testPassword, access.Value, refresh.Value} {
				if strings.Contains(f.logs.String(), secret) {
					t.Fatal("JSON rejection leaked a credential into logs")
				}
			}
		})
	}
}
