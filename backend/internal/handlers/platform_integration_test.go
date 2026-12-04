//go:build integration

package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wardhana-org/ekstra/backend/internal/auth"
	"github.com/wardhana-org/ekstra/backend/internal/models"
)

func platformBody(name, slug string) []byte {
	data, _ := json.Marshal(map[string]string{"name": name, "slug": slug, "description": " My creative work "})
	return data
}

func decodedPlatform(t *testing.T, r *httptest.ResponseRecorder) models.Platform {
	t.Helper()
	var body struct {
		Platform models.Platform `json:"platform"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Platform
}

func TestPlatformCreateEditAndPublicVisibility(t *testing.T) {
	f := newAPIFixture(t)
	access, _ := f.register(t)
	requireStatus(t, f.request("GET", "/me/platform", nil, access), 404)
	r := f.request("POST", "/platforms", platformBody(" My platform ", " My-Platform "), access)
	requireStatus(t, r, 201)
	p := decodedPlatform(t, r)
	if p.Name != "My platform" || p.Slug != "my-platform" || p.IsPublic || p.Status != "active" || p.Description == nil || *p.Description != "My creative work" {
		t.Fatal("creation defaults or normalization incorrect")
	}
	if f.count(t, "SELECT count(*) FROM users WHERE id=$1 AND email='user@example.com'", p.OwnerUserID) != 1 {
		t.Fatal("owner not derived from session")
	}
	if f.count(t, "SELECT count(*) FROM rbac_user_roles") != 0 || f.count(t, "SELECT count(*) FROM platform_operators") != 0 {
		t.Fatal("creation assigned unrelated roles")
	}
	requireStatus(t, f.request("GET", "/public/platforms/my-platform", nil), 404)
	requireStatus(t, f.request("GET", "/public/platforms/my-platform", nil, access), 404)
	r = f.request("PATCH", "/me/platform", []byte(`{"name":"Edited name","description":"line one\n<script>plain text</script>"}`), access)
	requireStatus(t, r, 200)
	p = decodedPlatform(t, r)
	if p.Name != "Edited name" || p.Slug != "my-platform" || p.IsPublic {
		t.Fatal("editing affected unrelated fields")
	}
	r = f.request("PATCH", "/me/platform", []byte(`{"is_public":true}`), access)
	requireStatus(t, r, 200)
	if decodedPlatform(t, r).Name != "Edited name" {
		t.Fatal("visibility update overwrote saved details")
	}
	r = f.request("GET", "/public/platforms/my-platform", nil)
	requireStatus(t, r, 200)
	var public map[string]map[string]json.RawMessage
	if err := json.Unmarshal(r.Body.Bytes(), &public); err != nil {
		t.Fatal(err)
	}
	fields := public["platform"]
	if len(fields) != 4 || fields["id"] == nil || fields["name"] == nil || fields["slug"] == nil || fields["description"] == nil {
		t.Fatal("public response includes private fields or omits profile data")
	}
	if r.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("public visibility can be cached")
	}
	requireStatus(t, f.request("PATCH", "/me/platform", []byte(`{"is_public":false,"description":null}`), access), 200)
	requireStatus(t, f.request("GET", "/public/platforms/my-platform", nil), 404)
	if decodedPlatform(t, f.request("GET", "/me/platform", nil, access)).Description != nil {
		t.Fatal("description was not cleared")
	}
	requireStatus(t, f.request("GET", "/public/platforms/does-not-exist", nil), 404)
}

func TestPlatformValidationAndImmutableFields(t *testing.T) {
	f := newAPIFixture(t)
	access, _ := f.register(t)
	for _, body := range [][]byte{
		[]byte("{"), []byte("null"), []byte(`{"name":"Valid","slug":"valid"} {}`),
		platformBody(" ", "valid"), platformBody(strings.Repeat("x", 256), "valid"), platformBody("Valid", "../invalid"),
		[]byte(`{"name":"Valid","slug":"valid","owner_user_id":99}`),
		[]byte(`{"name":"Valid","slug":"valid","status":"suspended"}`),
		[]byte(`{"name":"Valid","slug":"valid","is_public":true}`),
	} {
		requireStatus(t, f.request("POST", "/platforms", body, access), 400)
	}
	if f.count(t, "SELECT count(*) FROM platforms") != 0 {
		t.Fatal("invalid create wrote a platform")
	}
	requireStatus(t, f.request("POST", "/platforms", platformBody("Valid", "valid"), access), 201)
	for _, body := range []string{`{}`, `null`, `{"name":" "}`, `{"name":null}`, `{"is_public":null}`, `{"is_public":"true"}`, `{"description":{}}`, `{"slug":"changed"}`, `{"owner_user_id":99}`, `{"status":"active"}`, `{"id":99}`} {
		requireStatus(t, f.request("PATCH", "/me/platform", []byte(body), access), 400)
	}
	if f.count(t, "SELECT count(*) FROM platforms WHERE slug='valid' AND name='Valid' AND status='active' AND is_public=false") != 1 {
		t.Fatal("rejected patch changed platform")
	}
	requireStatus(t, f.request("PATCH", "/me/platform", []byte(`{"description":"`+strings.Repeat("x", 64*1024)+`"}`), access), 413)
	req := httptest.NewRequest("PATCH", "/me/platform", strings.NewReader(`{"is_public":true}`))
	req.AddCookie(access)
	req.Header.Set("Content-Type", "text/plain")
	r := httptest.NewRecorder()
	f.router.ServeHTTP(r, req)
	requireStatus(t, r, 415)
}

func TestPlatformPartialUpdateFieldPresence(t *testing.T) {
	fixture := newAPIFixture(t)
	access, _ := fixture.register(t)
	created := fixture.request("POST", "/platforms", platformBody("Original", "original"), access)
	requireStatus(t, created, http.StatusCreated)
	original := decodedPlatform(t, created)

	var payload struct {
		Platform map[string]json.RawMessage `json:"platform"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	fields := []string{"id", "owner_user_id", "name", "slug", "description", "is_public", "status", "created_at", "updated_at"}
	if len(payload.Platform) != len(fields) {
		t.Fatal("owner response fields changed")
	}
	for _, field := range fields {
		if payload.Platform[field] == nil {
			t.Fatalf("owner response omitted %s", field)
		}
	}

	cases := []struct {
		name        string
		body        string
		description string
	}{
		{"omitted description", `{"is_public":true}`, "My creative work"},
		{"null description", `{"description":null}`, ""},
		{"replacement description", `{"description":" New description "}`, "New description"},
		{"empty description", `{"description":""}`, ""},
		{"whitespace description", `{"description":" \n "}`, ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := fixture.request("PATCH", "/me/platform", []byte(testCase.body), access)
			requireStatus(t, response, http.StatusOK)
			platform := decodedPlatform(t, response)
			if platform.ID != original.ID || platform.OwnerUserID != original.OwnerUserID || platform.Name != original.Name || platform.Slug != original.Slug || !platform.IsPublic {
				t.Fatal("partial update changed an omitted field")
			}
			if testCase.description == "" {
				if platform.Description != nil {
					t.Fatal("explicit clearing did not store a null description")
				}
			} else if platform.Description == nil || *platform.Description != testCase.description {
				t.Fatal("description update semantics changed")
			}
		})
	}
}

func TestPlatformOwnerIsolationAndAccountStatus(t *testing.T) {
	f := newAPIFixture(t)
	first, refresh := f.register(t)
	requireStatus(t, f.request("POST", "/platforms", platformBody("First private", "first"), first), 201)
	other := f.request("POST", "/auth/register", credentials("second@example.com", "second", testPassword))
	requireStatus(t, other, 201)
	second := responseCookie(t, other, "access_token")
	requireStatus(t, f.request("GET", "/me/platform", nil, second), 404)
	requireStatus(t, f.request("PATCH", "/me/platform", []byte(`{"name":"Stolen"}`), second), 404)
	requireStatus(t, f.request("POST", "/platforms", platformBody("Second", "second"), second), 201)
	if decodedPlatform(t, f.request("GET", "/me/platform", nil, second)).Name != "Second" {
		t.Fatal("request loaded another owner's platform")
	}
	for _, endpoint := range []struct {
		method, path string
		body         []byte
	}{{"GET", "/me/platform", nil}, {"POST", "/platforms", platformBody("Invalid", "invalid")}, {"PATCH", "/me/platform", []byte(`{"name":"Stolen"}`)}} {
		requireStatus(t, f.request(endpoint.method, endpoint.path, endpoint.body), 401)
		requireStatus(t, f.request(endpoint.method, endpoint.path, endpoint.body, &http.Cookie{Name: "access_token", Value: refresh.Value}), 401)
	}
	f.exec(t, "UPDATE users SET status='suspended' WHERE email='user@example.com'")
	for _, method := range []string{"GET", "PATCH"} {
		requireStatus(t, f.request(method, "/me/platform", []byte(`{"name":"Blocked"}`), first), 403)
	}
	requireStatus(t, f.request("POST", "/platforms", platformBody("Blocked", "blocked"), first), 403)
	if f.count(t, "SELECT count(*) FROM platforms WHERE name='First private'") != 1 {
		t.Fatal("unauthorized request changed platform")
	}
	// Revocation and expiry remain enforced by the reusable auth middleware.
	f.exec(t, "UPDATE auth_tokens SET expires_at=now()-interval '1 second' WHERE token_hash=$1", auth.HashToken(second.Value))
	requireStatus(t, f.request("GET", "/me/platform", nil, second), 401)
}

func TestInactivePlatformIsReadOnlyAndHidden(t *testing.T) {
	f := newAPIFixture(t)
	access, _ := f.register(t)
	requireStatus(t, f.request("POST", "/platforms", platformBody("Original", "original"), access), 201)
	f.exec(t, "UPDATE platforms SET status='suspended', is_public=true")
	requireStatus(t, f.request("GET", "/me/platform", nil, access), 200)
	for _, body := range []string{`{"name":"Changed"}`, `{"is_public":false}`} {
		requireStatus(t, f.request("PATCH", "/me/platform", []byte(body), access), 403)
	}
	requireStatus(t, f.request("GET", "/public/platforms/original", nil), 404)
	if f.count(t, "SELECT count(*) FROM platforms WHERE name='Original' AND is_public=true") != 1 {
		t.Fatal("read-only platform was modified")
	}
}

func TestPlatformCreationConflicts(t *testing.T) {
	for _, sameOwner := range []bool{true, false} {
		t.Run(fmt.Sprintf("same owner %v", sameOwner), func(t *testing.T) {
			f := newAPIFixture(t)
			first, _ := f.register(t)
			second := first
			if !sameOwner {
				r := f.request("POST", "/auth/register", credentials("second@example.com", "second", testPassword))
				requireStatus(t, r, 201)
				second = responseCookie(t, r, "access_token")
			}
			start := make(chan struct{})
			results := make(chan *httptest.ResponseRecorder, 2)
			for i, cookie := range []*http.Cookie{first, second} {
				go func() {
					<-start
					slug := "shared-slug"
					if sameOwner {
						slug = fmt.Sprintf("slug-%d", i)
					}
					results <- f.request("POST", "/platforms", platformBody("Platform", slug), cookie)
				}()
			}
			close(start)
			created, conflicts := 0, 0
			for range 2 {
				r := <-results
				switch r.Code {
				case 201:
					created++
				case 409:
					conflicts++
				default:
					t.Fatalf("unexpected creation status %d: %s", r.Code, r.Body.String())
				}
			}
			if created != 1 || conflicts != 1 || f.count(t, "SELECT count(*) FROM platforms") != 1 {
				t.Fatal("creation race violated uniqueness")
			}
			// Sequential requests also return the correct conflict kind.
			if sameOwner {
				r := f.request("POST", "/platforms", platformBody("Again", "another"), first)
				requireStatus(t, r, 409)
				if !strings.Contains(r.Body.String(), "user already owns a platform") {
					t.Fatal("wrong owner conflict")
				}
			} else {
				ownerCookie := first
				if f.request("GET", "/me/platform", nil, first).Code == 200 {
					ownerCookie = second
				}
				r := f.request("POST", "/platforms", platformBody("Again", " SHARED-SLUG "), ownerCookie)
				requireStatus(t, r, 409)
				if !strings.Contains(r.Body.String(), "platform slug already in use") {
					t.Fatal("wrong slug conflict")
				}
			}
		})
	}
}

func TestPlatformDatabaseFailurePreservesSession(t *testing.T) {
	f := newAPIFixture(t)
	access, _ := f.register(t)
	f.db.Close()
	for _, request := range []struct {
		method, path string
		body         []byte
	}{
		{"GET", "/me/platform", nil}, {"POST", "/platforms", platformBody("New", "new")}, {"PATCH", "/me/platform", []byte(`{"name":"Updated"}`)}, {"GET", "/public/platforms/anything", nil},
	} {
		r := f.request(request.method, request.path, request.body, access)
		requireStatus(t, r, 500)
		if r.Body.String() != `{"error":"internal server error"}` || len(r.Result().Cookies()) != 0 {
			t.Fatal("database error leaked details or cleared session")
		}
	}
}
