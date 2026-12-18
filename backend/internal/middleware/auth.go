package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wardhana-org/ekstra/backend/internal/diagnostics"
	"github.com/wardhana-org/ekstra/backend/internal/models"
	"github.com/wardhana-org/ekstra/backend/internal/services"
)

type AccessAuthenticator interface {
	AuthenticateAccessToken(context.Context, string) (*models.User, error)
}

const authenticatedUserKey = "authenticated_user"

// RequireActiveUser checks the database-backed session on every request.
func RequireActiveUser(auth AccessAuthenticator, cookieName string) gin.HandlerFunc {
	if cookieName == "" {
		cookieName = "access_token"
	}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		token, err := c.Cookie(cookieName)
		if err != nil || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
			return
		}
		user, err := auth.AuthenticateAccessToken(c.Request.Context(), token)
		if err != nil {
			if errors.Is(err, services.ErrUnauthenticated) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
			} else {
				diagnostics.Unexpected(c, "auth.require_active_user", err)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			}
			return
		}
		if user.Status != "active" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "active account required"})
			return
		}
		c.Set(authenticatedUserKey, user)
		c.Next()
	}
}

func CurrentUser(c *gin.Context) *models.User {
	value, _ := c.Get(authenticatedUserKey)
	user, _ := value.(*models.User)
	return user
}
