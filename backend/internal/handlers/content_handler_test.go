package handlers

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/wardhana-org/ekstra/backend/internal/middleware"
	"github.com/wardhana-org/ekstra/backend/internal/services"
)

func TestUnconfirmedDraftWriteReturnsSafeRetryableResponse(t *testing.T) {
	var logs bytes.Buffer
	router := gin.New()
	router.Use(middleware.RequestDiagnostics(slog.New(slog.NewJSONHandler(&logs, nil))))
	router.POST("/draft", func(c *gin.Context) {
		writeContentError(c, "content.create", errors.Join(services.ErrContentPending, errors.New("private request details")))
	})
	r := httptest.NewRecorder()
	router.ServeHTTP(r, httptest.NewRequest("POST", "/draft", nil))
	if r.Code != http.StatusServiceUnavailable || r.Header().Get("X-Request-ID") == "" || len(r.Result().Cookies()) != 0 {
		t.Fatal("unconfirmed response contract incorrect")
	}
	if !strings.Contains(r.Body.String(), "could not be confirmed") || strings.Contains(r.Body.String()+logs.String(), "private request details") {
		t.Fatal("unconfirmed response leaked diagnostics")
	}
	if !strings.Contains(logs.String(), `"operation":"content.create"`) {
		t.Fatal("missing failure context")
	}
}
