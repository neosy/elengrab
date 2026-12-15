package linkweb

import (
	"net/url"
	"strings"
)

func (u *linkWeb) isAbsURL(baseURL string) bool {
	if baseURL == "" {
		return false
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return false
	}

	return parsedURL.IsAbs()
}

func (u *linkWeb) shortURL(shortCode string) string {
	return strings.TrimSuffix(u.options.BaseShortURL, "/") + "/" + shortCode
}

func (u *linkWeb) shareURL(shortCode string) string {
	return strings.TrimSuffix(u.options.BaseShareURL, "/") + "/" + shortCode
}
