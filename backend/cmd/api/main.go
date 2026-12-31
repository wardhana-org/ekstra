package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/wardhana-org/ekstra/backend/internal/config"
	"github.com/wardhana-org/ekstra/backend/internal/database"
	"github.com/wardhana-org/ekstra/backend/internal/handlers"
	"github.com/wardhana-org/ekstra/backend/internal/middleware"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
	"github.com/wardhana-org/ekstra/backend/internal/services"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load configuration: ", err)
	}

	ctx := context.Background()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}
	defer db.Close()

	// config
	authCookieConfig := handlers.DefaultAuthCookieConfig()
	authCookieConfig.Domain = cfg.AuthCookieDomain
	authCookieConfig.Secure = cfg.AuthCookieSecure
	authCookieConfig.SameSite = cfg.AuthCookieSameSite

	//router init
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	router := gin.New()
	router.Use(middleware.RequestDiagnostics(logger), middleware.SafeRecovery(), middleware.ProtectAgainstCSRF())
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatal("failed to configure trusted proxies: ", err)
	}

	// create repositories
	userRepository := repository.NewUserRepository(db)
	authRepository := repository.NewAuthRepository(db)
	platformRepository := repository.NewPlatformRepository(db)
	contentRepository := repository.NewContentRepository(db, cfg.PlatformDraftLimit)

	// create services
	authService := services.NewAuthService(userRepository, authRepository)
	platformService := services.NewPlatformService(platformRepository)
	contentService := services.NewContentService(contentRepository)

	// create handlers
	webAuthHandler := handlers.NewWebAuthHandler(authService, authCookieConfig)
	platformHandler := handlers.NewPlatformHandler(platformService)
	contentHandler := handlers.NewContentHandler(contentService)

	// register routes
	router.GET("/live", handlers.Live())
	router.GET("/ready", handlers.Ready(db))
	router.POST("/auth/login", webAuthHandler.Login)
	router.POST("/auth/register", webAuthHandler.Register)
	router.GET("/auth/me", webAuthHandler.Me)
	router.POST("/auth/refresh", webAuthHandler.Refresh)
	router.POST("/auth/logout", webAuthHandler.Logout)
	router.GET("/public/platforms/:slug", platformHandler.Public)

	creatorRoutes := router.Group("", middleware.RequireActiveUser(authService, authCookieConfig.AccessTokenName))
	creatorRoutes.POST("/platforms", platformHandler.Create)
	creatorRoutes.GET("/me/platform", platformHandler.Owned)
	creatorRoutes.PATCH("/me/platform", platformHandler.Update)
	creatorRoutes.POST("/platforms/:platformId/content", contentHandler.Create)
	creatorRoutes.GET("/platforms/:platformId/content", contentHandler.List)
	creatorRoutes.GET("/content/:contentId", contentHandler.Get)
	creatorRoutes.PATCH("/content/:contentId", contentHandler.Update)
	creatorRoutes.DELETE("/content/:contentId", contentHandler.Delete)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("failed to start server: ", err)
	}
}
