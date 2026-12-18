package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wardhana-org/ekstra/backend/internal/middleware"
	"github.com/wardhana-org/ekstra/backend/internal/services"
)

type PlatformHandler struct {
	platformService *services.PlatformService
}

func NewPlatformHandler(platformService *services.PlatformService) *PlatformHandler {
	return &PlatformHandler{platformService: platformService}
}

func writePlatformError(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidPlatform):
		writeError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrPlatformNotFound):
		writeError(c, http.StatusNotFound, err.Error())
	case errors.Is(err, services.ErrPlatformReadOnly):
		writeError(c, http.StatusForbidden, err.Error())
	case errors.Is(err, services.ErrPlatformAlreadyOwned), errors.Is(err, services.ErrPlatformSlugTaken):
		writeError(c, http.StatusConflict, err.Error())
	default:
		writeInternalServerError(c, operation, err)
	}
}

func (h *PlatformHandler) Create(c *gin.Context) {
	var request CreatePlatformRequest
	if !decodePlatformRequest(c, &request) {
		return
	}
	platform, err := h.platformService.Create(c.Request.Context(), services.CreatePlatformInput{
		OwnerUserID: middleware.CurrentUser(c).ID,
		Name:        request.Name,
		Slug:        request.Slug,
		Description: request.Description,
	})
	if err != nil {
		writePlatformError(c, "platform.create", err)
		return
	}
	c.JSON(http.StatusCreated, toPlatformResponse(platform))
}

func (h *PlatformHandler) Owned(c *gin.Context) {
	platform, err := h.platformService.GetOwned(c.Request.Context(), middleware.CurrentUser(c).ID)
	if err != nil {
		writePlatformError(c, "platform.owned", err)
		return
	}
	c.JSON(http.StatusOK, toPlatformResponse(platform))
}

func (h *PlatformHandler) Update(c *gin.Context) {
	var request UpdatePlatformRequest
	if !decodePlatformRequest(c, &request) {
		return
	}
	input, err := request.toServiceInput(middleware.CurrentUser(c).ID)
	if err != nil {
		writeInvalidRequest(c)
		return
	}
	platform, err := h.platformService.UpdateOwned(c.Request.Context(), input)
	if err != nil {
		writePlatformError(c, "platform.update", err)
		return
	}
	c.JSON(http.StatusOK, toPlatformResponse(platform))
}

func (h *PlatformHandler) Public(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	platform, err := h.platformService.GetPublic(c.Request.Context(), c.Param("slug"))
	if err != nil {
		writePlatformError(c, "platform.public", err)
		return
	}
	c.JSON(http.StatusOK, toPublicPlatformResponse(platform))
}
