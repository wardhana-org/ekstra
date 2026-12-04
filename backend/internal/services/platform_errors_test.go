package services

import (
	"errors"
	"fmt"
	"testing"

	"github.com/wardhana-org/ekstra/backend/internal/repository"
)

func TestPlatformServiceErrorTranslation(t *testing.T) {
	cases := []struct {
		name       string
		storageErr error
		serviceErr error
	}{
		{"not found", repository.ErrNotFound, ErrPlatformNotFound},
		{"duplicate owner", repository.ErrPlatformOwnerExists, ErrPlatformAlreadyOwned},
		{"duplicate slug", repository.ErrPlatformSlugTaken, ErrPlatformSlugTaken},
		{"inactive platform", repository.ErrPlatformInactive, ErrPlatformReadOnly},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			storageErr := fmt.Errorf("storage operation: %w", testCase.storageErr)
			serviceErr := mapPlatformRepositoryError(storageErr)
			if !errors.Is(serviceErr, testCase.serviceErr) {
				t.Fatalf("expected service error %v, got %v", testCase.serviceErr, serviceErr)
			}
			if errors.Is(serviceErr, testCase.storageErr) {
				t.Fatal("storage error crossed the service boundary")
			}
		})
	}
	unexpected := errors.New("unexpected storage failure")
	if mapPlatformRepositoryError(unexpected) != unexpected {
		t.Fatal("unexpected errors must reach the HTTP layer's generic error handler")
	}
	if mapPlatformRepositoryError(nil) != nil {
		t.Fatal("successful operation became an error")
	}
}
