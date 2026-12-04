package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wardhana-org/ekstra/backend/internal/middleware"
	"github.com/wardhana-org/ekstra/backend/internal/repository"
	"github.com/wardhana-org/ekstra/backend/internal/services"
)

// RegisterPlatformRoutes is shared by application startup and integration tests.
func RegisterPlatformRoutes(r *gin.Engine, auth *services.AuthService, platforms *services.PlatformService, cookies AuthCookieConfig) {
	h := &PlatformHandler{platforms: platforms}
	r.GET("/public/platforms/:slug", h.Public)
	owned := r.Group("", middleware.RequireActiveUser(auth, cookies.AccessTokenName))
	owned.POST("/platforms", h.Create)
	owned.GET("/me/platform", h.Owned)
	owned.PATCH("/me/platform", h.Update)
}

type PlatformHandler struct{ platforms *services.PlatformService }

// Bound and strictly decode mutation bodies, including unknown fields and trailing JSON.
func decodePlatformRequest(c *gin.Context, target any) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(c, http.StatusUnsupportedMediaType, "application/json required")
		return false
	}
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 64*1024))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(c, http.StatusRequestEntityTooLarge, "request too large")
		} else {
			writeInvalidRequest(c)
		}
		return false
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeInvalidRequest(c)
		return false
	}
	if decoder.Decode(new(json.RawMessage)) != io.EOF {
		writeInvalidRequest(c)
		return false
	}
	return true
}

func writePlatformError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidPlatform):
		writeError(c, 400, err.Error())
	case errors.Is(err, repository.ErrNotFound):
		writeError(c, 404, "platform not found")
	case errors.Is(err, repository.ErrPlatformInactive):
		writeError(c, 403, err.Error())
	case errors.Is(err, repository.ErrPlatformOwnerExists), errors.Is(err, repository.ErrPlatformSlugTaken):
		writeError(c, 409, err.Error())
	default:
		writeInternalServerError(c)
	}
}

func (h *PlatformHandler) Create(c *gin.Context) {
	var input struct {
		Name        string `json:"name"`
		Slug        string `json:"slug"`
		Description string `json:"description"`
	}
	if !decodePlatformRequest(c, &input) {
		return
	}
	p, err := h.platforms.Create(c.Request.Context(), middleware.CurrentUser(c).ID, input.Name, input.Slug, input.Description)
	if err != nil {
		writePlatformError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"platform": p})
}

func (h *PlatformHandler) Owned(c *gin.Context) {
	p, err := h.platforms.GetOwned(c.Request.Context(), middleware.CurrentUser(c).ID)
	if err != nil {
		writePlatformError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"platform": p})
}

func (h *PlatformHandler) Update(c *gin.Context) {
	var input struct {
		Name        json.RawMessage `json:"name"`
		Description json.RawMessage `json:"description"`
		IsPublic    json.RawMessage `json:"is_public"`
	}
	if !decodePlatformRequest(c, &input) {
		return
	}
	var patch repository.UpdatePlatformInput
	if input.Name != nil {
		var value string
		if bytes.Equal(input.Name, []byte("null")) || json.Unmarshal(input.Name, &value) != nil {
			writeInvalidRequest(c)
			return
		}
		patch.Name = &value
	}
	if input.Description != nil {
		var value string
		if !bytes.Equal(input.Description, []byte("null")) && json.Unmarshal(input.Description, &value) != nil {
			writeInvalidRequest(c)
			return
		}
		patch.Description = &value
	}
	if input.IsPublic != nil {
		var value bool
		if bytes.Equal(input.IsPublic, []byte("null")) || json.Unmarshal(input.IsPublic, &value) != nil {
			writeInvalidRequest(c)
			return
		}
		patch.IsPublic = &value
	}
	p, err := h.platforms.UpdateOwned(c.Request.Context(), middleware.CurrentUser(c).ID, patch)
	if err != nil {
		writePlatformError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"platform": p})
}

func (h *PlatformHandler) Public(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	p, err := h.platforms.GetPublic(c.Request.Context(), c.Param("slug"))
	if err != nil {
		writePlatformError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"platform": p})
}
