package linkcode

import (
	"fmt"
	"time"

	hashcode "github.com/neosy/elengrab/internal/pkg/hash_code"
)

const (
	// Min length in characters in the link code
	minLinkCodeLength uint8 = 4
)

// GenerateLinkCode generates a link code based on a unique prefix and URL.
//   - uniquePrefix - ensures uniqueness even for identical URLs;
//   - len - specifies the desired code length; if greater than zero but less than
//     minLinkCodeLength, the minimum allowed length is used.
//   - deterministic - determines whether the generated code is deterministic;
//     when true, the same prefix and URL always produce the same code;
//     when false, a timestamp is added to generate a different code on each call.
//
// The generated code length is at least minLinkCodeLength.
func GenerateLinkCode(url string, uniquePrefix string, len uint8, deterministic bool) string {
	linkCodeLength := uint8(0)

	// If a length (len) is provided and greater than zero — use it
	if len > 0 {
		linkCodeLength = len
	}

	// Minimum allowed length is minLinkCodeLength; if less is provided — enforce the minimum
	if linkCodeLength > 0 && linkCodeLength < minLinkCodeLength {
		linkCodeLength = minLinkCodeLength
	}

	// Combine UUID, URL, and timestamp into a single string
	var combinedKey string
	if deterministic {
		combinedKey = fmt.Sprintf("%s:%s", uniquePrefix, url)
	} else {
		combinedKey = fmt.Sprintf("%s:%s:%d", uniquePrefix, url, time.Now().UTC().UnixNano())
	}

	// Generate link code using the combined string
	return hashcode.GenerateShortCode(combinedKey, linkCodeLength, deterministic)
}
