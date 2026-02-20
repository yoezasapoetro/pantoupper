package device

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
)

// GenerateAPIKey creates a cryptographically secure random API key.
// The key is 32 bytes (256 bits) encoded as URL-safe base64 without padding.
func GenerateAPIKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// ValidateAPIKey checks if the provided key is non-empty and of appropriate length.
// Returns an error if the key is invalid.
func validateAPIKey(key string) error {
	if len(key) == 0 {
		return errors.New("api key is required")
	}
	if len(key) < 32 {
		return errors.New("api key is too short")
	}
	return nil
}
