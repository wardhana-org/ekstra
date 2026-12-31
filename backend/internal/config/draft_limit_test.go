package config

import "testing"

func TestPlatformDraftLimitConfiguration(t *testing.T) {
	for _, tc := range []struct {
		value   string
		want    int
		invalid bool
	}{{"", 20, false}, {"20", 20, false}, {"5", 5, false}, {"0", 0, true}, {"-1", 0, true}, {"bad", 0, true}} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("PLATFORM_DRAFT_LIMIT", tc.value)
			got, err := platformDraftLimitEnv()
			if (err != nil) != tc.invalid || got != tc.want {
				t.Fatalf("got %d, %v", got, err)
			}
		})
	}
}
