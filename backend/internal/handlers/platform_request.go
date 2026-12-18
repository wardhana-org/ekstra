package handlers

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/wardhana-org/ekstra/backend/internal/services"
)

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
