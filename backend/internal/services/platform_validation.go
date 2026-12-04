package services

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxPlatformNameLength = 255
	maxPlatformSlugLength = 255
)

var platformSlugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func normalizePlatformName(value string) (string, error) {
	value = strings.TrimSpace(value)
	length := utf8.RuneCountInString(value)
	if !utf8.ValidString(value) || length < 1 || length > maxPlatformNameLength {
		return "", ErrInvalidPlatform
	}
	return value, nil
}

func normalizePlatformSlug(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) > maxPlatformSlugLength || !platformSlugPattern.MatchString(value) {
		return "", ErrInvalidPlatform
	}
	return value, nil
}

func normalizePlatformDescription(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}
