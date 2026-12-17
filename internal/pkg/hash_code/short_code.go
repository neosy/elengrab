package hashcode

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"hash/fnv"
	"math/rand"
	"strconv"
	"strings"
)

const (
	// Contains all lowercase and uppercase English letters and digits
	base62 = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	// Maximum length for the URL code
	maxShortCodeLength = 64
)

// GenerateShortCode generates a short, URL-safe string based on the hash of the input `key` string.
// It uses FNV-32, FNV-64, or SHA-256 depending on the requested length.
// This can be used to produce deterministic and compact identifiers (e.g., short codes for links).
//
// Parameters:
//   - key: a string to be hashed (e.g., a UUID, URL, or a combined string like uuid:url:timestamp).
//   - length: the desired length of the generated code. If 0, the default length (maxShortCodeLength) is used.
//   - deterministic: determines whether the generated code is deterministic;
//     when true, the same key always produces the same code.
//
// Returns:
//   - A URL-safe Base62-encoded string representing the hash of the input string.
//     If `key` is empty, an empty string is returned.
func GenerateShortCode(key string, length uint8, deterministic bool) string {
	// Check that the key is not an empty string
	if key == "" {
		return ""
	}

	// If length is 0, set the default length (maxShortCodeLength)
	if length == 0 || length > maxShortCodeLength {
		length = maxShortCodeLength
	}

	var code string
	if length <= 5 {
		code = hashFnv32ToBase62(key, length, deterministic)
	} else if length <= 8 {
		code = hashFnv64ToBase62(key, length, deterministic)
	} else if length <= 40 {
		code = hashSha256ToBase62(key, length, deterministic)
	} else {
		code = hashSha512ToBase62(key, length, deterministic)
	}

	return code
}

// GenerateHMACShortCode generates a short, URL-safe string based on the HMAC of the input `key` string.
// It uses HMAC-SHA256 with different truncation sizes depending on the requested length.
//
// Parameters:
//   - key: a string to be hashed (e.g., a UUID, URL, or a combined string like uuid:url:timestamp).
//   - length: the desired length of the generated code. If 0, the default length (maxShortCodeLength) is used.
//   - deterministic: determines whether the generated code is deterministic;
//     when true, the same key and secret always produce the same code.
//   - secret: a secret key used to generate the HMAC.
//
// Returns:
//   - A URL-safe Base62-encoded string representing the HMAC of the input string.
//     If `key` or `secret` is empty, an empty string is returned.
func GenerateHMACShortCode(key string, length uint8, deterministic bool, secret []byte) string {
	// Check that the key and secret are not empty
	if key == "" || len(secret) == 0 {
		return ""
	}

	// If length is 0, set the default length (maxShortCodeLength)
	if length == 0 || length > maxShortCodeLength {
		length = maxShortCodeLength
	}

	var code string
	if length <= 5 {
		code = hashHMACFnv32ToBase62(key, length, deterministic, secret)
	} else if length <= 8 {
		code = hashHMACFnv64ToBase62(key, length, deterministic, secret)
	} else if length <= 40 {
		code = hashHMACSHA256ToBase62(key, length, deterministic, secret)
	} else {
		code = hashHMACSHA512ToBase62(key, length, deterministic, secret)
	}

	return code
}

// Generate a random character (digit or letter)
func randomChar() string {
	return string(base62[rand.Intn(len(base62))])
}

// hashFnv32ToBase62
// Length up to 6 characters
func hashFnv32ToBase62(key string, length uint8, deterministic bool) string {
	if !deterministic {
		key += strconv.FormatUint(rand.Uint64(), 16)
	}

	// FNV-1a 32-bit hash
	h := fnv.New32a() // hash.Hash32
	h.Write([]byte(key))

	return encodeUint64ToBase62(uint64(h.Sum32()), length, 6)
}

// hashHMACFnv32ToBase62
// Length up to 6 characters
func hashHMACFnv32ToBase62(key string, length uint8, deterministic bool, secret []byte) string {
	if !deterministic {
		key += strconv.FormatUint(rand.Uint64(), 16)
	}

	// HMAC-SHA256 with FNV-1a 32-bit hash
	mac := hmac.New(sha256.New, secret)
	_, err := mac.Write([]byte(key))
	if err != nil {
		return ""
	}

	h := fnv.New32a()
	_, err = h.Write(mac.Sum(nil))
	if err != nil {
		return ""
	}

	return encodeUint64ToBase62(uint64(h.Sum32()), length, 6)
}

// encodeUint64ToBase62
func encodeUint64ToBase62(num uint64, length uint8, maxLength int) string {
	l := min(int(length), maxLength)

	code := ""
	if num == 0 {
		code = string(base62[0])
	} else {
		for num > 0 {
			code = string(base62[num%62]) + code
			num /= 62
		}
	}

	// Pad with '0' if shorter than length
	for len(code) < l {
		code = string(base62[0]) + code
	}

	// Trim if longer than length
	if len(code) > l {
		code = code[:l]
	}

	return code
}

// hashFnv64ToBase62
// Length up to 11 characters
func hashFnv64ToBase62(key string, length uint8, deterministic bool) string {
	if !deterministic {
		key += strconv.FormatUint(rand.Uint64(), 16)
	}

	// FNV-1a 64-bit hash
	h := fnv.New64a() // hash.Hash64
	h.Write([]byte(key))

	return encodeUint64ToBase62(h.Sum64(), length, 11)
}

// hashHMACFnv64ToBase62
// Length up to 11 characters
func hashHMACFnv64ToBase62(key string, length uint8, deterministic bool, secret []byte) string {
	if !deterministic {
		key += strconv.FormatUint(rand.Uint64(), 16)
	}

	// HMAC-SHA256 with FNV-1a 64-bit hash
	mac := hmac.New(sha256.New, secret)
	_, err := mac.Write([]byte(key))
	if err != nil {
		return ""
	}

	h := fnv.New64a()
	_, err = h.Write(mac.Sum(nil))
	if err != nil {
		return ""
	}

	return encodeUint64ToBase62(h.Sum64(), length, 11)
}

// hashSha256ToBase62
// Length up to 40 characters
func hashSha256ToBase62(key string, length uint8, deterministic bool) string {
	// Hash using SHA-256
	hash := sha256.Sum256([]byte(key))

	return encodeHashToBase64URL(hash[:], length, deterministic)
}

// hashHMACSHA256ToBase62
// Length up to 40 characters
func hashHMACSHA256ToBase62(key string, length uint8, deterministic bool, secret []byte) string {
	// Hash using HMAC-SHA256
	mac := hmac.New(sha256.New, secret)
	_, err := mac.Write([]byte(key))
	if err != nil {
		return ""
	}

	return encodeHashToBase64URL(mac.Sum(nil), length, deterministic)
}

// encodeHashToBase64URL
func encodeHashToBase64URL(hash []byte, length uint8, deterministic bool) string {
	// Encode to base64 (URL-safe), remove padding ('=' characters)
	code := base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(hash)

	// Replace '-' and '_' with random characters
	if deterministic {
		code = strings.ReplaceAll(code, "-", "")
		code = strings.ReplaceAll(code, "_", "")
	} else {
		// Можно добавить случайные символы для не детерминированного варианта
		code = strings.ReplaceAll(code, "-", randomChar())
		code = strings.ReplaceAll(code, "_", randomChar())
	}

	// Trim the code to the specified length
	if len(code) > int(length) {
		code = code[:length]
	}

	// Trim the code if it exceeds the maximum length
	if len(code) > maxShortCodeLength {
		code = code[:maxShortCodeLength]
	}

	return code
}

// hashSha512ToBase62
// Length up to 64 characters
func hashSha512ToBase62(key string, length uint8, deterministic bool) string {
	// Hash using SHA-512
	hash := sha512.Sum512([]byte(key))

	return encodeHashToBase64URL(hash[:], length, deterministic)
}

// hashHMACSHA512ToBase62
// Length up to 64 characters
func hashHMACSHA512ToBase62(key string, length uint8, deterministic bool, secret []byte) string {
	// Hash using HMAC-SHA512
	mac := hmac.New(sha512.New, secret)
	_, err := mac.Write([]byte(key))
	if err != nil {
		return ""
	}

	return encodeHashToBase64URL(mac.Sum(nil), length, deterministic)
}
