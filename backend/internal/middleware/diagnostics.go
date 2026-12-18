package middleware

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wardhana-org/ekstra/backend/internal/diagnostics"
)

func RequestDiagnostics(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		id := rand.Text()
		c.Header("X-Request-ID", id)
		c.Request = c.Request.WithContext(diagnostics.WithRequest(c.Request.Context(), logger, id))
		defer func() { diagnostics.Complete(c, time.Since(started)) }()
		c.Next()
	}
}

// SafeRecovery disables Gin's request/panic dumps while preserving its special
// handling for broken connections, which cannot receive another response.
func SafeRecovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, value any) {
		diagnostics.RecoveredPanic(c, value)
		if c.Writer.Written() {
			c.Abort()
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	})
}
