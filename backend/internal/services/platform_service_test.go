package services

import (
	"strings"
	"testing"
)

func TestPlatformNameValidation(t *testing.T) {
	for _, value := range []string{"", " \n ", strings.Repeat("x", 256), strings.Repeat("密", 256)} {
		if _, err := normalizePlatformName(value); err == nil {
			t.Fatal("invalid platform name accepted")
		}
	}
	for _, value := range []string{"A", strings.Repeat("密", 255)} {
		got, err := normalizePlatformName("  " + value + "  ")
		if err != nil || got != value {
			t.Fatalf("valid name rejected: %v", err)
		}
	}
}

func TestPlatformSlugValidation(t *testing.T) {
	for _, value := range []string{"", " ", "-slug", "slug-", "two--hyphens", "with spaces", "with_underscore", "日本語", "../account", "https://example.com", strings.Repeat("a", 256)} {
		if _, err := normalizePlatformSlug(value); err == nil {
			t.Fatalf("invalid slug accepted: %q", value)
		}
	}
	for _, value := range []string{"a", "123", "my-creator-123", strings.Repeat("a", 255)} {
		got, err := normalizePlatformSlug(" " + strings.ToUpper(value) + " ")
		if err != nil || got != value {
			t.Fatalf("slug normalization failed: %v", err)
		}
	}
}

func TestPlatformDescriptionNormalization(t *testing.T) {
	if normalizePlatformDescription(" \n ") != nil {
		t.Fatal("blank description should be absent")
	}
	value := normalizePlatformDescription("  first\n<script>plain text</script>  ")
	if value == nil || *value != "first\n<script>plain text</script>" {
		t.Fatal("description content was not preserved as text")
	}
}
