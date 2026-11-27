package auth

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPassword(t *testing.T) {
	for _, invalid := range []string{"too short", strings.Repeat("é", 37)} {
		if _, err := HashPassword(invalid); err == nil {
			t.Fatal("accepted invalid password length")
		}
	}
	password := "fixture-password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if hash == password {
		t.Fatal("returned plaintext")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("different-password")); err == nil {
		t.Fatal("accepted a different password")
	}
}
