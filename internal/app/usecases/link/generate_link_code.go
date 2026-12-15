package link

import linkcode "github.com/neosy/elengrab/internal/app/usecases/link/internal/link_code"

// GenerateLinkCode generates a link code based on a unique prefix and URL.
//   - uniquePrefix - ensures uniqueness even for identical URLs;
//   - len - specifies the desired code length; if greater than zero but less than
//     minLinkCodeLength, the minimum allowed length is used.
//   - deterministic - determines whether the generated code is deterministic;
//     when true, the same prefix and URL always produce the same code;
//     when false, a timestamp is added to generate a different code on each call.
//
// The generated code length is at least minLinkCodeLength.
func (u *link) GenerateLinkCode(url string, uniquePrefix string, length uint8, deterministic bool) string {
	return linkcode.GenerateLinkCode(uniquePrefix, url, length, deterministic)
}
