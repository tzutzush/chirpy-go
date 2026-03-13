package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTFlow(t *testing.T) {
	secret := "my-super-secret-key"
	userID := uuid.New()

	t.Run("Valid Token", func(t *testing.T) {
		// 1. Create a token valid for 1 hour
		token, err := MakeJWT(userID, secret, time.Hour)
		if err != nil {
			t.Fatalf("failed to make JWT: %v", err)
		}

		// 2. Validate it immediately
		returnedID, err := ValidateJWT(token, secret)
		if err != nil {
			t.Fatalf("failed to validate valid JWT: %v", err)
		}

		// 3. Ensure the IDs match
		if returnedID != userID {
			t.Errorf("expected UUID %v, got %v", userID, returnedID)
		}
	})

	t.Run("Expired Token", func(t *testing.T) {
		// Create a token that expired 1 hour ago
		token, err := MakeJWT(userID, secret, -time.Hour)
		if err != nil {
			t.Fatalf("failed to make JWT: %v", err)
		}

		// Validation should fail
		_, err = ValidateJWT(token, secret)
		if err == nil {
			t.Error("expected error for expired token, but got nil")
		}
	})

	t.Run("Wrong Secret", func(t *testing.T) {
		token, _ := MakeJWT(userID, secret, time.Hour)

		// Try to validate with the wrong secret
		_, err := ValidateJWT(token, "the-wrong-secret")
		if err == nil {
			t.Error("expected error when validating with wrong secret, but got nil")
		}
	})

	t.Run("Malformed Token", func(t *testing.T) {
		_, err := ValidateJWT("not-a-real-token-string", secret)
		if err == nil {
			t.Error("expected error for malformed token, but got nil")
		}
	})
}
