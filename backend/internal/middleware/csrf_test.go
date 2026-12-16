package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestProtectAgainstCSRF(t *testing.T) {
	router := gin.New()
	router.Use(ProtectAgainstCSRF())
	router.Any("/test", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	for _, tc := range []struct {
		name, method, fetchSite, origin string
		want                            int
	}{
		{"cross-site POST", http.MethodPost, "cross-site", "", 403},
		{"same-site PATCH", http.MethodPatch, "same-site", "http://other.example.test:8080", 403},
		{"same-origin POST", http.MethodPost, "same-origin", "http://app.example.test:8080", 204},
		{"matching Origin fallback", http.MethodPost, "", "http://app.example.test:8080", 204},
		{"different Origin port", http.MethodPost, "", "http://app.example.test:8081", 403},
		{"null Origin", http.MethodPost, "", "null", 403},
		{"cross-site GET", http.MethodGet, "cross-site", "", 204},
		{"headerless server POST", http.MethodPost, "", "", 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, "http://app.example.test:8080/test", nil)
			if tc.fetchSite != "" {
				request.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			if tc.origin != "" {
				request.Header.Set("Origin", tc.origin)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.want {
				t.Fatalf("got %d, want %d: %s", response.Code, tc.want, response.Body.String())
			}
		})
	}
}
