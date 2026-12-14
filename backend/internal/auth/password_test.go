package auth

import "testing"

func TestHashPassword_ProducesVerifiableHash(t *testing.T) {
	hash, err := HashPassword("Correct-Horse-Battery-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hash == "" {
		t.Fatalf("expected a non-empty hash")
	}
	if hash == "Correct-Horse-Battery-1" {
		t.Fatalf("password must never be stored as plain text")
	}
	if !CheckPassword(hash, "Correct-Horse-Battery-1") {
		t.Fatalf("expected the correct password to verify against its own hash")
	}
}

func TestCheckPassword_RejectsWrongPassword(t *testing.T) {
	hash, err := HashPassword("Correct-Horse-Battery-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if CheckPassword(hash, "wrong-password") {
		t.Fatalf("expected a wrong password to fail verification")
	}
}

func TestHashPassword_SameInputProducesDifferentHashes(t *testing.T) {

	h1, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	h2, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h1 == h2 {
		t.Fatalf("expected bcrypt salting to produce distinct hashes for identical input")
	}
	if !CheckPassword(h1, "same-password") || !CheckPassword(h2, "same-password") {
		t.Fatalf("both independently-salted hashes must still verify the same password")
	}
}
