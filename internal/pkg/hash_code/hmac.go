package hashcode

import (
	"crypto/hmac"
	"crypto/sha256"
)

// GenerateHMACSHA256Code generates a deterministic HMAC-SHA256 code.
// The same key and secret always produce the same code.
func GenerateHMACSHA256Code(key string, secret []byte) []byte {
	if key == "" || len(secret) == 0 {
		return nil
	}

	mac := hmac.New(sha256.New, secret)
	_, err := mac.Write([]byte(key))
	if err != nil {
		return nil
	}

	return mac.Sum(nil)
}
