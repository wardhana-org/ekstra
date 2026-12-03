package auth

import (
	"encoding/base64"
	"testing"
)

func TestGeneratedTokens(t *testing.T) {
	seen := make(map[string]bool)
	for range 100 {
		token, err := GenerateRawToken()
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil || len(decoded) != 32 {
			t.Fatalf("expected 32 URL-safe random bytes: %v", err)
		}
		if seen[token] {
			t.Fatal("duplicate token generated")
		}
		seen[token] = true
	}
}

func TestHashToken(t *testing.T) {
	// Standard SHA-256 test vector; independent of the implementation.
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := HashToken("abc"); got != want {
		t.Fatalf("unexpected token digest: %s", got)
	}
	if HashToken("abc") == HashToken("abcd") {
		t.Fatal("different tokens shared a digest")
	}
}
