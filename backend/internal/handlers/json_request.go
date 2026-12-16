package handlers

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
)

func requireJSONContentType(c *gin.Context) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(c, http.StatusUnsupportedMediaType, "application/json required")
		return false
	}
	return true
}
