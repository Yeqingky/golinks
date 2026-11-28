package session

import (
	"testing"
)

func TestSignAndVerify(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	token, err := Sign(secret, "admin")
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}

	username, err := Verify(secret, token)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if username != "admin" {
		t.Fatalf("username = %q, want admin", username)
	}
}

func TestVerifyRejectsWrongSecret(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	token, err := Sign(secret, "admin")
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}

	if _, err := Verify([]byte("fedcba9876543210fedcba9876543210"), token); err == nil {
		t.Fatal("Verify() accepted a token signed with another secret")
	}
}

func TestVerifyRejectsTamperedToken(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	token, err := Sign(secret, "admin")
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}

	tampered := token[:len(token)-1] + "x"
	if _, err := Verify(secret, tampered); err == nil {
		t.Fatal("Verify() accepted a tampered token")
	}
}
