package hasher

import "testing"

func TestHashPassword(t *testing.T) {
	password := "mySecurePassword123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}
	if hash == "" {
		t.Fatal("Expected hash, got empty string")
	}
	if hash == password {
		t.Fatal("Hash is equal to original password")
	}

	hash2, _ := HashPassword(password)
	if hash == hash2 {
		t.Fatal("Expected different hashes for same password due to salt")
	}
}

func TestCheckPassword(t *testing.T) {
	password := "mySecurePassword123"
	wrongPassword := "wrongPassword"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	if !CheckPassword(password, hash) {
		t.Fatal("CheckPassword returned false for correct password")
	}

	if CheckPassword(wrongPassword, hash) {
		t.Fatal("CheckPassword returned true for incorrect password")
	}
}
