package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wardhana-org/ekstra/backend/internal/services"
)

const maxPlatformRequestBytes = 64 * 1024

// Keep strict decoding separate from Gin's permissive auth decoder: platform
// mutations must reject unknown fields, oversized bodies and extra JSON values.
func decodePlatformRequest(c *gin.Context, target any) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(c, http.StatusUnsupportedMediaType, "application/json required")
		return false
	}
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxPlatformRequestBytes))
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
	var trailingValue json.RawMessage
	if decoder.Decode(&trailingValue) != io.EOF {
		writeInvalidRequest(c)
		return false
	}
	return true
}

func (request UpdatePlatformRequest) toServiceInput(ownerID int64) (services.UpdatePlatformInput, error) {
	input := services.UpdatePlatformInput{OwnerUserID: ownerID}
	var err error
	input.Name, err = decodePlatformString(request.Name, false)
	if err != nil {
		return input, err
	}
	input.Description, err = decodePlatformString(request.Description, true)
	if err != nil {
		return input, err
	}
	if request.IsPublic != nil {
		var value bool
		if bytes.Equal(request.IsPublic, []byte("null")) {
			return input, errors.New("visibility cannot be null")
		}
		if err := json.Unmarshal(request.IsPublic, &value); err != nil {
			return input, err
		}
		input.IsPublic = &value
	}
	return input, nil
}

func decodePlatformString(raw json.RawMessage, allowNull bool) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	var value string
	if bytes.Equal(raw, []byte("null")) {
		if !allowNull {
			return nil, errors.New("field cannot be null")
		}
		// Explicit null clears a description; omitted fields stay nil.
		return &value, nil
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	return &value, nil
}
