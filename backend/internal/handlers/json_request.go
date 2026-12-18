package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

const maxJSONRequestBytes = 64 * 1024

// decodeJSONRequest bounds the body, accepts exactly one object, rejects unknown
// fields, and preserves validation declared by the endpoint's binding tags.
func decodeJSONRequest(c *gin.Context, target any) bool {
	if !requireJSONContentType(c) {
		return false
	}
	if c.Request.Body == nil {
		writeInvalidRequest(c)
		return false
	}
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONRequestBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(c, http.StatusRequestEntityTooLarge, "request too large")
		} else {
			writeInvalidRequest(c)
		}
		return false
	}
	data = bytes.Trim(data, " \t\r\n")
	if len(data) == 0 || data[0] != '{' {
		writeInvalidRequest(c)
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
	if err := binding.Validator.ValidateStruct(target); err != nil {
		writeInvalidRequest(c)
		return false
	}
	return true
}

func requireJSONContentType(c *gin.Context) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(c, http.StatusUnsupportedMediaType, "application/json required")
		return false
	}
	return true
}
