//go:build integration

package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wardhana-org/ekstra/backend/internal/models"
)

const draftTestKey = "01234567-89ab-cdef-0123-456789abcdef"

func (f *apiFixture) draftRequest(method, path, body, key string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	return f.serve(req)
}

func decodedContent(t *testing.T, r *httptest.ResponseRecorder) models.ContentDraft {
	t.Helper()
	var body struct {
		Content models.ContentDraft `json:"content"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Content
}

func draftPlatform(t *testing.T, f *apiFixture) (*http.Cookie, models.Platform) {
	t.Helper()
	access, _ := f.register(t)
	r := f.request("POST", "/platforms", platformBody("Studio", "studio"), access)
	requireStatus(t, r, 201)
	return access, decodedPlatform(t, r)
}

func TestVideoDraftLifecycleAndVersions(t *testing.T) {
	f := newAPIFixture(t)
	access, p := draftPlatform(t, f)
	path := fmt.Sprintf("/platforms/%d/content", p.ID)
	r := f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access)
	requireStatus(t, r, 201)
	c := decodedContent(t, r)
	detail := fmt.Sprintf("/content/%d", c.ID)
	if c.Title != "Untitled video" || c.Summary != nil || c.Status != "DRAFT" || c.ContentType != "VIDEO" || c.Version != 1 || c.Slug != fmt.Sprintf("video-%d", c.ID) {
		t.Fatalf("incorrect defaults: %+v", c)
	}
	for _, table := range []string{"media_assets", "content_assets", "content_access_policies"} {
		if f.count(t, "SELECT count(*) FROM "+table) != 0 {
			t.Fatal("draft created unrelated records")
		}
	}
	r = f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, strings.ToUpper(draftTestKey), access)
	requireStatus(t, r, 200)
	if decodedContent(t, r).ID != c.ID || f.count(t, "SELECT count(*) FROM contents") != 1 || f.count(t, "SELECT count(*) FROM content_draft_creation_requests") != 1 {
		t.Fatal("replay duplicated draft")
	}
	r = f.draftRequest("PATCH", detail, `{"expectedContentVersion":1,"title":" Edited ","summary":" <script>text</script> "}`, "", access)
	requireStatus(t, r, 200)
	c = decodedContent(t, r)
	if c.Title != "Edited" || c.Summary == nil || *c.Summary != "<script>text</script>" || c.Version != 2 {
		t.Fatal("metadata update incorrect")
	}
	r = f.draftRequest("PATCH", detail, `{"expectedContentVersion":2,"title":"Edited"}`, "", access)
	requireStatus(t, r, 200)
	if got := decodedContent(t, r); got.Version != 2 || !got.UpdatedAt.Equal(c.UpdatedAt) {
		t.Fatal("no-op advanced version/time")
	}
	requireStatus(t, f.draftRequest("PATCH", detail, `{"expectedContentVersion":1,"title":"stale"}`, "", access), 409)
	r = f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access)
	requireStatus(t, r, 200)
	if got := decodedContent(t, r); got.ID != c.ID || got.Version != 2 || got.Title != "Edited" {
		t.Fatal("replay reset edited draft")
	}
	r = f.draftRequest("PATCH", detail, `{"expectedContentVersion":2,"summary":null}`, "", access)
	requireStatus(t, r, 200)
	if got := decodedContent(t, r); got.Summary != nil || got.Title != "Edited" || got.Version != 3 {
		t.Fatal("clear changed unrelated fields")
	}
	for _, title := range []string{strings.Repeat("😀", 256), " ", "bad\x00title"} {
		body, _ := json.Marshal(map[string]any{"expectedContentVersion": 3, "title": title})
		requireStatus(t, f.draftRequest("PATCH", detail, string(body), "", access), 422)
	}
	body, _ := json.Marshal(map[string]any{"expectedContentVersion": 3, "title": strings.Repeat("😀", 255)})
	requireStatus(t, f.draftRequest("PATCH", detail, string(body), "", access), 200)
	for _, body := range []string{`{"expectedContentVersion":4,"title":null}`, `{"expectedContentVersion":4,"summary":12}`, `{"expectedContentVersion":4,"status":"PUBLISHED"}`, `{"expectedContentVersion":4,"title":"x"} {}`} {
		requireStatus(t, f.draftRequest("PATCH", detail, body, "", access), 400)
	}
	requireStatus(t, f.draftRequest("PATCH", detail, `{"expectedContentVersion":4}`, "", access), 422)
	requireStatus(t, f.draftRequest("PATCH", detail, `{"expectedContentVersion":4,"summary":"`+strings.Repeat("x", 64*1024)+`"}`, "", access), 413)
	f.exec(t, "DELETE FROM contents WHERE id=$1", c.ID)
	requireStatus(t, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access), 404)
	if f.count(t, "SELECT count(*) FROM contents") != 0 || f.count(t, "SELECT count(*) FROM content_draft_creation_requests") != 1 {
		t.Fatal("deleted identity resurrected")
	}
}

func TestDraftAuthorizationAndInactivePlatforms(t *testing.T) {
	f := newAPIFixture(t)
	access, p := draftPlatform(t, f)
	path := fmt.Sprintf("/platforms/%d/content", p.ID)
	r := f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access)
	requireStatus(t, r, 201)
	detail := fmt.Sprintf("/content/%d", decodedContent(t, r).ID)
	second := f.request("POST", "/auth/register", credentials("other@example.com", "other", testPassword))
	requireStatus(t, second, 201)
	other := responseCookie(t, second, "access_token")
	for _, cookie := range []*http.Cookie{nil, other} {
		status := 403
		if cookie == nil {
			status = 401
		}
		requireStatus(t, f.draftRequest("GET", path, "", "", cookie), status)
		requireStatus(t, f.draftRequest("GET", detail, "", "", cookie), status)
		requireStatus(t, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, cookie), status)
		requireStatus(t, f.draftRequest("PATCH", detail, `{"expectedContentVersion":1,"title":"Attack"}`, "", cookie), status)
	}
	f.exec(t, "UPDATE platforms SET status='inactive',is_public=true WHERE id=$1", p.ID)
	requireStatus(t, f.draftRequest("GET", path, "", "", access), 200)
	requireStatus(t, f.draftRequest("GET", detail, "", "", access), 200)
	requireStatus(t, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access), 403)
	requireStatus(t, f.draftRequest("PATCH", detail, `{"expectedContentVersion":1,"title":"Blocked"}`, "", access), 403)
	requireStatus(t, f.request("GET", "/public/platforms/studio", nil), 404)
	if f.count(t, "SELECT count(*) FROM contents WHERE title='Untitled video' AND version=1") != 1 {
		t.Fatal("inactive write changed draft")
	}
	f.exec(t, "UPDATE platforms SET status='active' WHERE id=$1", p.ID)
	requireStatus(t, f.draftRequest("PATCH", detail, `{"expectedContentVersion":1,"title":"Active public platform"}`, "", access), 200)
	f.exec(t, "UPDATE contents SET status='ARCHIVED',archived_at=now()")
	requireStatus(t, f.draftRequest("PATCH", detail, `{"expectedContentVersion":2,"title":"Wrong state"}`, "", access), 409)
	requireStatus(t, f.draftRequest("GET", "/content/999999", "", "", access), 404)
	f.exec(t, "UPDATE users SET status='suspended' WHERE email='user@example.com'")
	requireStatus(t, f.draftRequest("GET", path, "", "", access), 403)
}

func TestDraftCreationRollbackAndRetry(t *testing.T) {
	for _, table := range []string{"contents", "content_draft_creation_requests"} {
		t.Run(table, func(t *testing.T) {
			f := newAPIFixture(t)
			access, p := draftPlatform(t, f)
			path := fmt.Sprintf("/platforms/%d/content", p.ID)
			f.exec(t, `CREATE FUNCTION fail_draft_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected draft failure'; END $$`)
			f.exec(t, "CREATE TRIGGER reject_draft BEFORE INSERT ON "+table+" FOR EACH ROW EXECUTE FUNCTION fail_draft_insert()")
			r := f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access)
			requireStatus(t, r, 500)
			if r.Body.String() != "{\"error\":\"internal server error\"}" || len(r.Result().Cookies()) != 0 {
				t.Fatal("unsafe failure response")
			}
			if f.count(t, "SELECT count(*) FROM contents") != 0 || f.count(t, "SELECT count(*) FROM content_draft_creation_requests") != 0 {
				t.Fatal("partial creation committed")
			}
			if !strings.Contains(f.logs.String(), `"operation":"content.create"`) {
				t.Fatal("missing operation diagnostic")
			}
			f.exec(t, "DROP TRIGGER reject_draft ON "+table)
			requireStatus(t, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access), 201)
		})
	}
}

func TestConcurrentDraftCreationAndEdits(t *testing.T) {
	f := newAPIFixture(t)
	access, p := draftPlatform(t, f)
	path := fmt.Sprintf("/platforms/%d/content", p.ID)
	start := make(chan struct{})
	responses := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() {
			<-start
			responses <- f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access)
		}()
	}
	close(start)
	counts := map[int]int{}
	var id int64
	for range 2 {
		r := <-responses
		counts[r.Code]++
		if r.Code != 200 && r.Code != 201 {
			t.Fatal(r.Body.String())
		}
		got := decodedContent(t, r)
		if id != 0 && id != got.ID {
			t.Fatal("different creation identities")
		}
		id = got.ID
	}
	if counts[200] != 1 || counts[201] != 1 || f.count(t, "SELECT count(*) FROM contents") != 1 {
		t.Fatal("creation not serialized")
	}
	start = make(chan struct{})
	detail := fmt.Sprintf("/content/%d", id)
	for i := range 2 {
		go func() {
			<-start
			responses <- f.draftRequest("PATCH", detail, fmt.Sprintf(`{"expectedContentVersion":1,"title":"Edit %d"}`, i), "", access)
		}()
	}
	close(start)
	counts = map[int]int{}
	for range 2 {
		r := <-responses
		counts[r.Code]++
		if r.Code != 200 && r.Code != 409 {
			t.Fatal(r.Body.String())
		}
	}
	if counts[200] != 1 || counts[409] != 1 || f.count(t, "SELECT count(*) FROM contents WHERE version=2") != 1 {
		t.Fatal("lost update/version conflict")
	}
}

func TestDraftPaginationConflictAndSlugCollision(t *testing.T) {
	f := newAPIFixtureWithDraftLimit(t, 30)
	access, p := draftPlatform(t, f)
	path := fmt.Sprintf("/platforms/%d/content", p.ID)
	f.exec(t, `INSERT INTO contents(platform_id,content_type,status,title,slug) SELECT $1,'VIDEO','DRAFT','Draft '||n,'seed-'||n FROM generate_series(1,22) n`, p.ID)
	r := f.draftRequest("GET", path, "", "", access)
	requireStatus(t, r, 200)
	var page models.ContentDraftPage
	if err := json.Unmarshal(r.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Contents) != 20 || page.NextCursor == nil || page.Contents[0].ID <= page.Contents[19].ID {
		t.Fatal("bad first page")
	}
	r = f.draftRequest("GET", fmt.Sprintf("%s?beforeId=%d", path, *page.NextCursor), "", "", access)
	requireStatus(t, r, 200)
	if err := json.Unmarshal(r.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Contents) != 2 || page.NextCursor != nil {
		t.Fatal("bad older page")
	}
	for _, query := range []string{"?beforeId=0", "?beforeId=bad", "?beforeId=1&beforeId=2"} {
		requireStatus(t, f.draftRequest("GET", path+query, "", "", access), 400)
	}
	// Force the next generated default slug to collide with an existing post.
	f.exec(t, "UPDATE contents SET slug='video-23' WHERE id=1")
	r = f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access)
	requireStatus(t, r, 201)
	if c := decodedContent(t, r); c.ID != 23 || !strings.HasPrefix(c.Slug, "video-23-") {
		t.Fatal("slug collision not resolved")
	}
	f.exec(t, "UPDATE content_draft_creation_requests SET request_hash=repeat('0',64)")
	requireStatus(t, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access), 409)
	for _, body := range []string{`{"contentType":"VIDEO","title":"extra"}`, `{"contentType":"VIDEO"} {}`, `null`} {
		requireStatus(t, f.draftRequest("POST", path, body, draftTestKey, access), 400)
	}
	requireStatus(t, f.draftRequest("POST", path, `{"contentType":"ARTICLE"}`, draftTestKey, access), 422)
	requireStatus(t, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, "bad", access), 422)
	req := httptest.NewRequest("POST", path, strings.NewReader(`{"contentType":"VIDEO"}`))
	req.AddCookie(access)
	req.Header.Set("Content-Type", "text/plain")
	requireStatus(t, f.serve(req), 415)
	req = httptest.NewRequest("POST", path, strings.NewReader(`{"contentType":"VIDEO"}`))
	req.AddCookie(access)
	req.Header.Set("Origin", "https://attacker.example")
	req.Header.Set("Content-Type", "application/json")
	requireStatus(t, f.serve(req), 403)
}
