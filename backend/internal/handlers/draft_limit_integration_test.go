//go:build integration

package handlers

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
)

func TestDraftLimitSerializesAdmissionAndAllowsReplayAndEditing(t *testing.T) {
	f := newAPIFixture(t)
	access, p := draftPlatform(t, f)
	path := fmt.Sprintf("/platforms/%d/content", p.ID)
	f.exec(t, `INSERT INTO contents(platform_id,content_type,status,title,slug)
		SELECT $1,'VIDEO','DRAFT','Existing','existing-'||n FROM generate_series(1,19)n`, p.ID)
	keys := []string{"01234567-89ab-cdef-0123-456789abcde1", "01234567-89ab-cdef-0123-456789abcde2"}
	type result struct {
		key string
		r   *httptest.ResponseRecorder
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for _, key := range keys {
		go func() {
			<-start
			results <- result{key, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, key, access)}
		}()
	}
	close(start)
	var winner, loser string
	var id int64
	counts := map[int]int{}
	for range 2 {
		got := <-results
		counts[got.r.Code]++
		switch got.r.Code {
		case 201:
			winner = got.key
			id = decodedContent(t, got.r).ID
		case 409:
			loser = got.key
		default:
			t.Fatal(got.r.Body.String())
		}
	}
	if counts[201] != 1 || counts[409] != 1 || f.count(t, "SELECT count(*) FROM contents WHERE status='DRAFT'") != 20 || f.count(t, "SELECT count(*) FROM content_draft_creation_requests") != 1 {
		t.Fatal("draft cap was not atomic")
	}
	requireStatus(t, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, winner, access), 200)
	requireStatus(t, f.draftRequest("PATCH", fmt.Sprintf("/content/%d", id), `{"expectedContentVersion":1,"title":"Edit at capacity"}`, "", access), 200)
	r := f.draftRequest("GET", path, "", "", access)
	requireStatus(t, r, 200)
	var stats struct {
		DraftCount int `json:"draftCount"`
		DraftLimit int `json:"draftLimit"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &stats); err != nil || stats.DraftCount != 20 || stats.DraftLimit != 20 {
		t.Fatal("incorrect count/limit response")
	}
	requireStatus(t, f.draftRequest("DELETE", "/content/1", `{"expectedContentVersion":1}`, "", access), 204)
	requireStatus(t, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, loser, access), 201)
	if f.count(t, "SELECT count(*) FROM contents WHERE status='DRAFT'") != 20 {
		t.Fatal("discard did not free exactly one slot")
	}
}

func TestPlatformDraftLimitCountsOtherContentKinds(t *testing.T) {
	f := newAPIFixture(t)
	access, p := draftPlatform(t, f)
	path := fmt.Sprintf("/platforms/%d/content", p.ID)
	f.exec(t, `INSERT INTO contents(platform_id,content_type,status,title,slug)
		SELECT $1,'ARTICLE','DRAFT','Other kind','article-'||n FROM generate_series(1,20)n`, p.ID)
	requireStatus(t, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access), 409)
	if f.count(t, "SELECT count(*) FROM content_draft_creation_requests") != 0 {
		t.Fatal("rejected request consumed an idempotency key")
	}
}

func TestDraftDiscardVersionRetriesAndRetainedMedia(t *testing.T) {
	f := newAPIFixture(t)
	access, p := draftPlatform(t, f)
	path := fmt.Sprintf("/platforms/%d/content", p.ID)
	r := f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access)
	requireStatus(t, r, 201)
	id := decodedContent(t, r).ID
	detail := fmt.Sprintf("/content/%d", id)
	f.exec(t, `INSERT INTO media_assets(platform_id,media_kind,original_filename,mime_type) VALUES ($1,'VIDEO','source.mp4','video/mp4')`, p.ID)
	f.exec(t, `INSERT INTO content_assets(platform_id,content_id,media_asset_id,asset_role) VALUES ($1,$2,1,'PRIMARY')`, p.ID, id)
	requireStatus(t, f.draftRequest("PATCH", detail, `{"expectedContentVersion":1,"title":"Current"}`, "", access), 200)
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":1}`, "", access), 409)
	f.exec(t, "UPDATE platforms SET status='inactive'")
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":2}`, "", access), 403)
	f.exec(t, "UPDATE platforms SET status='active'")
	otherResponse := f.request("POST", "/auth/register", credentials("delete-other@example.com", "delete-other", testPassword))
	requireStatus(t, otherResponse, 201)
	other := responseCookie(t, otherResponse, "access_token")
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":2}`, "", other), 403)
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":2}`, "", nil), 401)
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":2}`, "", access), 204)
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":2}`, "", access), 204)
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":1}`, "", access), 409)
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":2}`, "", other), 403)
	requireStatus(t, f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access), 404)
	if f.count(t, "SELECT count(*) FROM contents") != 0 || f.count(t, "SELECT count(*) FROM content_assets") != 0 || f.count(t, "SELECT count(*) FROM media_assets") != 1 || f.count(t, "SELECT count(*) FROM content_draft_deletions") != 1 {
		t.Fatal("discard changed media or lost deletion proof")
	}
}

func TestDraftDiscardRollsBackAndRechecksCurrentState(t *testing.T) {
	f := newAPIFixture(t)
	access, p := draftPlatform(t, f)
	path := fmt.Sprintf("/platforms/%d/content", p.ID)
	r := f.draftRequest("POST", path, `{"contentType":"VIDEO"}`, draftTestKey, access)
	requireStatus(t, r, 201)
	detail := fmt.Sprintf("/content/%d", decodedContent(t, r).ID)
	f.exec(t, `CREATE FUNCTION fail_discard() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected discard failure'; END $$`)
	f.exec(t, `CREATE TRIGGER reject_discard BEFORE DELETE ON contents FOR EACH ROW EXECUTE FUNCTION fail_discard()`)
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":1}`, "", access), 500)
	if f.count(t, "SELECT count(*) FROM contents") != 1 || f.count(t, "SELECT count(*) FROM content_draft_deletions") != 0 {
		t.Fatal("partial discard committed")
	}
	f.exec(t, "DROP TRIGGER reject_discard ON contents")
	f.exec(t, "UPDATE contents SET status='ARCHIVED',archived_at=now()")
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":1}`, "", access), 409)
	f.exec(t, "UPDATE contents SET status='DRAFT',archived_at=null")
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":0}`, "", access), 422)
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":1,"status":"DRAFT"}`, "", access), 400)
	requireStatus(t, f.draftRequest("DELETE", detail, `{"expectedContentVersion":1}`, "", access), 204)
}
