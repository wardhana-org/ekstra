package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/wardhana-org/ekstra/backend/internal/diagnostics"
	"github.com/wardhana-org/ekstra/backend/internal/middleware"
	"github.com/wardhana-org/ekstra/backend/internal/services"
)

type ContentHandler struct{ service *services.ContentService }

func NewContentHandler(service *services.ContentService) *ContentHandler {
	return &ContentHandler{service: service}
}

func contentID(c *gin.Context, name string) (int64, bool) {
	value, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || value <= 0 {
		writeInvalidRequest(c)
		return 0, false
	}
	return value, true
}

func writeContentError(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, services.ErrContentPending):
		diagnostics.Unexpected(c, operation, err)
		writeError(c, http.StatusServiceUnavailable, services.ErrContentPending.Error())
	case errors.Is(err, services.ErrInvalidContent):
		writeError(c, http.StatusUnprocessableEntity, services.ErrInvalidContent.Error())
	case errors.Is(err, services.ErrContentNotFound):
		writeError(c, http.StatusNotFound, services.ErrContentNotFound.Error())
	case errors.Is(err, services.ErrContentForbidden), errors.Is(err, services.ErrPlatformReadOnly):
		writeError(c, http.StatusForbidden, err.Error())
	case errors.Is(err, services.ErrContentConflict), errors.Is(err, services.ErrDraftKeyConflict):
		writeError(c, http.StatusConflict, err.Error())
	case errors.Is(err, services.ErrDraftLimit):
		writeError(c, http.StatusConflict, services.ErrDraftLimit.Error())
	default:
		writeInternalServerError(c, operation, err)
	}
}

func (h *ContentHandler) Delete(c *gin.Context) {
	id, ok := contentID(c, "contentId")
	if !ok {
		return
	}
	var request struct {
		ExpectedContentVersion int64 `json:"expectedContentVersion"`
	}
	if !decodeJSONRequest(c, &request) {
		return
	}
	if err := h.service.Delete(c.Request.Context(), middleware.CurrentUser(c).ID, id, request.ExpectedContentVersion); err != nil {
		writeContentError(c, "content.delete", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ContentHandler) Create(c *gin.Context) {
	platformID, ok := contentID(c, "platformId")
	if !ok {
		return
	}
	var request struct {
		ContentType string `json:"contentType"`
	}
	if !decodeJSONRequest(c, &request) {
		return
	}
	content, created, err := h.service.Create(c.Request.Context(), services.CreateVideoDraftInput{
		UserID: middleware.CurrentUser(c).ID, PlatformID: platformID, ContentType: request.ContentType, CreationKey: c.GetHeader("Idempotency-Key"),
	})
	if err != nil {
		writeContentError(c, "content.create", err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, gin.H{"content": content})
}

func (h *ContentHandler) List(c *gin.Context) {
	platformID, ok := contentID(c, "platformId")
	if !ok {
		return
	}
	var beforeID int64
	if values, provided := c.Request.URL.Query()["beforeId"]; provided {
		var err error
		if len(values) != 1 {
			writeInvalidRequest(c)
			return
		}
		beforeID, err = strconv.ParseInt(values[0], 10, 64)
		if err != nil || beforeID <= 0 {
			writeInvalidRequest(c)
			return
		}
	}
	page, err := h.service.List(c.Request.Context(), middleware.CurrentUser(c).ID, platformID, beforeID)
	if err != nil {
		writeContentError(c, "content.list", err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *ContentHandler) Get(c *gin.Context) {
	id, ok := contentID(c, "contentId")
	if !ok {
		return
	}
	content, err := h.service.Get(c.Request.Context(), middleware.CurrentUser(c).ID, id)
	if err != nil {
		writeContentError(c, "content.get", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"content": content})
}

func (h *ContentHandler) Update(c *gin.Context) {
	id, ok := contentID(c, "contentId")
	if !ok {
		return
	}
	var request struct {
		ExpectedContentVersion int64           `json:"expectedContentVersion"`
		Title                  json.RawMessage `json:"title"`
		Summary                json.RawMessage `json:"summary"`
	}
	if !decodeJSONRequest(c, &request) {
		return
	}
	input := services.UpdateVideoDraftInput{UserID: middleware.CurrentUser(c).ID, ContentID: id, ExpectedVersion: request.ExpectedContentVersion}
	if request.Title != nil {
		if bytes.Equal(request.Title, []byte("null")) {
			writeInvalidRequest(c)
			return
		}
		var title string
		if err := json.Unmarshal(request.Title, &title); err != nil {
			writeInvalidRequest(c)
			return
		}
		input.Title = &title
	}
	input.SummaryProvided = request.Summary != nil
	if input.SummaryProvided && !bytes.Equal(request.Summary, []byte("null")) {
		var summary string
		if err := json.Unmarshal(request.Summary, &summary); err != nil {
			writeInvalidRequest(c)
			return
		}
		input.Summary = &summary
	}
	content, err := h.service.Update(c.Request.Context(), input)
	if err != nil {
		writeContentError(c, "content.update", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"content": content})
}
