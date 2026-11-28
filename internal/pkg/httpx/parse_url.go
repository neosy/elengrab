package httpx

import (
	"fmt"
	"net/url"
	"strings"
)

// IsValidURL reports whether rawURL is a valid HTTP or HTTPS URL.
func IsValidURL(rawURL string) bool {
	_, err := ParseURL(rawURL)
	return err == nil
}

// ParseURL parses rawURL and returns the parsed URL as a string.
func ParseURL(rawURL string) (string, error) {
	u, err := url.ParseRequestURI(strings.TrimSpace(rawURL))
	if err != nil {
		return "", err
	}

	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("invalid HTTP URL")
	}

	return u.String(), nil
}
