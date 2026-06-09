package auth

import "testing"

func TestHashAndCheck(t *testing.T) {
	hash, err := HashPassword("secret123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !CheckPassword("secret123", hash) {
		t.Fatal("correct password should pass")
	}

	if CheckPassword("wrong", hash) {
		t.Fatal("wrong password should not pass")
	}
}
