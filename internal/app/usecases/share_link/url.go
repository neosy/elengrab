package sharelink

import (
	"net/url"
	"strings"
)

func (u *shareLink) isAbsURL(baseURL string) bool {
	if baseURL == "" {
		return false
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return false
	}

	return parsedURL.IsAbs()
}

func (u *shareLink) shortURL(shortCode string) string {
	return strings.TrimSuffix(u.options.BaseShortURL, "/") + "/" + shortCode
}

func (u *shareLink) shareURL(shortCode string) string {
	return strings.TrimSuffix(u.options.BaseShareURL, "/") + "/" + shortCode
}
