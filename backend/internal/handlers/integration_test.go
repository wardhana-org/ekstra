//go:build integration

package handlers

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wardhana-org/ekstra/backend/internal/middleware"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
	"github.com/wardhana-org/ekstra/backend/internal/services"
	"github.com/wardhana-org/ekstra/backend/internal/testutil"
)

type apiFixture struct {
	db     *pgxpool.Pool
	router http.Handler
	logs   *bytes.Buffer
}

func newAPIFixture(t *testing.T) *apiFixture {
	return newAPIFixtureWithDraftLimit(t, 20)
}

func newAPIFixtureWithDraftLimit(t *testing.T, limit int) *apiFixture {
	t.Helper()
	database := testutil.NewDatabase(t)
	userRepository := repository.NewUserRepository(database)
	authRepository := repository.NewAuthRepository(database)
	platformRepository := repository.NewPlatformRepository(database)
	authService := services.NewAuthService(userRepository, authRepository)
	platformService := services.NewPlatformService(platformRepository)
	contentService := services.NewContentService(repository.NewContentRepository(database, limit))
	cookies := DefaultAuthCookieConfig()
	authHandler := NewWebAuthHandler(authService, cookies)
	platformHandler := NewPlatformHandler(platformService)
	contentHandler := NewContentHandler(contentService)

	router := gin.New()
	logs := new(bytes.Buffer)
	router.Use(middleware.RequestDiagnostics(slog.New(slog.NewJSONHandler(logs, nil))), middleware.SafeRecovery(), middleware.ProtectAgainstCSRF())
	if err := router.SetTrustedProxies(nil); err != nil {
		t.Fatal(err)
	}
	router.GET("/live", Live())
	router.GET("/ready", Ready(database))
	router.POST("/auth/register", authHandler.Register)
	router.POST("/auth/login", authHandler.Login)
	router.GET("/auth/me", authHandler.Me)
	router.POST("/auth/refresh", authHandler.Refresh)
	router.POST("/auth/logout", authHandler.Logout)
	router.GET("/public/platforms/:slug", platformHandler.Public)

	creatorRoutes := router.Group("", middleware.RequireActiveUser(authService, cookies.AccessTokenName))
	creatorRoutes.POST("/platforms", platformHandler.Create)
	creatorRoutes.GET("/me/platform", platformHandler.Owned)
	creatorRoutes.PATCH("/me/platform", platformHandler.Update)
	creatorRoutes.POST("/platforms/:platformId/content", contentHandler.Create)
	creatorRoutes.GET("/platforms/:platformId/content", contentHandler.List)
	creatorRoutes.GET("/content/:contentId", contentHandler.Get)
	creatorRoutes.PATCH("/content/:contentId", contentHandler.Update)
	creatorRoutes.DELETE("/content/:contentId", contentHandler.Delete)
	return &apiFixture{db: database, router: router, logs: logs}
}

func (fixture *apiFixture) request(method, path string, body []byte, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "api-integration-test")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	return fixture.serve(request)
}

func (fixture *apiFixture) serve(request *http.Request) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	fixture.router.ServeHTTP(response, request)
	return response
}

func requireStatus(t *testing.T, response *httptest.ResponseRecorder, expected int) {
	t.Helper()
	if response.Code != expected {
		t.Fatalf("status %d, want %d; body: %s", response.Code, expected, response.Body.String())
	}
}

func responseCookie(t *testing.T, response *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("missing %s cookie", name)
	return nil
}

func (fixture *apiFixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := fixture.db.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (fixture *apiFixture) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var count int
	if err := fixture.db.QueryRow(t.Context(), sql, args...).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}
