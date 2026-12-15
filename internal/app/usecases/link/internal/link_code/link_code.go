package linkcode

import "strings"

// GetLinkCodeFromURL extracts and returns the last segment of the linkCode URL path.
// For example, if linkCode is "https://example.com/abc123", it returns "abc123".
func GetLinkCodeFromURL(linkURL string) string {
	parts := strings.Split(strings.TrimRight(linkURL, "/"), "/")

	if len(parts) > 0 {
		return parts[len(parts)-1]
	}

	return ""
}
