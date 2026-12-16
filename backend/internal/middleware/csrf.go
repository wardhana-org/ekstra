package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ProtectAgainstCSRF applies Go's browser-source checks before handlers run.
func ProtectAgainstCSRF() gin.HandlerFunc {
	protection := http.NewCrossOriginProtection()
	return func(c *gin.Context) {
		if err := protection.Check(c.Request); err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "cross-origin request forbidden"})
			return
		}
		c.Next()
	}
}
