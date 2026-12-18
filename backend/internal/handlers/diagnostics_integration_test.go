//go:build integration

package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requireRequestDiagnostics(t *testing.T, f *apiFixture, response *httptest.ResponseRecorder, operation, kind string) {
	t.Helper()
	id := response.Header().Get("X-Request-ID")
	if id == "" {
		t.Fatal("response has no request ID")
	}
	decoder := json.NewDecoder(bytes.NewReader(f.logs.Bytes()))
	var failures, completions int
	for {
		var record map[string]any
		if err := decoder.Decode(&record); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if record["request_id"] != id {
			continue
		}
		switch record["level"] {
		case "ERROR":
			failures++
			if record["operation"] != operation || record["error_kind"] != kind {
				t.Fatalf("wrong failure attributes: %v", record)
			}
		case "INFO":
			completions++
			if record["status"] != float64(response.Code) {
				t.Fatalf("wrong completion status: %v", record)
			}
		}
	}
	wantFailures := 0
	if operation != "" {
		wantFailures = 1
	}
	if failures != wantFailures || completions != 1 {
		t.Fatalf("got %d failures and %d completions; want %d and 1", failures, completions, wantFailures)
	}
}

func TestAuthDatabaseFailureDiagnostics(t *testing.T) {
	f := newAPIFixture(t)
	access, refresh := f.register(t)
	f.db.Close()
	for _, tc := range []struct {
		method, path, operation string
		body                    []byte
		cookie                  *http.Cookie
	}{
		{http.MethodPost, "/auth/register", "auth.register", credentials("new@example.com", "new", testPassword), nil},
		{http.MethodPost, "/auth/login", "auth.login", loginCredentials("user@example.com", testPassword), nil},
		{http.MethodGet, "/auth/me", "auth.me", nil, access},
		{http.MethodPost, "/auth/refresh", "auth.refresh", nil, refresh},
		{http.MethodPost, "/auth/logout", "auth.logout", nil, refresh},
		{http.MethodGet, "/me/platform", "auth.require_active_user", nil, access},
		{http.MethodGet, "/public/platforms/example", "platform.public", nil, nil},
	} {
		t.Run(tc.operation, func(t *testing.T) {
			var cookies []*http.Cookie
			if tc.cookie != nil {
				cookies = append(cookies, tc.cookie)
			}
			response := f.request(tc.method, tc.path, tc.body, cookies...)
			requireStatus(t, response, http.StatusInternalServerError)
			if response.Body.String() != `{"error":"internal server error"}` || len(response.Result().Cookies()) != 0 {
				t.Fatal("error details leaked or cookies changed")
			}
			requireRequestDiagnostics(t, f, response, tc.operation, "pool_closed")
		})
	}
	for _, secret := range []string{testPassword, access.Value, refresh.Value} {
		if strings.Contains(f.logs.String(), secret) {
			t.Fatal("request secret leaked into logs")
		}
	}
	ready := f.request(http.MethodGet, "/ready", nil)
	requireStatus(t, ready, http.StatusServiceUnavailable)
	requireRequestDiagnostics(t, f, ready, "", "")
}

func TestPlatformHandlerDatabaseFailureDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		method, path, operation string
		body                    []byte
	}{
		{http.MethodPost, "/platforms", "platform.create", platformBody("New", "new")},
		{http.MethodGet, "/me/platform", "platform.owned", nil},
		{http.MethodPatch, "/me/platform", "platform.update", []byte(`{"name":"Changed"}`)},
	} {
		t.Run(tc.operation, func(t *testing.T) {
			f := newAPIFixture(t)
			access, _ := f.register(t)
			// Keep access authentication working; fail only the platform repository.
			f.exec(t, "ALTER TABLE platforms RENAME TO unavailable_platforms")
			response := f.request(tc.method, tc.path, tc.body, access)
			requireStatus(t, response, http.StatusInternalServerError)
			if response.Body.String() != `{"error":"internal server error"}` || len(response.Result().Cookies()) != 0 {
				t.Fatal("error details leaked or cookies changed")
			}
			requireRequestDiagnostics(t, f, response, tc.operation, "postgresql")
		})
	}
}

func TestExpectedResponsesOnlyLogCompletion(t *testing.T) {
	f := newAPIFixture(t)
	access, _ := f.register(t)
	for _, response := range []*httptest.ResponseRecorder{
		f.request(http.MethodGet, "/live", nil),
		f.request(http.MethodGet, "/ready", nil),
		f.request(http.MethodPost, "/auth/register", credentials("bad", "user", testPassword)),
		f.request(http.MethodPost, "/auth/register", credentials("user@example.com", "other", testPassword)),
		f.request(http.MethodPost, "/auth/login", loginCredentials("user@example.com", "wrong-password")),
		f.request(http.MethodGet, "/me/platform", nil, access),
	} {
		requireRequestDiagnostics(t, f, response, "", "")
	}
}
