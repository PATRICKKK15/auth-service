package auth

import "testing"

func TestGenerateTOTP(t *testing.T) {
	key, err := GenerateTOTP("test@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if key.Secret == "" {
		t.Fatal("secret should not be empty")
	}
	if key.QRURL == "" {
		t.Fatal("qr url should not be empty")
	}
}
