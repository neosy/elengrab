package link

import (
	"net/url"
	"strings"

	dlink "github.com/neosy/elengrab/internal/domain/link"
)

func (u *link) linkURL(shortCode string, baseURL string) string {
	baseURL = u.resolveBaseURL(baseURL)

	if baseURL == "" {
		return ""
	}

	return baseURL + "/" + shortCode
}

func (u *link) isAbsURL(baseURL string) bool {
	baseURL = u.resolveBaseURL(baseURL)

	if baseURL == "" {
		return false
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return false
	}

	return parsedURL.IsAbs()
}

func (u *link) shouldMatchLinkURL(link *dlink.Link, baseURL string) bool {
	if link == nil || !link.IsMatchShortURL {
		return false
	}

	baseURL = u.resolveBaseURL(baseURL)

	if baseURL == "" {
		return false
	}

	return u.isAbsURL(baseURL)
}

func (u *link) resolveBaseURL(baseURL string) string {
	if baseURL == "" {
		baseURL = u.options.BaseURL
	}

	return strings.TrimSuffix(baseURL, "/")
}
