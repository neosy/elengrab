package cryptox

import (
	cryptorand "crypto/rand"
	mathrand "math/rand/v2"
)

const base62 = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// GenerateRandomBase62 generates a cryptographically secure random Base62 string.
func GenerateSecureRandomBase62(length uint8) (string, error) {
	result := make([]byte, length)
	randomBytes := make([]byte, length)

	_, err := cryptorand.Read(randomBytes)
	if err != nil {
		return "", err
	}

	for i, b := range randomBytes {
		result[i] = base62[int(b)%len(base62)]
	}

	return string(result), nil
}

// GenerateRandomBase62 generates a random Base62 string.
func GenerateRandomBase62(length uint8) string {
	result := make([]byte, length)

	for i := range result {
		result[i] = base62[mathrand.IntN(len(base62))]
	}

	return string(result)
}
