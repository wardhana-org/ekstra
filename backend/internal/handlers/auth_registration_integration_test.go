//go:build integration

package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wardhana-org/ekstra/backend/internal/auth"
)

func TestAuthRegistrationFailureRollsBackAndCanRetry(t *testing.T) {
	for _, tc := range []struct {
		name, table, condition string
	}{
		{"password provider", "user_auth_providers", ""},
		{"session", "auth_sessions", ""},
		{"access token", "auth_tokens", "WHEN (NEW.token_type = 'access')"},
		{"refresh token", "auth_tokens", "WHEN (NEW.token_type = 'refresh')"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newAPIFixture(t)
			// Each fixture owns its database; these triggers never reach application databases.
			f.exec(t, fmt.Sprintf(`
				CREATE FUNCTION fail_registration_insert() RETURNS trigger
				LANGUAGE plpgsql AS $$
				BEGIN
					RAISE EXCEPTION 'registration insert blocked';
				END;
				$$;
				CREATE TRIGGER fail_registration_insert BEFORE INSERT ON %s
				FOR EACH ROW %s EXECUTE FUNCTION fail_registration_insert();
			`, tc.table, tc.condition))

			body := credentials("retry@example.com", "retryuser", testPassword)
			failed := f.request(http.MethodPost, "/auth/register", body)
			requireStatus(t, failed, http.StatusInternalServerError)
			requireRequestDiagnostics(t, f, failed, "auth.register", "postgresql")
			if failed.Body.String() != `{"error":"internal server error"}` {
				t.Fatalf("unexpected registration failure: %s", failed.Body.String())
			}
			if len(failed.Result().Cookies()) != 0 {
				t.Fatal("failed registration issued cookies")
			}
			requireRegistrationRecordCounts(t, f, 0)

			f.exec(t, "DROP TRIGGER fail_registration_insert ON "+tc.table)
			f.exec(t, "DROP FUNCTION fail_registration_insert()")
			retried := f.request(http.MethodPost, "/auth/register", body)
			requireStatus(t, retried, http.StatusCreated)
			requireRegistrationRecordCounts(t, f, 1)
			access := responseCookie(t, retried, "access_token")
			refresh := responseCookie(t, retried, "refresh_token")
			for _, cookie := range []*http.Cookie{access, refresh} {
				if f.count(t, "SELECT count(*) FROM auth_tokens WHERE token_hash=$1", auth.HashToken(cookie.Value)) != 1 {
					t.Fatal("retry did not persist a token hash")
				}
			}
			requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, access), http.StatusOK)
		})
	}
}

func TestAuthConcurrentRegistrationsCreateOneAccount(t *testing.T) {
	for _, tc := range []struct {
		name   string
		bodies [2][]byte
	}{
		{"same email", [2][]byte{
			credentials("shared@example.com", "firstuser", testPassword),
			credentials("SHARED@example.com", "seconduser", testPassword),
		}},
		{"same username", [2][]byte{
			credentials("first@example.com", "shareduser", testPassword),
			credentials("second@example.com", "shareduser", testPassword),
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newAPIFixture(t)
			start := make(chan struct{})
			responses := make(chan *httptest.ResponseRecorder, len(tc.bodies))
			for _, body := range tc.bodies {
				go func() {
					<-start
					responses <- f.request(http.MethodPost, "/auth/register", body)
				}()
			}
			close(start)

			// Drain both requests before assertions so fixture cleanup cannot race a writer.
			completed := [2]*httptest.ResponseRecorder{<-responses, <-responses}
			var winner, loser *httptest.ResponseRecorder
			for _, response := range completed {
				switch response.Code {
				case http.StatusCreated:
					if winner != nil {
						t.Fatal("both registrations succeeded")
					}
					winner = response
				case http.StatusConflict:
					if loser != nil {
						t.Fatal("both registrations failed with conflicts")
					}
					loser = response
				default:
					t.Fatalf("unexpected registration response: %d %s", response.Code, response.Body.String())
				}
			}
			if winner == nil || loser == nil {
				t.Fatal("expected one created account and one conflict")
			}
			if len(loser.Result().Cookies()) != 0 {
				t.Fatal("conflicting registration issued cookies")
			}
			requireRegistrationRecordCounts(t, f, 1)
			access := responseCookie(t, winner, "access_token")
			responseCookie(t, winner, "refresh_token")
			requireStatus(t, f.request(http.MethodGet, "/auth/me", nil, access), http.StatusOK)
		})
	}
}

func requireRegistrationRecordCounts(t *testing.T, f *apiFixture, accounts int) {
	t.Helper()
	for _, table := range []string{"users", "user_auth_providers", "auth_sessions", "auth_tokens"} {
		want := accounts
		if table == "auth_tokens" {
			want *= 2
		}
		if got := f.count(t, "SELECT count(*) FROM "+table); got != want {
			t.Errorf("%s has %d records, want %d", table, got, want)
		}
	}
}
