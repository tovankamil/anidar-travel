package utils

import (
	"testing"
)

func TestPasswordHashing(t *testing.T) {
	password := "Bismillah2026!"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if !CheckPasswordHash(password, hash) {
		t.Fatal("Expected password hash verification to succeed")
	}

	if CheckPasswordHash("WrongPassword!", hash) {
		t.Fatal("Expected password hash verification to fail for incorrect password")
	}
}
