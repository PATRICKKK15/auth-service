package store

import (
	"testing"
)

func TestSave(t *testing.T) {
	s := New()

	err := s.Save(User{Email: "a@b.com", PasswordHash: "hash"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSaveDuplicateReturnsError(t *testing.T) {
	s := New()
	user := User{Email: "a@b.com", PasswordHash: "hash"}

	s.Save(user)
	err := s.Save(user)

	if err != ErrUserExists {
		t.Fatalf("expected ErrUserExists, got: %v", err)
	}
}

func TestFind(t *testing.T) {
	s := New()
	s.Save(User{Email: "a@b.com", PasswordHash: "hash123"})

	user, err := s.Find("a@b.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.PasswordHash != "hash123" {
		t.Fatalf("wrong hash: %s", user.PasswordHash)
	}
}

func TestFindMissingReturnsError(t *testing.T) {
	s := New()

	_, err := s.Find("nobody@example.com")
	if err != ErrUserNotFound {
		t.Fatalf("expected ErrUserNotFound, got: %v", err)
	}
}

func TestUpdate(t *testing.T) {
	s := New()
	s.Save(User{Email: "a@b.com", PasswordHash: "old"})

	err := s.Update(User{Email: "a@b.com", PasswordHash: "new", TOTPSecret: "secret"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	user, _ := s.Find("a@b.com")
	if user.TOTPSecret != "secret" {
		t.Fatalf("totp secret not updated")
	}
}
