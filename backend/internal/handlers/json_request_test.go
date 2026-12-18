package handlers

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDecodeJSONRequest(t *testing.T) {
	const valid = `{"email":"user@example.com","password":"test-password"}`
	for _, tc := range []struct {
		name, body, contentType string
		status                  int
	}{
		{"valid", valid, "application/json", 204},
		{"charset parameter", valid, "application/json; charset=utf-8", 204},
		{"trailing whitespace", valid + " \t\r\n", "application/json", 204},
		{"non-JSON leading whitespace", "\u00a0" + valid, "application/json", 400},
		{"non-JSON trailing whitespace", valid + "\u00a0", "application/json", 400},
		{"exact body limit", valid + strings.Repeat(" ", maxJSONRequestBytes-len(valid)), "application/json", 204},
		{"over body limit", valid + strings.Repeat(" ", maxJSONRequestBytes-len(valid)+1), "application/json", 413},
		{"unsupported type takes precedence", strings.Repeat("x", maxJSONRequestBytes+1), "text/plain", 415},
		{"missing content type", valid, "", 415},
		{"plain text", valid, "text/plain", 415},
		{"malformed content type", valid, "application/json; charset", 415},
		{"empty", "", "application/json", 400},
		{"whitespace only", " \t\n", "application/json", 400},
		{"null", "null", "application/json", 400},
		{"array", "[]", "application/json", 400},
		{"string", `"text"`, "application/json", 400},
		{"number", "42", "application/json", 400},
		{"boolean", "true", "application/json", 400},
		{"malformed", "{", "application/json", 400},
		{"unknown field", `{"email":"user@example.com","password":"test-password","username":"unused"}`, "application/json", 400},
		{"wrong field type", `{"email":42,"password":"test-password"}`, "application/json", 400},
		{"missing required fields", `{}`, "application/json", 400},
		{"missing password", `{"email":"user@example.com"}`, "application/json", 400},
		{"invalid email", `{"email":"invalid","password":"test-password"}`, "application/json", 400},
		{"second object", valid + " {}", "application/json", 400},
		{"second null", valid + " null", "application/json", 400},
		{"trailing garbage", valid + " broken", "application/json", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.POST("/json", func(c *gin.Context) {
				var request LoginRequest
				if !decodeJSONRequest(c, &request) {
					return
				}
				if request.Email != "user@example.com" || request.Password != "test-password" {
					t.Error("decoded fields changed")
				}
				c.Status(http.StatusNoContent)
			})
			request := httptest.NewRequest(http.MethodPost, "/json", strings.NewReader(tc.body))
			// Exercise actual reads rather than trusting a Content-Length header.
			request.ContentLength = -1
			request.Header.Set("Content-Type", tc.contentType)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("got %d %s, want %d", response.Code, response.Body.String(), tc.status)
			}
			wantBody := map[int]string{400: `{"error":"invalid request"}`, 413: `{"error":"request too large"}`, 415: `{"error":"application/json required"}`}[tc.status]
			if response.Body.String() != wantBody {
				t.Fatalf("got body %q, want %q", response.Body.String(), wantBody)
			}
		})
	}
}

type failedRequestReader struct{}

func (failedRequestReader) Read([]byte) (int, error) {
	return 0, errors.New("request body read failed")
}

func TestDecodeJSONRequestUnreadableBody(t *testing.T) {
	for _, body := range []io.ReadCloser{nil, io.NopCloser(failedRequestReader{})} {
		router := gin.New()
		router.POST("/json", func(c *gin.Context) {
			var request LoginRequest
			if decodeJSONRequest(c, &request) {
				t.Error("unreadable body accepted")
			}
		})
		request := httptest.NewRequest(http.MethodPost, "/json", nil)
		request.Body = body
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != 400 || response.Body.String() != `{"error":"invalid request"}` {
			t.Fatalf("unexpected body-read response: %d %s", response.Code, response.Body.String())
		}
	}
}
