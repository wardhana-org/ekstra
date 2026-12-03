package auth

import (
	"strings"
	"testing"
)

func TestPasswordHashAndVerify(t *testing.T) {
	const password = "a long 密码 password"
	first, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("password hashes must have independent salts")
	}
	if strings.Contains(first, password) || !strings.HasPrefix(first, "$argon2id$") {
		t.Fatal("expected an Argon2id hash without plaintext")
	}
	if err := VerifyPassword(first, password); err != nil {
		t.Fatalf("correct password rejected: %v", err)
	}
	for _, wrong := range []string{"a different password", "", strings.Repeat("x", 1025)} {
		if VerifyPassword(first, wrong) == nil {
			t.Fatal("invalid password accepted")
		}
	}
	needs, err := PasswordNeedsRehash(first)
	if err != nil || needs {
		t.Fatalf("current hash should not need rehash: %v, %v", needs, err)
	}
	older := strings.Replace(first, "t=2", "t=1", 1)
	needs, err = PasswordNeedsRehash(older)
	if err != nil || !needs {
		t.Fatalf("older parameters should need rehash: %v, %v", needs, err)
	}
}

func TestPasswordByteLimit(t *testing.T) {
	for _, password := range []string{"", strings.Repeat("x", 1025), strings.Repeat("密", 342)} {
		if _, err := HashPassword(password); err == nil {
			t.Fatal("invalid password length accepted")
		}
	}
	password := strings.Repeat("x", 1024)
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyPassword(hash, password); err != nil {
		t.Fatal(err)
	}
}

func TestMalformedPasswordHashesAreRejected(t *testing.T) {
	hash, err := HashPassword("correct-password-123")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"empty": "", "truncated": "$argon2id$v=19",
		"algorithm":            strings.Replace(hash, "argon2id", "bcrypt", 1),
		"version":              strings.Replace(hash, "v=19", "v=18", 1),
		"memory too low":       strings.Replace(hash, "m=19456", "m=1", 1),
		"memory too high":      strings.Replace(hash, "m=19456", "m=4294967295", 1),
		"zero iterations":      strings.Replace(hash, "t=2", "t=0", 1),
		"excessive iterations": strings.Replace(hash, "t=2", "t=11", 1),
		"zero lanes":           strings.Replace(hash, "p=1", "p=0", 1),
		"excessive lanes":      strings.Replace(hash, "p=1", "p=5", 1),
		"unknown parameter":    strings.Replace(hash, "p=1", "x=1", 1),
		"invalid encoding":     hash + "!",
		"short salt and key":   "$argon2id$v=19$m=19456,t=2,p=1$YQ$YQ",
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			if VerifyPassword(value, "correct-password-123") == nil {
				t.Fatal("malformed hash accepted")
			}
			if _, err := PasswordNeedsRehash(value); err == nil {
				t.Fatal("malformed hash accepted for rehash inspection")
			}
		})
	}
}
