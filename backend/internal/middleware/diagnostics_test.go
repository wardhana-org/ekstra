package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/wardhana-org/ekstra/backend/internal/diagnostics"
	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/services"
)

func diagnosticRecords(t *testing.T, output *bytes.Buffer) []map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(output.Bytes()))
	var records []map[string]any
	for {
		var record map[string]any
		if err := decoder.Decode(&record); err == io.EOF {
			return records
		} else if err != nil {
			t.Fatal(err)
		}
		records = append(records, record)
	}
}

func TestRequestDiagnosticsAndRecovery(t *testing.T) {
	const secret = "request-credential-secret"
	var output bytes.Buffer
	router := gin.New()
	router.Use(RequestDiagnostics(slog.New(slog.NewJSONHandler(&output, nil))), SafeRecovery(), ProtectAgainstCSRF())
	router.GET("/ok/:slug", func(c *gin.Context) {
		if diagnostics.RequestID(c.Request.Context()) != c.Writer.Header().Get("X-Request-ID") {
			t.Error("request context and response ID differ")
		}
		c.Status(http.StatusNoContent)
	})
	router.GET("/expected", func(c *gin.Context) { c.Status(http.StatusBadRequest) })
	router.POST("/blocked", func(c *gin.Context) { t.Error("CSRF protection did not abort") })
	router.GET("/failure", func(c *gin.Context) {
		diagnostics.Unexpected(c, "test.failure", errors.New(secret))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	})
	router.GET("/panic", func(c *gin.Context) { panic(secret) })
	router.GET("/panic-error", func(c *gin.Context) { panic(errors.New(secret)) })
	router.GET("/written", func(c *gin.Context) { c.String(http.StatusAccepted, "started"); panic(secret) })
	router.GET("/disconnected", func(c *gin.Context) {
		panic(&net.OpError{Op: "write", Net: "tcp", Err: syscall.EPIPE})
	})
	seen := map[string]bool{}
	for _, tc := range []struct {
		method, path, route, operation, body string
		status                               int
	}{
		{http.MethodGet, "/ok/" + secret, "/ok/:slug", "", "", 204},
		{http.MethodGet, "/expected", "/expected", "", "", 400},
		{http.MethodPost, "/blocked", "/blocked", "", `{"error":"cross-origin request forbidden"}`, 403},
		{http.MethodGet, "/missing/" + secret, "unmatched", "", "404 page not found", 404},
		{http.MethodGet, "/failure", "/failure", "test.failure", `{"error":"internal server error"}`, 500},
		{http.MethodGet, "/panic", "/panic", "http.recover", `{"error":"internal server error"}`, 500},
		{http.MethodGet, "/panic-error", "/panic-error", "http.recover", `{"error":"internal server error"}`, 500},
		{http.MethodGet, "/written", "/written", "http.recover", "started", 202},
		{http.MethodGet, "/disconnected", "/disconnected", "", "", 200},
	} {
		t.Run(tc.path, func(t *testing.T) {
			output.Reset()
			request := httptest.NewRequest(tc.method, tc.path+"?token="+secret, strings.NewReader(secret))
			request.Header.Set("X-Request-ID", secret)
			request.Header.Set("Authorization", "Bearer "+secret)
			request.Header.Set("Cookie", "access_token="+secret)
			request.Header.Set("User-Agent", secret)
			request.Header.Set("Sec-Fetch-Site", "cross-site")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.status || response.Body.String() != tc.body {
				t.Fatalf("got %d %q, want %d %q", response.Code, response.Body.String(), tc.status, tc.body)
			}
			id := response.Header().Get("X-Request-ID")
			if id == "" || id == secret || seen[id] {
				t.Fatalf("missing, trusted, or reused request ID: %q", id)
			}
			seen[id] = true
			if strings.Contains(output.String(), secret) {
				t.Fatalf("request data or panic value leaked: %s", output.String())
			}
			records := diagnosticRecords(t, &output)
			wantRecords := 1
			if tc.operation != "" {
				wantRecords++
			}
			if len(records) != wantRecords {
				t.Fatalf("got %d records, want %d: %s", len(records), wantRecords, output.String())
			}
			for _, record := range records {
				if record["request_id"] != id || record["route"] != tc.route || record["method"] != tc.method {
					t.Fatalf("wrong correlation attributes: %v", record)
				}
			}
			completion := records[len(records)-1]
			if completion["level"] != "INFO" || completion["status"] != float64(tc.status) || completion["duration_ms"] == nil {
				t.Fatalf("invalid completion record: %v", completion)
			}
			if tc.operation != "" && (records[0]["operation"] != tc.operation || records[0]["level"] != "ERROR") {
				t.Fatalf("invalid error record: %v", records[0])
			}
			if tc.operation == "http.recover" && (records[0]["stack"] == nil || records[0]["panic_type"] == nil) {
				t.Fatalf("panic diagnostics missing: %v", records[0])
			}
		})
	}
}

type failingAuthenticator struct{ err error }

func (auth failingAuthenticator) AuthenticateAccessToken(context.Context, string) (*models.User, error) {
	return nil, auth.err
}

func TestAuthenticationMiddlewareDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name           string
		err            error
		status, errors int
	}{
		{"unexpected failure", errors.New("sensitive database message"), 500, 1},
		{"invalid token", services.ErrUnauthenticated, 401, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			router := gin.New()
			router.Use(RequestDiagnostics(slog.New(slog.NewJSONHandler(&output, nil))), SafeRecovery())
			router.GET("/protected", RequireActiveUser(failingAuthenticator{tc.err}, "access_token"), func(c *gin.Context) { t.Error("authentication did not abort") })
			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			request.AddCookie(&http.Cookie{Name: "access_token", Value: "secret-token"})
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("got %d, want %d", response.Code, tc.status)
			}
			records := diagnosticRecords(t, &output)
			if len(records) != tc.errors+1 {
				t.Fatalf("unexpected records: %v", records)
			}
			if tc.errors == 1 && records[0]["operation"] != "auth.require_active_user" {
				t.Fatalf("missing operation: %v", records[0])
			}
			if strings.Contains(output.String(), "sensitive") || strings.Contains(output.String(), "secret-token") {
				t.Fatal("credentials or error message leaked")
			}
		})
	}
}
